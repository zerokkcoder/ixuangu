package store

import (
	"context"
	"reflect"
	"testing"

	"ixuangu/internal/domain"
)

func TestWatermark(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	if err := db.UpsertWatermark(ctx, "000001", domain.PeriodDaily, "2026-01-02", "2026-12-01T09:00:00Z"); err != nil {
		t.Fatal(err)
	}
	if err := db.UpsertWatermark(ctx, "000001", domain.PeriodDaily, "2026-01-03", "2026-12-01T09:01:00Z"); err != nil {
		t.Fatal(err)
	}
	got, err := db.Watermark(ctx, "000001", domain.PeriodDaily)
	if err != nil {
		t.Fatal(err)
	}
	if got.LastDate != "2026-01-03" || got.SourceAt != "2026-12-01T09:01:00Z" {
		t.Fatalf("watermark = %+v", got)
	}
}

func TestWatermarkRejectsBadRows(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	if err := db.UpsertWatermark(ctx, "000001", "bad", "2026-01-02", "2026-12-01T09:00:00Z"); err == nil {
		t.Fatal("want error for invalid period")
	}
	if err := db.UpsertWatermark(ctx, "000001", domain.PeriodDaily, "bad", "2026-12-01T09:00:00Z"); err == nil {
		t.Fatal("want error for invalid date")
	}
}

func TestEngineTasks(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	task := domain.EngineTask{Code: "000001", Period: domain.PeriodDaily, Status: domain.TaskFailed, Detail: "network"}
	if err := db.RecordTask(ctx, task); err != nil {
		t.Fatal(err)
	}
	got, err := db.Task(ctx, "000001", domain.PeriodDaily)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.TaskFailed || got.Detail != "network" {
		t.Fatalf("task = %+v", got)
	}
	if err := db.RecordTask(ctx, domain.EngineTask{Code: "000001", Period: domain.PeriodDaily, Status: domain.TaskDone}); err != nil {
		t.Fatal(err)
	}
	tasks, err := db.Tasks(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].Status != domain.TaskDone {
		t.Fatalf("tasks = %+v", tasks)
	}
}

func TestRecordTaskRejectsBadRows(t *testing.T) {
	db := newTestDB(t)
	if err := db.RecordTask(context.Background(), domain.EngineTask{Code: "000001", Period: domain.PeriodDaily, Status: "bad"}); err == nil {
		t.Fatal("want error for invalid status")
	}
}

func TestQualityAlerts(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	alert := domain.QualityAlert{Code: "000001", Period: domain.PeriodDaily, Kind: "missing_date", Detail: "2026-01-02", At: "2026-12-01T09:00:00Z"}
	if err := db.RecordQualityAlert(ctx, alert); err != nil {
		t.Fatal(err)
	}
	if err := db.RecordQualityAlert(ctx, alert); err != nil {
		t.Fatal(err)
	}
	got, err := db.QualityAlerts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []domain.QualityAlert{alert}) {
		t.Fatalf("quality alerts = %+v, want %+v", got, []domain.QualityAlert{alert})
	}
}

func TestRecordQualityAlertRejectsBadRows(t *testing.T) {
	db := newTestDB(t)
	if err := db.RecordQualityAlert(context.Background(), domain.QualityAlert{Code: "000001", Period: domain.PeriodDaily, Kind: ""}); err == nil {
		t.Fatal("want error for empty kind")
	}
}
