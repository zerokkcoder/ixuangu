// @vitest-environment jsdom
import { render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { binding } from "../lib/binding";
import { App } from "./App";

vi.mock("../lib/binding", () => ({
  binding: { ping: vi.fn(), onTick: vi.fn(), submitSnapshot: vi.fn() },
}));

vi.mock("stock-sdk", () => ({
  StockSDK: class {
    quotes = {
      cn: vi.fn(async () => [{ code: "000001", price: 10.5, timestamp: Date.parse("2026-12-01T02:00:00.000Z") }]),
    };
  },
}));

const mockedPing = vi.mocked(binding.ping);

describe("App", () => {
  beforeEach(() => {
    mockedPing.mockReset();
    vi.mocked(binding.submitSnapshot).mockReset().mockResolvedValue({ ok: true, value: undefined });
  });

  it("shows the Go bridge value on success", async () => {
    mockedPing.mockResolvedValue({ ok: true, value: "pong" });

    render(<App />);

    expect(await screen.findByText("Go bridge: pong")).toBeTruthy();
  });

  it("shows a distinct error state when the bridge fails", async () => {
    mockedPing.mockResolvedValue({ ok: false, error: { message: "bridge down" } });

    render(<App />);

    const alert = await screen.findByRole("alert");
    expect(alert.textContent).toContain("bridge down");
  });
});
