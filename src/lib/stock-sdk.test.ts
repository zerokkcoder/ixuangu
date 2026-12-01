import type { FullQuote, HistoryKline, MinuteTimeline } from "stock-sdk";
import { describe, expect, it, vi } from "vitest";
import {
  fetchDailyBars,
  fetchIntradayPoints,
  fetchMarketSnapshot,
  fetchRealtimeSnapshot,
  fetchTradingCalendar,
  fetchUniverseCodes,
  StockSdkError,
  type DailyBar,
  type IntradayPoint,
  type MarketQuote,
  type StockSdkLike,
} from "./stock-sdk";

function quote(overrides: Partial<FullQuote> = {}): FullQuote {
  return {
    code: "000001",
    name: "平安银行",
    price: 10.5,
    prevClose: 10,
    timestamp: Date.parse("2026-12-01T02:00:00.000Z"),
    changePercent: 5,
    amount: 1000,
    turnoverRate: 1.2,
    amplitude: 2.3,
    volumeRatio: 1.5,
    ...overrides,
  } as FullQuote;
}

function kline(overrides: Partial<HistoryKline> = {}): HistoryKline {
  return {
    code: "000001",
    date: "2026-01-05",
    timestamp: Date.parse("2026-01-05T00:00:00.000Z"),
    open: 10.1,
    close: 10.4,
    high: 10.5,
    low: 10,
    volume: 1000,
    amount: 10400,
    changePercent: 4,
    turnoverRate: 1.2,
    ...overrides,
  } as HistoryKline;
}

function minute(overrides: Partial<MinuteTimeline> = {}): MinuteTimeline {
  return {
    time: "2026-01-02 09:30",
    timestamp: Date.parse("2026-01-02T01:30:00.000Z"),
    open: 10.1,
    close: 10.2,
    high: 10.3,
    low: 10,
    volume: 100,
    amount: 1010,
    avgPrice: 10.1,
    ...overrides,
  } as MinuteTimeline;
}

function sdkReturning(quotes: FullQuote[] = [], minutes: MinuteTimeline[] = []): StockSdkLike {
  return {
    quotes: { cn: vi.fn(async () => quotes) },
    codes: { cn: vi.fn(async () => ["000001", "600000"]) },
    reference: { tradingCalendar: vi.fn(async () => ["2026-01-02", "2026-01-05"]) },
    batch: { cn: vi.fn(async () => quotes) },
    kline: {
      cn: vi.fn(async () => [] as HistoryKline[]),
      cnMinute: vi.fn(async () => minutes),
    },
  };
}

