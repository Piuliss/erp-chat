package datasource

import (
	"context"
	"fmt"
	"strings"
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

func NewDirectPGDriver(ctx context.Context, connString, searchPath string) (*DirectPGDriver, error) {
	cfg, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, err
	}
	if searchPath != "" {
		setSQL, err := buildSetSearchPathSQL(searchPath)
		if err != nil {
			return nil, err
		}
		cfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
			_, err := conn.Exec(ctx, setSQL)
			return err
		}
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

func BuildConnString(host string, port int, db, user, password, sslMode string) string {
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s", user, password, host, port, db, sslMode)
}

func buildSetSearchPathSQL(schemas string) (string, error) {
	if strings.TrimSpace(schemas) == "" {
		return "", nil
	}
	var parts []string
	for _, s := range strings.Split(schemas, ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		parts = append(parts, pgx.Identifier{s}.Sanitize())
	}
	if len(parts) == 0 {
		return "", nil
	}
	return "SET search_path TO " + strings.Join(parts, ", "), nil
}

var _ Driver = (*DirectPGDriver)(nil)

// unused import guard
var _ = pgx.ErrNoRows
