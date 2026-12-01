package main

import (
	"context"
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
