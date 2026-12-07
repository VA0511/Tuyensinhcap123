package postgresql

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type stubQueryer struct {
	database string
}

func (stubQueryer) Begin(context.Context) (pgx.Tx, error) {
	return nil, nil
}

func (stubQueryer) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}

func (stubQueryer) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, nil
}

func (stubQueryer) QueryRow(context.Context, string, ...any) pgx.Row {
	return nil
}

func TestProvinceRouterSelectsPoolFromContext(t *testing.T) {
	hanoi := &stubQueryer{database: "HN"}
	hcm := &stubQueryer{database: "HCM"}
	router := NewProvinceRouter(map[string]Queryer{
		"HN":  hanoi,
		"HCM": hcm,
	})

	pool, err := router.poolFor(WithProvinceCode(context.Background(), "hcm"))
	if err != nil {
		t.Fatal(err)
	}
	if pool != hcm {
		t.Fatal("router selected the wrong province database")
	}
}

func TestProvinceRouterRejectsMissingProvince(t *testing.T) {
	router := NewProvinceRouter(map[string]Queryer{"HN": stubQueryer{}})

	if _, err := router.poolFor(context.Background()); err != ErrProvinceDatabaseUnavailable {
		t.Fatalf("got error %v, want %v", err, ErrProvinceDatabaseUnavailable)
	}
	if _, err := router.poolFor(WithProvinceCode(context.Background(), "HCM")); err != ErrProvinceDatabaseUnavailable {
		t.Fatalf("got error %v, want %v", err, ErrProvinceDatabaseUnavailable)
	}
}
