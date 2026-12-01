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

// Bar is one historical OHLCV row.
type Bar struct {
	Code   StockCode
	Date   string
	Open   float64
	High   float64
	Low    float64
	Close  float64
	Volume int64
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
