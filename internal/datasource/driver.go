package datasource

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type QueryResult struct {
	Columns  []string
	Rows     [][]interface{}
	RowCount int
}

type Driver interface {
	TestConnection(ctx context.Context) error
	ExecuteReadQuery(ctx context.Context, sql string) (QueryResult, error)
	ListTables(ctx context.Context, schemas []string) ([]TableMeta, error)
}

type TableMeta struct {
	Schema string
	Table  string
	Columns []ColumnMeta
}

type ColumnMeta struct {
	Name     string
	DataType string
	Nullable bool
}

type DirectPGDriver struct {
	pool *pgxpool.Pool
}

func NewDirectPGDriver(ctx context.Context, connString string) (*DirectPGDriver, error) {
	cfg, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = 5
	cfg.MinConns = 1
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return &DirectPGDriver{pool: pool}, nil
}

func (d *DirectPGDriver) Close() { d.pool.Close() }

func (d *DirectPGDriver) TestConnection(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return d.pool.Ping(ctx)
}

func (d *DirectPGDriver) ExecuteReadQuery(ctx context.Context, sql string) (QueryResult, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	rows, err := d.pool.Query(ctx, sql)
	if err != nil {
		return QueryResult{}, err
	}
	defer rows.Close()

	fds := rows.FieldDescriptions()
	cols := make([]string, len(fds))
	for i, fd := range fds {
		cols[i] = string(fd.Name)
	}
	var data [][]interface{}
	for rows.Next() {
		vals, err := rows.Values()
		if err != nil {
			return QueryResult{}, err
		}
		data = append(data, vals)
	}
	return QueryResult{Columns: cols, Rows: data, RowCount: len(data)}, rows.Err()
}

func (d *DirectPGDriver) ListTables(ctx context.Context, schemas []string) ([]TableMeta, error) {
	q := `
		SELECT table_schema, table_name, column_name, data_type, is_nullable
		FROM information_schema.columns
		WHERE table_schema = ANY($1)
		ORDER BY table_schema, table_name, ordinal_position
	`
	rows, err := d.pool.Query(ctx, q, schemas)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type key struct{ schema, table string }
	grouped := map[key][]ColumnMeta{}
	for rows.Next() {
		var schema, table, col, dtype, nullable string
		if err := rows.Scan(&schema, &table, &col, &dtype, &nullable); err != nil {
			return nil, err
		}
		k := key{schema, table}
		grouped[k] = append(grouped[k], ColumnMeta{Name: col, DataType: dtype, Nullable: nullable == "YES"})
	}
	var result []TableMeta
	for k, cols := range grouped {
		result = append(result, TableMeta{Schema: k.schema, Table: k.table, Columns: cols})
	}
	return result, rows.Err()
}

func BuildConnString(host string, port int, db, user, password, sslMode, searchPath string) string {
	cs := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s", user, password, host, port, db, sslMode)
	if searchPath != "" {
		cs += "&search_path=" + searchPath
	}
	return cs
}

// SupabaseRESTDriver executes read queries via PostgREST (enterprise / phase 5).
type SupabaseRESTDriver struct {
	BaseURL string
	APIKey  string
}

func NewSupabaseRESTDriver(baseURL, apiKey string) *SupabaseRESTDriver {
	return &SupabaseRESTDriver{BaseURL: baseURL, APIKey: apiKey}
}

func (s *SupabaseRESTDriver) TestConnection(ctx context.Context) error {
	return fmt.Errorf("supabase REST driver: configure PostgREST URL and service key (phase 5)")
}

func (s *SupabaseRESTDriver) ExecuteReadQuery(ctx context.Context, sql string) (QueryResult, error) {
	return QueryResult{}, fmt.Errorf("supabase REST driver not implemented — use direct PG in MVP")
}

func (s *SupabaseRESTDriver) ListTables(ctx context.Context, schemas []string) ([]TableMeta, error) {
	return nil, fmt.Errorf("supabase REST driver not implemented")
}

var _ Driver = (*DirectPGDriver)(nil)

// unused import guard
var _ = pgx.ErrNoRows
