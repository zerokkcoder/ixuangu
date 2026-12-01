package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"path/filepath"
	"runtime"
	"time"

	"github.com/egoist/mygo"

	"ixuangu/internal/domain"
	"ixuangu/internal/realtime"
	"ixuangu/internal/store"
	"ixuangu/internal/store/barstore"
)

// Greeter is callable from the frontend: `mygo generate` turns its methods
// into typed TypeScript functions in src/mygo.ts.
type Greeter struct{}

// Greet returns a greeting for name.
func (Greeter) Greet(name string) string {
	if name == "" {
		name = "stranger"
	}
	return "Hello, " + name + "! This message comes from Go."
}

// SystemInfo describes the machine the app runs on.
type SystemInfo struct {
	OS        string `json:"os"`
	Arch      string `json:"arch"`
	GoVersion string `json:"goVersion"`
}

// Info returns information about the system.
func (Greeter) Info() SystemInfo {
	return SystemInfo{OS: runtime.GOOS, Arch: runtime.GOARCH, GoVersion: runtime.Version()}
}

// Ping is a minimal binding for the frontend to verify the Go bridge.
func (Greeter) Ping() string { return "pong" }

// RealtimeSnapshot is the generated TypeScript contract for one realtime quote.
type RealtimeSnapshot struct {
	Code  string  `json:"code"`
	Price float64 `json:"price"`
	At    string  `json:"at"`
}

func openStore(ctx context.Context) (*store.SQLite, error) {
	db, err := store.OpenSQLite(filepath.Join("data", "ixuangu.db"))
	if err != nil {
		return nil, fmt.Errorf("open store: %w", err)
	}
	if err := db.CreateSchema(ctx); err != nil {
		if closeErr := db.Close(); closeErr != nil {
			return nil, fmt.Errorf("create schema: %w (close store: %v)", err, closeErr)
		}
		return nil, fmt.Errorf("create schema: %w", err)
	}
	return db, nil
}

func withStore(fn func(context.Context, *store.SQLite) error) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	db, err := openStore(ctx)
	if err != nil {
		return err
	}
	defer db.Close()
	return fn(ctx, db)
}

func withStoreResult[T any](fn func(context.Context, *store.SQLite) (T, error)) (T, error) {
	var zero T
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	db, err := openStore(ctx)
	if err != nil {
		return zero, err
	}
	defer db.Close()
	return fn(ctx, db)
}

// SubmitSnapshot validates and persists one realtime snapshot.
func (Greeter) SubmitSnapshot(snapshot RealtimeSnapshot) error {
	quote, err := realtime.NewSnapshot(snapshot.Code, snapshot.Price, snapshot.At)
	if err != nil {
		return fmt.Errorf("invalid snapshot: %w", err)
	}
	return withStore(func(ctx context.Context, db *store.SQLite) error {
		if err := (realtime.SQLiteSink{DB: db}).Store(ctx, quote); err != nil {
			return fmt.Errorf("submit snapshot: %w", err)
		}
		return nil
	})
}

// AddWatch adds one code to the watchlist.
func (Greeter) AddWatch(code string) error {
	stockCode, err := domain.ParseStockCode(code)
	if err != nil {
		return fmt.Errorf("invalid stock code: %w", err)
	}
	return withStore(func(ctx context.Context, db *store.SQLite) error {
		if err := db.AddWatch(ctx, string(stockCode)); err != nil {
			return fmt.Errorf("add watch: %w", err)
		}
		return nil
	})
}

// RemoveWatch removes one code from the watchlist.
func (Greeter) RemoveWatch(code string) error {
	stockCode, err := domain.ParseStockCode(code)
	if err != nil {
		return fmt.Errorf("invalid stock code: %w", err)
	}
	return withStore(func(ctx context.Context, db *store.SQLite) error {
		if err := db.RemoveWatch(ctx, string(stockCode)); err != nil {
			return fmt.Errorf("remove watch: %w", err)
		}
		return nil
	})
}

