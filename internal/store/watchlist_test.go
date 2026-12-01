package store

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"
)

func TestWatchlistAddRemoveList(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "ixuangu.db"))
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

	if err := db.AddWatch(ctx, "000001"); err != nil {
		t.Fatal(err)
	}
	if err := db.AddWatch(ctx, "000001"); err != nil {
		t.Fatal(err)
	}
	if err := db.AddWatch(ctx, "600000"); err != nil {
		t.Fatal(err)
	}
	codes, err := db.ListWatchCodes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(codes, []string{"000001", "600000"}) {
		t.Fatalf("watchlist = %v, want [000001 600000]", codes)
	}

	if err := db.RemoveWatch(ctx, "000001"); err != nil {
		t.Fatal(err)
	}
	codes, err = db.ListWatchCodes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(codes, []string{"600000"}) {
		t.Fatalf("watchlist after removal = %v, want [600000]", codes)
	}
}
