package business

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

const businessSelect = `SELECT ci.id, ci.author_id, b.name_place, b.address,
	b.image, b.budget, b.type_business, b.contact, b.hours, ci.rating::double precision,
	ci.num_reviews, ci.created_at, ci.updated_at,
	COALESCE(ARRAY(SELECT rv.id FROM reviews rv WHERE rv.entity_id = ci.id AND rv.entity_type = 'Business' ORDER BY rv.created_at DESC, rv.id DESC), ARRAY[]::text[]),
	ST_X(ci.location::geometry), ST_Y(ci.location::geometry)
	FROM catalog_items ci JOIN businesses b ON b.item_id = ci.id
	WHERE ci.id = $1 AND ci.kind = 'Business'`

func (r *PostgresRepository) FindByID(ctx context.Context, id string) (Business, error) {
	canonicalID, err := businessID(id)
	if err != nil {
		return Business{}, ErrNotFound
	}
	item, err := scanBusiness(r.pool.QueryRow(ctx, businessSelect, canonicalID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Business{}, ErrNotFound
	}
	return item, err
}

func (r *PostgresRepository) List(ctx context.Context) ([]Business, error) {
	rows, err := r.pool.Query(ctx, `SELECT ci.id FROM catalog_items ci JOIN businesses b ON b.item_id = ci.id WHERE ci.kind = 'Business' ORDER BY ci.created_at DESC, ci.id DESC`)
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
	items := make([]Business, 0, len(ids))
	for _, id := range ids {
		item, err := scanBusiness(r.pool.QueryRow(ctx, businessSelect, id))
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *PostgresRepository) Create(ctx context.Context, item Business) (Business, error) {
	if item.ID.IsZero() {
		item.ID = objectid.NewObjectID()
	}
	if item.Author.IsZero() {
		return Business{}, ErrConflict
	}
	if err := validateBusinessLocation(item.Location); err != nil {
		return Business{}, err
	}
	now := time.Now().UTC()
	item.CreatedAt, item.UpdatedAt = now, now
	contact, err := json.Marshal(nonNil(item.Contact))
	if err != nil {
		return Business{}, err
	}
	hours, err := json.Marshal(nonNil(item.Hours))
	if err != nil {
		return Business{}, err
	}
	lon, lat := pointCoordinates(item.Location)
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Business{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	_, err = tx.Exec(ctx, `INSERT INTO catalog_items (id, kind, author_id, location, created_at, updated_at)
		VALUES ($1, 'Business', $2, ST_SetSRID(ST_MakePoint($3::double precision, $4::double precision), 4326)::geography, $5, $5)`, item.ID.Hex(), item.Author.Hex(), lon, lat, now)
	if err != nil {
		return Business{}, mapBusinessError(err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO businesses (item_id, name_place, address, image, budget, type_business, contact, hours)
		VALUES ($1,$2,$3,$4,$5,$6,$7::jsonb,$8::jsonb)`, item.ID.Hex(), strings.TrimSpace(item.NamePlace), strings.TrimSpace(item.Address), emptyToNil(item.Image), item.Budget, strings.TrimSpace(item.TypeBusiness), string(contact), string(hours))
	if err != nil {
		return Business{}, mapBusinessError(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO catalog_review_entity_types (item_id, catalog_kind, entity_type) VALUES ($1, 'Business', 'Business')`, item.ID.Hex()); err != nil {
		return Business{}, mapBusinessError(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Business{}, mapBusinessError(err)
	}
	return r.FindByID(ctx, item.ID.Hex())
}

func (r *PostgresRepository) Update(ctx context.Context, id string, patch UpdatePatch) (Business, error) {
	id, err := businessID(id)
	if err != nil {
		return Business{}, ErrNotFound
	}
	if err := validateBusinessLocation(patch.Location); err != nil {
		return Business{}, err
	}
	contact, err := marshalOptional(patch.Contact)
	if err != nil {
		return Business{}, err
	}
	hours, err := marshalOptional(patch.Hours)
	if err != nil {
		return Business{}, err
	}
	lon, lat := pointCoordinates(nil)
	if patch.Location != nil {
		lon, lat = pointCoordinates(patch.Location)
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Business{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	result, err := tx.Exec(ctx, `UPDATE catalog_items SET
		location = CASE WHEN $2 THEN ST_SetSRID(ST_MakePoint($3::double precision, $4::double precision), 4326)::geography ELSE location END,
		updated_at = $5 WHERE id = $1 AND kind = 'Business'`, id, patch.Location != nil, lon, lat, time.Now().UTC())
	if err != nil {
		return Business{}, mapBusinessError(err)
	}
	if result.RowsAffected() == 0 {
		return Business{}, ErrNotFound
	}
	_, err = tx.Exec(ctx, `UPDATE businesses SET
		name_place = CASE WHEN $2 THEN btrim($3) ELSE name_place END,
		address = CASE WHEN $4 THEN btrim($5) ELSE address END,
		image = CASE WHEN $6 THEN NULLIF(btrim($7), '') ELSE image END,
		budget = CASE WHEN $8 THEN $9 ELSE budget END,
		type_business = CASE WHEN $10 THEN btrim($11) ELSE type_business END,
		contact = CASE WHEN $12 THEN $13::jsonb ELSE contact END,
		hours = CASE WHEN $14 THEN $15::jsonb ELSE hours END
		WHERE item_id = $1`, id,
		patch.NamePlace != nil, optionalString(patch.NamePlace), patch.Address != nil, optionalString(patch.Address),
		patch.Image != nil, optionalString(patch.Image), patch.Budget != nil, optionalFloat(patch.Budget),
		patch.TypeBusiness != nil, optionalString(patch.TypeBusiness), patch.Contact != nil, contact,
		patch.Hours != nil, hours)
	if err != nil {
		return Business{}, mapBusinessError(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Business{}, mapBusinessError(err)
	}
	return r.FindByID(ctx, id)
}

func (r *PostgresRepository) Delete(ctx context.Context, id string) (Business, error) {
	id, err := businessID(id)
	if err != nil {
		return Business{}, ErrNotFound
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Business{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	item, err := scanBusiness(tx.QueryRow(ctx, businessSelect+` FOR UPDATE OF ci, b`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Business{}, ErrNotFound
	}
	if err != nil {
		return Business{}, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM businesses WHERE item_id = $1`, id); err != nil {
		return Business{}, mapBusinessError(err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM catalog_review_entity_types WHERE item_id = $1`, id); err != nil {
		return Business{}, mapBusinessError(err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM catalog_items WHERE id = $1`, id); err != nil {
		return Business{}, mapBusinessError(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Business{}, mapBusinessError(err)
	}
	return item, nil
}

type businessScanner interface{ Scan(...any) error }

func scanBusiness(row businessScanner) (Business, error) {
	var item Business
	var id, author string
	var image *string
	var budget *float64
	var contact, hours []byte
	var reviewIDs []string
	var lon, lat *float64
	if err := row.Scan(&id, &author, &item.NamePlace, &item.Address, &image, &budget, &item.TypeBusiness, &contact, &hours, &item.Rating, &item.NumReviews, &item.CreatedAt, &item.UpdatedAt, &reviewIDs, &lon, &lat); err != nil {
		return Business{}, err
	}
	item.ID, _ = objectid.ObjectIDFromHex(id)
	item.Author, _ = objectid.ObjectIDFromHex(author)
	if image != nil {
		item.Image = *image
	}
	if budget != nil {
		item.Budget = *budget
	}
	if err := json.Unmarshal(contact, &item.Contact); err != nil {
		return Business{}, err
	}
	if err := json.Unmarshal(hours, &item.Hours); err != nil {
		return Business{}, err
	}
	if item.Contact == nil {
		item.Contact = []Contact{}
	}
	if item.Hours == nil {
		item.Hours = []Hours{}
	}
	item.Reviews = make([]objectid.ObjectID, 0, len(reviewIDs))
	for _, reviewID := range reviewIDs {
		objectID, err := objectid.ObjectIDFromHex(reviewID)
		if err != nil {
			return Business{}, err
		}
		item.Reviews = append(item.Reviews, objectID)
	}
	if lon != nil && lat != nil {
		item.Location = &GeoJSONPoint{Type: "Point", Coordinates: [2]float64{*lon, *lat}}
	}
	return item, nil
}

func businessID(id string) (string, error) {
	objectID, err := objectid.ObjectIDFromHex(id)
	if err != nil {
		return "", err
	}
	return objectID.Hex(), nil
}
func pointCoordinates(point *GeoJSONPoint) (any, any) {
	if point == nil {
		return nil, nil
	}
	return point.Coordinates[0], point.Coordinates[1]
}
func validateBusinessLocation(point *GeoJSONPoint) error {
	if point == nil {
		return nil
	}
	lon, lat := point.Coordinates[0], point.Coordinates[1]
	if point.Type != "Point" || lon < -180 || lon > 180 || lat < -90 || lat > 90 {
		return errors.New("invalid business location")
	}
	return nil
}
func nonNil[T any](value []T) []T {
	if value == nil {
		return []T{}
	}
	return value
}
func marshalOptional[T any](value *[]T) (any, error) {
	if value == nil {
		return nil, nil
	}
	encoded, err := json.Marshal(*value)
	if err != nil {
		return nil, err
	}
	return string(encoded), nil
}
func optionalString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
func optionalFloat(value *float64) any {
	if value == nil {
		return nil
	}
	return *value
}
func emptyToNil(value string) any {
	if value == "" {
		return nil
	}
	return strings.TrimSpace(value)
}
func mapBusinessError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && (pgErr.Code == "23505" || pgErr.Code == "23503") {
		return ErrConflict
	}
	return err
}

var _ Repository = (*PostgresRepository)(nil)
var _ Lister = (*PostgresRepository)(nil)
var _ Creator = (*PostgresRepository)(nil)
var _ Updater = (*PostgresRepository)(nil)
var _ Deleter = (*PostgresRepository)(nil)
