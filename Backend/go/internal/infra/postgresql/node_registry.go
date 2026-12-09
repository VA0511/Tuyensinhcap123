package postgresql

import (
	"context"
	"errors"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	// ErrNoActiveRoute means no active province/year route points to an active node.
	ErrNoActiveRoute = errors.New("no active database route for province and academic year")
	// ErrNodeEnvMissing means the node's connection environment variable is unset.
	ErrNodeEnvMissing = errors.New("database node connection variable is not configured")
)

// DefaultRouteRefreshInterval bounds how long a mapping change made on another
// backend instance can take to be picked up.
const DefaultRouteRefreshInterval = 30 * time.Second

// NodePool is a provincial connection pool.
type NodePool interface {
	Queryer
	Ping(ctx context.Context) error
	Close()
}

// CentralQueryer reads the gateway configuration.
type CentralQueryer interface {
	Query(ctx context.Context, sql string, arguments ...any) (pgx.Rows, error)
}

type routeKey struct {
	province string
	year     string
}

type routeEntry struct {
	node     string
	isActive bool
}

type nodeEntry struct {
	env    string
	status string
}

type openedPool struct {
	dsn  string
	pool NodePool
}

// NodeRegistry resolves (province, academic year) to a database node using the
// core.province_year_routes mapping and keeps one pool per node.
type NodeRegistry struct {
	central   CentralQueryer
	lookupEnv func(string) (string, bool)
	openPool  func(ctx context.Context, dsn string) (NodePool, error)
	interval  time.Duration
	now       func() time.Time

	mu          sync.RWMutex
	routes      map[routeKey]routeEntry
	nodes       map[string]nodeEntry
	currentYear string
	loadedAt    time.Time

	reloadMu sync.Mutex

	poolMu sync.Mutex
	pools  map[string]openedPool
}

func NewNodeRegistry(central CentralQueryer) *NodeRegistry {
	return &NodeRegistry{
		central:   central,
		lookupEnv: os.LookupEnv,
		openPool: func(ctx context.Context, dsn string) (NodePool, error) {
			return pgxpool.New(ctx, dsn)
		},
		interval: DefaultRouteRefreshInterval,
		now:      time.Now,
		routes:   map[routeKey]routeEntry{},
		nodes:    map[string]nodeEntry{},
		pools:    map[string]openedPool{},
	}
}

// Reload reads nodes, routes and the current academic year from the gateway
// database and closes pools whose node was removed, disabled or re-pointed.
func (r *NodeRegistry) Reload(ctx context.Context) error {
	r.reloadMu.Lock()
	defer r.reloadMu.Unlock()

	nodes, err := r.loadNodes(ctx)
	if err != nil {
		return err
	}
	routes, err := r.loadRoutes(ctx)
	if err != nil {
		return err
	}
	currentYear, err := r.loadCurrentYear(ctx)
	if err != nil {
		return err
	}

	r.mu.Lock()
	r.nodes = nodes
	r.routes = routes
	r.currentYear = currentYear
	r.loadedAt = r.now()
	r.mu.Unlock()

	r.evictStalePools(nodes)
	return nil
}

