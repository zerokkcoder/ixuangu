// Package history fetches A-share daily bars.
package history

import (
	"context"
	"time"

	"ixuangu/internal/domain"
)

// HistorySource supplies daily bars for one stock over an inclusive date range.
type HistorySource interface {
	FetchBars(ctx context.Context, code domain.StockCode, start, end time.Time) ([]domain.Bar, error)
}
