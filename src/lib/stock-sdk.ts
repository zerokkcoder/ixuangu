import { StockSDK, type FullQuote, type HistoryKline, type MinuteKline, type MinuteTimeline } from "stock-sdk";

export { StockSDK };
import type { RealtimeSnapshot } from "./binding";

export const REFRESH_INTERVAL_MS = 5_000;

export class StockSdkError extends Error {
  constructor(message: string, cause?: unknown) {
    super(message, cause === undefined ? undefined : { cause });
    this.name = "StockSdkError";
  }
}

/**
 * Narrow seam over stock-sdk so tests can inject partial mocks without
 * depending on the full SDK surface.
 */
export type StockSdkLike = {
  quotes?: { cn: (codes: string[]) => Promise<FullQuote[]> };
  codes?: { cn: (options: { simple: true }) => Promise<string[]> };
  reference?: { tradingCalendar: () => Promise<string[]> };
  batch?: { cn: () => Promise<FullQuote[]> };
  kline?: {
    cn: (code: string, options: { period: "daily"; adjust: "qfq"; startDate: string; endDate: string }) => Promise<HistoryKline[]>;
    cnMinute: (code: string, options: { period: "1"; adjust: ""; startDate: string; endDate: string }) => Promise<MinuteTimeline[] | MinuteKline[]>;
  };
};

export interface DailyBar {
  code: string;
  date: string;
  open: number;
  high: number;
  low: number;
  close: number;
  volume: number;
  amount: number;
  preClose: number;
  changePct: number;
  turnover: number;
  sourceAt: string;
}

export interface IntradayPoint {
  code: string;
  at: string;
  open: number;
  high: number;
  low: number;
  close: number;
  volume: number;
  amount: number;
  prevClose: number;
  changePct: number;
  sourceAt: string;
}

export interface MarketQuote {
  code: string;
  name: string;
  price: number;
  prevClose: number;
  changePercent: number;
  amount: number;
  turnoverRate: number | null;
  amplitude: number | null;
  volumeRatio: number | null;
  at: string;
  sourceAt: string;
}

function nowIso(): string {
  return new Date().toISOString();
}

function compactDate(date: string): string {
  return date.replaceAll("-", "");
}

async function call<T>(message: string, fn: () => Promise<T>): Promise<T> {
  try {
    return await fn();
  } catch (error) {
    throw new StockSdkError(message, error);
  }
}

export async function fetchRealtimeSnapshot(
  code: string,
  sdk: StockSdkLike = new StockSDK(),
): Promise<RealtimeSnapshot> {
  if (!sdk.quotes?.cn) {
    throw new StockSdkError("实时行情接口不可用");
  }
  const quotes = await call("实时行情获取失败", () => sdk.quotes!.cn([code]));

  const quote = quotes[0];
  if (!quote) {
    throw new StockSdkError("实时行情返回为空");
  }
  if (quote.timestamp === null) {
    throw new StockSdkError("行情时间不可用");
  }
  return { code: quote.code, price: quote.price, at: new Date(quote.timestamp).toISOString() };
}

export async function fetchUniverseCodes(sdk: StockSdkLike = new StockSDK()): Promise<string[]> {
  if (!sdk.codes?.cn) {
    throw new StockSdkError("代码列表接口不可用");
  }
  return call("A股代码列表获取失败", () => sdk.codes!.cn({ simple: true }));
}

export async function fetchTradingCalendar(sdk: StockSdkLike = new StockSDK()): Promise<string[]> {
  if (!sdk.reference?.tradingCalendar) {
    throw new StockSdkError("交易日历接口不可用");
  }
  return call("交易日历获取失败", () => sdk.reference!.tradingCalendar());
}

export async function fetchMarketSnapshot(sdk: StockSdkLike = new StockSDK()): Promise<MarketQuote[]> {
  if (!sdk.batch?.cn) {
    throw new StockSdkError("全市场快照接口不可用");
  }
  const quotes = await call("全市场快照获取失败", () => sdk.batch!.cn());
  return quotes.map((quote) => {
    if (quote.timestamp === null) {
      throw new StockSdkError(`全市场快照 ${quote.code} 缺少行情时间`);
    }
    return {
      code: quote.code,
      name: quote.name,
      price: quote.price,
      prevClose: quote.prevClose,
      changePercent: quote.changePercent,
      amount: quote.amount,
      turnoverRate: quote.turnoverRate,
      amplitude: quote.amplitude,
      volumeRatio: quote.volumeRatio,
      at: new Date(quote.timestamp).toISOString(),
      sourceAt: nowIso(),
    };
  });
}

export async function fetchDailyBars(
  code: string,
  start: string,
  end: string,
  sdk: StockSdkLike = new StockSDK(),
): Promise<DailyBar[]> {
  if (!sdk.kline?.cn) {
    throw new StockSdkError("日线接口不可用");
  }
  const bars = await call("日线获取失败", () =>
    sdk.kline!.cn(code, {
      period: "daily",
      adjust: "qfq",
      startDate: compactDate(start),
      endDate: compactDate(end),
    }),
  );
  const result: DailyBar[] = [];
  // shortcut: SDK 没给 prev_close，首日按 changePct 反推，后续用前一日 qfq close；上游补字段时替换。
  for (const bar of bars) {
    if (bar.open === null || bar.high === null || bar.low === null || bar.close === null) {
      throw new StockSdkError(`日线 ${bar.date} 缺少 OHLC`);
    }
    const close = bar.close;
    const changePct = bar.changePercent ?? 0;
    let preClose = 0;
    if (result.length > 0) {
      preClose = result[result.length - 1]!.close;
    } else if (changePct !== 0) {
      preClose = close / (1 + changePct / 100);
    }
    result.push({
      code: bar.code,
      date: bar.date,
      open: bar.open,
      high: bar.high,
      low: bar.low,
      close,
      volume: bar.volume ?? 0,
      amount: bar.amount ?? 0,
      preClose,
      changePct,
      turnover: bar.turnoverRate ?? 0,
      sourceAt: nowIso(),
    });
  }
  return result;
}

export async function fetchIntradayPoints(
  code: string,
  date: string,
  sdk: StockSdkLike = new StockSDK(),
): Promise<IntradayPoint[]> {
  if (!sdk.kline?.cnMinute) {
    throw new StockSdkError("分时接口不可用");
  }
  const points = await call("分时获取失败", () =>
    sdk.kline!.cnMinute(code, {
      period: "1",
      adjust: "",
      startDate: date,
      endDate: date,
    }),
  );
  // shortcut: 1 分钟分时拿不到昨收，prevClose/changePct 先置 0，M4 从日线补齐。
  return points.map((point) => {
    if (point.open === null || point.high === null || point.low === null || point.close === null) {
      throw new StockSdkError(`分时 ${point.time} 缺少 OHLC`);
    }
    return {
      code,
      at: point.time,
      open: point.open,
      high: point.high,
      low: point.low,
      close: point.close,
      volume: point.volume ?? 0,
      amount: point.amount ?? 0,
      prevClose: 0,
      changePct: 0,
      sourceAt: nowIso(),
    };
  });
}
