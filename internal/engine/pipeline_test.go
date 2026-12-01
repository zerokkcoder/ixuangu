package engine

import (
	"context"
	"path/filepath"
	"testing"

	"ixuangu/internal/domain"
	"ixuangu/internal/store"
	"ixuangu/internal/store/barstore"
)

func newTestDB(t *testing.T) (*store.SQLite, context.Context) {
	t.Helper()
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "ixuangu.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	if err := db.CreateSchema(ctx); err != nil {
		t.Fatal(err)
	}
	return db, ctx
}

func tradingDays() []domain.TradingDay {
	return []domain.TradingDay{
		{Date: "2026-01-01", IsTrading: true, SourceAt: "2026-12-01T09:00:00Z"},
		{Date: "2026-01-02", IsTrading: false, SourceAt: "2026-12-01T09:00:00Z"},
	}
}

func TestWriteDailyBarsMergesAndAdvancesWatermark(t *testing.T) {
	db, ctx := newTestDB(t)
	if err := db.UpsertTradingDays(ctx, tradingDays()); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	code := domain.StockCode("000001")
	first := []domain.Bar{{
		Code: code, Date: "2026-01-01", Open: 1, High: 2, Low: 1, Close: 2,
		Volume: 10, Amount: 20, SourceAt: "2026-12-01T09:00:01Z",
	}}
	if err := WriteDailyBars(ctx, db, dir, code, first); err != nil {
		t.Fatal(err)
	}
	replay := []domain.Bar{{
		Code: code, Date: "2026-01-01", Open: 1, High: 2, Low: 1, Close: 2.5,
		Volume: 11, Amount: 22, SourceAt: "2026-12-01T09:00:02Z",
	}}
	if err := WriteDailyBars(ctx, db, dir, code, replay); err != nil {
		t.Fatal(err)
	}
	bars, err := barstore.ReadYear(dir, code, 2026)
	if err != nil {
		t.Fatal(err)
	}
	if len(bars) != 1 || bars[0].Close != 2.5 {
		t.Fatalf("bars = %+v, want one replayed close", bars)
	}
	mark, err := db.Watermark(ctx, "000001", domain.PeriodDaily)
	if err != nil {
		t.Fatal(err)
	}
	if mark.LastDate != "2026-01-01" || mark.SourceAt != "2026-12-01T09:00:02Z" {
		t.Fatalf("watermark = %+v, want replayed source", mark)
	}
	task, err := db.Task(ctx, "000001", domain.PeriodDaily)
	if err != nil {
		t.Fatal(err)
	}
	if task.Status != domain.TaskDone {
		t.Fatalf("task = %+v, want done", task)
	}
}

func TestWriteDailyBarsDoesNotRollWatermarkBack(t *testing.T) {
	db, ctx := newTestDB(t)
	if err := db.UpsertTradingDays(ctx, []domain.TradingDay{
		{Date: "2025-12-31", IsTrading: true, SourceAt: "2026-12-01T09:00:00Z"},
		{Date: "2026-01-01", IsTrading: true, SourceAt: "2026-12-01T09:00:00Z"},
	}); err != nil {
		t.Fatal(err)
	}
	code := domain.StockCode("000001")
	dir := t.TempDir()
	first := []domain.Bar{{Code: code, Date: "2026-01-01", Open: 1, High: 2, Low: 1, Close: 2, SourceAt: "2026-12-01T09:00:02Z"}}
	if err := WriteDailyBars(ctx, db, dir, code, first); err != nil {
		t.Fatal(err)
	}
	stale := []domain.Bar{{Code: code, Date: "2025-12-31", Open: 1, High: 2, Low: 1, Close: 2, SourceAt: "2026-12-01T09:00:01Z"}}
	if err := WriteDailyBars(ctx, db, dir, code, stale); err != nil {
		t.Fatal(err)
	}
	mark, err := db.Watermark(ctx, "000001", domain.PeriodDaily)
	if err != nil {
		t.Fatal(err)
	}
	if mark.LastDate != "2026-01-01" {
		t.Fatalf("watermark = %+v, want 2026-01-01", mark)
	}
}

