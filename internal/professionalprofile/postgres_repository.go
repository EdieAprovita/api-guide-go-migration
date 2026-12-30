package professionalprofile

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct{ pool *pgxpool.Pool }

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Ready(ctx context.Context) error { return r.pool.Ping(ctx) }

const profileSelect = `SELECT id, user_id, contact, skills, experience, education, social, profile_date,
	reviews, rating::double precision, num_reviews, created_at, updated_at
	FROM professional_profiles WHERE id=$1`

func (r *PostgresRepository) FindByID(ctx context.Context, id string) (ProfessionalProfile, error) {
	objectID, err := objectid.ObjectIDFromHex(id)
	if err != nil {
		return ProfessionalProfile{}, ErrNotFound
	}
	item, err := scanProfile(r.pool.QueryRow(ctx, profileSelect, objectID.Hex()))
	if errors.Is(err, pgx.ErrNoRows) {
		return ProfessionalProfile{}, ErrNotFound
	}
	return item, err
}

func (r *PostgresRepository) List(ctx context.Context) ([]ProfessionalProfile, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, user_id, contact, skills, experience, education, social, profile_date, reviews, rating::double precision, num_reviews, created_at, updated_at FROM professional_profiles ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]ProfessionalProfile, 0)
	for rows.Next() {
		item, err := scanProfile(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *PostgresRepository) Create(ctx context.Context, item ProfessionalProfile) (ProfessionalProfile, error) {
	if item.ID.IsZero() {
		item.ID = objectid.NewObjectID()
	}
	now := time.Now().UTC()
	if item.CreatedAt.IsZero() {
		item.CreatedAt = now
	}
	if item.UpdatedAt.IsZero() {
		item.UpdatedAt = item.CreatedAt
	}
	if item.Date.IsZero() {
		item.Date = now
	}

	contact, err := json.Marshal(nonNil(item.Contact))
	if err != nil {
		return ProfessionalProfile{}, err
	}
	skills, err := json.Marshal(nonNil(item.Skills))
	if err != nil {
		return ProfessionalProfile{}, err
	}
	experience, err := json.Marshal(nonNil(item.Experience))
	if err != nil {
		return ProfessionalProfile{}, err
	}
	education, err := json.Marshal(nonNil(item.Education))
	if err != nil {
		return ProfessionalProfile{}, err
	}
	social, err := json.Marshal(nonNil(item.Social))
	if err != nil {
		return ProfessionalProfile{}, err
	}
	reviews := make([]string, 0, len(item.Reviews))
	for _, reviewID := range item.Reviews {
		reviews = append(reviews, reviewID.Hex())
	}
	_, err = r.pool.Exec(ctx, `INSERT INTO professional_profiles
		(id, user_id, contact, skills, experience, education, social, profile_date, reviews, rating, num_reviews, created_at, updated_at)
		VALUES ($1,$2,$3::jsonb,$4::jsonb,$5::jsonb,$6::jsonb,$7::jsonb,$8,$9,$10,$11,$12,$13)`,
		item.ID.Hex(), item.User.Hex(), string(contact), string(skills), string(experience), string(education), string(social),
		item.Date.UTC(), reviews, item.Rating, item.NumReviews, item.CreatedAt.UTC(), item.UpdatedAt.UTC())
	if err != nil {
		return ProfessionalProfile{}, err
	}
	return r.FindByID(ctx, item.ID.Hex())
}

func (r *PostgresRepository) Update(ctx context.Context, id, ownerID string, patch UpdatePatch) (ProfessionalProfile, error) {
	profileID, err := objectid.ObjectIDFromHex(id)
	if err != nil {
		return ProfessionalProfile{}, ErrNotFound
	}
	owner, err := objectid.ObjectIDFromHex(ownerID)
	if err != nil {
		return ProfessionalProfile{}, ErrNotFound
	}

	args := []any{profileID.Hex(), owner.Hex(), time.Now().UTC()}
	fields := []string{"updated_at=$3"}
	appendJSON := func(column string, value any) error {
		data, err := json.Marshal(value)
		if err != nil {
			return err
		}
		args = append(args, string(data))
		fields = append(fields, column+"=$"+strconv.Itoa(len(args))+"::jsonb")
		return nil
	}
	if patch.Contact != nil {
		if err := appendJSON("contact", nonNil(*patch.Contact)); err != nil {
			return ProfessionalProfile{}, err
		}
	}
	if patch.Skills != nil {
		if err := appendJSON("skills", nonNil(*patch.Skills)); err != nil {
			return ProfessionalProfile{}, err
		}
	}
	if patch.Experience != nil {
		if err := appendJSON("experience", nonNil(*patch.Experience)); err != nil {
			return ProfessionalProfile{}, err
		}
	}
	if patch.Education != nil {
		if err := appendJSON("education", nonNil(*patch.Education)); err != nil {
			return ProfessionalProfile{}, err
		}
	}
	if patch.Social != nil {
		if err := appendJSON("social", nonNil(*patch.Social)); err != nil {
			return ProfessionalProfile{}, err
		}
	}
	if patch.Date != nil {
		args = append(args, patch.Date.UTC())
		fields = append(fields, "profile_date=$"+strconv.Itoa(len(args)))
	}

	query := "UPDATE professional_profiles SET " + strings.Join(fields, ",") + " WHERE id=$1 AND user_id=$2"
	result, err := r.pool.Exec(ctx, query, args...)
	if err != nil {
		return ProfessionalProfile{}, err
	}
	if result.RowsAffected() == 0 {
		return ProfessionalProfile{}, ErrNotFound
	}
	return r.FindByID(ctx, profileID.Hex())
}

func (r *PostgresRepository) Delete(ctx context.Context, id string) (ProfessionalProfile, error) {
	profileID, err := objectid.ObjectIDFromHex(id)
	if err != nil {
		return ProfessionalProfile{}, ErrNotFound
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return ProfessionalProfile{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	item, err := scanProfile(tx.QueryRow(ctx, profileSelect+` FOR UPDATE`, profileID.Hex()))
	if errors.Is(err, pgx.ErrNoRows) {
		return ProfessionalProfile{}, ErrNotFound
	}
	if err != nil {
		return ProfessionalProfile{}, err
	}
	result, err := tx.Exec(ctx, `DELETE FROM professional_profiles WHERE id=$1`, profileID.Hex())
	if err != nil {
		return ProfessionalProfile{}, err
	}
	if result.RowsAffected() == 0 {
		return ProfessionalProfile{}, ErrNotFound
	}
	if err := tx.Commit(ctx); err != nil {
		return ProfessionalProfile{}, err
	}
	return item, nil
}

type profileScanner interface{ Scan(...any) error }

func scanProfile(row profileScanner) (ProfessionalProfile, error) {
	var item ProfessionalProfile
	var id, userID string
	var contact, skills, experience, education, social []byte
	var reviews []string
	if err := row.Scan(&id, &userID, &contact, &skills, &experience, &education, &social, &item.Date,
		&reviews, &item.Rating, &item.NumReviews, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return ProfessionalProfile{}, err
	}
	var err error
	item.ID, err = objectid.ObjectIDFromHex(id)
	if err != nil {
		return ProfessionalProfile{}, err
	}
	item.User, err = objectid.ObjectIDFromHex(userID)
	if err != nil {
		return ProfessionalProfile{}, err
	}
	if err := json.Unmarshal(contact, &item.Contact); err != nil {
		return ProfessionalProfile{}, err
	}
	if err := json.Unmarshal(skills, &item.Skills); err != nil {
		return ProfessionalProfile{}, err
	}
	if err := json.Unmarshal(experience, &item.Experience); err != nil {
		return ProfessionalProfile{}, err
	}
	if err := json.Unmarshal(education, &item.Education); err != nil {
		return ProfessionalProfile{}, err
	}
	if err := json.Unmarshal(social, &item.Social); err != nil {
		return ProfessionalProfile{}, err
	}
	item.Reviews = make([]objectid.ObjectID, 0, len(reviews))
	for _, value := range reviews {
		reviewID, err := objectid.ObjectIDFromHex(value)
		if err != nil {
			return ProfessionalProfile{}, err
		}
		item.Reviews = append(item.Reviews, reviewID)
	}
	return item, nil
}

func nonNil[T any](value []T) []T {
	if value == nil {
		return []T{}
	}
	return value
}

var _ Repository = (*PostgresRepository)(nil)
var _ Lister = (*PostgresRepository)(nil)
var _ Creator = (*PostgresRepository)(nil)
var _ Updater = (*PostgresRepository)(nil)
var _ Deleter = (*PostgresRepository)(nil)
