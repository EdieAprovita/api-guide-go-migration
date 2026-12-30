package profession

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

const professionSelect = `SELECT ci.id, ci.author_id, p.profession_name, p.address, p.specialty, p.contact,
ci.rating::double precision, ci.num_reviews, ci.created_at, ci.updated_at,
COALESCE(ARRAY(SELECT rv.id FROM reviews rv WHERE rv.entity_id=ci.id AND rv.entity_type='Business' ORDER BY rv.created_at DESC, rv.id DESC), ARRAY[]::text[]),
ST_X(ci.location::geometry), ST_Y(ci.location::geometry)
FROM catalog_items ci JOIN professions p ON p.item_id=ci.id WHERE ci.id=$1 AND ci.kind='Profession'`

func (r *PostgresRepository) FindByID(ctx context.Context, id string) (Profession, error) {
	id, err := professionID(id)
	if err != nil {
		return Profession{}, ErrNotFound
	}
	item, err := scanProfession(r.pool.QueryRow(ctx, professionSelect, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Profession{}, ErrNotFound
	}
	return item, err
}

func (r *PostgresRepository) List(ctx context.Context) ([]Profession, error) {
	rows, err := r.pool.Query(ctx, `SELECT ci.id FROM catalog_items ci JOIN professions p ON p.item_id=ci.id WHERE ci.kind='Profession' ORDER BY ci.created_at DESC, ci.id DESC`)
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
	items := make([]Profession, 0, len(ids))
	for _, id := range ids {
		item, err := r.FindByID(ctx, id)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *PostgresRepository) Create(ctx context.Context, item Profession) (Profession, error) {
	if item.ID.IsZero() {
		item.ID = objectid.NewObjectID()
	}
	if item.Author.IsZero() || math.IsNaN(item.Rating) || math.IsInf(item.Rating, 0) || item.Rating < 0 || item.Rating > 5 {
		return Profession{}, ErrConflict
	}
	if err := validateProfessionLocation(item.Location); err != nil {
		return Profession{}, err
	}
	if item.Contact == nil {
		item.Contact = []Contact{}
	}
	contact, err := json.Marshal(item.Contact)
	if err != nil {
		return Profession{}, err
	}
	if item.CreatedAt.IsZero() {
		item.CreatedAt = time.Now().UTC()
	}
	if item.UpdatedAt.IsZero() {
		item.UpdatedAt = item.CreatedAt
	}
	lon, lat := professionCoordinates(item.Location)
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Profession{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	_, err = tx.Exec(ctx, `INSERT INTO catalog_items(id,kind,author_id,location,rating,num_reviews,created_at,updated_at)
VALUES($1,'Profession',$2,CASE WHEN $3::boolean THEN ST_SetSRID(ST_MakePoint($4::double precision,$5::double precision),4326)::geography ELSE NULL END,$6,0,$7,$8)`, item.ID.Hex(), item.Author.Hex(), item.Location != nil, lon, lat, item.Rating, item.CreatedAt.UTC(), item.UpdatedAt.UTC())
	if err != nil {
		return Profession{}, mapProfessionError(err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO professions(item_id,profession_name,address,specialty,contact) VALUES($1,$2,$3,$4,$5::jsonb)`, item.ID.Hex(), strings.TrimSpace(item.ProfessionName), strings.TrimSpace(item.Address), strings.TrimSpace(item.Specialty), string(contact))
	if err != nil {
		return Profession{}, mapProfessionError(err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO catalog_review_entity_types(item_id,catalog_kind,entity_type) VALUES($1,'Profession','Business')`, item.ID.Hex())
	if err != nil {
		return Profession{}, mapProfessionError(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Profession{}, mapProfessionError(err)
	}
	return r.FindByID(ctx, item.ID.Hex())
}

func (r *PostgresRepository) Update(ctx context.Context, id string, patch UpdatePatch) (Profession, error) {
	id, err := professionID(id)
	if err != nil {
		return Profession{}, ErrNotFound
	}
	if err := validateProfessionLocation(patch.Location); err != nil {
		return Profession{}, err
	}
	var contact []byte
	if patch.Contact != nil {
		contacts := *patch.Contact
		if contacts == nil {
			contacts = []Contact{}
		}
		contact, err = json.Marshal(contacts)
		if err != nil {
			return Profession{}, err
		}
	}
	lon, lat := professionCoordinates(patch.Location)
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Profession{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	result, err := tx.Exec(ctx, `UPDATE catalog_items SET location=CASE WHEN $2 THEN CASE WHEN $3 THEN ST_SetSRID(ST_MakePoint($4::double precision,$5::double precision),4326)::geography ELSE NULL END ELSE location END,updated_at=$6 WHERE id=$1 AND kind='Profession'`, id, patch.Location != nil, patch.Location != nil, lon, lat, time.Now().UTC())
	if err != nil {
		return Profession{}, mapProfessionError(err)
	}
	if result.RowsAffected() == 0 {
		return Profession{}, ErrNotFound
	}
	_, err = tx.Exec(ctx, `UPDATE professions SET profession_name=CASE WHEN $2 THEN btrim($3) ELSE profession_name END,address=CASE WHEN $4 THEN btrim($5) ELSE address END,specialty=CASE WHEN $6 THEN btrim($7) ELSE specialty END,contact=CASE WHEN $8 THEN $9::jsonb ELSE contact END WHERE item_id=$1`, id, patch.ProfessionName != nil, optionalProfessionString(patch.ProfessionName), patch.Address != nil, optionalProfessionString(patch.Address), patch.Specialty != nil, optionalProfessionString(patch.Specialty), patch.Contact != nil, contact)
	if err != nil {
		return Profession{}, mapProfessionError(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Profession{}, mapProfessionError(err)
	}
	return r.FindByID(ctx, id)
}

func (r *PostgresRepository) Delete(ctx context.Context, id string) (Profession, error) {
	id, err := professionID(id)
	if err != nil {
		return Profession{}, ErrNotFound
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Profession{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	item, err := scanProfession(tx.QueryRow(ctx, professionSelect+` FOR UPDATE OF ci,p`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Profession{}, ErrNotFound
	}
	if err != nil {
		return Profession{}, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM professions WHERE item_id=$1`, id); err != nil {
		return Profession{}, mapProfessionError(err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM catalog_review_entity_types WHERE item_id=$1`, id); err != nil {
		return Profession{}, mapProfessionError(err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM catalog_items WHERE id=$1`, id); err != nil {
		return Profession{}, mapProfessionError(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Profession{}, mapProfessionError(err)
	}
	return item, nil
}

type professionScanner interface{ Scan(...any) error }

func scanProfession(row professionScanner) (Profession, error) {
	var item Profession
	var id, author string
	var contact []byte
	var reviewIDs []string
	var lon, lat *float64
	if err := row.Scan(&id, &author, &item.ProfessionName, &item.Address, &item.Specialty, &contact, &item.Rating, &item.NumReviews, &item.CreatedAt, &item.UpdatedAt, &reviewIDs, &lon, &lat); err != nil {
		return Profession{}, err
	}
	var err error
	item.ID, err = objectid.ObjectIDFromHex(id)
	if err != nil {
		return Profession{}, err
	}
	item.Author, err = objectid.ObjectIDFromHex(author)
	if err != nil {
		return Profession{}, err
	}
	if err := json.Unmarshal(contact, &item.Contact); err != nil {
		return Profession{}, err
	}
	if lon != nil && lat != nil {
		item.Location = &GeoJSONPoint{Type: "Point", Coordinates: [2]float64{*lon, *lat}}
	}
	item.Reviews = make([]objectid.ObjectID, 0, len(reviewIDs))
	for _, id := range reviewIDs {
		reviewID, err := objectid.ObjectIDFromHex(id)
		if err != nil {
			return Profession{}, err
		}
		item.Reviews = append(item.Reviews, reviewID)
	}
	return item, nil
}

func professionID(id string) (string, error) {
	parsed, err := objectid.ObjectIDFromHex(id)
	if err != nil {
		return "", err
	}
	return parsed.Hex(), nil
}

func professionCoordinates(point *GeoJSONPoint) (float64, float64) {
	if point == nil {
		return 0, 0
	}
	return point.Coordinates[0], point.Coordinates[1]
}

func validateProfessionLocation(point *GeoJSONPoint) error {
	if point == nil {
		return nil
	}
	if point.Type != "Point" || math.IsNaN(point.Coordinates[0]) || math.IsInf(point.Coordinates[0], 0) || math.IsNaN(point.Coordinates[1]) || math.IsInf(point.Coordinates[1], 0) || point.Coordinates[0] < -180 || point.Coordinates[0] > 180 || point.Coordinates[1] < -90 || point.Coordinates[1] > 90 {
		return errors.New("invalid profession location")
	}
	return nil
}

func optionalProfessionString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func mapProfessionError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == "23505" || pgErr.Code == "23503" {
			return ErrConflict
		}
	}
	return err
}
