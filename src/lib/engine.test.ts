import { describe, expect, it, vi } from "vitest";
import { catchUpDaily, pollIntraday, runEngineTick, syncTradingCalendar } from "./engine";
import type { EngineStatusDTO, TradingDayDTO } from "./binding";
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

function status(isTrading = true, failedTasks: EngineStatusDTO["failedTasks"] = []): EngineStatusDTO {
  return {
    generatedAt: "2026-01-02T10:00:00Z",
    tradingDay: { date: "2026-01-02", isTrading, sourceAt: "2026-01-02T00:00:00Z" },
    watermarks: [],
    failedTasks,
    alerts: [],
    barRows: 0,
    universeCount: 0,
  };
}

function sink(tradingDay: EngineStatusDTO["tradingDay"] = status().tradingDay, failedTasks: EngineStatusDTO["failedTasks"] = []) {
  const ok = () => Promise.resolve({ ok: true as const, value: undefined });
  return {
    submitTradingCalendar: vi.fn(async (_days: TradingDayDTO[]) => ok()),
    getEngineStatus: vi.fn(async () => ({ ok: true as const, value: status(tradingDay.isTrading, failedTasks) })),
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

  it("runs a trading-day tick and skips collection on a closed day", async () => {
    const sdk = sdkWithCalendar(["2026-01-02"]);
    const tradingSink = sink();
    await runEngineTick(["000001"], "2026-01-02", sdk, tradingSink as never);
    expect(tradingSink.submitDailyBars).toHaveBeenCalledWith({ code: "000001", bars: [] });
    expect(tradingSink.submitIntradayBatch).toHaveBeenCalledWith({ code: "000001", date: "2026-01-02", points: [] });

    const closedSink = sink({ date: "2026-01-03", isTrading: false, sourceAt: "2026-01-03T00:00:00Z" });
    await runEngineTick(["000001"], "2026-01-03", sdk, closedSink as never);
    expect(closedSink.submitDailyBars).not.toHaveBeenCalled();
    expect(closedSink.submitIntradayBatch).not.toHaveBeenCalled();
  });

  it("retries only failed codes on a tick", async () => {
    const sdk = sdkWithCalendar(["2026-01-02"]);
    const sinkValue = sink(undefined, [
      { code: "000002", period: "intraday", status: "failed", detail: "network", updatedAt: "2026-01-02T10:00:00Z" },
    ]);

    await runEngineTick(["000001", "000002"], "2026-01-02", sdk, sinkValue as never);

    expect(sinkValue.submitDailyBars).toHaveBeenCalledTimes(1);
    expect(sinkValue.submitIntradayBatch).toHaveBeenCalledTimes(1);
    expect(sinkValue.submitDailyBars).toHaveBeenCalledWith({ code: "000002", bars: [] });
    expect(sinkValue.submitIntradayBatch).toHaveBeenCalledWith({ code: "000002", date: "2026-01-02", points: [] });
  });

  it("surfaces a failed binding result", async () => {
    const sdk = sdkWithCalendar([]);
    const sinkValue = {
      submitTradingCalendar: vi.fn(async () => ({ ok: false, error: { message: "calendar failed" } })),
    };

    await expect(syncTradingCalendar(sdk, sinkValue as never)).rejects.toThrow("calendar failed");
  });
});
