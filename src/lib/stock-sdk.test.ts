import type { FullQuote } from "stock-sdk";
import { describe, expect, it, vi } from "vitest";
import { fetchRealtimeSnapshot, StockSdkError, type StockSdkLike } from "./stock-sdk";

function quote(overrides: Partial<FullQuote> = {}): FullQuote {
  return {
    code: "000001",
    price: 10.5,
    timestamp: Date.parse("2026-12-01T02:00:00.000Z"),
    ...overrides,
  } as FullQuote;
}

function sdkReturning(quotes: FullQuote[]): StockSdkLike {
  return { quotes: { cn: vi.fn(async () => quotes) } };
}

describe("stock-sdk adapter", () => {
  it("maps a realtime quote to the generated snapshot contract", async () => {
    const sdk = sdkReturning([quote()]);

    const snapshot = await fetchRealtimeSnapshot("000001", sdk);

    expect(snapshot).toEqual({ code: "000001", price: 10.5, at: "2026-12-01T02:00:00.000Z" });
    expect(sdk.quotes.cn).toHaveBeenCalledWith(["000001"]);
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
});
