// Package engine runs the calendar-aware daily and intraday ingestion pipeline.
package engine

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"sort"
	"time"

	"ixuangu/internal/domain"
	"ixuangu/internal/store"
	"ixuangu/internal/store/barstore"
)

// WriteDailyBars merges one calendar-checked daily batch into the year shards,
// advances the watermark and records the task outcome.
func WriteDailyBars(ctx context.Context, db *store.SQLite, dataDir string, code domain.StockCode, bars []domain.Bar) error {
	if len(bars) == 0 {
		return nil
	}
	for _, bar := range bars {
		bar.Code = code
		if _, err := domain.ParseDate(bar.Date); err != nil {
			return recordFailure(ctx, db, code, domain.PeriodDaily, "bad_date", err)
		}
		if err := requireTradingDay(ctx, db, bar.Date); err != nil {
			return recordFailure(ctx, db, code, domain.PeriodDaily, "calendar", err)
		}
	}
	if err := writeDailyShards(ctx, db, dataDir, code, bars); err != nil {
		return recordFailure(ctx, db, code, domain.PeriodDaily, "write", err)
	}
	sourceAt := latestSourceAt(bars)
	lastDate := latestDate(bars)
	if err := db.UpsertWatermark(ctx, string(code), domain.PeriodDaily, lastDate, sourceAt); err != nil {
		return fmt.Errorf("advance daily watermark: %w", err)
	}
	if err := db.RecordTask(ctx, domain.EngineTask{Code: code, Period: domain.PeriodDaily, Status: domain.TaskDone}); err != nil {
		return fmt.Errorf("record daily task: %w", err)
	}
	return nil
}

// WriteIntradayDay stores one calendar-checked intraday shard and advances the watermark.
func WriteIntradayDay(ctx context.Context, db *store.SQLite, dataDir string, code domain.StockCode, date string, points []domain.IntradayPoint) error {
	if _, err := domain.ParseDate(date); err != nil {
		return recordFailure(ctx, db, code, domain.PeriodIntraday, "bad_date", err)
	}
	if len(points) == 0 {
		return nil
	}
	if err := requireTradingDay(ctx, db, date); err != nil {
		return recordFailure(ctx, db, code, domain.PeriodIntraday, "calendar", err)
	}
	converted := make([]domain.IntradayPoint, 0, len(points))
	for _, point := range points {
		point.Code = code
		if err := point.ValidateForDate(date); err != nil {
			return recordFailure(ctx, db, code, domain.PeriodIntraday, "bad_point", err)
		}
		converted = append(converted, point)
	}
	existing, err := existingIntradayPoints(dataDir, code, date)
	if err != nil {
		return recordFailure(ctx, db, code, domain.PeriodIntraday, "write", err)
	}
	if err := store.WriteIntradayPoints(barstore.IntradayDayPath(dataDir, code, date), append(existing, converted...)); err != nil {
		return recordFailure(ctx, db, code, domain.PeriodIntraday, "write", err)
	}
	sourceAt := latestPointSourceAt(points)
	if err := db.UpsertWatermark(ctx, string(code), domain.PeriodIntraday, date, sourceAt); err != nil {
		return fmt.Errorf("advance intraday watermark: %w", err)
	}
	if err := db.RecordTask(ctx, domain.EngineTask{Code: code, Period: domain.PeriodIntraday, Status: domain.TaskDone}); err != nil {
		return fmt.Errorf("record intraday task: %w", err)
	}
	return nil
}

func writeDailyShards(ctx context.Context, db *store.SQLite, dataDir string, code domain.StockCode, bars []domain.Bar) error {
	byYear := make(map[int][]domain.Bar)
	for _, bar := range bars {
		bar.Code = code
		t, err := domain.ParseDate(bar.Date)
		if err != nil {
			return err
		}
		byYear[t.Year()] = append(byYear[t.Year()], bar)
	}
	years := make([]int, 0, len(byYear))
	for year := range byYear {
		years = append(years, year)
	}
	sort.Ints(years)
	for _, year := range years {
		existing, err := barstore.ReadYear(dataDir, code, year)
		if err != nil {
			return fmt.Errorf("read daily shard %d: %w", year, err)
		}
		merged := append(existing, byYear[year]...)
		if err := barstore.ReplaceYear(ctx, db, dataDir, code, year, merged); err != nil {
			return fmt.Errorf("write daily shard %d: %w", year, err)
		}
	}
	return nil
}

func requireTradingDay(ctx context.Context, db *store.SQLite, date string) error {
	day, err := db.TradingDay(ctx, date)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("trading calendar missing %s", date)
	}
	if err != nil {
		return fmt.Errorf("query trading day %s: %w", date, err)
	}
	if !day.IsTrading {
		return fmt.Errorf("%s is not a trading day", date)
	}
	return nil
}

func recordFailure(ctx context.Context, db *store.SQLite, code domain.StockCode, period domain.Period, kind string, err error) error {
	detail := err.Error()
	if taskErr := db.RecordTask(ctx, domain.EngineTask{
		Code: code, Period: period, Status: domain.TaskFailed, Detail: detail,
	}); taskErr != nil {
		return fmt.Errorf("%w (record task: %v)", err, taskErr)
	}
	if alertErr := db.RecordQualityAlert(ctx, domain.QualityAlert{
		Code: code, Period: period, Kind: kind, Detail: detail, At: nowISO(),
	}); alertErr != nil {
		return fmt.Errorf("%w (record quality alert: %v)", err, alertErr)
	}
	return err
}

func nowISO() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func latestDate(bars []domain.Bar) string {
	latest := ""
	for _, bar := range bars {
		if bar.Date > latest {
			latest = bar.Date
		}
	}
	return latest
}

func latestSourceAt(bars []domain.Bar) string {
	latest := ""
	for _, bar := range bars {
		if bar.SourceAt > latest {
			latest = bar.SourceAt
		}
	}
	return latest
}

func latestPointSourceAt(points []domain.IntradayPoint) string {
	latest := ""
	for _, point := range points {
		if point.SourceAt > latest {
			latest = point.SourceAt
		}
	}
	return latest
}

func existingIntradayPoints(dataDir string, code domain.StockCode, date string) ([]domain.IntradayPoint, error) {
	path := barstore.IntradayDayPath(dataDir, code, date)
	if _, err := os.Stat(path); err != nil && os.IsNotExist(err) {
		return nil, nil
	}
	return store.ReadIntradayPoints(path)
}
