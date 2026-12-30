package restaurant

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"math"
	"regexp"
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

const postgresRestaurantSelect = `SELECT ci.id, ci.author_id, r.restaurant_name, r.budget, r.address,
	r.contact, r.cuisine,
	COALESCE((SELECT round(avg(rv.rating)::numeric, 2)::double precision FROM reviews rv WHERE (rv.entity_type = 'Restaurant' AND rv.entity_id = ci.id) OR rv.legacy_restaurant_id = ci.id), 0),
	(SELECT count(*)::integer FROM reviews rv WHERE (rv.entity_type = 'Restaurant' AND rv.entity_id = ci.id) OR rv.legacy_restaurant_id = ci.id),
	ci.created_at, ci.updated_at,
	COALESCE(ARRAY(SELECT rv.id FROM reviews rv WHERE (rv.entity_type = 'Restaurant' AND rv.entity_id = ci.id) OR rv.legacy_restaurant_id = ci.id ORDER BY rv.created_at DESC, rv.id DESC), ARRAY[]::text[]),
	ST_X(ci.location::geometry), ST_Y(ci.location::geometry)
	FROM catalog_items ci JOIN restaurants r ON r.item_id = ci.id WHERE ci.id = $1 AND ci.kind = 'Restaurant'`
const postgresRestaurantStoredSelect = `SELECT ci.id, ci.author_id, r.restaurant_name, r.budget, r.address,
	r.contact, r.cuisine, ci.rating::double precision, ci.num_reviews,
	ci.created_at, ci.updated_at,
	COALESCE(ARRAY(SELECT rv.id FROM reviews rv WHERE (rv.entity_type = 'Restaurant' AND rv.entity_id = ci.id) OR rv.legacy_restaurant_id = ci.id ORDER BY rv.created_at DESC, rv.id DESC), ARRAY[]::text[]),
	ST_X(ci.location::geometry), ST_Y(ci.location::geometry)
	FROM catalog_items ci JOIN restaurants r ON r.item_id = ci.id WHERE ci.id = $1 AND ci.kind = 'Restaurant'`

