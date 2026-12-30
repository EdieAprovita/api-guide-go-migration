package post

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

const postgresPostColumns = `id, user_id, text, name_snapshot, avatar_snapshot,
	post_date, created_at, updated_at`

type PostgresRepository struct {
	pool *pgxpool.Pool
}

type postQuerier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Ready(ctx context.Context) error {
	return r.pool.Ping(ctx)
}

func (r *PostgresRepository) FindByID(ctx context.Context, id string) (Post, error) {
	canonicalID, err := canonicalPostID(id)
	if err != nil {
		return Post{}, ErrNotFound
	}
	return readPost(ctx, r.pool, canonicalID)
}

func (r *PostgresRepository) List(ctx context.Context) ([]Post, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	rows, err := tx.Query(ctx, "SELECT id FROM posts ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	items := make([]Post, 0, len(ids))
	for _, id := range ids {
		item, err := readPost(ctx, tx, id)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *PostgresRepository) Create(ctx context.Context, item Post) (Post, error) {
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
	if item.Likes == nil {
		item.Likes = []Like{}
	}
	if item.Comments == nil {
		item.Comments = []Comment{}
	}
	var userID any
	if item.Username != nil {
		userID = item.Username.Hex()
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Post{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	_, err = tx.Exec(ctx, `INSERT INTO posts (id, user_id, text, name_snapshot, avatar_snapshot, post_date, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, item.ID.Hex(), userID, item.Text, nullablePostText(item.Name),
		nullablePostText(item.Avatar), item.Date, item.CreatedAt.UTC(), item.UpdatedAt.UTC())
	if err != nil {
		return Post{}, mapPostgresError(err)
	}
	for index, like := range item.Likes {
		var likeUserID any
		if !like.Username.IsZero() {
			likeUserID = like.Username.Hex()
		}
		if _, err := tx.Exec(ctx, "INSERT INTO post_likes (post_id, source_index, user_id) VALUES ($1,$2,$3)", item.ID.Hex(), index, likeUserID); err != nil {
			return Post{}, mapPostgresError(err)
		}
	}
	for index, comment := range item.Comments {
		if comment.ID.IsZero() {
			comment.ID = objectid.NewObjectID()
		}
		var commentUserID any
		if !comment.Username.IsZero() {
			commentUserID = comment.Username.Hex()
		}
		if _, err := tx.Exec(ctx, `INSERT INTO post_comments
			(id, post_id, source_index, user_id, text, name_snapshot, avatar_snapshot, comment_date)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, comment.ID.Hex(), item.ID.Hex(), index, commentUserID,
			comment.Text, nullablePostText(comment.Name), nullablePostText(comment.Avatar), comment.Date); err != nil {
			return Post{}, mapPostgresError(err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return Post{}, err
	}
	return r.FindByID(ctx, item.ID.Hex())
}

func (r *PostgresRepository) Like(ctx context.Context, postID, userID string) ([]Like, error) {
	postID, err := canonicalPostID(postID)
	if err != nil {
		return nil, ErrNotFound
	}
	userID, err = canonicalPostID(userID)
	if err != nil {
		return nil, ErrNotFound
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockPost(ctx, tx, postID); err != nil {
		return nil, err
	}
	var alreadyLiked bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM post_likes WHERE post_id = $1 AND user_id = $2)", postID, userID).Scan(&alreadyLiked); err != nil {
		return nil, err
	}
	if alreadyLiked {
		return nil, ErrAlreadyLiked
	}
	var sourceIndex int
	if err := tx.QueryRow(ctx, "SELECT COALESCE(MAX(source_index), -1) + 1 FROM post_likes WHERE post_id = $1", postID).Scan(&sourceIndex); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, "INSERT INTO post_likes (post_id, source_index, user_id) VALUES ($1,$2,$3)", postID, sourceIndex, userID); err != nil {
		return nil, mapPostgresError(err)
	}
	if _, err := tx.Exec(ctx, "UPDATE posts SET updated_at = $2 WHERE id = $1", postID, time.Now().UTC()); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	item, err := r.FindByID(ctx, postID)
	return item.Likes, err
}

func (r *PostgresRepository) Unlike(ctx context.Context, postID, userID string) ([]Like, error) {
	postID, err := canonicalPostID(postID)
	if err != nil {
		return nil, ErrNotFound
	}
	userID, err = canonicalPostID(userID)
	if err != nil {
		return nil, ErrNotFound
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockPost(ctx, tx, postID); err != nil {
		return nil, err
	}
	result, err := tx.Exec(ctx, "DELETE FROM post_likes WHERE post_id = $1 AND user_id = $2", postID, userID)
	if err != nil {
		return nil, err
	}
	if result.RowsAffected() == 0 {
		return nil, ErrNotLiked
	}
	if _, err := tx.Exec(ctx, "UPDATE posts SET updated_at = $2 WHERE id = $1", postID, time.Now().UTC()); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	item, err := r.FindByID(ctx, postID)
	return item.Likes, err
}

func (r *PostgresRepository) Comment(ctx context.Context, postID, userID string, comment Comment) ([]Comment, error) {
	postID, err := canonicalPostID(postID)
	if err != nil {
		return nil, ErrNotFound
	}
	userID, err = canonicalPostID(userID)
	if err != nil {
		return nil, ErrNotFound
	}
	if comment.ID.IsZero() {
		comment.ID = objectid.NewObjectID()
	}
	comment.Username, _ = objectid.ObjectIDFromHex(userID)
	comment.Text = strings.TrimSpace(comment.Text)
	if comment.Date == nil {
		now := time.Now().UTC()
		comment.Date = &now
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockPost(ctx, tx, postID); err != nil {
		return nil, err
	}
	var sourceIndex int
	if err := tx.QueryRow(ctx, "SELECT COALESCE(MAX(source_index), -1) + 1 FROM post_comments WHERE post_id = $1", postID).Scan(&sourceIndex); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO post_comments
		(id, post_id, source_index, user_id, text, name_snapshot, avatar_snapshot, comment_date)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, comment.ID.Hex(), postID, sourceIndex, userID, comment.Text,
		nullablePostText(comment.Name), nullablePostText(comment.Avatar), comment.Date); err != nil {
		return nil, mapPostgresError(err)
	}
	if _, err := tx.Exec(ctx, "UPDATE posts SET updated_at = $2 WHERE id = $1", postID, time.Now().UTC()); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	item, err := r.FindByID(ctx, postID)
	return item.Comments, err
}

func (r *PostgresRepository) Update(ctx context.Context, postID, userID string, patch UpdatePatch) (Post, error) {
	postID, err := canonicalPostID(postID)
	if err != nil {
		return Post{}, ErrNotFound
	}
	userID, err = canonicalPostID(userID)
	if err != nil {
		return Post{}, ErrForbidden
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Post{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	ownerID, err := lockPostOwner(ctx, tx, postID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Post{}, ErrNotFound
	}
	if err != nil {
		return Post{}, err
	}
	if ownerID == nil || *ownerID != userID {
		return Post{}, ErrForbidden
	}
	if _, err := tx.Exec(ctx, `UPDATE posts SET text = COALESCE($3, text),
		name_snapshot = COALESCE($4, name_snapshot), avatar_snapshot = COALESCE($5, avatar_snapshot),
		updated_at = $6 WHERE id = $1 AND user_id = $2`, postID, userID, trimmedPostValue(patch.Text),
		trimmedPostValue(patch.Name), trimmedPostValue(patch.Avatar), time.Now().UTC()); err != nil {
		return Post{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Post{}, err
	}
	return r.FindByID(ctx, postID)
}

func (r *PostgresRepository) Delete(ctx context.Context, postID, userID string) (Post, error) {
	postID, err := canonicalPostID(postID)
	if err != nil {
		return Post{}, ErrNotFound
	}
	userID, err = canonicalPostID(userID)
	if err != nil {
		return Post{}, ErrForbidden
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Post{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	ownerID, err := lockPostOwner(ctx, tx, postID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Post{}, ErrNotFound
	}
	if err != nil {
		return Post{}, err
	}
	if ownerID == nil || *ownerID != userID {
		return Post{}, ErrForbidden
	}
	existing, err := readPost(ctx, tx, postID)
	if err != nil {
		return Post{}, err
	}
	if _, err := tx.Exec(ctx, "DELETE FROM post_comments WHERE post_id = $1", postID); err != nil {
		return Post{}, err
	}
	if _, err := tx.Exec(ctx, "DELETE FROM post_likes WHERE post_id = $1", postID); err != nil {
		return Post{}, err
	}
	if _, err := tx.Exec(ctx, "DELETE FROM posts WHERE id = $1", postID); err != nil {
		return Post{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Post{}, err
	}
	return existing, nil
}

func (r *PostgresRepository) AuditOwnership(ctx context.Context, sampleLimit int) (OwnershipAudit, error) {
	var audit OwnershipAudit
	if err := r.pool.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE user_id IS NOT NULL),
		count(*) FILTER (WHERE user_id IS NULL) FROM posts`).Scan(&audit.Scanned, &audit.Owned, &audit.MissingOwner); err != nil {
		return OwnershipAudit{}, err
	}
	if sampleLimit <= 0 {
		return audit, nil
	}
	rows, err := r.pool.Query(ctx, "SELECT id FROM posts WHERE user_id IS NULL ORDER BY created_at DESC, id DESC LIMIT $1", sampleLimit)
	if err != nil {
		return OwnershipAudit{}, err
	}
	defer rows.Close()
	audit.SampleIDs = make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return OwnershipAudit{}, err
		}
		audit.SampleIDs = append(audit.SampleIDs, id)
	}
	return audit, rows.Err()
}

func readPost(ctx context.Context, q postQuerier, id string) (Post, error) {
	var item Post
	var storedID string
	var userID, name, avatar *string
	if err := q.QueryRow(ctx, "SELECT "+postgresPostColumns+" FROM posts WHERE id = $1", id).Scan(
		&storedID, &userID, &item.Text, &name, &avatar, &item.Date, &item.CreatedAt, &item.UpdatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Post{}, ErrNotFound
		}
		return Post{}, err
	}
	objectID, err := objectid.ObjectIDFromHex(storedID)
	if err != nil {
		return Post{}, err
	}
	item.ID = objectID
	if userID != nil {
		owner, err := objectid.ObjectIDFromHex(*userID)
		if err != nil {
			return Post{}, err
		}
		item.Username = &owner
	}
	item.Name = postText(name)
	item.Avatar = postText(avatar)
	item.Likes = make([]Like, 0)
	item.Comments = make([]Comment, 0)

	likeRows, err := q.Query(ctx, "SELECT user_id FROM post_likes WHERE post_id = $1 ORDER BY source_index", id)
	if err != nil {
		return Post{}, err
	}
	for likeRows.Next() {
		var userID *string
		if err := likeRows.Scan(&userID); err != nil {
			likeRows.Close()
			return Post{}, err
		}
		like := Like{}
		if userID != nil {
			like.Username, err = objectid.ObjectIDFromHex(*userID)
			if err != nil {
				likeRows.Close()
				return Post{}, err
			}
		}
		item.Likes = append(item.Likes, like)
	}
	if err := likeRows.Err(); err != nil {
		likeRows.Close()
		return Post{}, err
	}
	likeRows.Close()

	commentRows, err := q.Query(ctx, `SELECT id, user_id, text, name_snapshot, avatar_snapshot, comment_date
		FROM post_comments WHERE post_id = $1 ORDER BY source_index`, id)
	if err != nil {
		return Post{}, err
	}
	for commentRows.Next() {
		var comment Comment
		var commentID string
		var authorID, commentName, commentAvatar *string
		if err := commentRows.Scan(&commentID, &authorID, &comment.Text, &commentName, &commentAvatar, &comment.Date); err != nil {
			commentRows.Close()
			return Post{}, err
		}
		comment.ID, err = objectid.ObjectIDFromHex(commentID)
		if err != nil {
			commentRows.Close()
			return Post{}, err
		}
		if authorID != nil {
			comment.Username, err = objectid.ObjectIDFromHex(*authorID)
			if err != nil {
				commentRows.Close()
				return Post{}, err
			}
		}
		comment.Name = postText(commentName)
		comment.Avatar = postText(commentAvatar)
		item.Comments = append(item.Comments, comment)
	}
	if err := commentRows.Err(); err != nil {
		commentRows.Close()
		return Post{}, err
	}
	commentRows.Close()
	return item, nil
}

func lockPost(ctx context.Context, tx pgx.Tx, postID string) error {
	_, err := lockPostOwner(ctx, tx, postID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func lockPostOwner(ctx context.Context, tx pgx.Tx, postID string) (*string, error) {
	var ownerID *string
	err := tx.QueryRow(ctx, "SELECT user_id FROM posts WHERE id = $1 FOR UPDATE", postID).Scan(&ownerID)
	return ownerID, err
}

func canonicalPostID(id string) (string, error) {
	objectID, err := objectid.ObjectIDFromHex(id)
	if err != nil {
		return "", ErrNotFound
	}
	return objectID.Hex(), nil
}

func nullablePostText(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func trimmedPostValue(value *string) any {
	if value == nil {
		return nil
	}
	return strings.TrimSpace(*value)
}

func postText(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func mapPostgresError(err error) error {
	if err == nil {
		return nil
	}
	var pgError *pgconn.PgError
	if errors.As(err, &pgError) && pgError.Code == "23503" {
		return ErrNotFound
	}
	return err
}

var _ Repository = (*PostgresRepository)(nil)
var _ Lister = (*PostgresRepository)(nil)
var _ Creator = (*PostgresRepository)(nil)
var _ Liker = (*PostgresRepository)(nil)
var _ Unliker = (*PostgresRepository)(nil)
var _ Commenter = (*PostgresRepository)(nil)
var _ Updater = (*PostgresRepository)(nil)
var _ Deleter = (*PostgresRepository)(nil)
var _ OwnershipAuditor = (*PostgresRepository)(nil)
