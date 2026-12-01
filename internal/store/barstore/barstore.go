// Package barstore manages per-year Parquet shards and their SQLite index rows.
package barstore

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"ixuangu/internal/domain"
	"ixuangu/internal/store"
)

// YearPath returns the shard path for one stock and year.
func YearPath(dataDir string, code domain.StockCode, year int) string {
	return filepath.Join(dataDir, "bars", string(code), fmt.Sprintf("%d.parquet", year))
}

// ReplaceYear atomically replaces one shard, then records its row count.
func ReplaceYear(ctx context.Context, db *store.SQLite, dataDir string, code domain.StockCode, year int, bars []domain.Bar) error {
	if err := store.WriteBars(YearPath(dataDir, code, year), bars); err != nil {
		return fmt.Errorf("write year %d shard: %w", year, err)
	}
	if err := db.UpsertBarIndex(ctx, string(code), year, len(bars)); err != nil {
		return fmt.Errorf("index year %d: %w", year, err)
	}
	return nil
}

// DeleteYear removes one year's shard and its index row.
func DeleteYear(ctx context.Context, db *store.SQLite, dataDir string, code domain.StockCode, year int) error {
	if err := os.Remove(YearPath(dataDir, code, year)); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove year %d shard: %w", year, err)
	}
	if err := db.DeleteBarIndex(ctx, string(code), year); err != nil {
		return fmt.Errorf("delete year %d index: %w", year, err)
	}
	return nil
}

// ReadYear reads one year's shard, returning nil when it does not exist yet.
func ReadYear(dataDir string, code domain.StockCode, year int) ([]domain.Bar, error) {
	path := YearPath(dataDir, code, year)
	if _, err := os.Stat(path); err != nil && os.IsNotExist(err) {
		return nil, nil
	}
	return store.ReadBars(path)
}

// Years lists the years touched by an inclusive range.
func Years(start, end time.Time) []int {
	years := make([]int, 0, end.Year()-start.Year()+1)
	for y := start.Year(); y <= end.Year(); y++ {
		years = append(years, y)
	}
	return years
}
