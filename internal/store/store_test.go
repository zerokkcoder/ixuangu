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
		{Code: code, Date: "2026-01-05", Open: 10.1, High: 10.5, Low: 10.0, Close: 10.4, Volume: 1000},
		{Code: code, Date: "2026-01-06", Open: 10.4, High: 10.8, Low: 10.3, Close: 10.7, Volume: 1200},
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
