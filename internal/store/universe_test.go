package store

import (
	"context"
	"reflect"
	"testing"

	"ixuangu/internal/domain"
)

func TestUniverse(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	stock, err := domain.ParseStockCode("000001")
	if err != nil {
		t.Fatal(err)
	}
	index, err := domain.ParseStockCode("000300")
	if err != nil {
		t.Fatal(err)
	}
	instruments := []domain.Instrument{
		{Code: stock, Name: "平安银行", Kind: domain.InstrumentStock, SourceAt: "2026-12-01T09:00:00Z"},
		{Code: index, Name: "上证指数", Kind: domain.InstrumentIndex, SourceAt: "2026-12-01T09:00:00Z"},
	}
	if err := db.UpsertInstruments(ctx, instruments); err != nil {
		t.Fatal(err)
	}
	got, err := db.Instrument(ctx, "000001")
	if err != nil {
		t.Fatal(err)
	}
	if got != instruments[0] {
		t.Fatalf("instrument = %+v, want %+v", got, instruments[0])
	}
	codes, err := db.InstrumentCodes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(codes, []string{"000001", "000300"}) {
		t.Fatalf("instrument codes = %v, want [000001 000300]", codes)
	}
}

func TestUpsertInstrumentsRejectsBadRows(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	good, _ := domain.ParseStockCode("000001")
	if err := db.UpsertInstruments(ctx, []domain.Instrument{
		{Code: good, Name: "x", Kind: domain.InstrumentStock, SourceAt: "2026-12-01T09:00:00Z"},
		{Code: good, Name: "x", Kind: domain.InstrumentStock},
	}); err == nil {
		t.Fatal("want error for empty source_at")
	}
	codes, err := db.InstrumentCodes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(codes) != 0 {
		t.Fatalf("bad batch wrote rows: %v", codes)
	}
	if err := db.UpsertInstruments(ctx, []domain.Instrument{{Code: "badcode", Name: "x", Kind: domain.InstrumentStock, SourceAt: "2026-12-01T09:00:00Z"}}); err == nil {
		t.Fatal("want error for invalid code")
	}
}
