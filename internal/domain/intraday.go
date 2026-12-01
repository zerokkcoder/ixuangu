package domain

import (
	"fmt"
	"strings"
)

// IntradayPoint is one raw-price minute/timeline row.
type IntradayPoint struct {
	Code      StockCode `json:"code"`
	At        string    `json:"at"`
	Open      float64   `json:"open"`
	High      float64   `json:"high"`
	Low       float64   `json:"low"`
	Close     float64   `json:"close"`
	Volume    int64     `json:"volume"`
	Amount    float64   `json:"amount"`
	PrevClose float64   `json:"prevClose"`
	ChangePct float64   `json:"changePct"`
	SourceAt  string    `json:"sourceAt"`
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
	if !strings.HasPrefix(p.At, date+" ") && !strings.HasPrefix(p.At, date+"T") {
		return fmt.Errorf("intraday point %s does not belong to %s", p.At, date)
	}
	return p.Validate()
}
