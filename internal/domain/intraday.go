package domain

import (
	"fmt"
	"strings"
)

// IntradayPoint is one raw-price minute/timeline row.
type IntradayPoint struct {
	Code      StockCode
	At        string
	Open      float64
	High      float64
	Low       float64
	Close     float64
	Volume    int64
	Amount    float64
	PrevClose float64
	ChangePct float64
	SourceAt  string
}

// Validate rejects rows that would poison a raw-price intraday shard.
func (p IntradayPoint) Validate() error {
	if _, err := ParseStockCode(string(p.Code)); err != nil {
		return err
	}
	if p.At == "" {
		return fmt.Errorf("intraday point for %s requires at", p.Code)
	}
	if p.Open <= 0 || p.High <= 0 || p.Low <= 0 || p.Close <= 0 {
		return fmt.Errorf("intraday point %s/%s has non-positive OHLC", p.Code, p.At)
	}
	if p.High < p.Low {
		return fmt.Errorf("intraday point %s/%s has high below low", p.Code, p.At)
	}
	if p.SourceAt == "" {
		return fmt.Errorf("intraday point %s/%s requires source_at", p.Code, p.At)
	}
	return nil
}

// ValidateForDate rejects a point that belongs to another trading day.
func (p IntradayPoint) ValidateForDate(date string) error {
	if !strings.HasPrefix(p.At, date) {
		return fmt.Errorf("intraday point %s does not belong to %s", p.At, date)
	}
	return p.Validate()
}
