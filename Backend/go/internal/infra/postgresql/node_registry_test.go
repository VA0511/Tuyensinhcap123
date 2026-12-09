package postgresql

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// fakeRows is a minimal pgx.Rows over in-memory values.
type fakeRows struct {
	values [][]any
	index  int
}

func (r *fakeRows) Close()                                       {}
func (r *fakeRows) Err() error                                   { return nil }
func (r *fakeRows) CommandTag() pgconn.CommandTag                { return pgconn.CommandTag{} }
func (r *fakeRows) FieldDescriptions() []pgconn.FieldDescription { return nil }
func (r *fakeRows) Values() ([]any, error)                       { return r.values[r.index-1], nil }
func (r *fakeRows) RawValues() [][]byte                          { return nil }
func (r *fakeRows) Conn() *pgx.Conn                              { return nil }

func (r *fakeRows) Next() bool {
	if r.index >= len(r.values) {
		return false
	}
	r.index++
	return true
}

func (r *fakeRows) Scan(dest ...any) error {
	row := r.values[r.index-1]
	for i, target := range dest {
		switch typed := target.(type) {
		case *string:
			*typed = row[i].(string)
		case *bool:
			*typed = row[i].(bool)
		default:
			return errors.New("unsupported scan target")
		}
	}
	return nil
}

type fakeCentral struct {
	mu     sync.Mutex
	nodes  [][]any
	routes [][]any
	year   string
	calls  int
}

func (c *fakeCentral) Query(_ context.Context, sql string, _ ...any) (pgx.Rows, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.calls++
	switch {
	case strings.Contains(sql, "core.database_nodes"):
		return &fakeRows{values: c.nodes}, nil
	case strings.Contains(sql, "core.province_year_routes"):
		return &fakeRows{values: c.routes}, nil
	case strings.Contains(sql, "core.academic_years"):
		if c.year == "" {
			return &fakeRows{}, nil
		}
		return &fakeRows{values: [][]any{{c.year}}}, nil
	}
	return nil, errors.New("unexpected query")
}

type fakePool struct {
	stubQueryer
	dsn     string
	closed  chan struct{}
	pingErr error
}

func (p *fakePool) Ping(context.Context) error { return p.pingErr }
func (p *fakePool) Close() {
	select {
	case <-p.closed:
	default:
		close(p.closed)
	}
}

func newTestRegistry(central *fakeCentral, env map[string]string) (*NodeRegistry, *[]*fakePool) {
	opened := &[]*fakePool{}
	registry := NewNodeRegistry(central)
	registry.lookupEnv = func(key string) (string, bool) {
		value, ok := env[key]
		return value, ok
	}
	registry.openPool = func(_ context.Context, dsn string) (NodePool, error) {
		pool := &fakePool{dsn: dsn, closed: make(chan struct{})}
		*opened = append(*opened, pool)
		return pool, nil
	}
	return registry, opened
}

func twoYearCentral() *fakeCentral {
	return &fakeCentral{
		nodes: [][]any{
			{"NODE_01", "PROVINCE_DATABASE_URL_HN", "active"},
			{"NODE_02", "NODE_DATABASE_URL_HN_2027", "active"},
			{"NODE_OFF", "NODE_DATABASE_URL_OFF", "disabled"},
		},
		routes: [][]any{
			{"HN", "2026-2027", "NODE_01", true},
			{"HN", "2027-2028", "NODE_02", true},
			{"HCM", "2026-2027", "NODE_OFF", true},
			{"DN", "2026-2027", "NODE_01", false},
		},
		year: "2026-2027",
	}
}

func TestNodeRegistryResolvesProvinceAndYearToNode(t *testing.T) {
	registry, _ := newTestRegistry(twoYearCentral(), map[string]string{
		"PROVINCE_DATABASE_URL_HN":  "dsn-node-01",
		"NODE_DATABASE_URL_HN_2027": "dsn-node-02",
		"NODE_DATABASE_URL_OFF":     "dsn-off",
	})
	if err := registry.Reload(context.Background()); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		province, year, wantDSN string
	}{
		{province: "hn", year: "", wantDSN: "dsn-node-01"},
		{province: "HN", year: "2026-2027", wantDSN: "dsn-node-01"},
		{province: "HN", year: "2027-2028", wantDSN: "dsn-node-02"},
	} {
		pool, err := registry.Resolve(context.Background(), test.province, test.year)
		if err != nil {
			t.Fatalf("Resolve(%s, %q): %v", test.province, test.year, err)
		}
		if got := pool.(*fakePool).dsn; got != test.wantDSN {
			t.Fatalf("Resolve(%s, %q) used %s, want %s", test.province, test.year, got, test.wantDSN)
		}
	}
}

