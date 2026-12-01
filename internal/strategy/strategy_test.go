package strategy

import (
	"context"
	"fmt"
	"testing"

	"ixuangu/internal/domain"
)

type fakeStrategy struct {
	signals []domain.Signal
	err     error
}

func (f fakeStrategy) Evaluate(context.Context, Input) ([]domain.Signal, error) {
	return f.signals, f.err
}

func fakeBars(code domain.StockCode) []domain.Bar {
	return []domain.Bar{{Code: code, Date: "2026-12-01", Open: 10, High: 11, Low: 9, Close: 10.5, Volume: 100}}
}

func fakeQuote(code domain.StockCode) domain.Quote {
	return domain.Quote{Code: code, Price: 10.5, At: "2026-12-01T02:00:00.000Z"}
}

func registerForTest(t *testing.T, name string, factory func(Params) Strategy) {
	t.Helper()
	Register(name, factory)
	t.Cleanup(func() { delete(factories, name) })
}

func TestStrategyContractReturnsStructuredSignals(t *testing.T) {
	code := domain.StockCode("000001")
	signal := domain.Signal{
		Code: code, Name: "测试信号", Strategy: "fake", At: fakeQuote(code).At, Strength: 0.8,
	}

	got, err := (fakeStrategy{signals: []domain.Signal{signal}}).Evaluate(context.Background(), Input{
		Bars: fakeBars(code), Quote: fakeQuote(code), Params: Params{Window: 3, Threshold: 0.5},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != signal {
		t.Fatalf("signals = %+v, want one %+v", got, signal)
	}
}

func TestStrategyContractPropagatesErrors(t *testing.T) {
	want := fmt.Errorf("evaluation failed")
	if _, err := (fakeStrategy{err: want}).Evaluate(context.Background(), Input{}); err != want {
		t.Fatalf("error = %v, want %v", err, want)
	}
}

func TestRegistryResolvesRegisteredStrategy(t *testing.T) {
	var got Params
	registerForTest(t, "test-resolve", func(p Params) Strategy {
		got = p
		return fakeStrategy{}
	})

	params := Params{Window: 5, Threshold: 0.25}
	if _, err := Resolve("test-resolve", params); err != nil {
		t.Fatal(err)
	}
	if got != params {
		t.Fatalf("factory params = %+v, want %+v", got, params)
	}
}

func TestStrategiesAreReplaceableThroughRegistry(t *testing.T) {
	code := domain.StockCode("000001")
	for _, name := range []string{"test-first", "test-second"} {
		registerForTest(t, name, func(n string) func(Params) Strategy {
			return func(Params) Strategy {
				return fakeStrategy{signals: []domain.Signal{{Code: code, Strategy: n}}}
			}
		}(name))
	}

	run := func(name string) []domain.Signal {
		strategy, err := Resolve(name, Params{})
		if err != nil {
			t.Fatal(err)
		}
		signals, err := strategy.Evaluate(context.Background(), Input{Bars: fakeBars(code), Quote: fakeQuote(code)})
		if err != nil {
			t.Fatal(err)
		}
		return signals
	}

	first, second := run("test-first"), run("test-second")
	if len(first) != 1 || first[0].Strategy != "test-first" {
		t.Fatalf("first strategy output = %+v", first)
	}
	if len(second) != 1 || second[0].Strategy != "test-second" {
		t.Fatalf("second strategy output = %+v", second)
	}
}

func TestRegistryRejectsUnknownName(t *testing.T) {
	if _, err := Resolve("test-missing", Params{}); err == nil {
		t.Fatal("Resolve succeeded, want unknown name error")
	}
}
