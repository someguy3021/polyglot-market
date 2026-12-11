package infrastructure

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Querier — набор запросов, который умеют и *pgxpool.Pool, и pgx.Tx:
// сервисы управляют транзакциями, репозитории получают любой из них
// (прагматичный Clean — как JdbcTemplate у spring4).
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Tx — pgx-транзакция уже удовлетворяет Querier (alias для читаемости).
type Tx = pgx.Tx

// PgxPool — пул соединений (alias: сервисы не должны тащить pgxpool напрямую).
type PgxPool = pgxpool.Pool

// BeginTx — открыть транзакцию на пуле.
func BeginTx(ctx context.Context, pool *pgxpool.Pool) (Tx, error) {
	return pool.Begin(ctx)
}

// ConnectPgxPool — пул соединений к общей PostgreSQL (ADR-001).
func ConnectPgxPool(ctx context.Context, cfg Config) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, cfg.PostgresDSN())
	if err != nil {
		return nil, err
	}
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, err
	}
	slog.Info("postgres подключена", "host", cfg.DBHost, "port", cfg.DBPort, "db", cfg.DBDatabase)
	return pool, nil
}

// IsForeignKeyViolation — 23503: FK, который сервис не поймал сам
// (например, товар участвует в заказах → DELETE /admin/products/{id}).
func IsForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	if ok := asPgError(err, &pgErr); ok {
		return pgErr.Code == "23503"
	}
	return false
}

func asPgError(err error, target **pgconn.PgError) bool {
	for err != nil {
		if e, ok := err.(*pgconn.PgError); ok {
			*target = e
			return true
		}
		type unwrapper interface{ Unwrap() error }
		u, ok := err.(unwrapper)
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}
