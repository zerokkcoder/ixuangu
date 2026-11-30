package domain

import "testing"

func TestParseStockCode(t *testing.T) {
	tests := []struct {
		in   string
		want StockCode
		ok   bool
	}{
		{in: "000001", want: "000001", ok: true},
		{in: "600519", want: "600519", ok: true},
		{in: "00000", ok: false},
		{in: "0000011", ok: false},
		{in: "abc123", ok: false},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := ParseStockCode(tt.in)
			if tt.ok && err != nil {
				t.Fatalf("ParseStockCode(%q) returned error: %v", tt.in, err)
			}
			if !tt.ok && err == nil {
				t.Fatalf("ParseStockCode(%q) accepted invalid code", tt.in)
			}
			if got != tt.want {
				t.Fatalf("ParseStockCode(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
