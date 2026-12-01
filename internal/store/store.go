// Package store persists metadata in SQLite and historical bars in Parquet.
package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"github.com/parquet-go/parquet-go"
	_ "modernc.org/sqlite"

	"ixuangu/internal/domain"
)

// SQLite is the metadata store.
type SQLite struct {
	db *sql.DB
}

// OpenSQLite opens (or creates) the SQLite database at path.
func OpenSQLite(path string) (*SQLite, error) {
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create data dir: %w", err)
		}
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	return &SQLite{db: db}, nil
}

// Close closes the database.
func (s *SQLite) Close() error { return s.db.Close() }

// CreateSchema creates the bar_index table.
func (s *SQLite) CreateSchema(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS bar_index (
		code TEXT NOT NULL,
		year INTEGER NOT NULL,
		rows INTEGER NOT NULL,
		updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (code, year)
	)`)
	if err != nil {
		return fmt.Errorf("create schema: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS realtime_snapshot (
		code TEXT NOT NULL,
		at TEXT NOT NULL,
		price REAL NOT NULL,
		PRIMARY KEY (code, at)
	)`)
	if err != nil {
		return fmt.Errorf("create realtime schema: %w", err)
	}
	return nil
}

// UpsertBarIndex records the row count for one code/year shard.
func (s *SQLite) UpsertBarIndex(ctx context.Context, code string, year, rows int) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO bar_index (code, year, rows, updated_at)
		VALUES (?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(code, year) DO UPDATE SET rows = excluded.rows, updated_at = CURRENT_TIMESTAMP`,
		code, year, rows)
	if err != nil {
		return fmt.Errorf("upsert bar index: %w", err)
	}
	return nil
}

// InsertRealtimeSnapshot stores one snapshot, ignoring duplicate (code, at) rows.
func (s *SQLite) InsertRealtimeSnapshot(ctx context.Context, code, at string, price float64) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO realtime_snapshot (code, at, price) VALUES (?, ?, ?)`, code, at, price)
	if err != nil {
		return fmt.Errorf("insert realtime snapshot: %w", err)
	}
	return nil
}

// RealtimeSnapshotRows counts all stored snapshots.
func (s *SQLite) RealtimeSnapshotRows(ctx context.Context) (int, error) {
	var rows int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM realtime_snapshot`).Scan(&rows); err != nil {
		return 0, fmt.Errorf("count realtime snapshots: %w", err)
	}
	return rows, nil
}

// DeleteBarIndex removes the index row for one code/year shard.
func (s *SQLite) DeleteBarIndex(ctx context.Context, code string, year int) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM bar_index WHERE code = ? AND year = ?`, code, year)
	if err != nil {
		return fmt.Errorf("delete bar index: %w", err)
	}
	return nil
}

// BarIndexRowsFor returns the indexed row count for one code/year shard.
func (s *SQLite) BarIndexRowsFor(ctx context.Context, code string, year int) (int, error) {
	var rows int
	err := s.db.QueryRowContext(ctx, `SELECT rows FROM bar_index WHERE code = ? AND year = ?`, code, year).Scan(&rows)
	if err != nil {
		return 0, fmt.Errorf("query bar index for %s/%d: %w", code, year, err)
	}
	return rows, nil
}

// BarIndexRows returns the total number of indexed bars.
func (s *SQLite) BarIndexRows(ctx context.Context) (int, error) {
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(rows), 0) FROM bar_index`).Scan(&total); err != nil {
		return 0, fmt.Errorf("query bar index: %w", err)
	}
	return total, nil
}

type barRow struct {
	Code   string  `parquet:"code"`
	Date   string  `parquet:"date"`
	Open   float64 `parquet:"open"`
	High   float64 `parquet:"high"`
	Low    float64 `parquet:"low"`
	Close  float64 `parquet:"close"`
	Volume int64   `parquet:"volume"`
}

// WriteBars writes bars to a Parquet file.
func WriteBars(path string, bars []domain.Bar) error {
	rows := make([]barRow, len(bars))
	for i, b := range bars {
		rows[i] = barRow{
			Code: string(b.Code), Date: b.Date, Open: b.Open, High: b.High,
			Low: b.Low, Close: b.Close, Volume: b.Volume,
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create parquet dir: %w", err)
	}
	tmp := path + ".tmp"
	if err := parquet.WriteFile(tmp, rows); err != nil {
		if removeErr := os.Remove(tmp); removeErr != nil && !os.IsNotExist(removeErr) {
			return fmt.Errorf("write parquet temp: %w (remove temp: %v)", err, removeErr)
		}
		return fmt.Errorf("write parquet temp: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		if removeErr := os.Remove(tmp); removeErr != nil {
			return fmt.Errorf("commit parquet: %w (remove temp: %v)", err, removeErr)
		}
		return fmt.Errorf("commit parquet: %w", err)
	}
	return nil
}

// ReadBars reads bars from a Parquet file.
func ReadBars(path string) ([]domain.Bar, error) {
	rows, err := parquet.ReadFile[barRow](path)
	if err != nil {
		return nil, fmt.Errorf("read parquet: %w", err)
	}
	bars := make([]domain.Bar, len(rows))
	for i, r := range rows {
		bars[i] = domain.Bar{
			Code: domain.StockCode(r.Code), Date: r.Date, Open: r.Open, High: r.High,
			Low: r.Low, Close: r.Close, Volume: r.Volume,
		}
	}
	return bars, nil
}
