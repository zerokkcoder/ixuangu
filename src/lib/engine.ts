import { binding, type SubmitDailyRequest, type SubmitIntradayRequest, type TradingDayDTO } from "./binding";
import { fetchDailyBars, fetchIntradayPoints, fetchTradingCalendar, StockSDK, type StockSdkLike } from "./stock-sdk";

function unwrap<T>(result: { ok: true; value: T } | { ok: false; error: { message: string } }): T {
  if (!result.ok) throw new Error(result.error.message);
  return result.value;
}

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
