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
	_, err = s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS strategy_signal (
		code TEXT NOT NULL,
		strategy TEXT NOT NULL,
		at TEXT NOT NULL,
		name TEXT NOT NULL,
		strength REAL NOT NULL,
		PRIMARY KEY (code, strategy, at)
	)`)
	if err != nil {
		return fmt.Errorf("create strategy schema: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS watchlist (
		code TEXT PRIMARY KEY,
		added_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`)
	if err != nil {
		return fmt.Errorf("create watchlist schema: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS trading_calendar (
		date TEXT PRIMARY KEY,
		is_trading INTEGER NOT NULL,
		source_at TEXT NOT NULL
	)`)
	if err != nil {
		return fmt.Errorf("create calendar schema: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS universe (
		code TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		kind TEXT NOT NULL,
		source_at TEXT NOT NULL
	)`)
	if err != nil {
		return fmt.Errorf("create universe schema: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS engine_watermark (
		code TEXT NOT NULL,
		period TEXT NOT NULL,
		last_date TEXT NOT NULL,
		source_at TEXT NOT NULL,
		updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (code, period)
	)`)
	if err != nil {
		return fmt.Errorf("create watermark schema: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS engine_task (
		code TEXT NOT NULL,
		period TEXT NOT NULL,
		status TEXT NOT NULL,
		detail TEXT NOT NULL,
		updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (code, period)
	)`)
	if err != nil {
		return fmt.Errorf("create task schema: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS engine_quality_alert (
		code TEXT NOT NULL,
		period TEXT NOT NULL,
		kind TEXT NOT NULL,
		detail TEXT NOT NULL,
		at TEXT NOT NULL,
		PRIMARY KEY (code, period, kind, at)
	)`)
	if err != nil {
		return fmt.Errorf("create quality alert schema: %w", err)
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

// InsertStrategySignal stores one signal, ignoring duplicates by (code, strategy, at).
func (s *SQLite) InsertStrategySignal(ctx context.Context, signal domain.Signal) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO strategy_signal (code, strategy, at, name, strength)
		VALUES (?, ?, ?, ?, ?)`, string(signal.Code), signal.Strategy, signal.At, signal.Name, signal.Strength)
	if err != nil {
		return fmt.Errorf("insert strategy signal: %w", err)
	}
	return nil
}

// StrategySignalRows counts all stored signals.
func (s *SQLite) StrategySignalRows(ctx context.Context) (int, error) {
	var rows int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM strategy_signal`).Scan(&rows); err != nil {
		return 0, fmt.Errorf("count strategy signals: %w", err)
	}
	return rows, nil
}

// StrategySignals returns all stored signals for read-back verification.
func (s *SQLite) StrategySignals(ctx context.Context) ([]domain.Signal, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT code, strategy, at, name, strength FROM strategy_signal ORDER BY code, strategy, at`)
	if err != nil {
		return nil, fmt.Errorf("query strategy signals: %w", err)
	}
	defer rows.Close()

	var signals []domain.Signal
	for rows.Next() {
		var signal domain.Signal
		var code string
		if err := rows.Scan(&code, &signal.Strategy, &signal.At, &signal.Name, &signal.Strength); err != nil {
			return nil, fmt.Errorf("scan strategy signal: %w", err)
		}
		signal.Code = domain.StockCode(code)
		signals = append(signals, signal)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate strategy signals: %w", err)
	}
	return signals, nil
}

// AddWatch adds one code to the watchlist, ignoring duplicates.
func (s *SQLite) AddWatch(ctx context.Context, code string) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO watchlist (code) VALUES (?)`, code)
	if err != nil {
		return fmt.Errorf("add watch: %w", err)
	}
	return nil
}

// RemoveWatch removes one code from the watchlist.
func (s *SQLite) RemoveWatch(ctx context.Context, code string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM watchlist WHERE code = ?`, code)
	if err != nil {
		return fmt.Errorf("remove watch: %w", err)
	}
	return nil
}

// ListWatchCodes returns watchlist codes in insertion order.
func (s *SQLite) ListWatchCodes(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT code FROM watchlist ORDER BY added_at, code`)
	if err != nil {
		return nil, fmt.Errorf("list watchlist: %w", err)
	}
	defer rows.Close()

	var codes []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, fmt.Errorf("scan watch code: %w", err)
		}
		codes = append(codes, code)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate watchlist: %w", err)
	}
	return codes, nil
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
	Code      string  `parquet:"code"`
	Date      string  `parquet:"date"`
	Open      float64 `parquet:"open"`
	High      float64 `parquet:"high"`
	Low       float64 `parquet:"low"`
	Close     float64 `parquet:"close"`
	Volume    int64   `parquet:"volume"`
	Amount    float64 `parquet:"amount"`
	PreClose  float64 `parquet:"pre_close"`
	ChangePct float64 `parquet:"change_pct"`
	Turnover  float64 `parquet:"turnover"`
	SourceAt  string  `parquet:"source_at"`
}

// WriteBars writes bars to a Parquet file.
func WriteBars(path string, bars []domain.Bar) error {
	bars = dedupeBars(bars)
	for _, bar := range bars {
		if err := bar.Validate(); err != nil {
			return err
		}
	}
	rows := make([]barRow, len(bars))
	for i, b := range bars {
		rows[i] = barRow{
			Code: string(b.Code), Date: b.Date, Open: b.Open, High: b.High,
			Low: b.Low, Close: b.Close, Volume: b.Volume, Amount: b.Amount,
			PreClose: b.PreClose, ChangePct: b.ChangePct, Turnover: b.Turnover, SourceAt: b.SourceAt,
		}
	}
	return writeParquetFile(path, rows)
}

func dedupeBars(bars []domain.Bar) []domain.Bar {
	seen := make(map[string]int, len(bars))
	out := bars[:0]
	for _, bar := range bars {
		key := string(bar.Code) + "|" + bar.Date
		if idx, ok := seen[key]; ok {
			out[idx] = bar
			continue
		}
		seen[key] = len(out)
		out = append(out, bar)
	}
	return out
}

func writeParquetFile[T any](path string, rows []T) error {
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
			Low: r.Low, Close: r.Close, Volume: r.Volume, Amount: r.Amount,
			PreClose: r.PreClose, ChangePct: r.ChangePct, Turnover: r.Turnover, SourceAt: r.SourceAt,
		}
	}
	return bars, nil
}
