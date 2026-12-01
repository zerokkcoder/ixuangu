// Package domain defines the data contracts shared across the app.
package domain

import "fmt"

// StockCode is a six-digit A-share code.
type StockCode string

// ParseStockCode validates and normalises a six-digit A-share code.
func ParseStockCode(s string) (StockCode, error) {
	if len(s) != 6 {
		return "", fmt.Errorf("stock code must be 6 digits, got %q", s)
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return "", fmt.Errorf("stock code must be 6 digits, got %q", s)
		}
	}
	return StockCode(s), nil
}

// Bar is one historical OHLCV row with the short-line fields a dashboard needs.
type Bar struct {
	Code      StockCode `json:"code"`
	Date      string    `json:"date"`
	Open      float64   `json:"open"`
	High      float64   `json:"high"`
	Low       float64   `json:"low"`
	Close     float64   `json:"close"`
	Volume    int64     `json:"volume"`
	Amount    float64   `json:"amount"`
	PreClose  float64   `json:"preClose"`
	ChangePct float64   `json:"changePct"`
	Turnover  float64   `json:"turnover"`
	SourceAt  string    `json:"sourceAt"`
}

// Validate rejects rows that would poison a daily shard.
func (b Bar) Validate() error {
	if _, err := ParseStockCode(string(b.Code)); err != nil {
		return err
	}
	if _, err := ParseDate(b.Date); err != nil {
		return err
	}
	if b.Open <= 0 || b.High <= 0 || b.Low <= 0 || b.Close <= 0 {
		return fmt.Errorf("bar %s/%s has non-positive OHLC", b.Code, b.Date)
	}
	if b.High < b.Low {
		return fmt.Errorf("bar %s/%s has high below low", b.Code, b.Date)
	}
	if b.Volume < 0 || b.Amount < 0 || b.Turnover < 0 {
		return fmt.Errorf("bar %s/%s has negative volume/amount/turnover", b.Code, b.Date)
	}
	if b.SourceAt == "" {
		return fmt.Errorf("bar %s/%s requires source_at", b.Code, b.Date)
	}
	return nil
}

// Quote is one realtime snapshot.
type Quote struct {
	Code  StockCode
	Price float64
	At    string
}

// Signal is a strategy output with its source and timestamp.
type Signal struct {
	Code     StockCode
	Name     string
	Strategy string
	At       string
	Strength float64
}
