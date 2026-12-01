package domain

import "testing"

func TestValidateForDate(t *testing.T) {
	point := IntradayPoint{
		Code: "000001", At: "2026-01-02 09:30", Open: 1, High: 2, Low: 1, Close: 2,
		SourceAt: "2026-12-01T09:30:01Z",
	}
	if err := point.ValidateForDate("2026-01-02"); err != nil {
		t.Fatalf("ValidateForDate = %v, want nil", err)
	}
	if err := point.ValidateForDate("2026-01-025"); err == nil {
		t.Fatal("ValidateForDate accepted another date with a longer suffix")
	}
}
