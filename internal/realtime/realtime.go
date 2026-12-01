// Package realtime persists realtime market snapshots.
package realtime

import (
	"context"
	"fmt"

	"ixuangu/internal/domain"
	"ixuangu/internal/store"
)

// NewSnapshot validates raw quote fields and converts them to the domain contract.
func NewSnapshot(code string, price float64, at string) (domain.Quote, error) {
	stockCode, err := domain.ParseStockCode(code)
	if err != nil {
		return domain.Quote{}, fmt.Errorf("invalid snapshot code: %w", err)
	}
	if at == "" {
		return domain.Quote{}, fmt.Errorf("invalid snapshot time: empty")
	}
	if price <= 0 {
		return domain.Quote{}, fmt.Errorf("invalid snapshot price: %v", price)
	}
	return domain.Quote{Code: stockCode, Price: price, At: at}, nil
}

// RealtimeSink is the persistence boundary for realtime snapshots.
type RealtimeSink interface {
	Store(ctx context.Context, snapshot domain.Quote) error
}

// SQLiteSink stores snapshots in SQLite.
type SQLiteSink struct {
	DB *store.SQLite
}

// Store inserts one snapshot; duplicates by (code, at) are ignored.
func (s SQLiteSink) Store(ctx context.Context, snapshot domain.Quote) error {
	if err := s.DB.InsertRealtimeSnapshot(ctx, string(snapshot.Code), snapshot.At, snapshot.Price); err != nil {
		return fmt.Errorf("store snapshot: %w", err)
	}
	return nil
}