func (r *NodeRegistry) loadNodes(ctx context.Context) (map[string]nodeEntry, error) {
	rows, err := r.central.Query(ctx, `SELECT node_code, connection_env, status FROM core.database_nodes`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	nodes := map[string]nodeEntry{}
	for rows.Next() {
		var code string
		var entry nodeEntry
		if err := rows.Scan(&code, &entry.env, &entry.status); err != nil {
			return nil, err
		}
		nodes[normalizeCode(code)] = entry
	}
	return nodes, rows.Err()
}

func (r *NodeRegistry) loadRoutes(ctx context.Context) (map[routeKey]routeEntry, error) {
	rows, err := r.central.Query(ctx, `
		SELECT province_code, year_code, node_code, is_active FROM core.province_year_routes
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	routes := map[routeKey]routeEntry{}
	for rows.Next() {
		var province, year, node string
		var isActive bool
		if err := rows.Scan(&province, &year, &node, &isActive); err != nil {
			return nil, err
		}
		routes[routeKey{province: normalizeCode(province), year: year}] = routeEntry{
			node: normalizeCode(node), isActive: isActive,
		}
	}
	return routes, rows.Err()
}

func (r *NodeRegistry) loadCurrentYear(ctx context.Context) (string, error) {
	rows, err := r.central.Query(ctx, `SELECT year_code FROM core.academic_years WHERE is_current LIMIT 1`)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	year := ""
	if rows.Next() {
		if err := rows.Scan(&year); err != nil {
			return "", err
		}
	}
	return year, rows.Err()
}

func (r *NodeRegistry) refreshIfStale(ctx context.Context) {
	r.mu.RLock()
	stale := r.interval > 0 && r.now().Sub(r.loadedAt) > r.interval
	r.mu.RUnlock()
	if !stale {
		return
	}
	if err := r.Reload(ctx); err != nil {
		// Keep serving the last known mapping; the next request retries.
		log.Printf("Unable to refresh database routes: %v", err)
	}
}

// CurrentYear returns the academic year flagged as current.
func (r *NodeRegistry) CurrentYear(ctx context.Context) string {
	r.refreshIfStale(ctx)
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.currentYear
}

// ResolveYear returns the academic year a session should use for a province:
// the requested year, or the current year when none is requested. It fails
// when that province/year has no usable route.
func (r *NodeRegistry) ResolveYear(ctx context.Context, provinceCode, yearCode string) (string, error) {
	r.refreshIfStale(ctx)
	_, resolvedYear, node, err := r.lookup(provinceCode, yearCode)
	if err != nil {
		return "", err
	}
	if _, ok := r.lookupEnv(node.env); !ok {
		return "", ErrNodeEnvMissing
	}
	return resolvedYear, nil
}

// Resolve returns the pool of the node serving the province and academic year.
func (r *NodeRegistry) Resolve(ctx context.Context, provinceCode, yearCode string) (Queryer, error) {
	r.refreshIfStale(ctx)
	nodeCode, _, node, err := r.lookup(provinceCode, yearCode)
	if err != nil {
		return nil, ErrProvinceDatabaseUnavailable
	}
	pool, err := r.poolFor(ctx, nodeCode, node.env)
	if err != nil {
		log.Printf("Unable to open database node %s: %v", nodeCode, err)
		return nil, ErrProvinceDatabaseUnavailable
	}
	return pool, nil
}

func (r *NodeRegistry) lookup(provinceCode, yearCode string) (string, string, nodeEntry, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	year := strings.TrimSpace(yearCode)
	if year == "" {
		year = r.currentYear
	}
	route, ok := r.routes[routeKey{province: normalizeCode(provinceCode), year: year}]
	if !ok || !route.isActive {
		return "", "", nodeEntry{}, ErrNoActiveRoute
	}
	node, ok := r.nodes[route.node]
	if !ok || node.status != "active" {
		return "", "", nodeEntry{}, ErrNoActiveRoute
	}
	return route.node, year, node, nil
}

func (r *NodeRegistry) poolFor(ctx context.Context, nodeCode, env string) (NodePool, error) {
	dsn, ok := r.lookupEnv(env)
	if !ok || strings.TrimSpace(dsn) == "" {
		return nil, ErrNodeEnvMissing
	}

	r.poolMu.Lock()
	defer r.poolMu.Unlock()
	if existing, ok := r.pools[nodeCode]; ok {
		if existing.dsn == dsn {
			return existing.pool, nil
		}
		closeAsync(existing.pool)
		delete(r.pools, nodeCode)
	}
	pool, err := r.openPool(ctx, dsn)
	if err != nil {
		return nil, err
	}
	r.pools[nodeCode] = openedPool{dsn: dsn, pool: pool}
	return pool, nil
}

func (r *NodeRegistry) evictStalePools(nodes map[string]nodeEntry) {
	r.poolMu.Lock()
	defer r.poolMu.Unlock()
	for code, opened := range r.pools {
		node, ok := nodes[code]
		dsn, envOK := "", false
		if ok {
			dsn, envOK = r.lookupEnv(node.env)
		}
		if !ok || node.status != "active" || !envOK || dsn != opened.dsn {
			closeAsync(opened.pool)
			delete(r.pools, code)
		}
	}
}

// EnvConfigured reports whether a node connection variable is set.
func (r *NodeRegistry) EnvConfigured(env string) bool {
	value, ok := r.lookupEnv(env)
	return ok && strings.TrimSpace(value) != ""
}

// Ping opens a short-lived connection with the DSN in env and pings it. It
// never reuses or affects the serving pools.
func (r *NodeRegistry) Ping(ctx context.Context, env string) error {
	dsn, ok := r.lookupEnv(env)
	if !ok || strings.TrimSpace(dsn) == "" {
		return ErrNodeEnvMissing
	}
	pool, err := r.openPool(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()
	return pool.Ping(ctx)
}

// Close closes every node pool.
func (r *NodeRegistry) Close() {
	r.poolMu.Lock()
	defer r.poolMu.Unlock()
	for code, opened := range r.pools {
		opened.pool.Close()
		delete(r.pools, code)
	}
}

// closeAsync closes a pool without blocking on connections still in use.
func closeAsync(pool NodePool) {
	go pool.Close()
}

func normalizeCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}