// ListWatch returns the watchlist codes.
func (Greeter) ListWatch() ([]string, error) {
	return withStoreResult(func(ctx context.Context, db *store.SQLite) ([]string, error) {
		codes, err := db.ListWatchCodes(ctx)
		if err != nil {
			return nil, fmt.Errorf("list watchlist: %w", err)
		}
		return codes, nil
	})
}

// BarDTO is the generated TypeScript contract for one historical bar.
type BarDTO struct {
	Code   string  `json:"code"`
	Date   string  `json:"date"`
	Open   float64 `json:"open"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Close  float64 `json:"close"`
	Volume int64   `json:"volume"`
}

// GetBars returns historical bars inside an inclusive date range.
func (Greeter) GetBars(code, start, end string) ([]BarDTO, error) {
	stockCode, err := domain.ParseStockCode(code)
	if err != nil {
		return nil, fmt.Errorf("invalid stock code: %w", err)
	}
	bars, err := barstore.ReadRange("data", stockCode, start, end)
	if err != nil {
		return nil, fmt.Errorf("get bars: %w", err)
	}
	result := make([]BarDTO, 0, len(bars))
	for _, bar := range bars {
		result = append(result, BarDTO{
			Code: string(bar.Code), Date: bar.Date, Open: bar.Open, High: bar.High,
			Low: bar.Low, Close: bar.Close, Volume: bar.Volume,
		})
	}
	return result, nil
}

// TradingDayDTO is the generated TypeScript contract for one calendar row.
type TradingDayDTO struct {
	Date      string `json:"date"`
	IsTrading bool   `json:"isTrading"`
	SourceAt  string `json:"sourceAt"`
}

// WatermarkDTO is the generated TypeScript contract for one watermark row.
type WatermarkDTO struct {
	Code      string `json:"code"`
	Period    string `json:"period"`
	LastDate  string `json:"lastDate"`
	SourceAt  string `json:"sourceAt"`
	UpdatedAt string `json:"updatedAt"`
}

// EngineTaskDTO is the generated TypeScript contract for one engine task.
type EngineTaskDTO struct {
	Code      string `json:"code"`
	Period    string `json:"period"`
	Status    string `json:"status"`
	Detail    string `json:"detail"`
	UpdatedAt string `json:"updatedAt"`
}

// QualityAlertDTO is the generated TypeScript contract for one quality alert.
type QualityAlertDTO struct {
	Code   string `json:"code"`
	Period string `json:"period"`
	Kind   string `json:"kind"`
	Detail string `json:"detail"`
	At     string `json:"at"`
}

// EngineStatusDTO is the read model behind the dashboard data-status panel.
type EngineStatusDTO struct {
	GeneratedAt   string            `json:"generatedAt"`
	TradingDay    TradingDayDTO     `json:"tradingDay"`
	Watermarks    []WatermarkDTO    `json:"watermarks"`
	FailedTasks   []EngineTaskDTO   `json:"failedTasks"`
	Alerts        []QualityAlertDTO `json:"alerts"`
	BarRows       int               `json:"barRows"`
	UniverseCount int               `json:"universeCount"`
}

// DashboardSnapshotDTO is the minimal dashboard read model.
type DashboardSnapshotDTO struct {
	GeneratedAt  string          `json:"generatedAt"`
	Status       EngineStatusDTO `json:"status"`
	Watchlist    []string        `json:"watchlist"`
	SnapshotRows int             `json:"snapshotRows"`
	SignalRows   int             `json:"signalRows"`
}

// IntradayPointDTO is the generated TypeScript contract for one raw-price point.
type IntradayPointDTO struct {
	Code      string  `json:"code"`
	At        string  `json:"at"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Close     float64 `json:"close"`
	Volume    int64   `json:"volume"`
	Amount    float64 `json:"amount"`
	PrevClose float64 `json:"prevClose"`
	ChangePct float64 `json:"changePct"`
	SourceAt  string  `json:"sourceAt"`
}

// SubmitIntradayRequest is the payload for one code/date intraday shard.
type SubmitIntradayRequest struct {
	Code   string             `json:"code"`
	Date   string             `json:"date"`
	Points []IntradayPointDTO `json:"points"`
}

