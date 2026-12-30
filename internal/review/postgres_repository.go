package review

import (
	"context"
	"errors"
	"fmt"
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

const postgresReviewSelect = `SELECT rv.id, rv.author_id, rv.entity_type, rv.entity_id,
	rv.legacy_restaurant_id, rv.rating, rv.title, rv.content, rv.visit_date,
	rv.recommended_dishes, rv.tags, rv.created_at, rv.updated_at,
	(SELECT count(*)::integer FROM review_helpful_votes v WHERE v.review_id = rv.id),
	COALESCE(ARRAY(SELECT v.user_id FROM review_helpful_votes v WHERE v.review_id = rv.id ORDER BY v.created_at, v.user_id), ARRAY[]::text[])
	FROM reviews rv WHERE rv.id = $1`

func (r *PostgresRepository) FindByID(ctx context.Context, id string) (Review, error) {
	id, err := canonicalReviewID(id)
	if err != nil {
		return Review{}, ErrNotFound
	}
	item, err := scanPostgresReview(r.pool.QueryRow(ctx, postgresReviewSelect, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Review{}, ErrNotFound
	}
	return item, err
}

func (r *PostgresRepository) Create(ctx context.Context, item Review) (Review, error) {
	if item.ID.IsZero() {
		item.ID = objectid.NewObjectID()
	}
	if item.Entity.IsZero() && item.Restaurant != nil {
		item.Entity = *item.Restaurant
		if item.EntityType == "" {
			item.EntityType = "Restaurant"
		}
	}
	if item.Author.IsZero() || item.Entity.IsZero() || strings.TrimSpace(item.EntityType) == "" {
		return Review{}, ErrNotFound
	}
	item.EntityType = strings.TrimSpace(item.EntityType)
	item.Title, item.Content = strings.TrimSpace(item.Title), strings.TrimSpace(item.Content)
	now := time.Now().UTC()
	if item.CreatedAt.IsZero() {
		item.CreatedAt = now
	}
	if item.UpdatedAt.IsZero() {
		item.UpdatedAt = item.CreatedAt
	}
	normalizeReview(&item)
	if item.Rating < 1 || item.Rating > 5 {
		return Review{}, fmt.Errorf("rating must be between 1 and 5")
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Review{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockReviewCatalog(ctx, tx, item.Entity.Hex(), item.EntityType); err != nil {
		return Review{}, err
	}
	var legacyRestaurant any
	if item.Restaurant != nil {
		legacyRestaurant = item.Restaurant.Hex()
	}
	_, err = tx.Exec(ctx, `INSERT INTO reviews (id, author_id, entity_id, entity_type, legacy_restaurant_id, rating, title, content, visit_date, recommended_dishes, tags, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`, item.ID.Hex(), item.Author.Hex(), item.Entity.Hex(), item.EntityType, legacyRestaurant, item.Rating, item.Title, item.Content, item.VisitDate, item.RecommendedDishes, item.Tags, item.CreatedAt.UTC(), item.UpdatedAt.UTC())
	if err != nil {
		return Review{}, mapPostgresReviewError(err)
	}
	for _, voter := range item.HelpfulVotes {
		if _, err := tx.Exec(ctx, `INSERT INTO review_helpful_votes (review_id,user_id,created_at) VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`, item.ID.Hex(), voter.Hex(), now); err != nil {
			return Review{}, mapPostgresReviewError(err)
		}
	}
	if err := refreshReviewAggregate(ctx, tx, item.Entity.Hex(), item.EntityType); err != nil {
		return Review{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Review{}, mapPostgresReviewError(err)
	}
	return r.FindByID(ctx, item.ID.Hex())
}

func (r *PostgresRepository) Update(ctx context.Context, id, userID string, patch UpdatePatch) (Review, error) {
	id, err := canonicalReviewID(id)
	if err != nil {
		return Review{}, ErrNotFound
	}
	userID, err = canonicalReviewID(userID)
	if err != nil {
		return Review{}, ErrForbidden
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Review{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var entityID, entityType string
	if err := tx.QueryRow(ctx, `SELECT entity_id, entity_type FROM reviews WHERE id = $1`, id).Scan(&entityID, &entityType); errors.Is(err, pgx.ErrNoRows) {
		return Review{}, ErrNotFound
	} else if err != nil {
		return Review{}, err
	}
	if err := lockReviewCatalog(ctx, tx, entityID, entityType); err != nil {
		return Review{}, err
	}
	var authorID string
	if err := tx.QueryRow(ctx, `SELECT author_id FROM reviews WHERE id = $1 FOR UPDATE`, id).Scan(&authorID); errors.Is(err, pgx.ErrNoRows) {
		return Review{}, ErrNotFound
	} else if err != nil {
		return Review{}, err
	}
	if authorID != userID {
		return Review{}, ErrForbidden
	}
	if patch.Rating != nil && (*patch.Rating < 1 || *patch.Rating > 5) {
		return Review{}, fmt.Errorf("rating must be between 1 and 5")
	}
	dishes, err := marshalReviewStrings(patch.RecommendedDishes)
	if err != nil {
		return Review{}, err
	}
	tags, err := marshalReviewStrings(patch.Tags)
	if err != nil {
		return Review{}, err
	}
	_, err = tx.Exec(ctx, `UPDATE reviews SET
		rating = CASE WHEN $2 THEN $3 ELSE rating END,
		title = CASE WHEN $4 THEN btrim($5) ELSE title END,
		content = CASE WHEN $6 THEN btrim($7) ELSE content END,
		visit_date = CASE WHEN $8 THEN $9::timestamptz ELSE visit_date END,
		recommended_dishes = CASE WHEN $10 THEN $11::text[] ELSE recommended_dishes END,
		tags = CASE WHEN $12 THEN $13::text[] ELSE tags END,
		updated_at = $14 WHERE id = $1`, id,
		patch.Rating != nil, optionalReviewInt(patch.Rating), patch.Title != nil, optionalReviewString(patch.Title),
		patch.Content != nil, optionalReviewString(patch.Content), patch.VisitDateSet, patch.VisitDate,
		patch.RecommendedDishes != nil, dishes, patch.Tags != nil, tags, time.Now().UTC())
	if err != nil {
		return Review{}, mapPostgresReviewError(err)
	}
	if err := refreshReviewAggregate(ctx, tx, entityID, entityType); err != nil {
		return Review{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Review{}, mapPostgresReviewError(err)
	}
	return r.FindByID(ctx, id)
}

func (r *PostgresRepository) Delete(ctx context.Context, id, userID string) (Review, error) {
	id, err := canonicalReviewID(id)
	if err != nil {
		return Review{}, ErrNotFound
	}
	userID, err = canonicalReviewID(userID)
	if err != nil {
		return Review{}, ErrForbidden
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Review{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var entityID, entityType string
	if err := tx.QueryRow(ctx, `SELECT entity_id, entity_type FROM reviews WHERE id = $1`, id).Scan(&entityID, &entityType); errors.Is(err, pgx.ErrNoRows) {
		return Review{}, ErrNotFound
	} else if err != nil {
		return Review{}, err
	}
	if err := lockReviewCatalog(ctx, tx, entityID, entityType); err != nil {
		return Review{}, err
	}
	item, err := scanPostgresReview(tx.QueryRow(ctx, postgresReviewSelect+` FOR UPDATE`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Review{}, ErrNotFound
	}
	if err != nil {
		return Review{}, err
	}
	if item.Author.Hex() != userID {
		return Review{}, ErrForbidden
	}
	if _, err := tx.Exec(ctx, `DELETE FROM review_helpful_votes WHERE review_id = $1`, id); err != nil {
		return Review{}, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM reviews WHERE id = $1`, id); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return Review{}, ErrConflict
		}
		return Review{}, mapPostgresReviewError(err)
	}
	if err := refreshReviewAggregate(ctx, tx, item.Entity.Hex(), item.EntityType); err != nil {
		return Review{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Review{}, mapPostgresReviewError(err)
	}
	return item, nil
}

func (r *PostgresRepository) AddHelpful(ctx context.Context, reviewID, userID string) (Review, error) {
	reviewID, err := canonicalReviewID(reviewID)
	if err != nil {
		return Review{}, ErrNotFound
	}
	userID, err = canonicalReviewID(userID)
	if err != nil {
		return Review{}, ErrNotFound
	}
	result, err := r.pool.Exec(ctx, `INSERT INTO review_helpful_votes (review_id,user_id,created_at) VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`, reviewID, userID, time.Now().UTC())
	if err != nil {
		return Review{}, mapPostgresReviewError(err)
	}
	if result.RowsAffected() == 0 {
		if _, err := r.FindByID(ctx, reviewID); errors.Is(err, ErrNotFound) {
			return Review{}, ErrNotFound
		}
		return Review{}, ErrAlreadyHelpful
	}
	return r.FindByID(ctx, reviewID)
}

func (r *PostgresRepository) RemoveHelpful(ctx context.Context, reviewID, userID string) (Review, error) {
	reviewID, err := canonicalReviewID(reviewID)
	if err != nil {
		return Review{}, ErrNotFound
	}
	userID, err = canonicalReviewID(userID)
	if err != nil {
		return Review{}, ErrNotFound
	}
	result, err := r.pool.Exec(ctx, `DELETE FROM review_helpful_votes WHERE review_id = $1 AND user_id = $2`, reviewID, userID)
	if err != nil {
		return Review{}, err
	}
	if result.RowsAffected() == 0 {
		if _, err := r.FindByID(ctx, reviewID); errors.Is(err, ErrNotFound) {
			return Review{}, ErrNotFound
		}
		return Review{}, ErrHelpfulNotFound
	}
	return r.FindByID(ctx, reviewID)
}

func (r *PostgresRepository) GetStats(ctx context.Context, entityType, entityID string) (Stats, error) {
	entityID, err := canonicalReviewID(entityID)
	if err != nil {
		return Stats{}, err
	}
	var total, one, two, three, four, five int
	var average float64
	err = r.pool.QueryRow(ctx, `SELECT count(*)::integer,
		COALESCE(round(avg(rv.rating)::numeric, 2)::double precision, 0),
		count(*) FILTER (WHERE rv.rating = 1)::integer,
		count(*) FILTER (WHERE rv.rating = 2)::integer,
		count(*) FILTER (WHERE rv.rating = 3)::integer,
		count(*) FILTER (WHERE rv.rating = 4)::integer,
		count(*) FILTER (WHERE rv.rating = 5)::integer
		FROM reviews rv WHERE (rv.entity_type = $1 AND rv.entity_id = $2) OR rv.legacy_restaurant_id = $2`, strings.TrimSpace(entityType), entityID).Scan(&total, &average, &one, &two, &three, &four, &five)
	if err != nil {
		return Stats{}, err
	}
	return Stats{TotalReviews: total, AverageRating: average, RatingDistribution: map[string]int{"1": one, "2": two, "3": three, "4": four, "5": five}}, nil
}

func (r *PostgresRepository) ListByEntity(ctx context.Context, entityType, entityID string, page, limit int, rating *int, sortField string) (ListResult, error) {
	entityID, err := canonicalReviewID(entityID)
	if err != nil {
		return ListResult{}, err
	}
	entityType = strings.TrimSpace(entityType)
	if entityType == "" {
		return ListResult{}, fmt.Errorf("entity type is required")
	}
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 1
	}
	if limit > 100 {
		limit = 100
	}
	direction := "DESC"
	sortField = strings.TrimPrefix(sortField, "-")
	columns := map[string]string{"rating": "rv.rating", "createdAt": "rv.created_at", "helpfulCount": "(SELECT count(*) FROM review_helpful_votes v WHERE v.review_id = rv.id)", "visitDate": "rv.visit_date"}
	column, ok := columns[sortField]
	if !ok {
		column = "rv.created_at"
		direction = "DESC"
	}
	var safeRating any
	if rating != nil {
		value := *rating
		if value < 1 {
			value = 1
		}
		if value > 5 {
			value = 5
		}
		safeRating = value
	}
	filter := `((rv.entity_type = $1 AND rv.entity_id = $2) OR rv.legacy_restaurant_id = $2) AND ($3::smallint IS NULL OR rv.rating = $3)`
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*)::integer FROM reviews rv WHERE `+filter, entityType, entityID, safeRating).Scan(&total); err != nil {
		return ListResult{}, err
	}
	pageOffset := int64(page - 1)
	if pageOffset > math.MaxInt64/int64(limit) {
		pageOffset = math.MaxInt64 / int64(limit)
	}
	offset := pageOffset * int64(limit)
	rows, err := r.pool.Query(ctx, `SELECT rv.id FROM reviews rv WHERE `+filter+` ORDER BY `+column+` `+direction+`, rv.id DESC LIMIT $4 OFFSET $5`, entityType, entityID, safeRating, limit, offset)
	if err != nil {
		return ListResult{}, err
	}
	defer rows.Close()
	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return ListResult{}, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return ListResult{}, err
	}
	items := make([]Review, 0, len(ids))
	for _, id := range ids {
		item, err := r.FindByID(ctx, id)
		if err != nil {
			return ListResult{}, err
		}
		items = append(items, item)
	}
	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	return ListResult{Data: items, Pagination: Pagination{CurrentPage: page, TotalPages: totalPages, TotalItems: total, ItemsPerPage: limit, HasNext: page < totalPages, HasPrevious: page > 1}}, nil
}

func (r *PostgresRepository) TopRated(ctx context.Context, entityType string) ([]Review, error) {
	entityType = strings.TrimSpace(entityType)
	if entityType == "" {
		return nil, fmt.Errorf("entity type is required")
	}
	rows, err := r.pool.Query(ctx, `SELECT id FROM reviews WHERE entity_type = $1 AND rating >= 4 ORDER BY rating DESC, (SELECT count(*) FROM review_helpful_votes v WHERE v.review_id = reviews.id) DESC, created_at DESC LIMIT 10`, entityType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := make([]string, 0, 10)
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
	items := make([]Review, 0, len(ids))
	for _, id := range ids {
		item, err := r.FindByID(ctx, id)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

type reviewScanner interface{ Scan(...any) error }

func scanPostgresReview(row reviewScanner) (Review, error) {
	var item Review
	var id, author, entity string
	var legacyRestaurant *string
	var voteIDs []string
	if err := row.Scan(&id, &author, &item.EntityType, &entity, &legacyRestaurant, &item.Rating, &item.Title, &item.Content, &item.VisitDate, &item.RecommendedDishes, &item.Tags, &item.CreatedAt, &item.UpdatedAt, &item.HelpfulCount, &voteIDs); err != nil {
		return Review{}, err
	}
	item.ID, _ = objectid.ObjectIDFromHex(id)
	item.Author, _ = objectid.ObjectIDFromHex(author)
	item.Entity, _ = objectid.ObjectIDFromHex(entity)
	if legacyRestaurant != nil {
		value, err := objectid.ObjectIDFromHex(*legacyRestaurant)
		if err != nil {
			return Review{}, err
		}
		item.Restaurant = &value
	}
	item.HelpfulVotes = make([]objectid.ObjectID, 0, len(voteIDs))
	for _, id := range voteIDs {
		value, err := objectid.ObjectIDFromHex(id)
		if err != nil {
			return Review{}, err
		}
		item.HelpfulVotes = append(item.HelpfulVotes, value)
	}
	normalizeReview(&item)
	return item, nil
}

func refreshReviewAggregate(ctx context.Context, tx pgx.Tx, entityID, entityType string) error {
	var kind, predicate string
	switch entityType {
	case "Business":
		kind, predicate = "Business", `rv.entity_type = 'Business' AND rv.entity_id = ci.id`
	case "Restaurant":
		kind, predicate = "Restaurant", `((rv.entity_type = 'Restaurant' AND rv.entity_id = ci.id) OR rv.legacy_restaurant_id = ci.id)`
	case "Doctor":
		kind, predicate = "Doctor", `rv.entity_type = 'Doctor' AND rv.entity_id = ci.id`
	case "Market":
		kind, predicate = "Market", `rv.entity_type = 'Market' AND rv.entity_id = ci.id`
	case "Recipe":
		kind, predicate = "Recipe", `rv.entity_type = 'Recipe' AND rv.entity_id = ci.id`
	case "Sanctuary":
		kind, predicate = "Sanctuary", `rv.entity_type = 'Sanctuary' AND rv.entity_id = ci.id`
	default:
		return nil
	}
	_, err := tx.Exec(ctx, `UPDATE catalog_items ci SET
		num_reviews = (SELECT count(*)::integer FROM reviews rv WHERE `+predicate+`),
		rating = COALESCE((SELECT round(avg(rv.rating)::numeric, 2)::numeric(4,2) FROM reviews rv WHERE `+predicate+`), 0),
		updated_at = $2 WHERE ci.id = $1 AND (ci.kind = $3 OR ($3 = 'Business' AND ci.kind = 'Profession'))`, entityID, time.Now().UTC(), kind)
	return err
}

func lockReviewCatalog(ctx context.Context, tx pgx.Tx, entityID, entityType string) error {
	var kind, table string
	switch entityType {
	case "Business":
		var lockedID string
		err := tx.QueryRow(ctx, `SELECT ci.id FROM catalog_items ci
			WHERE ci.id = $1 AND ((ci.kind = 'Business' AND EXISTS (SELECT 1 FROM businesses b WHERE b.item_id = ci.id))
				OR (ci.kind = 'Profession' AND EXISTS (SELECT 1 FROM professions p WHERE p.item_id = ci.id)))
			FOR UPDATE OF ci`, entityID).Scan(&lockedID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	case "Restaurant":
		kind, table = "Restaurant", "restaurants"
	case "Doctor":
		kind, table = "Doctor", "doctors"
	case "Market":
		kind, table = "Market", "markets"
	case "Recipe":
		kind, table = "Recipe", "recipes"
	case "Sanctuary":
		kind, table = "Sanctuary", "sanctuaries"
	default:
		return nil
	}
	var lockedID string
	query := `SELECT ci.id FROM catalog_items ci JOIN ` + table + ` domain ON domain.item_id = ci.id WHERE ci.id = $1 AND ci.kind = $2 FOR UPDATE OF ci`
	if err := tx.QueryRow(ctx, query, entityID, kind).Scan(&lockedID); errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return err
	}
	return nil
}
func canonicalReviewID(id string) (string, error) {
	objectID, err := objectid.ObjectIDFromHex(id)
	if err != nil {
		return "", err
	}
	return objectID.Hex(), nil
}
func optionalReviewInt(value *int) any {
	if value == nil {
		return nil
	}
	return *value
}
func optionalReviewString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
func marshalReviewStrings(value *[]string) (any, error) {
	if value == nil {
		return nil, nil
	}
	return normalizeStrings(*value), nil
}

func normalizeStrings(value []string) []string {
	return append([]string{}, value...)
}
func mapPostgresReviewError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return ErrConflict
		case "23503":
			return ErrNotFound
		}
	}
	return err
}

var _ Repository = (*PostgresRepository)(nil)
var _ Creator = (*PostgresRepository)(nil)
var _ Updater = (*PostgresRepository)(nil)
var _ Deleter = (*PostgresRepository)(nil)
var _ HelpfulVoter = (*PostgresRepository)(nil)
var _ StatsRepository = (*PostgresRepository)(nil)
var _ ListRepository = (*PostgresRepository)(nil)
var _ TopRatedRepository = (*PostgresRepository)(nil)
