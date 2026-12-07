package postgresql

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var ErrProvinceDatabaseUnavailable = errors.New("province database is unavailable")

type Queryer interface {
	Begin(ctx context.Context) (pgx.Tx, error)
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, arguments ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, arguments ...any) pgx.Row
}

type ProvinceRouter struct {
	pools map[string]Queryer
}

type provinceCodeContextKey struct{}

func NewProvinceRouter(pools map[string]Queryer) *ProvinceRouter {
	normalizedPools := make(map[string]Queryer, len(pools))
	for code, pool := range pools {
		normalizedPools[strings.ToUpper(strings.TrimSpace(code))] = pool
	}
	return &ProvinceRouter{pools: normalizedPools}
}

func WithProvinceCode(ctx context.Context, provinceCode string) context.Context {
	return context.WithValue(ctx, provinceCodeContextKey{}, strings.ToUpper(strings.TrimSpace(provinceCode)))
}

func (r *ProvinceRouter) poolFor(ctx context.Context) (Queryer, error) {
	provinceCode, ok := ctx.Value(provinceCodeContextKey{}).(string)
	if !ok || provinceCode == "" {
		return nil, ErrProvinceDatabaseUnavailable
	}
	pool, ok := r.pools[provinceCode]
	if !ok || pool == nil {
		return nil, ErrProvinceDatabaseUnavailable
	}
	return pool, nil
}

func (r *ProvinceRouter) Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error) {
	pool, err := r.poolFor(ctx)
	if err != nil {
		return pgconn.CommandTag{}, err
	}
	return pool.Exec(ctx, sql, arguments...)
}

func (r *ProvinceRouter) Begin(ctx context.Context) (pgx.Tx, error) {
	pool, err := r.poolFor(ctx)
	if err != nil {
		return nil, err
	}
	return pool.Begin(ctx)
}

func (r *ProvinceRouter) Query(ctx context.Context, sql string, arguments ...any) (pgx.Rows, error) {
	pool, err := r.poolFor(ctx)
	if err != nil {
		return nil, err
	}
	return pool.Query(ctx, sql, arguments...)
}

func (r *ProvinceRouter) QueryRow(ctx context.Context, sql string, arguments ...any) pgx.Row {
	pool, err := r.poolFor(ctx)
	if err != nil {
		return errorRow{err: err}
	}
	return pool.QueryRow(ctx, sql, arguments...)
}

type errorRow struct {
	err error
}

func (r errorRow) Scan(...any) error {
	return r.err
}
