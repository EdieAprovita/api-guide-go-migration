package doctor

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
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

const postgresDoctorSelect = `SELECT ci.id, ci.author_id, d.doctor_name, d.address, ci.rating::double precision, ci.num_reviews, ci.created_at, ci.updated_at, COALESCE(ARRAY(SELECT rv.id FROM reviews rv WHERE rv.entity_type = 'Doctor' AND rv.entity_id = ci.id ORDER BY rv.created_at DESC, rv.id DESC), ARRAY[]::text[]), d.image, d.specialty, d.contact, ST_X(ci.location::geometry), ST_Y(ci.location::geometry) FROM catalog_items ci JOIN doctors d ON d.item_id = ci.id WHERE ci.id = $1 AND ci.kind = 'Doctor'`

func (r *PostgresRepository) FindByID(ctx context.Context, id string) (Doctor, error) {
	id, err := doctorID(id)
	if err != nil {
		return Doctor{}, ErrNotFound
	}
	item, err := scanDoctor(r.pool.QueryRow(ctx, postgresDoctorSelect, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Doctor{}, ErrNotFound
	}
	return item, err
}
func (r *PostgresRepository) List(ctx context.Context) ([]Doctor, error) {
	rows, err := r.pool.Query(ctx, `SELECT ci.id FROM catalog_items ci JOIN doctors d ON d.item_id = ci.id WHERE ci.kind = 'Doctor' ORDER BY ci.created_at DESC, ci.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := make([]string, 0)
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
	items := make([]Doctor, 0, len(ids))
	for _, id := range ids {
		item, err := scanDoctor(r.pool.QueryRow(ctx, postgresDoctorSelect, id))
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}
func (r *PostgresRepository) Create(ctx context.Context, item Doctor) (Doctor, error) {
	if item.ID.IsZero() {
		item.ID = objectid.NewObjectID()
	}
	if item.Author.IsZero() {
		return Doctor{}, ErrConflict
	}
	if err := validateDoctorLocation(item.Location); err != nil {
		return Doctor{}, err
	}
	contact, err := json.Marshal(nonNilDoctorContacts(item.Contact))
	if err != nil {
		return Doctor{}, err
	}
	now := time.Now().UTC()
	lon, lat := doctorCoordinates(item.Location)
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Doctor{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	_, err = tx.Exec(ctx, `INSERT INTO catalog_items (id,kind,author_id,location,rating,num_reviews,created_at,updated_at) VALUES ($1,'Doctor',$2,ST_SetSRID(ST_MakePoint($3::double precision,$4::double precision),4326)::geography,$5,$6,$7,$7)`, item.ID.Hex(), item.Author.Hex(), lon, lat, item.Rating, item.NumReviews, now)
	if err != nil {
		return Doctor{}, mapDoctorError(err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO doctors (item_id,doctor_name,address,image,specialty,contact) VALUES ($1,$2,$3,$4,$5,$6::jsonb)`, item.ID.Hex(), strings.TrimSpace(item.DoctorName), strings.TrimSpace(item.Address), doctorOptionalString(item.Image), strings.TrimSpace(item.Specialty), string(contact))
	if err != nil {
		return Doctor{}, mapDoctorError(err)
	}
	if _, err = tx.Exec(ctx, `INSERT INTO catalog_review_entity_types (item_id,catalog_kind,entity_type) VALUES ($1,'Doctor','Doctor')`, item.ID.Hex()); err != nil {
		return Doctor{}, mapDoctorError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return Doctor{}, mapDoctorError(err)
	}
	return r.FindByID(ctx, item.ID.Hex())
}
func (r *PostgresRepository) Update(ctx context.Context, id string, patch UpdatePatch) (Doctor, error) {
	id, err := doctorID(id)
	if err != nil {
		return Doctor{}, ErrNotFound
	}
	if err := validateDoctorLocation(patch.Location); err != nil {
		return Doctor{}, err
	}
	var contact any
	if patch.Contact != nil {
		encoded, err := json.Marshal(nonNilDoctorContacts(*patch.Contact))
		if err != nil {
			return Doctor{}, err
		}
		contact = string(encoded)
	}
	lon, lat := doctorCoordinates(patch.Location)
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Doctor{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	result, err := tx.Exec(ctx, `UPDATE catalog_items SET location=CASE WHEN $2 THEN ST_SetSRID(ST_MakePoint($3::double precision,$4::double precision),4326)::geography ELSE location END, updated_at=$5 WHERE id=$1 AND kind='Doctor'`, id, patch.Location != nil, lon, lat, time.Now().UTC())
	if err != nil {
		return Doctor{}, mapDoctorError(err)
	}
	if result.RowsAffected() == 0 {
		return Doctor{}, ErrNotFound
	}
	_, err = tx.Exec(ctx, `UPDATE doctors SET doctor_name=CASE WHEN $2 THEN btrim($3) ELSE doctor_name END, address=CASE WHEN $4 THEN btrim($5) ELSE address END, image=CASE WHEN $6 THEN NULLIF(btrim($7),'') ELSE image END, specialty=CASE WHEN $8 THEN btrim($9) ELSE specialty END, contact=CASE WHEN $10 THEN $11::jsonb ELSE contact END WHERE item_id=$1`, id, patch.DoctorName != nil, doctorString(patch.DoctorName), patch.Address != nil, doctorString(patch.Address), patch.Image != nil, doctorString(patch.Image), patch.Specialty != nil, doctorString(patch.Specialty), patch.Contact != nil, contact)
	if err != nil {
		return Doctor{}, mapDoctorError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return Doctor{}, mapDoctorError(err)
	}
	return r.FindByID(ctx, id)
}
func (r *PostgresRepository) Delete(ctx context.Context, id string) (Doctor, error) {
	id, err := doctorID(id)
	if err != nil {
		return Doctor{}, ErrNotFound
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Doctor{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	item, err := scanDoctor(tx.QueryRow(ctx, postgresDoctorSelect+` FOR UPDATE OF ci,d`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Doctor{}, ErrNotFound
	}
	if err != nil {
		return Doctor{}, err
	}
	if _, err = tx.Exec(ctx, `DELETE FROM doctors WHERE item_id=$1`, id); err != nil {
		return Doctor{}, mapDoctorError(err)
	}
	if _, err = tx.Exec(ctx, `DELETE FROM catalog_review_entity_types WHERE item_id=$1`, id); err != nil {
		return Doctor{}, mapDoctorError(err)
	}
	if _, err = tx.Exec(ctx, `DELETE FROM catalog_items WHERE id=$1`, id); err != nil {
		return Doctor{}, mapDoctorError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return Doctor{}, mapDoctorError(err)
	}
	return item, nil
}

type doctorScanner interface{ Scan(...any) error }

func scanDoctor(row doctorScanner) (Doctor, error) {
	var item Doctor
	var id, author string
	var reviews []string
	var image *string
	var contact []byte
	var lon, lat *float64
	err := row.Scan(&id, &author, &item.DoctorName, &item.Address, &item.Rating, &item.NumReviews, &item.CreatedAt, &item.UpdatedAt, &reviews, &image, &item.Specialty, &contact, &lon, &lat)
	if err != nil {
		return Doctor{}, err
	}
	item.ID, _ = objectid.ObjectIDFromHex(id)
	item.Author, _ = objectid.ObjectIDFromHex(author)
	if image != nil {
		item.Image = *image
	}
	if err = json.Unmarshal(contact, &item.Contact); err != nil {
		return Doctor{}, err
	}
	if item.Contact == nil {
		item.Contact = []Contact{}
	}
	item.Reviews = make([]objectid.ObjectID, 0, len(reviews))
	for _, id := range reviews {
		oid, e := objectid.ObjectIDFromHex(id)
		if e != nil {
			return Doctor{}, e
		}
		item.Reviews = append(item.Reviews, oid)
	}
	if lon != nil && lat != nil {
		item.Location = &GeoJSONPoint{Type: "Point", Coordinates: [2]float64{*lon, *lat}}
	}
	return item, nil
}
func doctorID(id string) (string, error) {
	oid, err := objectid.ObjectIDFromHex(id)
	if err != nil {
		return "", err
	}
	return oid.Hex(), nil
}
func validateDoctorLocation(p *GeoJSONPoint) error {
	if p == nil {
		return nil
	}
	x, y := p.Coordinates[0], p.Coordinates[1]
	if p.Type != "Point" || x < -180 || x > 180 || y < -90 || y > 90 {
		return errors.New("invalid doctor location")
	}
	return nil
}
func doctorCoordinates(p *GeoJSONPoint) (float64, float64) {
	if p == nil {
		return 0, 0
	}
	return p.Coordinates[0], p.Coordinates[1]
}
func doctorString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
func doctorOptionalString(v string) any {
	v = strings.TrimSpace(v)
	if v == "" {
		return nil
	}
	return v
}
func nonNilDoctorContacts(v []Contact) []Contact {
	if v == nil {
		return []Contact{}
	}
	return v
}
func mapDoctorError(err error) error {
	var pe *pgconn.PgError
	if errors.As(err, &pe) && (pe.Code == "23505" || pe.Code == "23503") {
		return ErrConflict
	}
	return err
}

var _ Repository = (*PostgresRepository)(nil)
var _ Lister = (*PostgresRepository)(nil)
var _ Creator = (*PostgresRepository)(nil)
var _ Updater = (*PostgresRepository)(nil)
var _ Deleter = (*PostgresRepository)(nil)
