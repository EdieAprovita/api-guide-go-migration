package user

import (
	"context"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const postgresUserColumns = `id, username, first_name, last_name, email, password_hash, role,
	is_admin, is_active, is_deleted, photo, reset_token_hash, reset_token_expires_at,
	created_at, updated_at`

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) FindByEmail(ctx context.Context, email string) (User, error) {
	item, err := scanPostgresUser(r.pool.QueryRow(ctx, "SELECT "+postgresUserColumns+" FROM users WHERE email = $1", normalizeEmail(email)))
	return item, mapPostgresUserError(err)
}

func (r *PostgresRepository) FindByID(ctx context.Context, id string) (User, error) {
	canonicalID, err := canonicalUserID(id)
	if err != nil {
		return User{}, ErrNotFound
	}
	item, err := scanPostgresUser(r.pool.QueryRow(ctx, "SELECT "+postgresUserColumns+" FROM users WHERE id = $1", canonicalID))
	return item, mapPostgresUserError(err)
}

func (r *PostgresRepository) Create(ctx context.Context, item User) (User, error) {
	if item.ID.IsZero() {
		item.ID = objectid.NewObjectID()
	}
	if item.CreatedAt.IsZero() {
		item.CreatedAt = time.Now().UTC()
	}
	if item.UpdatedAt.IsZero() {
		item.UpdatedAt = item.CreatedAt
	}
	item.Email = normalizeEmail(item.Email)
	query := `INSERT INTO users (id, username, first_name, last_name, email, password_hash, role,
		is_admin, is_active, is_deleted, photo, reset_token_hash, reset_token_expires_at, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
		RETURNING ` + postgresUserColumns
	created, err := scanPostgresUser(r.pool.QueryRow(ctx, query,
		item.ID.Hex(), item.Username, nullableUserText(item.FirstName), nullableUserText(item.LastName), item.Email,
		item.Password, item.Role, item.IsAdmin, item.IsActive, item.IsDeleted, nullableUserText(item.Photo),
		nullableUserText(item.ResetTokenHash), item.ResetTokenExpiresAt, item.CreatedAt.UTC(), item.UpdatedAt.UTC(),
	))
	return created, mapPostgresUserError(err)
}

func (r *PostgresRepository) UpdateProfile(ctx context.Context, id string, patch ProfileUpdate) (User, error) {
	canonicalID, err := canonicalUserID(id)
	if err != nil {
		return User{}, ErrNotFound
	}
	if patch.Username == nil && patch.FirstName == nil && patch.LastName == nil {
		return r.FindByID(ctx, canonicalID)
	}
	username := trimmedUserValue(patch.Username)
	firstName := trimmedUserValue(patch.FirstName)
	lastName := trimmedUserValue(patch.LastName)
	query := `UPDATE users SET username = COALESCE($2, username), first_name = COALESCE($3, first_name),
		last_name = COALESCE($4, last_name), updated_at = $5
		WHERE id = $1 AND is_active = true AND is_deleted = false RETURNING ` + postgresUserColumns
	item, err := scanPostgresUser(r.pool.QueryRow(ctx, query, canonicalID, username, firstName, lastName, time.Now().UTC()))
	if err == nil {
		return item, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return User{}, mapPostgresUserError(err)
	}
	current, findErr := r.FindByID(ctx, canonicalID)
	if findErr != nil && !errors.Is(findErr, ErrNotFound) {
		return User{}, findErr
	}
	if findErr == nil && (current.IsDeleted || !current.IsActive) {
		return User{}, ErrInactive
	}
	return User{}, ErrNotFound
}

func (r *PostgresRepository) SetPasswordReset(ctx context.Context, email, tokenHash string, expiresAt time.Time) (bool, error) {
	var id string
	err := r.pool.QueryRow(ctx, `UPDATE users SET reset_token_hash = $2, reset_token_expires_at = $3,
		updated_at = $4 WHERE email = $1 AND is_deleted = false RETURNING id`,
		normalizeEmail(email), tokenHash, expiresAt.UTC(), time.Now().UTC()).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, mapPostgresUserError(err)
}

