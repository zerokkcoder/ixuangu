package realtime

import (
	"context"
	"path/filepath"
	"testing"

	"ixuangu/internal/store"
)

func newTestDB(t *testing.T) (*store.SQLite, context.Context) {
	t.Helper()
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
	return db, ctx
}

func TestSQLiteSinkStoresAndDeduplicatesSnapshots(t *testing.T) {
	db, ctx := newTestDB(t)
	sink := SQLiteSink{DB: db}
	snap, err := NewSnapshot("000001", 10.5, "2026-12-01T02:00:00.000Z")
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 2; i++ {
		if err := sink.Store(ctx, snap); err != nil {
			t.Fatal(err)
		}
	}

	n, err := db.RealtimeSnapshotRows(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("snapshot rows = %d, want 1", n)
	}
}

func TestNewSnapshotRejectsInvalidFields(t *testing.T) {
	at := "2026-12-01T02:00:00.000Z"
	cases := []struct {
		name  string
		code  string
		price float64
		at    string
	}{
		{"invalid code", "123", 10, at},
		{"empty time", "000001", 10, ""},
		{"zero price", "000001", 0, at},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewSnapshot(tc.code, tc.price, tc.at); err == nil {
				t.Fatal("NewSnapshot succeeded, want validation error")
			}
		})
	}
}