describe("stock-sdk adapter", () => {
  it("maps a realtime quote to the generated snapshot contract", async () => {
    const sdk = sdkReturning([quote()]);

    const snapshot = await fetchRealtimeSnapshot("000001", sdk);

    expect(snapshot).toEqual({ code: "000001", price: 10.5, at: "2026-12-01T02:00:00.000Z" });
    expect(sdk.quotes?.cn).toHaveBeenCalledWith(["000001"]);
  });

  it("rejects a quote whose timestamp cannot be parsed", async () => {
    const sdk = sdkReturning([quote({ timestamp: null })]);

    await expect(fetchRealtimeSnapshot("000001", sdk)).rejects.toBeInstanceOf(StockSdkError);
  });

  it("rejects an empty result", async () => {
    const sdk = sdkReturning([]);

    await expect(fetchRealtimeSnapshot("000001", sdk)).rejects.toBeInstanceOf(StockSdkError);
  });

  it("normalises SDK failures into StockSdkError", async () => {
    const sdk: StockSdkLike = {
      quotes: {
        cn: vi.fn(async () => {
          throw new Error("network down");
        }),
      },
    };

    await expect(fetchRealtimeSnapshot("000001", sdk)).rejects.toMatchObject({ message: "实时行情获取失败" });
  });

  it("collects the simple A-share universe", async () => {
    const sdk = sdkReturning();

    const codes = await fetchUniverseCodes(sdk);

    expect(codes).toEqual(["000001", "600000"]);
    expect(sdk.codes?.cn).toHaveBeenCalledWith({ simple: true });
  });

  it("collects the trading calendar", async () => {
    const sdk = sdkReturning();

    const dates = await fetchTradingCalendar(sdk);

    expect(dates).toEqual(["2026-01-02", "2026-01-05"]);
    expect(sdk.reference?.tradingCalendar).toHaveBeenCalled();
  });

  it("maps a market snapshot into the dashboard shape", async () => {
    const sdk = sdkReturning([quote()]);

    const quotes: MarketQuote[] = await fetchMarketSnapshot(sdk);

    expect(quotes[0]).toEqual({
      code: "000001",
      name: "平安银行",
      price: 10.5,
      prevClose: 10,
      changePercent: 5,
      amount: 1000,
      turnoverRate: 1.2,
      amplitude: 2.3,
      volumeRatio: 1.5,
      at: "2026-12-01T02:00:00.000Z",
      sourceAt: expect.any(String),
    });
    expect(sdk.batch?.cn).toHaveBeenCalled();
  });

  it("rejects a market snapshot row without a quote time", async () => {
    const sdk = sdkReturning([quote({ timestamp: null })]);

    await expect(fetchMarketSnapshot(sdk)).rejects.toBeInstanceOf(StockSdkError);
  });

  it("maps daily bars into the dashboard shape", async () => {
    const sdk = sdkReturning();
    sdk.kline = {
      cn: vi.fn(async () => [kline()]),
      cnMinute: vi.fn(async () => [] as MinuteTimeline[]),
    };

    const bars: DailyBar[] = await fetchDailyBars("000001", "2026-01-01", "2026-01-31", sdk);

    expect(bars).toHaveLength(1);
    expect(bars[0]).toEqual({
      code: "000001",
      date: "2026-01-05",
      open: 10.1,
      high: 10.5,
      low: 10,
      close: 10.4,
      volume: 1000,
      amount: 10400,
      preClose: 10,
      changePct: 4,
      turnover: 1.2,
      sourceAt: expect.any(String),
    });
    expect(sdk.kline?.cn).toHaveBeenCalledWith("000001", {
      period: "daily",
      adjust: "qfq",
      startDate: "20260101",
      endDate: "20260131",
    });
  });

  it("maps intraday points into the dashboard shape", async () => {
    const sdk = sdkReturning([], [minute()]);

    const points: IntradayPoint[] = await fetchIntradayPoints("000001", "2026-01-02", sdk);

    expect(points).toHaveLength(1);
    expect(points[0]).toEqual({
      code: "000001",
      at: "2026-01-02 09:30",
      open: 10.1,
      high: 10.3,
      low: 10,
      close: 10.2,
      volume: 100,
      amount: 1010,
      prevClose: 0,
      changePct: 0,
      sourceAt: expect.any(String),
    });
    expect(sdk.kline?.cnMinute).toHaveBeenCalledWith("000001", {
      period: "1",
      adjust: "",
      startDate: "2026-01-02",
      endDate: "2026-01-02",
    });
  });

  it("rejects daily rows with missing OHLC", async () => {
    const sdk = sdkReturning();
    sdk.kline = {
      cn: vi.fn(async () => [kline({ high: null })]),
      cnMinute: vi.fn(async () => [] as MinuteTimeline[]),
    };

    await expect(fetchDailyBars("000001", "2026-01-01", "2026-01-31", sdk)).rejects.toBeInstanceOf(StockSdkError);
  });

  it("rejects intraday rows with missing OHLC", async () => {
    const sdk = sdkReturning([], [minute({ high: null })]);

    await expect(fetchIntradayPoints("000001", "2026-01-02", sdk)).rejects.toBeInstanceOf(StockSdkError);
  });
});
