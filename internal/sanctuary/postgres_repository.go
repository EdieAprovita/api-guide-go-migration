package sanctuary

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct{ pool *pgxpool.Pool }

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}
func (r *PostgresRepository) Ready(ctx context.Context) error { return r.pool.Ping(ctx) }

const sanctuarySelect = `SELECT ci.id,ci.author_id,s.sanctuary_name,COALESCE(s.address,''),ST_X(ci.location::geometry),ST_Y(ci.location::geometry),s.image,s.type_of_sanctuary,s.animals,s.capacity,s.caretakers,s.contact,
	COALESCE((SELECT array_agg(rv.id ORDER BY rv.created_at DESC,rv.id DESC) FROM reviews rv WHERE rv.entity_type='Sanctuary' AND rv.entity_id=ci.id),ARRAY[]::text[]),
	COALESCE((SELECT round(avg(rv.rating)::numeric,2)::double precision FROM reviews rv WHERE rv.entity_type='Sanctuary' AND rv.entity_id=ci.id),ci.rating::double precision),
	(SELECT count(*)::integer FROM reviews rv WHERE rv.entity_type='Sanctuary' AND rv.entity_id=ci.id),ci.created_at,ci.updated_at
	FROM catalog_items ci JOIN sanctuaries s ON s.item_id=ci.id WHERE ci.id=$1 AND ci.kind='Sanctuary'`

