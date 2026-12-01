package main

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"

	"ixuangu/internal/domain"
	"ixuangu/internal/history"
	"ixuangu/internal/store"
	"ixuangu/internal/store/barstore"
)

// Run fetches bars and replaces the shards covering the requested range.
func Run(ctx context.Context, source history.HistorySource, dataDir, code, start, end string) (int, error) {
	stockCode, err := domain.ParseStockCode(code)
	if err != nil {
		return 0, fmt.Errorf("invalid stock code: %w", err)
	}
	from, to, err := domain.ValidateDateRange(start, end)
	if err != nil {
		return 0, fmt.Errorf("invalid date range: %w", err)
	}

	bars, err := source.FetchBars(ctx, stockCode, from, to)
	if err != nil {
		return 0, fmt.Errorf("fetch history: %w", err)
	}

	db, err := store.OpenSQLite(filepath.Join(dataDir, "ixuangu.db"))
	if err != nil {
		return 0, fmt.Errorf("open store: %w", err)
	}
	defer db.Close()
	if err := db.CreateSchema(ctx); err != nil {
		return 0, fmt.Errorf("create schema: %w", err)
	}

	byYear := make(map[int][]domain.Bar)
	for _, b := range bars {
		if b.Date < start || b.Date > end {
			continue
		}
		date, err := domain.ParseDate(b.Date)
		if err != nil {
			return 0, fmt.Errorf("invalid bar date %q: %w", b.Date, err)
		}
		byYear[date.Year()] = append(byYear[date.Year()], b)
	}

	total := 0
	for _, year := range barstore.Years(from, to) {
		yearBars := byYear[year]
		if len(yearBars) == 0 {
			if err := barstore.DeleteYear(ctx, db, dataDir, stockCode, year); err != nil {
				return total, err
			}
			continue
		}
		sort.Slice(yearBars, func(i, j int) bool { return yearBars[i].Date < yearBars[j].Date })
		if err := barstore.ReplaceYear(ctx, db, dataDir, stockCode, year, yearBars); err != nil {
			return total, err
		}
		total += len(yearBars)
	}
	return total, nil
}