// SignalDTO is the generated TypeScript contract for one strategy signal.
type SignalDTO struct {
	Code     string  `json:"code"`
	Name     string  `json:"name"`
	Strategy string  `json:"strategy"`
	At       string  `json:"at"`
	Strength float64 `json:"strength"`
}

// ListSignals returns all stored strategy signals.
func (Greeter) ListSignals() ([]SignalDTO, error) {
	return withStoreResult(func(ctx context.Context, db *store.SQLite) ([]SignalDTO, error) {
		signals, err := db.StrategySignals(ctx)
		if err != nil {
			return nil, fmt.Errorf("list signals: %w", err)
		}
		result := make([]SignalDTO, 0, len(signals))
		for _, signal := range signals {
			result = append(result, SignalDTO{
				Code: string(signal.Code), Name: signal.Name, Strategy: signal.Strategy,
				At: signal.At, Strength: signal.Strength,
			})
		}
		return result, nil
	})
}

// GetEngineStatus returns the minimal dashboard data-status read model.
func (Greeter) GetEngineStatus() (EngineStatusDTO, error) {
	return withStoreResult(engineStatus)
}

// GetDashboardSnapshot returns the minimal dashboard snapshot read model.
func (Greeter) GetDashboardSnapshot() (DashboardSnapshotDTO, error) {
	return withStoreResult(dashboardSnapshot)
}

// SubmitIntradayBatch validates and persists one code/date intraday shard.
func (Greeter) SubmitIntradayBatch(request SubmitIntradayRequest) error {
	return withStore(func(ctx context.Context, db *store.SQLite) error {
		return submitIntradayBatch(ctx, db, "data", request)
	})
}

func tradingDayDTO(ctx context.Context, db *store.SQLite, date string) (TradingDayDTO, error) {
	day, err := db.TradingDay(ctx, date)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return TradingDayDTO{}, fmt.Errorf("query trading day: %w", err)
	}
	return TradingDayDTO{Date: date, IsTrading: day.IsTrading, SourceAt: day.SourceAt}, nil
}

func engineStatus(ctx context.Context, db *store.SQLite) (EngineStatusDTO, error) {
	today := time.Now().Format("2006-01-02")
	day, err := tradingDayDTO(ctx, db, today)
	if err != nil {
		return EngineStatusDTO{}, err
	}
	watermarks, err := db.Watermarks(ctx)
	if err != nil {
		return EngineStatusDTO{}, fmt.Errorf("list watermarks: %w", err)
	}
	tasks, err := db.Tasks(ctx)
	if err != nil {
		return EngineStatusDTO{}, fmt.Errorf("list engine tasks: %w", err)
	}
	alerts, err := db.QualityAlerts(ctx)
	if err != nil {
		return EngineStatusDTO{}, fmt.Errorf("list quality alerts: %w", err)
	}
	barRows, err := db.BarIndexRows(ctx)
	if err != nil {
		return EngineStatusDTO{}, fmt.Errorf("count bar rows: %w", err)
	}
	codes, err := db.InstrumentCodes(ctx)
	if err != nil {
		return EngineStatusDTO{}, fmt.Errorf("count universe: %w", err)
	}

	var failed []EngineTaskDTO
	for _, task := range tasks {
		if task.Status != domain.TaskFailed {
			continue
		}
		failed = append(failed, EngineTaskDTO{
			Code: string(task.Code), Period: string(task.Period), Status: string(task.Status),
			Detail: task.Detail, UpdatedAt: task.UpdatedAt,
		})
	}
	status := EngineStatusDTO{
		GeneratedAt:   time.Now().UTC().Format(time.RFC3339Nano),
		TradingDay:    day,
		Watermarks:    make([]WatermarkDTO, 0, len(watermarks)),
		FailedTasks:   failed,
		Alerts:        make([]QualityAlertDTO, 0, len(alerts)),
		BarRows:       barRows,
		UniverseCount: len(codes),
	}
	for _, mark := range watermarks {
		status.Watermarks = append(status.Watermarks, WatermarkDTO{
			Code: string(mark.Code), Period: string(mark.Period), LastDate: mark.LastDate,
			SourceAt: mark.SourceAt, UpdatedAt: mark.UpdatedAt,
		})
	}
	for _, alert := range alerts {
		status.Alerts = append(status.Alerts, QualityAlertDTO{
			Code: string(alert.Code), Period: string(alert.Period), Kind: alert.Kind,
			Detail: alert.Detail, At: alert.At,
		})
	}
	return status, nil
}

