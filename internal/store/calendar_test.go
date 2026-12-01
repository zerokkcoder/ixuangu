package store

import (
	"context"
	"reflect"
	"testing"

	"ixuangu/internal/domain"
)

func TestTradingCalendar(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	days := []domain.TradingDay{
		{Date: "2026-01-01", IsTrading: false, SourceAt: "2026-12-01T09:00:00Z"},
		{Date: "2026-01-02", IsTrading: true, SourceAt: "2026-12-01T09:00:00Z"},
	}
	if err := db.UpsertTradingDays(ctx, days); err != nil {
		t.Fatal(err)
	}
	got, err := db.TradingDay(ctx, "2026-01-02")
	if err != nil {
		t.Fatal(err)
	}
	if got != (domain.TradingDay{Date: "2026-01-02", IsTrading: true, SourceAt: "2026-12-01T09:00:00Z"}) {
		t.Fatalf("trading day = %+v, want %+v", got, days[1])
	}
	dates, err := db.TradingDatesBetween(ctx, "2026-01-01", "2026-01-02")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(dates, []string{"2026-01-02"}) {
		t.Fatalf("trading dates = %v, want [2026-01-02]", dates)
	}
}

func TestUpsertTradingDaysRejectsBadRows(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	if err := db.UpsertTradingDays(ctx, []domain.TradingDay{
		{Date: "2026-01-01", IsTrading: true, SourceAt: "2026-12-01T09:00:00Z"},
		{Date: "bad", IsTrading: true, SourceAt: "2026-12-01T09:00:00Z"},
	}); err == nil {
		t.Fatal("want error for invalid date")
	}
	dates, err := db.TradingDatesBetween(ctx, "2026-01-01", "2026-12-31")
	if err != nil {
		t.Fatal(err)
	}
	if len(dates) != 0 {
		t.Fatalf("bad batch wrote rows: %v", dates)
	}
	if err := db.UpsertTradingDays(ctx, []domain.TradingDay{{Date: "2026-01-02", IsTrading: true}}); err == nil {
		t.Fatal("want error for empty source_at")
	}
}