func (r *PostgresRepository) FindByID(ctx context.Context, id string) (Restaurant, error) {
	id, err := restaurantID(id)
	if err != nil {
		return Restaurant{}, ErrNotFound
	}
	item, err := scanPostgresRestaurant(r.pool.QueryRow(ctx, postgresRestaurantStoredSelect, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Restaurant{}, ErrNotFound
	}
	return item, err
}

func (r *PostgresRepository) List(ctx context.Context) ([]Restaurant, error) {
	rows, err := r.pool.Query(ctx, `SELECT ci.id FROM catalog_items ci JOIN restaurants r ON r.item_id = ci.id WHERE ci.kind = 'Restaurant' ORDER BY ci.created_at DESC, ci.id DESC`)
	if err != nil {
		return nil, err
	}
	ids, err := restaurantIDs(rows)
	if err != nil {
		return nil, err
	}
	items := make([]Restaurant, 0, len(ids))
	for _, id := range ids {
		item, err := scanPostgresRestaurant(r.pool.QueryRow(ctx, postgresRestaurantSelect, id))
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *PostgresRepository) Search(ctx context.Context, query SearchQuery) ([]Restaurant, int, error) {
	if err := validateRestaurantLocation(query.Location); err != nil {
		return nil, 0, err
	}
	if query.Page < 1 {
		query.Page = 1
	}
	if query.Limit < 1 {
		query.Limit = 10
	}
	if query.Limit > 100 {
		query.Limit = 100
	}
	namePattern := regexp.QuoteMeta(strings.TrimSpace(query.Name))
	cuisinePattern := regexp.QuoteMeta(strings.TrimSpace(query.Cuisine))
	var lon, lat any
	if query.Location != nil {
		lon, lat = query.Location.Coordinates[0], query.Location.Coordinates[1]
	}
	withRadius := query.Location != nil && query.RadiusMeters > 0
	if math.IsNaN(query.RadiusMeters) || math.IsInf(query.RadiusMeters, 0) {
		return nil, 0, errors.New("invalid search radius")
	}
	if query.RadiusMeters < 0 {
		return nil, 0, errors.New("invalid search radius")
	}
	filter := `($1 = '' OR r.restaurant_name ~* $1)
		AND ($2 = '' OR EXISTS (SELECT 1 FROM unnest(r.cuisine) cuisine_value WHERE cuisine_value ~* ('^' || $2 || '$')))
		AND (NOT $3 OR (ci.location IS NOT NULL AND ST_DWithin(ci.location, ST_SetSRID(ST_MakePoint($4::double precision, $5::double precision), 4326)::geography, $6, false)))`
	args := []any{namePattern, cuisinePattern, withRadius, lon, lat, query.RadiusMeters}
	var total int
	countQuery := `SELECT count(*)::integer FROM catalog_items ci JOIN restaurants r ON r.item_id = ci.id WHERE ci.kind = 'Restaurant' AND ` + filter
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	pageOffset := int64(query.Page - 1)
	if pageOffset > math.MaxInt64/int64(query.Limit) {
		pageOffset = math.MaxInt64 / int64(query.Limit)
	}
	selectQuery := `SELECT ci.id FROM catalog_items ci JOIN restaurants r ON r.item_id = ci.id WHERE ci.kind = 'Restaurant' AND ` + filter + ` ORDER BY ci.created_at DESC, ci.id DESC LIMIT $7 OFFSET $8`
	args = append(args, query.Limit, pageOffset*int64(query.Limit))
	rows, err := r.pool.Query(ctx, selectQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	ids, err := restaurantIDs(rows)
	if err != nil {
		return nil, 0, err
	}
	items := make([]Restaurant, 0, len(ids))
	for _, id := range ids {
		item, err := scanPostgresRestaurant(r.pool.QueryRow(ctx, postgresRestaurantSelect, id))
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, nil
}

func (r *PostgresRepository) Create(ctx context.Context, item Restaurant) (Restaurant, error) {
	if item.ID.IsZero() {
		item.ID = objectid.NewObjectID()
	}
	if item.Author.IsZero() {
		return Restaurant{}, ErrNotFound
	}
	if err := validateRestaurantLocation(item.Location); err != nil {
		return Restaurant{}, err
	}
	if math.IsNaN(item.Rating) || math.IsInf(item.Rating, 0) || item.Rating > 5 {
		return Restaurant{}, errors.New("invalid restaurant rating")
	}
	contact, err := json.Marshal(nonNilContacts(item.Contact))
	if err != nil {
		return Restaurant{}, err
	}
	now := time.Now().UTC()
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Restaurant{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	lon, lat := restaurantCoordinates(item.Location)
	_, err = tx.Exec(ctx, `INSERT INTO catalog_items (id, kind, author_id, location, rating, num_reviews, created_at, updated_at)
		VALUES ($1,'Restaurant',$2,ST_SetSRID(ST_MakePoint($3::double precision,$4::double precision),4326)::geography,$5,0,$6,$6)`, item.ID.Hex(), item.Author.Hex(), lon, lat, clampInitialRating(item.Rating), now)
	if err != nil {
		return Restaurant{}, mapRestaurantError(err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO restaurants (item_id, restaurant_name, budget, address, contact, cuisine) VALUES ($1,$2,$3,$4,$5::jsonb,$6)`, item.ID.Hex(), strings.TrimSpace(item.RestaurantName), emptyRestaurantString(item.Budget), strings.TrimSpace(item.Address), string(contact), trimPostgresCuisine(item.Cuisine))
	if err != nil {
		return Restaurant{}, mapRestaurantError(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO catalog_review_entity_types (item_id,catalog_kind,entity_type) VALUES ($1,'Restaurant','Restaurant')`, item.ID.Hex()); err != nil {
		return Restaurant{}, mapRestaurantError(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Restaurant{}, mapRestaurantError(err)
	}
	return r.FindByID(ctx, item.ID.Hex())
}

func (r *PostgresRepository) Update(ctx context.Context, id string, patch UpdatePatch) (Restaurant, error) {
	id, err := restaurantID(id)
	if err != nil {
		return Restaurant{}, ErrNotFound
	}
	if err := validateRestaurantLocation(patch.Location); err != nil {
		return Restaurant{}, err
	}
	if patch.Rating != nil && (math.IsNaN(*patch.Rating) || math.IsInf(*patch.Rating, 0) || *patch.Rating < 0 || *patch.Rating > 5) {
		return Restaurant{}, errors.New("invalid restaurant rating")
	}
	contact, err := marshalRestaurantContacts(patch.Contact)
	if err != nil {
		return Restaurant{}, err
	}
	cuisine, err := marshalCuisine(patch.Cuisine)
	if err != nil {
		return Restaurant{}, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Restaurant{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	lon, lat := restaurantCoordinates(patch.Location)
	result, err := tx.Exec(ctx, `UPDATE catalog_items SET
		location = CASE WHEN $2 THEN ST_SetSRID(ST_MakePoint($3::double precision,$4::double precision),4326)::geography ELSE location END,
		rating = CASE WHEN $5 THEN $6 ELSE rating END, updated_at = $7
		WHERE id = $1 AND kind = 'Restaurant'`, id, patch.Location != nil, lon, lat, patch.Rating != nil, optionalRestaurantRating(patch.Rating), time.Now().UTC())
	if err != nil {
		return Restaurant{}, mapRestaurantError(err)
	}
	if result.RowsAffected() == 0 {
		return Restaurant{}, ErrNotFound
	}
	result, err = tx.Exec(ctx, `UPDATE restaurants SET
		restaurant_name = CASE WHEN $2 THEN btrim($3) ELSE restaurant_name END,
		address = CASE WHEN $4 THEN btrim($5) ELSE address END,
		budget = CASE WHEN $6 THEN NULLIF(btrim($7),'') ELSE budget END,
		contact = CASE WHEN $8 THEN $9::jsonb ELSE contact END,
		cuisine = CASE WHEN $10 THEN $11::text[] ELSE cuisine END WHERE item_id = $1`, id,
		patch.RestaurantName != nil, optionalRestaurantString(patch.RestaurantName), patch.Address != nil, optionalRestaurantString(patch.Address),
		patch.Budget != nil, optionalRestaurantString(patch.Budget), patch.Contact != nil, contact, patch.Cuisine != nil, cuisine)
	if err != nil {
		return Restaurant{}, mapRestaurantError(err)
	}
	if result.RowsAffected() == 0 {
		return Restaurant{}, ErrNotFound
	}
	if err := tx.Commit(ctx); err != nil {
		return Restaurant{}, mapRestaurantError(err)
	}
	return r.FindByID(ctx, id)
}

func (r *PostgresRepository) Delete(ctx context.Context, id string) (Restaurant, error) {
	id, err := restaurantID(id)
	if err != nil {
		return Restaurant{}, ErrNotFound
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Restaurant{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	item, err := scanPostgresRestaurant(tx.QueryRow(ctx, postgresRestaurantStoredSelect+` FOR UPDATE OF ci,r`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Restaurant{}, ErrNotFound
	}
	if err != nil {
		return Restaurant{}, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM restaurants WHERE item_id = $1`, id); err != nil {
		return Restaurant{}, mapRestaurantError(err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM catalog_review_entity_types WHERE item_id = $1`, id); err != nil {
		return Restaurant{}, mapRestaurantError(err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM catalog_items WHERE id = $1`, id); err != nil {
		return Restaurant{}, mapRestaurantError(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Restaurant{}, mapRestaurantError(err)
	}
	return item, nil
}

type restaurantScanner interface{ Scan(...any) error }

func scanPostgresRestaurant(row restaurantScanner) (Restaurant, error) {
	var item Restaurant
	var id, author string
	var budget *string
	var contact []byte
	var reviewIDs []string
	var lon, lat *float64
	if err := row.Scan(&id, &author, &item.RestaurantName, &budget, &item.Address, &contact, &item.Cuisine, &item.Rating, &item.NumReviews, &item.CreatedAt, &item.UpdatedAt, &reviewIDs, &lon, &lat); err != nil {
		return Restaurant{}, err
	}
	item.ID, _ = objectid.ObjectIDFromHex(id)
	item.Author, _ = objectid.ObjectIDFromHex(author)
	if budget != nil {
		item.Budget = *budget
	}
	if err := json.Unmarshal(contact, &item.Contact); err != nil {
		return Restaurant{}, err
	}
	if item.Contact == nil {
		item.Contact = []Contact{}
	}
	if item.Cuisine == nil {
		item.Cuisine = []string{}
	}
	item.Reviews = make([]objectid.ObjectID, 0, len(reviewIDs))
	for _, reviewID := range reviewIDs {
		value, err := objectid.ObjectIDFromHex(reviewID)
		if err != nil {
			return Restaurant{}, err
		}
		item.Reviews = append(item.Reviews, value)
	}
	if lon != nil && lat != nil {
		item.Location = &GeoJSONPoint{Type: "Point", Coordinates: [2]float64{*lon, *lat}}
	}
	return item, nil
}
func restaurantIDs(rows pgx.Rows) ([]string, error) {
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
	return ids, nil
}
func restaurantID(id string) (string, error) {
	value, err := objectid.ObjectIDFromHex(id)
	if err != nil {
		return "", err
	}
	return value.Hex(), nil
}
func validateRestaurantLocation(point *GeoJSONPoint) error {
	if point == nil {
		return nil
	}
	lon, lat := point.Coordinates[0], point.Coordinates[1]
	if point.Type != "Point" || math.IsNaN(lon) || math.IsInf(lon, 0) || math.IsNaN(lat) || math.IsInf(lat, 0) || lon < -180 || lon > 180 || lat < -90 || lat > 90 {
		return errors.New("invalid restaurant location")
	}
	return nil
}
func restaurantCoordinates(point *GeoJSONPoint) (any, any) {
	if point == nil {
		return nil, nil
	}
	return point.Coordinates[0], point.Coordinates[1]
}
func nonNilContacts(value []Contact) []Contact {
	if value == nil {
		return []Contact{}
	}
	return value
}
func marshalRestaurantContacts(value *[]Contact) (any, error) {
	if value == nil {
		return nil, nil
	}
	encoded, err := json.Marshal(*value)
	if err != nil {
		return nil, err
	}
	return string(encoded), nil
}
func marshalCuisine(value *[]string) (any, error) {
	if value == nil {
		return nil, nil
	}
	return trimPostgresCuisine(*value), nil
}
func trimPostgresCuisine(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		out = append(out, strings.TrimSpace(value))
	}
	return out
}
func optionalRestaurantString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
func optionalRestaurantRating(value *float64) any {
	if value == nil {
		return nil
	}
	return *value
}
func emptyRestaurantString(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return strings.TrimSpace(value)
}
func clampInitialRating(value float64) float64 {
	if value < 0 {
		return 0
	}
	return value
}
func mapRestaurantError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && (pgErr.Code == "23505" || pgErr.Code == "23503") {
		return ErrConflict
	}
	return err
}

var _ Repository = (*PostgresRepository)(nil)
var _ Lister = (*PostgresRepository)(nil)
var _ Searcher = (*PostgresRepository)(nil)
var _ Creator = (*PostgresRepository)(nil)
var _ Updater = (*PostgresRepository)(nil)
var _ Deleter = (*PostgresRepository)(nil)
