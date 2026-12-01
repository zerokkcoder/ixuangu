package barstore_test

import (
	"path/filepath"
	"testing"

	"ixuangu/internal/domain"
	"ixuangu/internal/store"
	"ixuangu/internal/store/barstore"
)

func TestIntradayDayRoundTrip(t *testing.T) {
	code, err := domain.ParseStockCode("000001")
	if err != nil {
		t.Fatal(err)
	}
	want := []domain.IntradayPoint{
		{Code: code, At: "2026-01-02T09:30:00+08:00", Open: 10.1, High: 10.2, Low: 10.0, Close: 10.1, Volume: 100, Amount: 1010, PrevClose: 10.0, ChangePct: 1.0, SourceAt: "2026-12-01T09:30:01Z"},
		{Code: code, At: "2026-01-02T09:31:00+08:00", Open: 10.1, High: 10.3, Low: 10.1, Close: 10.2, Volume: 120, Amount: 1224, PrevClose: 10.0, ChangePct: 2.0, SourceAt: "2026-12-01T09:31:01Z"},
	}
	path := barstore.IntradayDayPath(t.TempDir(), "000001", "2026-01-02")
	if err := store.WriteIntradayPoints(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := store.ReadIntradayPoints(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) {
		t.Fatalf("got %d intraday points, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("intraday[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestWriteIntradayPointsDedupesByNaturalKey(t *testing.T) {
	code, _ := domain.ParseStockCode("000001")
	points := []domain.IntradayPoint{
		{Code: code, At: "2026-01-02T09:30:00+08:00", Open: 1, High: 2, Low: 1, Close: 2, SourceAt: "2026-12-01T09:30:01Z"},
		{Code: code, At: "2026-01-02T09:31:00+08:00", Open: 2, High: 3, Low: 2, Close: 3, SourceAt: "2026-12-01T09:31:01Z"},
		{Code: code, At: "2026-01-02T09:30:00+08:00", Open: 1.1, High: 2.1, Low: 1.1, Close: 2.1, SourceAt: "2026-12-01T09:30:02Z"},
	}
	path := filepath.Join(t.TempDir(), "day.parquet")
	if err := store.WriteIntradayPoints(path, points); err != nil {
		t.Fatal(err)
	}
	got, err := store.ReadIntradayPoints(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Close != 2.1 {
		t.Fatalf("points = %+v, want two rows with latest 09:30", got)
	}
}

func TestWriteIntradayPointsRejectsBadRows(t *testing.T) {
	code, _ := domain.ParseStockCode("000001")
	if err := store.WriteIntradayPoints(filepath.Join(t.TempDir(), "day.parquet"), []domain.IntradayPoint{{Code: code, At: ""}}); err == nil {
		t.Fatal("want error for empty at")
	}
}