func TestWriteIntradayDayMergesExistingPoints(t *testing.T) {
	db, ctx := newTestDB(t)
	if err := db.UpsertTradingDays(ctx, tradingDays()); err != nil {
		t.Fatal(err)
	}
	code := domain.StockCode("000001")
	dir := t.TempDir()
	first := []domain.IntradayPoint{{Code: code, At: "2026-01-01 09:30", Open: 1, High: 2, Low: 1, Close: 2, SourceAt: "2026-12-01T09:30:01Z"}}
	if err := WriteIntradayDay(ctx, db, dir, code, "2026-01-01", first); err != nil {
		t.Fatal(err)
	}
	second := []domain.IntradayPoint{{Code: code, At: "2026-01-01 09:31", Open: 2, High: 3, Low: 2, Close: 3, SourceAt: "2026-12-01T09:31:01Z"}}
	if err := WriteIntradayDay(ctx, db, dir, code, "2026-01-01", second); err != nil {
		t.Fatal(err)
	}
	points, err := store.ReadIntradayPoints(barstore.IntradayDayPath(dir, code, "2026-01-01"))
	if err != nil {
		t.Fatal(err)
	}
	if len(points) != 2 {
		t.Fatalf("points = %+v, want two merged rows", points)
	}
	mark, err := db.Watermark(ctx, "000001", domain.PeriodIntraday)
	if err != nil {
		t.Fatal(err)
	}
	if mark.LastDate != "2026-01-01" || mark.SourceAt != "2026-12-01T09:31:01Z" {
		t.Fatalf("watermark = %+v, want latest point source", mark)
	}
}

func TestWriteEmptyBatchesDoNotAdvanceWatermark(t *testing.T) {
	db, ctx := newTestDB(t)
	if err := db.UpsertTradingDays(ctx, tradingDays()); err != nil {
		t.Fatal(err)
	}
	code := domain.StockCode("000001")
	dir := t.TempDir()
	if err := WriteDailyBars(ctx, db, dir, code, nil); err != nil {
		t.Fatal(err)
	}
	if err := WriteIntradayDay(ctx, db, dir, code, "2026-01-01", nil); err != nil {
		t.Fatal(err)
	}
	mark, err := db.Watermark(ctx, "000001", domain.PeriodDaily)
	if err != nil {
		t.Fatal(err)
	}
	if mark.LastDate != "" {
		t.Fatalf("daily watermark = %+v, want empty", mark)
	}
}

func TestWriteDailyBarsRejectsNonTradingDay(t *testing.T) {
	db, ctx := newTestDB(t)
	if err := db.UpsertTradingDays(ctx, tradingDays()); err != nil {
		t.Fatal(err)
	}
	code := domain.StockCode("000001")
	bars := []domain.Bar{{
		Code: code, Date: "2026-01-02", Open: 1, High: 2, Low: 1, Close: 2,
		SourceAt: "2026-12-01T09:00:00Z",
	}}
	if err := WriteDailyBars(ctx, db, t.TempDir(), code, bars); err == nil {
		t.Fatal("WriteDailyBars succeeded, want non-trading day error")
	}
	alerts, err := db.QualityAlerts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(alerts) != 1 || alerts[0].Kind != "calendar" {
		t.Fatalf("alerts = %+v, want one calendar alert", alerts)
	}
	task, err := db.Task(ctx, "000001", domain.PeriodDaily)
	if err != nil {
		t.Fatal(err)
	}
	if task.Status != domain.TaskFailed {
		t.Fatalf("task = %+v, want failed", task)
	}
}

func TestWriteIntradayDayRejectsMissingCalendar(t *testing.T) {
	db, ctx := newTestDB(t)
	code := domain.StockCode("000001")
	points := []domain.IntradayPoint{{
		Code: code, At: "2026-01-02 09:30", Open: 1, High: 2, Low: 1, Close: 2,
		SourceAt: "2026-12-01T09:30:01Z",
	}}
	if err := WriteIntradayDay(ctx, db, t.TempDir(), code, "2026-01-02", points); err == nil {
		t.Fatal("WriteIntradayDay succeeded, want missing calendar error")
	}
	alerts, err := db.QualityAlerts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(alerts) != 1 || alerts[0].Kind != "calendar" {
		t.Fatalf("alerts = %+v, want one calendar alert", alerts)
	}
}
