package store

import (
	"context"
	"path/filepath"
	"testing"

	"ixuangu/internal/domain"
)

func TestSQLiteCreateSchemaAndBarIndex(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "ixuangu.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := db.CreateSchema(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := db.UpsertBarIndex(context.Background(), "000001", 2026, 30); err != nil {
		t.Fatal(err)
	}
	rows, err := db.BarIndexRows(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if rows != 30 {
		t.Fatalf("bar index rows = %d, want 30", rows)
	}
}

func TestParquetBarRoundTrip(t *testing.T) {
	code, err := domain.ParseStockCode("000001")
	if err != nil {
		t.Fatal(err)
	}
	want := []domain.Bar{
		{Code: code, Date: "2026-01-05", Open: 10.1, High: 10.5, Low: 10.0, Close: 10.4, Volume: 1000, Amount: 10400, PreClose: 10.0, ChangePct: 4.0, Turnover: 1.2, SourceAt: "2026-12-01T09:00:00Z"},
		{Code: code, Date: "2026-01-06", Open: 10.4, High: 10.8, Low: 10.3, Close: 10.7, Volume: 1200, Amount: 12840, PreClose: 10.4, ChangePct: 2.88, Turnover: 1.4, SourceAt: "2026-12-01T09:00:00Z"},
	}
	path := filepath.Join(t.TempDir(), "bars.parquet")
	if err := WriteBars(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := ReadBars(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) {
		t.Fatalf("got %d bars, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("bar[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestWriteBarsRejectsBadRows(t *testing.T) {
	code, _ := domain.ParseStockCode("000001")
	if err := WriteBars(filepath.Join(t.TempDir(), "bars.parquet"), []domain.Bar{{Code: code, Date: "2026-01-02", Open: 1, High: 0, Low: 1, Close: 1, SourceAt: "2026-12-01T09:00:00Z"}}); err == nil {
		t.Fatal("want error for high below low")
	}
	if err := WriteBars(filepath.Join(t.TempDir(), "bars.parquet"), []domain.Bar{{Code: code, Date: "2026-01-02", Open: 1, High: 2, Low: 1, Close: 2}}); err == nil {
		t.Fatal("want error for missing source_at")
	}
}

func TestWriteBarsDedupesByNaturalKey(t *testing.T) {
	code, _ := domain.ParseStockCode("000001")
	bars := []domain.Bar{
		{Code: code, Date: "2026-01-02", Open: 1, High: 2, Low: 1, Close: 2, SourceAt: "2026-12-01T09:00:00Z"},
		{Code: code, Date: "2026-01-03", Open: 2, High: 3, Low: 2, Close: 3, SourceAt: "2026-12-01T09:00:00Z"},
		{Code: code, Date: "2026-01-02", Open: 1.1, High: 2.1, Low: 1.1, Close: 2.1, SourceAt: "2026-12-01T09:01:00Z"},
	}
	path := filepath.Join(t.TempDir(), "bars.parquet")
	if err := WriteBars(path, bars); err != nil {
		t.Fatal(err)
	}
	got, err := ReadBars(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Close != 2.1 {
		t.Fatalf("bars = %+v, want two rows with latest 2026-01-02", got)
	}
}