func (r *PostgresRepository) FindByID(ctx context.Context, id string) (Sanctuary, error) {
	id, err := sanctuaryID(id)
	if err != nil {
		return Sanctuary{}, ErrNotFound
	}
	item, err := scanSanctuary(r.pool.QueryRow(ctx, sanctuarySelect, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Sanctuary{}, ErrNotFound
	}
	return item, err
}
func (r *PostgresRepository) List(ctx context.Context) ([]Sanctuary, error) {
	rows, err := r.pool.Query(ctx, `SELECT ci.id FROM catalog_items ci JOIN sanctuaries s ON s.item_id=ci.id WHERE ci.kind='Sanctuary' ORDER BY ci.created_at DESC,ci.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	var items []Sanctuary
	for _, id := range ids {
		item, err := scanSanctuary(r.pool.QueryRow(ctx, sanctuarySelect, id))
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}
func (r *PostgresRepository) Create(ctx context.Context, item Sanctuary) (Sanctuary, error) {
	if item.ID.IsZero() {
		item.ID = objectid.NewObjectID()
	}
	if item.Author.IsZero() {
		return Sanctuary{}, ErrNotFound
	}
	if item.Capacity < 0 {
		return Sanctuary{}, errors.New("invalid sanctuary capacity")
	}
	if math.IsNaN(item.Rating) || math.IsInf(item.Rating, 0) || item.Rating < 0 || item.Rating > 5 {
		return Sanctuary{}, errors.New("invalid sanctuary rating")
	}
	if err := validateSanctuaryLocation(item.Location); err != nil {
		return Sanctuary{}, err
	}
	animals, err := json.Marshal(nonNilAnimals(item.Animals))
	if err != nil {
		return Sanctuary{}, err
	}
	contact, err := json.Marshal(nonNilContacts(item.Contact))
	if err != nil {
		return Sanctuary{}, err
	}
	now := time.Now().UTC()
	lon, lat := sanctuaryCoordinates(item.Location)
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Sanctuary{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	_, err = tx.Exec(ctx, `INSERT INTO catalog_items(id,kind,author_id,location,rating,num_reviews,created_at,updated_at) VALUES($1,'Sanctuary',$2,CASE WHEN $3::boolean THEN ST_SetSRID(ST_MakePoint($4::double precision,$5::double precision),4326)::geography ELSE NULL END,$6,0,$7,$7)`, item.ID.Hex(), item.Author.Hex(), item.Location != nil, lon, lat, item.Rating, now)
	if err != nil {
		return Sanctuary{}, mapSanctuaryError(err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO sanctuaries(item_id,sanctuary_name,address,image,type_of_sanctuary,animals,capacity,caretakers,contact) VALUES($1,$2,NULLIF($3,''),$4,$5,$6::jsonb,$7,$8,$9::jsonb)`, item.ID.Hex(), strings.TrimSpace(item.SanctuaryName), strings.TrimSpace(item.Address), strings.TrimSpace(item.Image), strings.TrimSpace(item.TypeofSanctuary), string(animals), item.Capacity, nonNilStrings(item.Caretakers), string(contact))
	if err != nil {
		return Sanctuary{}, mapSanctuaryError(err)
	}
	if _, err = tx.Exec(ctx, `INSERT INTO catalog_review_entity_types(item_id,catalog_kind,entity_type) VALUES($1,'Sanctuary','Sanctuary')`, item.ID.Hex()); err != nil {
		return Sanctuary{}, mapSanctuaryError(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Sanctuary{}, mapSanctuaryError(err)
	}
	return r.FindByID(ctx, item.ID.Hex())
}
func (r *PostgresRepository) Update(ctx context.Context, id string, p UpdatePatch) (Sanctuary, error) {
	id, err := sanctuaryID(id)
	if err != nil {
		return Sanctuary{}, ErrNotFound
	}
	if p.Capacity != nil && *p.Capacity < 0 {
		return Sanctuary{}, errors.New("invalid sanctuary capacity")
	}
	if err := validateSanctuaryLocation(p.Location); err != nil {
		return Sanctuary{}, err
	}
	var animals, contact any
	if p.Animals != nil {
		value, e := json.Marshal(nonNilAnimals(*p.Animals))
		if e != nil {
			return Sanctuary{}, e
		}
		animals = string(value)
	}
	if p.Contact != nil {
		value, e := json.Marshal(nonNilContacts(*p.Contact))
		if e != nil {
			return Sanctuary{}, e
		}
		contact = string(value)
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Sanctuary{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	lon, lat := sanctuaryCoordinates(p.Location)
	result, err := tx.Exec(ctx, `UPDATE catalog_items SET location=CASE WHEN $2 THEN ST_SetSRID(ST_MakePoint($3::double precision,$4::double precision),4326)::geography ELSE location END,updated_at=$5 WHERE id=$1 AND kind='Sanctuary'`, id, p.Location != nil, lon, lat, time.Now().UTC())
	if err != nil {
		return Sanctuary{}, mapSanctuaryError(err)
	}
	if result.RowsAffected() == 0 {
		return Sanctuary{}, ErrNotFound
	}
	_, err = tx.Exec(ctx, `UPDATE sanctuaries SET sanctuary_name=CASE WHEN $2 THEN btrim($3) ELSE sanctuary_name END,address=CASE WHEN $4 THEN NULLIF(btrim($5),'') ELSE address END,image=CASE WHEN $6 THEN btrim($7) ELSE image END,type_of_sanctuary=CASE WHEN $8 THEN btrim($9) ELSE type_of_sanctuary END,animals=CASE WHEN $10 THEN $11::jsonb ELSE animals END,capacity=CASE WHEN $12 THEN $13 ELSE capacity END,caretakers=CASE WHEN $14 THEN $15::text[] ELSE caretakers END,contact=CASE WHEN $16 THEN $17::jsonb ELSE contact END WHERE item_id=$1`, id, p.SanctuaryName != nil, optionalSanctuaryString(p.SanctuaryName), p.Address != nil, optionalSanctuaryString(p.Address), p.Image != nil, optionalSanctuaryString(p.Image), p.TypeofSanctuary != nil, optionalSanctuaryString(p.TypeofSanctuary), p.Animals != nil, animals, p.Capacity != nil, optionalSanctuaryInt(p.Capacity), p.Caretakers != nil, nonNilStrings(optionalSanctuaryStrings(p.Caretakers)), p.Contact != nil, contact)
	if err != nil {
		return Sanctuary{}, mapSanctuaryError(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Sanctuary{}, mapSanctuaryError(err)
	}
	return r.FindByID(ctx, id)
}
func (r *PostgresRepository) Delete(ctx context.Context, id string) (Sanctuary, error) {
	id, err := sanctuaryID(id)
	if err != nil {
		return Sanctuary{}, ErrNotFound
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Sanctuary{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	item, err := scanSanctuary(tx.QueryRow(ctx, sanctuarySelect+` FOR UPDATE OF ci,s`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Sanctuary{}, ErrNotFound
	}
	if err != nil {
		return Sanctuary{}, err
	}
	for _, q := range []string{`DELETE FROM catalog_review_entity_types WHERE item_id=$1 AND catalog_kind='Sanctuary'`, `DELETE FROM sanctuaries WHERE item_id=$1`, `DELETE FROM catalog_items WHERE id=$1`} {
		if _, err := tx.Exec(ctx, q, id); err != nil {
			return Sanctuary{}, mapSanctuaryError(err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return Sanctuary{}, mapSanctuaryError(err)
	}
	return item, nil
}
func scanSanctuary(row pgx.Row) (Sanctuary, error) {
	var item Sanctuary
	var id, author string
	var lon, lat *float64
	var animals, contact []byte
	var reviewIDs []string
	if err := row.Scan(&id, &author, &item.SanctuaryName, &item.Address, &lon, &lat, &item.Image, &item.TypeofSanctuary, &animals, &item.Capacity, &item.Caretakers, &contact, &reviewIDs, &item.Rating, &item.NumReviews, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return Sanctuary{}, err
	}
	var err error
	if item.ID, err = objectid.ObjectIDFromHex(id); err != nil {
		return Sanctuary{}, err
	}
	if item.Author, err = objectid.ObjectIDFromHex(author); err != nil {
		return Sanctuary{}, err
	}
	if lon != nil && lat != nil {
		item.Location = &GeoJSONPoint{Type: "Point", Coordinates: [2]float64{*lon, *lat}}
	}
	if err = json.Unmarshal(animals, &item.Animals); err != nil {
		return Sanctuary{}, err
	}
	if err = json.Unmarshal(contact, &item.Contact); err != nil {
		return Sanctuary{}, err
	}
	if item.Animals == nil {
		item.Animals = []Animal{}
	}
	if item.Caretakers == nil {
		item.Caretakers = []string{}
	}
	if item.Contact == nil {
		item.Contact = []Contact{}
	}
	item.Reviews = make([]objectid.ObjectID, 0, len(reviewIDs))
	for _, value := range reviewIDs {
		parsed, e := objectid.ObjectIDFromHex(value)
		if e != nil {
			return Sanctuary{}, e
		}
		item.Reviews = append(item.Reviews, parsed)
	}
	return item, nil
}
func sanctuaryID(id string) (string, error) {
	parsed, err := objectid.ObjectIDFromHex(id)
	if err != nil {
		return "", err
	}
	return parsed.Hex(), nil
}
func sanctuaryCoordinates(p *GeoJSONPoint) (float64, float64) {
	if p == nil {
		return 0, 0
	}
	return p.Coordinates[0], p.Coordinates[1]
}
func validateSanctuaryLocation(p *GeoJSONPoint) error {
	if p == nil {
		return nil
	}
	if p.Type != "Point" || math.IsNaN(p.Coordinates[0]) || math.IsInf(p.Coordinates[0], 0) || math.IsNaN(p.Coordinates[1]) || math.IsInf(p.Coordinates[1], 0) || p.Coordinates[0] < -180 || p.Coordinates[0] > 180 || p.Coordinates[1] < -90 || p.Coordinates[1] > 90 {
		return errors.New("invalid sanctuary location")
	}
	return nil
}
func nonNilAnimals(v []Animal) []Animal {
	if v == nil {
		return []Animal{}
	}
	return v
}
func nonNilContacts(v []Contact) []Contact {
	if v == nil {
		return []Contact{}
	}
	return v
}
func nonNilStrings(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}
func optionalSanctuaryString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
func optionalSanctuaryInt(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}
func optionalSanctuaryStrings(p *[]string) []string {
	if p == nil {
		return nil
	}
	return *p
}
func mapSanctuaryError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == "23505" {
			return ErrConflict
		}
		if pgErr.Code == "23503" {
			return ErrConflict
		}
	}
	return err
}
