package main

import (
	"context"
	"path/filepath"
	"testing"

	"ixuangu/internal/domain"
	"ixuangu/internal/engine"
	"ixuangu/internal/store"
	"ixuangu/internal/store/barstore"
)

func TestBindingValidatesCodeAndDate(t *testing.T) {
	greeter := Greeter{}

	if err := greeter.AddWatch("123"); err == nil {
		t.Fatal("AddWatch succeeded, want invalid code error")
	}
	if err := greeter.RemoveWatch("123"); err == nil {
		t.Fatal("RemoveWatch succeeded, want invalid code error")
	}
	if _, err := greeter.GetBars("123", "2026-01-01", "2026-01-31"); err == nil {
		t.Fatal("GetBars succeeded, want invalid code error")
	}
	if _, err := greeter.GetBars("000001", "bad", "2026-01-31"); err == nil {
		t.Fatal("GetBars succeeded, want invalid date error")
	}
	if err := greeter.SubmitIntradayBatch(SubmitIntradayRequest{Code: "123"}); err == nil {
		t.Fatal("SubmitIntradayBatch succeeded, want invalid code error")
	}
	if err := greeter.SubmitIntradayBatch(SubmitIntradayRequest{Code: "000001", Date: "bad"}); err == nil {
		t.Fatal("SubmitIntradayBatch succeeded, want invalid date error")
	}
}

func TestSubmitIntradayBatchStoresPoints(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "ixuangu.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if err := db.CreateSchema(ctx); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := db.UpsertTradingDays(ctx, []domain.TradingDay{{Date: "2026-01-02", IsTrading: true, SourceAt: "2026-12-01T09:00:00Z"}}); err != nil {
		t.Fatal(err)
	}
	request := SubmitIntradayRequest{
		Code: "000001",
		Date: "2026-01-02",
		Points: []IntradayPointDTO{{
			Code: "000001", At: "2026-01-02 09:30", Open: 1, High: 2, Low: 1, Close: 2,
			Volume: 10, Amount: 20, PrevClose: 1, ChangePct: 100, SourceAt: "2026-12-01T09:30:01Z",
		}},
	}
	if err := engine.WriteIntradayDay(ctx, db, dir, domain.StockCode("000001"), request.Date, request.Points); err != nil {
		t.Fatal(err)
	}
	points, err := store.ReadIntradayPoints(barstore.IntradayDayPath(dir, domain.StockCode("000001"), "2026-01-02"))
	if err != nil {
		t.Fatal(err)
	}
	if len(points) != 1 || points[0].At != "2026-01-02 09:30" {
		t.Fatalf("points = %+v, want one 09:30 row", points)
	}
	mark, err := db.Watermark(ctx, "000001", domain.PeriodIntraday)
	if err != nil {
		t.Fatal(err)
	}
	if mark.LastDate != "2026-01-02" {
		t.Fatalf("watermark = %+v, want last date 2026-01-02", mark)
	}
	task, err := db.Task(ctx, "000001", domain.PeriodIntraday)
	if err != nil {
		t.Fatal(err)
	}
	if task.Status != domain.TaskDone {
		t.Fatalf("task = %+v, want done", task)
	}
}

func TestEngineStatusAndDashboardSnapshot(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "ixuangu.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if err := db.CreateSchema(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.AddWatch(ctx, "000001"); err != nil {
		t.Fatal(err)
	}
	if err := db.InsertRealtimeSnapshot(ctx, "000001", "2026-12-01T10:00:00Z", 10.5); err != nil {
		t.Fatal(err)
	}
	if err := db.RecordTask(ctx, domain.EngineTask{Code: "000001", Period: domain.PeriodIntraday, Status: domain.TaskFailed, Detail: "network"}); err != nil {
		t.Fatal(err)
	}
	if err := db.RecordQualityAlert(ctx, domain.QualityAlert{Code: "000001", Period: domain.PeriodDaily, Kind: "bad_bar", At: "2026-12-01T10:00:00Z"}); err != nil {
		t.Fatal(err)
	}

	status, err := engineStatus(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if len(status.FailedTasks) != 1 || len(status.Alerts) != 1 {
		t.Fatalf("status = %+v, want one failed task and one alert", status)
	}
	snapshot, err := dashboardSnapshot(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.SnapshotRows != 1 || snapshot.SignalRows != 0 || len(snapshot.Watchlist) != 1 {
		t.Fatalf("snapshot = %+v", snapshot)
	}
}
