package main

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"runtime"
	"time"

	"github.com/egoist/mygo"

	"ixuangu/internal/realtime"
	"ixuangu/internal/store"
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

// SubmitSnapshot validates and persists one realtime snapshot.
func (Greeter) SubmitSnapshot(snapshot RealtimeSnapshot) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	quote, err := realtime.NewSnapshot(snapshot.Code, snapshot.Price, snapshot.At)
	if err != nil {
		return fmt.Errorf("invalid snapshot: %w", err)
	}
	db, err := store.OpenSQLite(filepath.Join("data", "ixuangu.db"))
	if err != nil {
		return fmt.Errorf("open store: %w", err)
	}
	defer db.Close()
	if err := db.CreateSchema(ctx); err != nil {
		return fmt.Errorf("create schema: %w", err)
	}
	if err := (realtime.SQLiteSink{DB: db}).Store(ctx, quote); err != nil {
		return fmt.Errorf("submit snapshot: %w", err)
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
			BackgroundColor: "light-dark(#f6f7f9, #0f1115)", // the page's --bg in src/style.css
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