func TestNodeRegistryRejectsUnusableRoutes(t *testing.T) {
	registry, _ := newTestRegistry(twoYearCentral(), map[string]string{
		"PROVINCE_DATABASE_URL_HN": "dsn-node-01",
		"NODE_DATABASE_URL_OFF":    "dsn-off",
	})
	if err := registry.Reload(context.Background()); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name, province, year string
	}{
		{name: "disabled node", province: "HCM"},
		{name: "inactive route", province: "DN"},
		{name: "unknown province", province: "HP"},
		{name: "unrouted year", province: "HN", year: "2030-2031"},
		{name: "node variable missing", province: "HN", year: "2027-2028"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := registry.Resolve(context.Background(), test.province, test.year); err != ErrProvinceDatabaseUnavailable {
				t.Fatalf("Resolve error = %v, want %v", err, ErrProvinceDatabaseUnavailable)
			}
			if _, err := registry.ResolveYear(context.Background(), test.province, test.year); err == nil {
				t.Fatal("ResolveYear accepted an unusable route")
			}
		})
	}
}

func TestNodeRegistryResolveYearDefaultsToCurrentYear(t *testing.T) {
	registry, _ := newTestRegistry(twoYearCentral(), map[string]string{"PROVINCE_DATABASE_URL_HN": "dsn"})
	if err := registry.Reload(context.Background()); err != nil {
		t.Fatal(err)
	}
	year, err := registry.ResolveYear(context.Background(), "HN", "")
	if err != nil || year != "2026-2027" {
		t.Fatalf("ResolveYear = %q, %v; want 2026-2027", year, err)
	}
}

func TestNodeRegistryReusesPoolAndEvictsRepointedNode(t *testing.T) {
	central := twoYearCentral()
	env := map[string]string{"PROVINCE_DATABASE_URL_HN": "dsn-a"}
	registry, opened := newTestRegistry(central, env)
	if err := registry.Reload(context.Background()); err != nil {
		t.Fatal(err)
	}

	first, _ := registry.Resolve(context.Background(), "HN", "")
	second, _ := registry.Resolve(context.Background(), "HN", "")
	if first != second || len(*opened) != 1 {
		t.Fatalf("expected one shared pool, opened %d", len(*opened))
	}

	// Point NODE_01 at another variable: the old pool must be closed.
	central.mu.Lock()
	central.nodes[0] = []any{"NODE_01", "NODE_DATABASE_URL_NEW", "active"}
	central.mu.Unlock()
	env["NODE_DATABASE_URL_NEW"] = "dsn-b"
	if err := registry.Reload(context.Background()); err != nil {
		t.Fatal(err)
	}
	select {
	case <-(*opened)[0].closed:
	case <-time.After(time.Second):
		t.Fatal("stale pool was not closed")
	}
	third, err := registry.Resolve(context.Background(), "HN", "")
	if err != nil || third.(*fakePool).dsn != "dsn-b" {
		t.Fatalf("Resolve after re-point = %v, %v; want dsn-b", third, err)
	}
}

func TestNodeRegistryRefreshesStaleMapping(t *testing.T) {
	central := twoYearCentral()
	registry, _ := newTestRegistry(central, map[string]string{"PROVINCE_DATABASE_URL_HN": "dsn"})
	now := time.Date(2026, 12, 8, 8, 0, 0, 0, time.UTC)
	registry.now = func() time.Time { return now }
	if err := registry.Reload(context.Background()); err != nil {
		t.Fatal(err)
	}

	// Another instance disables the route.
	central.mu.Lock()
	central.routes[0] = []any{"HN", "2026-2027", "NODE_01", false}
	central.mu.Unlock()

	if _, err := registry.Resolve(context.Background(), "HN", ""); err != nil {
		t.Fatal("fresh mapping should still be served before the refresh interval")
	}
	now = now.Add(DefaultRouteRefreshInterval + time.Second)
	if _, err := registry.Resolve(context.Background(), "HN", ""); err != ErrProvinceDatabaseUnavailable {
		t.Fatalf("stale mapping was not refreshed: %v", err)
	}
}

func TestRoutedProvinceRouterPassesProvinceAndYear(t *testing.T) {
	resolver := &recordingResolver{}
	router := NewRoutedProvinceRouter(resolver)
	ctx := WithAcademicYear(WithProvinceCode(context.Background(), "hn"), "2027-2028")
	if _, err := router.poolFor(ctx); err != nil {
		t.Fatal(err)
	}
	if resolver.province != "HN" || resolver.year != "2027-2028" {
		t.Fatalf("resolver got %q/%q, want HN/2027-2028", resolver.province, resolver.year)
	}
	if _, err := router.poolFor(context.Background()); err != ErrProvinceDatabaseUnavailable {
		t.Fatalf("missing province error = %v", err)
	}
}

type recordingResolver struct {
	province, year string
}

func (r *recordingResolver) Resolve(_ context.Context, province, year string) (Queryer, error) {
	r.province, r.year = province, year
	return stubQueryer{}, nil
}
