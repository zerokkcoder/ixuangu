// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { binding } from "../lib/binding";
import { useSelectionStore } from "../stores/useSelectionStore";
import { App } from "./App";

vi.mock("../lib/binding", () => ({
  binding: {
    ping: vi.fn(),
    onTick: vi.fn(),
    submitSnapshot: vi.fn(),
    addWatch: vi.fn(),
    removeWatch: vi.fn(),
    listWatch: vi.fn(),
    getBars: vi.fn(),
    listSignals: vi.fn(),
  },
}));

vi.mock("stock-sdk", () => ({
  StockSDK: class {
    quotes = {
      cn: vi.fn(async () => [{ code: "000001", price: 10.5, timestamp: Date.parse("2026-12-01T02:00:00.000Z") }]),
    };
  },
}));

vi.mock("lightweight-charts", () => ({
  CandlestickSeries: {},
  ColorType: { Solid: "solid" },
  createChart: vi.fn(() => ({
    addSeries: vi.fn(() => ({ setData: vi.fn() })),
    timeScale: vi.fn(() => ({ fitContent: vi.fn() })),
    applyOptions: vi.fn(),
    remove: vi.fn(),
  })),
}));

const mockedPing = vi.mocked(binding.ping);

describe("App", () => {
  afterEach(() => cleanup());

  beforeEach(() => {
    useSelectionStore.setState({ selectedCode: "", start: "", end: "" });
    mockedPing.mockReset().mockResolvedValue({ ok: true, value: "pong" });
    vi.mocked(binding.submitSnapshot).mockReset().mockResolvedValue({ ok: true, value: undefined });
    vi.mocked(binding.listWatch).mockReset().mockResolvedValue({ ok: true, value: ["000001"] });
    vi.mocked(binding.getBars).mockReset().mockResolvedValue({ ok: true, value: [] });
    vi.mocked(binding.listSignals).mockReset().mockResolvedValue({ ok: true, value: [] });
    vi.mocked(binding.addWatch).mockReset().mockResolvedValue({ ok: true, value: undefined });
    vi.mocked(binding.removeWatch).mockReset().mockResolvedValue({ ok: true, value: undefined });
  });

  it("shows the Go bridge value on success", async () => {
    render(<App />);
    expect(await screen.findByText("Go bridge: pong")).toBeTruthy();
  });

  it("shows a distinct error state when the bridge fails", async () => {
    mockedPing.mockResolvedValue({ ok: false, error: { message: "bridge down" } });

    render(<App />);

    const alert = await screen.findByRole("alert");
    expect(alert.textContent).toContain("bridge down");
  });

  it("shows all four panels with their empty states", async () => {
    render(<App />);

    expect(await screen.findByText("自选股")).toBeTruthy();
    expect(screen.getByText("历史 K 线")).toBeTruthy();
    expect(screen.getByText("实时行情")).toBeTruthy();
    expect(screen.getByText("策略信号")).toBeTruthy();
    expect(screen.getByRole("button", { name: "选择 000001" })).toBeTruthy();
    expect(screen.getByLabelText("K 线容器")).toBeTruthy();
    expect(screen.getByText("暂无策略信号")).toBeTruthy();
    expect(binding.listWatch).toHaveBeenCalled();
    expect(binding.listSignals).toHaveBeenCalled();
  });

  it("loads bars for the selected code and range", async () => {
    useSelectionStore.setState({ selectedCode: "000001", start: "2026-01-01", end: "2026-01-31" });

    render(<App />);

    await screen.findByText("历史 K 线");
    expect(binding.getBars).toHaveBeenCalledWith("000001", "2026-01-01", "2026-01-31");
  });

  it("shows panel errors returned by binding", async () => {
    vi.mocked(binding.listWatch).mockResolvedValue({ ok: false, error: { message: "watch failed" } });
    vi.mocked(binding.getBars).mockResolvedValue({ ok: false, error: { message: "bars failed" } });
    vi.mocked(binding.listSignals).mockResolvedValue({ ok: false, error: { message: "signals failed" } });
    useSelectionStore.setState({ selectedCode: "000001", start: "2026-01-01", end: "2026-01-31" });

    render(<App />);

    const alerts = await screen.findAllByRole("alert");
    const text = alerts.map((node) => node.textContent).join(" | ");
    expect(text).toContain("watch failed");
    expect(text).toContain("bars failed");
    expect(text).toContain("signals failed");
  });

  it("updates the range from the date inputs", () => {
    render(<App />);
    const inputs = screen.getAllByLabelText(/日期/);

    fireEvent.change(inputs[0]!, { target: { value: "2026-01-01" } });

    expect(useSelectionStore.getState().start).toBe("2026-01-01");
  });
});
