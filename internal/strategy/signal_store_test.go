package strategy

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"

	"ixuangu/internal/domain"
	"ixuangu/internal/store"
)

func TestSignalSinkStoresAndDeduplicatesSignals(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "ixuangu.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close db: %v", err)
		}
	})
	ctx := context.Background()
	if err := db.CreateSchema(ctx); err != nil {
		t.Fatal(err)
	}

	sink := SQLiteSignalSink{DB: db}
	signal := domain.Signal{
		Code: domain.StockCode("000001"), Name: "测试信号", Strategy: "fake",
		At: "2026-12-01T02:00:00.000Z", Strength: 0.8,
	}
	for i := 0; i < 2; i++ {
		if err := sink.Store(ctx, signal); err != nil {
			t.Fatal(err)
		}
	}

	n, err := db.StrategySignalRows(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("signal rows = %d, want 1", n)
	}

	got, err := db.StrategySignals(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []domain.Signal{signal}) {
		t.Fatalf("stored signals = %+v, want %+v", got, signal)
	}
}

func TestSignalSinkRequiresInitialisedSchema(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "ixuangu.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close db: %v", err)
		}
	})

	if err := (SQLiteSignalSink{DB: db}).Store(context.Background(), domain.Signal{
		Code: domain.StockCode("000001"), Strategy: "fake", At: "2026-12-01T02:00:00.000Z",
	}); err == nil {
		t.Fatal("Store succeeded, want missing schema error")
	}
}