func dashboardSnapshot(ctx context.Context, db *store.SQLite) (DashboardSnapshotDTO, error) {
	status, err := engineStatus(ctx, db)
	if err != nil {
		return DashboardSnapshotDTO{}, err
	}
	watchlist, err := db.ListWatchCodes(ctx)
	if err != nil {
		return DashboardSnapshotDTO{}, fmt.Errorf("list watchlist: %w", err)
	}
	snapshots, err := db.RealtimeSnapshotRows(ctx)
	if err != nil {
		return DashboardSnapshotDTO{}, fmt.Errorf("count snapshots: %w", err)
	}
	signals, err := db.StrategySignalRows(ctx)
	if err != nil {
		return DashboardSnapshotDTO{}, fmt.Errorf("count signals: %w", err)
	}
	return DashboardSnapshotDTO{
		GeneratedAt:  time.Now().UTC().Format(time.RFC3339Nano),
		Status:       status,
		Watchlist:    watchlist,
		SnapshotRows: snapshots,
		SignalRows:   signals,
	}, nil
}

func submitIntradayBatch(ctx context.Context, db *store.SQLite, dataDir string, request SubmitIntradayRequest) error {
	code, err := domain.ParseStockCode(request.Code)
	if err != nil {
		return fmt.Errorf("invalid stock code: %w", err)
	}
	if _, err := domain.ParseDate(request.Date); err != nil {
		return fmt.Errorf("invalid intraday date: %w", err)
	}
	points := make([]domain.IntradayPoint, 0, len(request.Points))
	for _, point := range request.Points {
		domainPoint := domain.IntradayPoint{
			Code: code, At: point.At, Open: point.Open, High: point.High,
			Low: point.Low, Close: point.Close, Volume: point.Volume, Amount: point.Amount,
			PrevClose: point.PrevClose, ChangePct: point.ChangePct, SourceAt: point.SourceAt,
		}
		if err := domainPoint.ValidateForDate(request.Date); err != nil {
			return err
		}
		points = append(points, domainPoint)
	}
	if err := store.WriteIntradayPoints(barstore.IntradayDayPath(dataDir, code, request.Date), points); err != nil {
		if taskErr := db.RecordTask(ctx, domain.EngineTask{
			Code: code, Period: domain.PeriodIntraday, Status: domain.TaskFailed, Detail: err.Error(),
		}); taskErr != nil {
			return fmt.Errorf("submit intraday batch: %w (record task: %v)", err, taskErr)
		}
		return fmt.Errorf("submit intraday batch: %w", err)
	}
	sourceAt := request.Date
	for _, point := range request.Points {
		if point.SourceAt > sourceAt {
			sourceAt = point.SourceAt
		}
	}
	if err := db.UpsertWatermark(ctx, request.Code, domain.PeriodIntraday, request.Date, sourceAt); err != nil {
		return fmt.Errorf("advance intraday watermark: %w", err)
	}
	if err := db.RecordTask(ctx, domain.EngineTask{
		Code: code, Period: domain.PeriodIntraday, Status: domain.TaskDone,
	}); err != nil {
		return fmt.Errorf("record intraday task: %w", err)
	}
	return nil
}

// Tick is sent to the page every second.
var Tick = mygo.NewEvent[time.Time]("tick")

func main() {
	mygo.Bind(Greeter{})

	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:           "ixuangu",
			Width:           960,
			Height:          640,
			MinWidth:        480,
			MinHeight:       360,
			BackgroundColor: "#0a0c10", // the page's --bg in src/style.css
			FullScreen:      true,
			// Opens where the user left it last time.
			StateKey: "main",
			// The frontend: devUrl during `mygo dev`, frontendDist
			// embedded by `mygo build` otherwise (see mygo.json).
			URL: "/",
		})
		go func() {
			for t := range time.Tick(time.Second) {
				if Tick.Emit(win, t) != nil {
					return // the window was closed
				}
			}
		}()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
