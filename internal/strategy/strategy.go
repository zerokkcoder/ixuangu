// Package strategy defines the stock-selection strategy contract.
package strategy

import (
	"context"
	"fmt"

	"ixuangu/internal/domain"
	"ixuangu/internal/store"
)

// Params is the typed configuration passed to a strategy factory.
type Params struct {
	Window    int
	Threshold float64
}

// Input is the data injected into a strategy by its caller.
type Input struct {
	Bars   []domain.Bar
	Quote  domain.Quote
	Params Params
}

// Strategy turns injected bars and a quote into signals.
type Strategy interface {
	Evaluate(ctx context.Context, input Input) ([]domain.Signal, error)
}

// SQLiteSignalSink stores signals in SQLite.
type SQLiteSignalSink struct {
	DB *store.SQLite
}

// Store inserts one signal; duplicates by (code, strategy, at) are ignored.
func (s SQLiteSignalSink) Store(ctx context.Context, signal domain.Signal) error {
	if err := s.DB.InsertStrategySignal(ctx, signal); err != nil {
		return fmt.Errorf("store signal: %w", err)
	}
	return nil
}
