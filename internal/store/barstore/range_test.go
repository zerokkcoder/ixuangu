package barstore

import (
	"reflect"
	"testing"

	"ixuangu/internal/domain"
	"ixuangu/internal/store"
)

func TestReadRangeReturnsOnlyRequestedBars(t *testing.T) {
	dir := t.TempDir()
	code := domain.StockCode("000001")
	bars := []domain.Bar{
		{Code: code, Date: "2025-12-31", Open: 9, High: 10, Low: 9, Close: 10, SourceAt: "2026-12-01T09:00:00Z"},
		{Code: code, Date: "2026-01-05", Open: 10, High: 11, Low: 10, Close: 11, SourceAt: "2026-12-01T09:00:00Z"},
		{Code: code, Date: "2026-02-10", Open: 11, High: 12, Low: 11, Close: 12, SourceAt: "2026-12-01T09:00:00Z"},
	}
	if err := store.WriteBars(YearPath(dir, code, 2025), bars[:1]); err != nil {
		t.Fatal(err)
	}
	if err := store.WriteBars(YearPath(dir, code, 2026), bars[1:]); err != nil {
		t.Fatal(err)
	}

	got, err := ReadRange(dir, code, "2026-01-01", "2026-01-31")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, bars[1:2]) {
		t.Fatalf("bars = %+v, want %+v", got, bars[1:2])
	}
}

func TestReadRangeRejectsInvalidRange(t *testing.T) {
	if _, err := ReadRange(t.TempDir(), domain.StockCode("000001"), "2026-02-01", "2026-01-01"); err == nil {
		t.Fatal("ReadRange succeeded, want reversed range error")
	}
}

func TestReadRangeSkipsMissingYears(t *testing.T) {
	got, err := ReadRange(t.TempDir(), domain.StockCode("000001"), "2026-01-01", "2026-01-31")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("bars = %+v, want empty", got)
	}
}
