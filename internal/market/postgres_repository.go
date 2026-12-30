package market

import (
	"context"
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

const marketSelect = `SELECT ci.id, ci.author_id, m.market_name, m.address,
	ST_X(ci.location::geometry), ST_Y(ci.location::geometry), m.image, m.type_market,
	COALESCE((SELECT array_agg(rv.id ORDER BY rv.created_at DESC, rv.id DESC) FROM reviews rv WHERE rv.entity_type='Market' AND rv.entity_id=ci.id), ARRAY[]::text[]),
	COALESCE((SELECT round(avg(rv.rating)::numeric, 2)::double precision FROM reviews rv WHERE rv.entity_type='Market' AND rv.entity_id=ci.id), ci.rating::double precision),
	(SELECT count(*)::integer FROM reviews rv WHERE rv.entity_type='Market' AND rv.entity_id=ci.id), ci.created_at, ci.updated_at
	FROM catalog_items ci JOIN markets m ON m.item_id=ci.id WHERE ci.id=$1 AND ci.kind='Market'`

func (r *PostgresRepository) FindByID(ctx context.Context, id string) (Market, error) {
	id, err := marketID(id)
	if err != nil {
		return Market{}, ErrNotFound
	}
	item, err := scanMarket(r.pool.QueryRow(ctx, marketSelect, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Market{}, ErrNotFound
	}
	return item, err
}

func (r *PostgresRepository) List(ctx context.Context) ([]Market, error) {
	rows, err := r.pool.Query(ctx, `SELECT ci.id FROM catalog_items ci JOIN markets m ON m.item_id=ci.id WHERE ci.kind='Market' ORDER BY ci.created_at DESC, ci.id DESC`)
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
	var items []Market
	for _, id := range ids {
		item, err := scanMarket(r.pool.QueryRow(ctx, marketSelect, id))
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *PostgresRepository) Create(ctx context.Context, item Market) (Market, error) {
	if item.ID.IsZero() {
		item.ID = objectid.NewObjectID()
	}
	if item.Author.IsZero() {
		return Market{}, ErrNotFound
	}
	if math.IsNaN(item.Rating) || math.IsInf(item.Rating, 0) || item.Rating < 0 || item.Rating > 5 {
		return Market{}, errors.New("invalid market rating")
	}
	if err := validateMarketLocation(item.Location); err != nil {
		return Market{}, err
	}
	now := time.Now().UTC()
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Market{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	lon, lat := marketCoordinates(item.Location)
	_, err = tx.Exec(ctx, `INSERT INTO catalog_items(id,kind,author_id,location,rating,num_reviews,created_at,updated_at) VALUES($1,'Market',$2,CASE WHEN $3::boolean THEN ST_SetSRID(ST_MakePoint($4::double precision,$5::double precision),4326)::geography ELSE NULL END,$6,0,$7,$7)`, item.ID.Hex(), item.Author.Hex(), item.Location != nil, lon, lat, item.Rating, now)
	if err != nil {
		return Market{}, mapMarketError(err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO markets(item_id,market_name,address,image,type_market) VALUES($1,$2,$3,$4,$5)`, item.ID.Hex(), strings.TrimSpace(item.MarketName), strings.TrimSpace(item.Address), strings.TrimSpace(item.Image), strings.TrimSpace(item.TypeMarket))
	if err != nil {
		return Market{}, mapMarketError(err)
	}
	if _, err = tx.Exec(ctx, `INSERT INTO catalog_review_entity_types(item_id,catalog_kind,entity_type) VALUES($1,'Market','Market')`, item.ID.Hex()); err != nil {
		return Market{}, mapMarketError(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Market{}, mapMarketError(err)
	}
	return r.FindByID(ctx, item.ID.Hex())
}

func (r *PostgresRepository) Update(ctx context.Context, id string, p UpdatePatch) (Market, error) {
	id, err := marketID(id)
	if err != nil {
		return Market{}, ErrNotFound
	}
	if err := validateMarketLocation(p.Location); err != nil {
		return Market{}, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Market{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	lon, lat := marketCoordinates(p.Location)
	result, err := tx.Exec(ctx, `UPDATE catalog_items SET location=CASE WHEN $2 THEN CASE WHEN $3 THEN ST_SetSRID(ST_MakePoint($4::double precision,$5::double precision),4326)::geography ELSE NULL END ELSE location END, updated_at=$6 WHERE id=$1 AND kind='Market'`, id, p.Location != nil, p.Location != nil, lon, lat, time.Now().UTC())
	if err != nil {
		return Market{}, mapMarketError(err)
	}
	if result.RowsAffected() == 0 {
		return Market{}, ErrNotFound
	}
	_, err = tx.Exec(ctx, `UPDATE markets SET market_name=CASE WHEN $2 THEN btrim($3) ELSE market_name END,address=CASE WHEN $4 THEN btrim($5) ELSE address END,image=CASE WHEN $6 THEN btrim($7) ELSE image END,type_market=CASE WHEN $8 THEN btrim($9) ELSE type_market END WHERE item_id=$1`, id, p.MarketName != nil, optionalMarketString(p.MarketName), p.Address != nil, optionalMarketString(p.Address), p.Image != nil, optionalMarketString(p.Image), p.TypeMarket != nil, optionalMarketString(p.TypeMarket))
	if err != nil {
		return Market{}, mapMarketError(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Market{}, mapMarketError(err)
	}
	return r.FindByID(ctx, id)
}

func (r *PostgresRepository) Delete(ctx context.Context, id string) (Market, error) {
	id, err := marketID(id)
	if err != nil {
		return Market{}, ErrNotFound
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Market{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	item, err := scanMarket(tx.QueryRow(ctx, marketSelect+` FOR UPDATE OF ci,m`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Market{}, ErrNotFound
	}
	if err != nil {
		return Market{}, err
	}
	if _, err = tx.Exec(ctx, `DELETE FROM catalog_review_entity_types WHERE item_id=$1 AND catalog_kind='Market'`, id); err != nil {
		return Market{}, mapMarketError(err)
	}
	if _, err = tx.Exec(ctx, `DELETE FROM markets WHERE item_id=$1`, id); err != nil {
		return Market{}, mapMarketError(err)
	}
	if _, err = tx.Exec(ctx, `DELETE FROM catalog_items WHERE id=$1`, id); err != nil {
		return Market{}, mapMarketError(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Market{}, mapMarketError(err)
	}
	return item, nil
}

func scanMarket(row pgx.Row) (Market, error) {
	var item Market
	var lon, lat *float64
	var reviewIDs []string
	var id, author string
	if err := row.Scan(&id, &author, &item.MarketName, &item.Address, &lon, &lat, &item.Image, &item.TypeMarket, &reviewIDs, &item.Rating, &item.NumReviews, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return Market{}, err
	}
	var err error
	if item.ID, err = objectid.ObjectIDFromHex(id); err != nil {
		return Market{}, err
	}
	if item.Author, err = objectid.ObjectIDFromHex(author); err != nil {
		return Market{}, err
	}
	if lon != nil && lat != nil {
		item.Location = &GeoJSONPoint{Type: "Point", Coordinates: [2]float64{*lon, *lat}}
	}
	item.Reviews = make([]objectid.ObjectID, 0, len(reviewIDs))
	for _, id := range reviewIDs {
		parsed, err := objectid.ObjectIDFromHex(id)
		if err != nil {
			return Market{}, err
		}
		item.Reviews = append(item.Reviews, parsed)
	}
	return item, nil
}
func marketID(id string) (string, error) {
	parsed, err := objectid.ObjectIDFromHex(id)
	if err != nil {
		return "", err
	}
	return parsed.Hex(), nil
}
func marketCoordinates(p *GeoJSONPoint) (float64, float64) {
	if p == nil {
		return 0, 0
	}
	return p.Coordinates[0], p.Coordinates[1]
}
func validateMarketLocation(p *GeoJSONPoint) error {
	if p == nil {
		return nil
	}
	if p.Type != "Point" || math.IsNaN(p.Coordinates[0]) || math.IsInf(p.Coordinates[0], 0) || math.IsNaN(p.Coordinates[1]) || math.IsInf(p.Coordinates[1], 0) || p.Coordinates[0] < -180 || p.Coordinates[0] > 180 || p.Coordinates[1] < -90 || p.Coordinates[1] > 90 {
		return errors.New("invalid market location")
	}
	return nil
}
func optionalMarketString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
func mapMarketError(err error) error {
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
