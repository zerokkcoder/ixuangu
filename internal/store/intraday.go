package store

import (
	"fmt"

	"github.com/parquet-go/parquet-go"

	"ixuangu/internal/domain"
)

type intradayRow struct {
	Code      string  `parquet:"code"`
	At        string  `parquet:"at"`
	Open      float64 `parquet:"open"`
	High      float64 `parquet:"high"`
	Low       float64 `parquet:"low"`
	Close     float64 `parquet:"close"`
	Volume    int64   `parquet:"volume"`
	Amount    float64 `parquet:"amount"`
	PrevClose float64 `parquet:"prev_close"`
	ChangePct float64 `parquet:"change_pct"`
	SourceAt  string  `parquet:"source_at"`
}

// WriteIntradayPoints atomically writes one raw-price intraday shard.
func WriteIntradayPoints(path string, points []domain.IntradayPoint) error {
	points = dedupeIntradayPoints(points)
	rows := make([]intradayRow, len(points))
	for i, p := range points {
		if err := p.Validate(); err != nil {
			return err
		}
		rows[i] = intradayRow{
			Code: string(p.Code), At: p.At, Open: p.Open, High: p.High,
			Low: p.Low, Close: p.Close, Volume: p.Volume, Amount: p.Amount,
			PrevClose: p.PrevClose, ChangePct: p.ChangePct, SourceAt: p.SourceAt,
		}
	}
	return writeParquetFile(path, rows)
}

func dedupeIntradayPoints(points []domain.IntradayPoint) []domain.IntradayPoint {
	seen := make(map[string]int, len(points))
	out := points[:0]
	for _, point := range points {
		key := string(point.Code) + "|" + point.At
		if idx, ok := seen[key]; ok {
			out[idx] = point
			continue
		}
		seen[key] = len(out)
		out = append(out, point)
	}
	return out
}

// ReadIntradayPoints reads back one raw-price intraday shard.
func ReadIntradayPoints(path string) ([]domain.IntradayPoint, error) {
	rows, err := parquet.ReadFile[intradayRow](path)
	if err != nil {
		return nil, fmt.Errorf("read intraday parquet: %w", err)
	}
	points := make([]domain.IntradayPoint, len(rows))
	for i, r := range rows {
		points[i] = domain.IntradayPoint{
			Code: domain.StockCode(r.Code), At: r.At, Open: r.Open, High: r.High,
			Low: r.Low, Close: r.Close, Volume: r.Volume, Amount: r.Amount,
			PrevClose: r.PrevClose, ChangePct: r.ChangePct, SourceAt: r.SourceAt,
		}
	}
	return points, nil
}