func (r *PostgresRepository) FindByResetToken(ctx context.Context, tokenHash string) (User, error) {
	item, err := scanPostgresUser(r.pool.QueryRow(ctx, `SELECT `+postgresUserColumns+` FROM users
		WHERE reset_token_hash = $1 AND reset_token_expires_at > $2 AND is_deleted = false LIMIT 1`, tokenHash, time.Now().UTC()))
	return item, mapPostgresUserError(err)
}

func (r *PostgresRepository) ConsumePasswordReset(ctx context.Context, tokenHash, passwordHash string) (string, bool, error) {
	var id string
	err := r.pool.QueryRow(ctx, `WITH candidate AS (
		SELECT id FROM users WHERE reset_token_hash = $1 AND reset_token_expires_at > $3
			AND is_deleted = false ORDER BY id LIMIT 1 FOR UPDATE
	)
	UPDATE users AS target SET password_hash = $2, reset_token_hash = NULL,
		reset_token_expires_at = NULL, updated_at = $3
	FROM candidate WHERE target.id = candidate.id RETURNING target.id`,
		tokenHash, passwordHash, time.Now().UTC()).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, mapPostgresUserError(err)
	}
	return id, true, nil
}

func (r *PostgresRepository) UpdatePassword(ctx context.Context, id, passwordHash string) error {
	canonicalID, err := canonicalUserID(id)
	if err != nil {
		return ErrNotFound
	}
	result, err := r.pool.Exec(ctx, `UPDATE users SET password_hash = $2, reset_token_hash = NULL,
		reset_token_expires_at = NULL, updated_at = $3 WHERE id = $1`, canonicalID, passwordHash, time.Now().UTC())
	if err != nil {
		return mapPostgresUserError(err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) List(ctx context.Context) ([]User, error) {
	rows, err := r.pool.Query(ctx, "SELECT "+postgresUserColumns+" FROM users ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]User, 0)
	for rows.Next() {
		item, err := scanPostgresUser(rows)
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

func (r *PostgresRepository) Delete(ctx context.Context, id string) error {
	canonicalID, err := canonicalUserID(id)
	if err != nil {
		return ErrNotFound
	}
	result, err := r.pool.Exec(ctx, "DELETE FROM users WHERE id = $1", canonicalID)
	if err != nil {
		return mapPostgresUserError(err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func scanPostgresUser(row pgx.Row) (User, error) {
	var item User
	var id string
	var firstName, lastName, photo, resetHash *string
	if err := row.Scan(&id, &item.Username, &firstName, &lastName, &item.Email, &item.Password, &item.Role,
		&item.IsAdmin, &item.IsActive, &item.IsDeleted, &photo, &resetHash, &item.ResetTokenExpiresAt,
		&item.CreatedAt, &item.UpdatedAt); err != nil {
		return User{}, err
	}
	objectID, err := objectid.ObjectIDFromHex(id)
	if err != nil {
		return User{}, err
	}
	item.ID = objectID
	item.FirstName = userText(firstName)
	item.LastName = userText(lastName)
	item.Photo = userText(photo)
	item.ResetTokenHash = userText(resetHash)
	return item, nil
}

func canonicalUserID(id string) (string, error) {
	objectID, err := objectid.ObjectIDFromHex(id)
	if err != nil {
		return "", ErrNotFound
	}
	return objectID.Hex(), nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func nullableUserText(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func trimmedUserValue(value *string) any {
	if value == nil {
		return nil
	}
	return strings.TrimSpace(*value)
}

func userText(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func mapPostgresUserError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgError *pgconn.PgError
	if errors.As(err, &pgError) {
		switch pgError.Code {
		case "23505", "23503":
			return ErrConflict
		}
	}
	return err
}

var _ Repository = (*PostgresRepository)(nil)
var _ ProfileUpdater = (*PostgresRepository)(nil)
var _ PasswordResetStore = (*PostgresRepository)(nil)
var _ AdminRepository = (*PostgresRepository)(nil)
