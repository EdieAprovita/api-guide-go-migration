package moderation

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/eacm/api-guide-go-migration/internal/objectid"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct{ pool *pgxpool.Pool }

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) EnsureIndexes(context.Context) error { return nil }

const reportSelect = `SELECT id, review_id, reporter_id, reason, details, status, created_at, updated_at,
	COALESCE((SELECT jsonb_agg(jsonb_build_object('status', h.status, 'adminId', h.actor_id, 'note', h.note, 'at', h.created_at) ORDER BY h.id)
		FROM review_report_history h WHERE h.report_id = review_reports.id), '[]'::jsonb)
	FROM review_reports`

func (r *PostgresRepository) Create(ctx context.Context, item Report) (Report, error) {
	if item.ID.IsZero() {
		item.ID = objectid.NewObjectID()
	}
	now := time.Now().UTC()
	item.Status, item.CreatedAt, item.UpdatedAt = "open", now, now
	item.History = []Resolution{}
	_, err := r.pool.Exec(ctx, `INSERT INTO review_reports (id, review_id, reporter_id, reason, details, status, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, item.ID.Hex(), item.ReviewID.Hex(), item.ReporterID.Hex(), item.Reason, item.Details, item.Status, item.CreatedAt, item.UpdatedAt)
	if err != nil {
		return Report{}, mapPostgresError(err)
	}
	return item, nil
}

func (r *PostgresRepository) List(ctx context.Context, status string, page, limit int) ([]Report, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM review_reports WHERE status=$1`, status).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx, reportSelect+` WHERE status=$1 ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`, status, limit, (page-1)*limit)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := make([]Report, 0)
	for rows.Next() {
		item, err := scanReport(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *PostgresRepository) Resolve(ctx context.Context, id objectid.ObjectID, resolution Resolution) (Report, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Report{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	item, err := scanReport(tx.QueryRow(ctx, reportSelect+` WHERE id=$1 FOR UPDATE`, id.Hex()))
	if errors.Is(err, pgx.ErrNoRows) {
		return Report{}, ErrNotFound
	}
	if err != nil {
		return Report{}, err
	}
	if resolution.At.IsZero() {
		resolution.At = time.Now().UTC()
	}
	resolution.At = resolution.At.UTC().Truncate(time.Microsecond)
	updatedAt := time.Now().UTC().Truncate(time.Microsecond)
	if _, err := tx.Exec(ctx, `UPDATE review_reports SET status=$2, updated_at=$3 WHERE id=$1`, id.Hex(), resolution.Status, updatedAt); err != nil {
		return Report{}, mapPostgresError(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO review_report_history (report_id, actor_id, status, note, created_at) VALUES ($1,$2,$3,$4,$5)`, id.Hex(), resolution.AdminID.Hex(), resolution.Status, resolution.Note, resolution.At); err != nil {
		return Report{}, mapPostgresError(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Report{}, mapPostgresError(err)
	}
	item.Status, item.UpdatedAt = resolution.Status, updatedAt
	item.History = append(item.History, resolution)
	return item, nil
}

type reportScanner interface{ Scan(...any) error }

func scanReport(row reportScanner) (Report, error) {
	var item Report
	var id, reviewID, reporterID string
	var history []byte
	if err := row.Scan(&id, &reviewID, &reporterID, &item.Reason, &item.Details, &item.Status, &item.CreatedAt, &item.UpdatedAt, &history); err != nil {
		return Report{}, err
	}
	var err error
	item.ID, err = objectid.ObjectIDFromHex(id)
	if err != nil {
		return Report{}, err
	}
	item.ReviewID, err = objectid.ObjectIDFromHex(reviewID)
	if err != nil {
		return Report{}, err
	}
	item.ReporterID, err = objectid.ObjectIDFromHex(reporterID)
	if err != nil {
		return Report{}, err
	}
	if err := json.Unmarshal(history, &item.History); err != nil {
		return Report{}, err
	}
	if item.History == nil {
		item.History = []Resolution{}
	}
	return item, nil
}

func mapPostgresError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return ErrDuplicate
		case "23503":
			return ErrNotFound
		}
	}
	return err
}

var _ Repository = (*PostgresRepository)(nil)
