import { StockSDK, type FullQuote } from "stock-sdk";
import type { RealtimeSnapshot } from "./binding";

export const REFRESH_INTERVAL_MS = 5_000;

export class StockSdkError extends Error {
  constructor(message: string, cause?: unknown) {
    super(message, cause === undefined ? undefined : { cause });
    this.name = "StockSdkError";
  }
}

export type StockSdkLike = {
  quotes: { cn: (codes: string[]) => Promise<FullQuote[]> };
};

export async function fetchRealtimeSnapshot(
  code: string,
  sdk: StockSdkLike = new StockSDK(),
): Promise<RealtimeSnapshot> {
  let quotes: FullQuote[];
  try {
    quotes = await sdk.quotes.cn([code]);
  } catch (error) {
    throw new StockSdkError("实时行情获取失败", error);
  }

  const quote = quotes[0];
  if (!quote) {
    throw new StockSdkError("实时行情返回为空");
  }
  if (quote.timestamp === null) {
    throw new StockSdkError("行情时间不可用");
  }
  return { code: quote.code, price: quote.price, at: new Date(quote.timestamp).toISOString() };
}
