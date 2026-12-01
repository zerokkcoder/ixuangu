import { describe, expect, it, vi } from "vitest";
import { catchUpDaily, pollIntraday, syncTradingCalendar } from "./engine";
import type { TradingDayDTO } from "./binding";
import type { StockSdkLike } from "./stock-sdk";

function sdkWithCalendar(dates: string[]): StockSdkLike {
  return {
    reference: { tradingCalendar: vi.fn(async () => dates) },
    kline: {
      cn: vi.fn(async () => []),
      cnMinute: vi.fn(async () => []),
    },
  } as unknown as StockSdkLike;
}

function sink() {
  const ok = () => Promise.resolve({ ok: true as const, value: undefined });
  return {
    submitTradingCalendar: vi.fn(async (_days: TradingDayDTO[]) => ok()),
    submitDailyBars: vi.fn(async (_request: { code: string; bars: never[] }) => ok()),
    submitIntradayBatch: vi.fn(async (_request: { code: string; date: string; points: never[] }) => ok()),
  };
}

describe("engine orchestration", () => {
  it("syncs the trading calendar before writing", async () => {
    const sdk = sdkWithCalendar(["2026-01-02"]);
    const sinkValue = sink();

    await syncTradingCalendar(sdk, sinkValue as never);

    expect(sdk.reference?.tradingCalendar).toHaveBeenCalled();
    expect(sinkValue.submitTradingCalendar).toHaveBeenCalledWith([
      expect.objectContaining({ date: "2026-01-02", isTrading: true }),
    ]);
  });

  it("catches up daily bars after the calendar", async () => {
    const sdk = sdkWithCalendar(["2026-01-02"]);
    const sinkValue = sink();

    await catchUpDaily(["000001"], "2026-01-01", "2026-01-31", sdk, sinkValue as never);

    expect(sdk.kline?.cn).toHaveBeenCalledWith("000001", {
      period: "daily",
      adjust: "qfq",
      startDate: "20260101",
      endDate: "20260131",
    });
    expect(sinkValue.submitDailyBars).toHaveBeenCalledWith({ code: "000001", bars: [] });
  });

  it("polls intraday points for each code", async () => {
    const sdk = sdkWithCalendar([]);
    const sinkValue = sink();

    await pollIntraday(["000001"], "2026-01-02", sdk, sinkValue as never);

    expect(sdk.kline?.cnMinute).toHaveBeenCalledWith("000001", {
      period: "1",
      adjust: "",
      startDate: "2026-01-02",
      endDate: "2026-01-02",
    });
    expect(sinkValue.submitIntradayBatch).toHaveBeenCalledWith({ code: "000001", date: "2026-01-02", points: [] });
  });

  it("surfaces a failed binding result", async () => {
    const sdk = sdkWithCalendar([]);
    const sinkValue = {
      submitTradingCalendar: vi.fn(async () => ({ ok: false, error: { message: "calendar failed" } })),
    };

    await expect(syncTradingCalendar(sdk, sinkValue as never)).rejects.toThrow("calendar failed");
  });
});
