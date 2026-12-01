import {
  binding,
  type EngineStatusDTO,
  type SubmitDailyRequest,
  type SubmitIntradayRequest,
  type TradingDayDTO,
} from "./binding";
import { fetchDailyBars, fetchIntradayPoints, fetchTradingCalendar, StockSDK, type StockSdkLike } from "./stock-sdk";

function unwrap<T>(result: { ok: true; value: T } | { ok: false; error: { message: string } }): T {
  if (!result.ok) throw new Error(result.error.message);
  return result.value;
}

// shortcut: 上游日历只返回交易日数组，这里按上游语义全部标记为 isTrading: true。
function asCalendar(dates: string[]): TradingDayDTO[] {
  const sourceAt = new Date().toISOString();
  return dates.map((date) => ({ date, isTrading: true, sourceAt }));
}

/** Syncs the trading calendar before any calendar-checked write. */
export async function syncTradingCalendar(sdk: StockSdkLike = new StockSDK(), sink = binding): Promise<void> {
  const dates = await fetchTradingCalendar(sdk);
  unwrap(await sink.submitTradingCalendar(asCalendar(dates)));
}

/** Catches up daily bars for the given codes inside an inclusive range. */
export async function catchUpDaily(
  codes: string[],
  start: string,
  end: string,
  sdk: StockSdkLike = new StockSDK(),
  sink = binding,
): Promise<void> {
  await syncTradingCalendar(sdk, sink);
  for (const code of codes) {
    const bars = await fetchDailyBars(code, start, end, sdk);
    unwrap(await sink.submitDailyBars({ code, bars }));
  }
}

/** Polls intraday points for the given codes on one trading day. */
export async function pollIntraday(
  codes: string[],
  date: string,
  sdk: StockSdkLike = new StockSDK(),
  sink = binding,
): Promise<void> {
  for (const code of codes) {
    const points = await fetchIntradayPoints(code, date, sdk);
    unwrap(await sink.submitIntradayBatch({ code, date, points }));
  }
}

/**
 * Runs one calendar-aware tick: on a trading day it catches up the day's bars
 * and polls intraday data; failed tasks are retried before fresh codes.
 */
export async function runEngineTick(
  codes: string[],
  date: string,
  sdk: StockSdkLike = new StockSDK(),
  sink = binding,
): Promise<void> {
  await syncTradingCalendar(sdk, sink);
  const status = unwrap(await sink.getEngineStatus()) as EngineStatusDTO;
  if (!status.tradingDay.isTrading) {
    return;
  }
  const failed = new Set(status.failedTasks.map((task) => task.code));
  const targets = failed.size > 0 ? codes.filter((code) => failed.has(code)) : codes;
  await catchUpDaily(targets, date, date, sdk, sink);
  await pollIntraday(targets, date, sdk, sink);
}
