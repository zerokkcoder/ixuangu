package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"ixuangu/internal/domain"
	"ixuangu/internal/store"
	"ixuangu/internal/store/barstore"
)

type fakeSource struct {
	bars []domain.Bar
	err  error
}

func (f fakeSource) FetchBars(context.Context, domain.StockCode, time.Time, time.Time) ([]domain.Bar, error) {
	return f.bars, f.err
}

func TestRunStoresThirtyBars(t *testing.T) {
	code := domain.StockCode("000001")
	bars := make([]domain.Bar, 30)
	for i := range bars {
		bars[i] = domain.Bar{
			Code:   code,
			Date:   fmt.Sprintf("2026-01-%02d", i+1),
			Open:   float64(i + 1),
			High:   float64(i + 2),
			Low:    float64(i) + 1,
			Close:   float64(i + 1),
			Volume:  int64(i + 1),
			SourceAt: "2026-12-01T09:00:00Z",
		}
	}
	dir := t.TempDir()

	n, err := Run(context.Background(), fakeSource{bars: bars}, dir, "000001", "2026-01-01", "2026-01-31")
	if err != nil {
		t.Fatal(err)
	}
	if n != 30 {
		t.Fatalf("stored rows = %d, want 30", n)
	}

	got, err := barstore.ReadYear(dir, code, 2026)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 30 {
		t.Fatalf("read back %d bars, want 30", len(got))
	}
	if got[0].Date != "2026-01-01" || got[0].Open != 1 {
		t.Fatalf("first bar = %+v, want date 2026-01-01 open 1", got[0])
	}
	if got[29].Date != "2026-01-30" || got[29].Volume != 30 {
		t.Fatalf("last bar = %+v, want date 2026-01-30 volume 30", got[29])
	}

	db, err := store.OpenSQLite(filepath.Join(dir, "ixuangu.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	indexed, err := db.BarIndexRowsFor(context.Background(), "000001", 2026)
	if err != nil {
		t.Fatal(err)
	}
	if indexed != len(got) {
		t.Fatalf("bar index rows = %d, want %d to match parquet", indexed, len(got))
	}
}

func TestRunRemovesYearNoLongerInRange(t *testing.T) {
	code := domain.StockCode("000001")
	bars := []domain.Bar{
		{Code: code, Date: "2025-06-01", Open: 1, High: 2, Low: 1, Close: 2, Volume: 10, SourceAt: "2026-12-01T09:00:00Z"},
		{Code: code, Date: "2026-06-01", Open: 3, High: 4, Low: 3, Close: 4, Volume: 20, SourceAt: "2026-12-01T09:00:00Z"},
	}
	dir := t.TempDir()
	ctx := context.Background()

	if _, err := Run(ctx, fakeSource{bars: bars}, dir, "000001", "2025-01-01", "2026-12-31"); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(ctx, fakeSource{bars: bars[:1]}, dir, "000001", "2025-01-01", "2026-12-31"); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(barstore.YearPath(dir, code, 2026)); !os.IsNotExist(err) {
		t.Fatalf("stale 2026 shard still present, stat error = %v", err)
	}

	db, err := store.OpenSQLite(filepath.Join(dir, "ixuangu.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.BarIndexRows(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if rows != 1 {
		t.Fatalf("bar index rows = %d, want 1", rows)
	}
}

func TestRunRefreshesBarsOnRepeatFetch(t *testing.T) {
	code := domain.StockCode("000001")
	dir := t.TempDir()
	ctx := context.Background()
	start, end := "2026-01-01", "2026-01-31"

	first := []domain.Bar{{Code: code, Date: "2026-01-05", Open: 1, High: 2, Low: 1, Close: 10, Volume: 100, SourceAt: "2026-12-01T09:00:00Z"}}
	if _, err := Run(ctx, fakeSource{bars: first}, dir, "000001", start, end); err != nil {
		t.Fatal(err)
	}
	refreshed := []domain.Bar{{Code: code, Date: "2026-01-05", Open: 1, High: 2, Low: 1, Close: 99, Volume: 100, SourceAt: "2026-12-01T09:01:00Z"}}
	n, err := Run(ctx, fakeSource{bars: refreshed}, dir, "000001", start, end)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("stored rows = %d, want 1", n)
	}

	got, err := barstore.ReadYear(dir, code, 2026)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Close != 99 {
		t.Fatalf("bars after repeat fetch = %+v, want one bar with close 99", got)
	}
}

func TestRunLeavesNoFilesWhenFetchFails(t *testing.T) {
	code := domain.StockCode("000001")
	dir := t.TempDir()

	_, err := Run(context.Background(), fakeSource{err: fmt.Errorf("network down")}, dir, "000001", "2026-01-01", "2026-01-31")
	if err == nil {
		t.Fatal("Run succeeded, want fetch error")
	}
	if _, statErr := os.Stat(barstore.YearPath(dir, code, 2026)); !os.IsNotExist(statErr) {
		t.Fatalf("shard exists after failed fetch, stat error = %v", statErr)
	}
}

func TestRunRejectsInvalidInput(t *testing.T) {
	cases := []struct {
		name             string
		code, start, end string
	}{
		{"bad code", "123", "2026-01-01", "2026-01-31"},
		{"reversed range", "000001", "2026-02-01", "2026-01-01"},
		{"bad date", "000001", "2026/01/01", "2026-01-31"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Run(context.Background(), fakeSource{}, t.TempDir(), tc.code, tc.start, tc.end); err == nil {
				t.Fatal("Run succeeded, want validation error")
			}
		})
	}
}
