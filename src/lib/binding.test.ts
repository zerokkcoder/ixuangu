import { describe, expect, it, vi } from "vitest";
import type { BarDTO, SignalDTO, SystemInfo } from "../mygo";
import { createBinding, type BindingError, type RawBinding, type RealtimeSnapshot, type Result } from "./binding";

function fakeRaw(overrides: Partial<RawBinding> = {}): RawBinding {
  const info: SystemInfo = { os: "windows", arch: "amd64", goVersion: "go1.27.4" };
  return {
    greet: vi.fn(async (name: string) => `Hello, ${name}!`),
    info: vi.fn(async () => info),
    ping: vi.fn(async () => "pong"),
    submitSnapshot: vi.fn(async (_snapshot: RealtimeSnapshot) => undefined),
    addWatch: vi.fn(async (_code: string) => undefined),
    removeWatch: vi.fn(async (_code: string) => undefined),
    listWatch: vi.fn(async () => ["000001"]),
    getBars: vi.fn(async (_code: string, _start: string, _end: string) => [] as BarDTO[]),
    listSignals: vi.fn(async () => [] as SignalDTO[]),
    onTick: vi.fn(() => () => {}),
    ...overrides,
  };
}

describe("binding adapter", () => {
  it("returns a successful Result through the typed method facade", async () => {
    const binding = createBinding(fakeRaw());

    const result = await binding.ping();

    expect(result).toEqual({ ok: true, value: "pong" });
  });

  it("normalises a rejected call into BindingError", async () => {
    const raw = fakeRaw({
      ping: vi.fn(async () => {
        throw new Error("bridge down");
      }),
    });
    const binding = createBinding(raw);

    const result = await binding.ping();

    expect(result.ok).toBe(false);
    if (!result.ok) {
      expect(result.error).toMatchObject({ message: "bridge down" } satisfies Partial<BindingError>);
    }
  });

  it("passes arguments through to the generated binding", async () => {
    const raw = fakeRaw();
    const binding = createBinding(raw);

    await binding.greet("ixuangu");

    expect(raw.greet).toHaveBeenCalledWith("ixuangu");
  });

  it("submits a snapshot through the typed facade", async () => {
    const snapshot: RealtimeSnapshot = { code: "000001", price: 10.5, at: "2026-12-01T02:00:00.000Z" };
    const raw = fakeRaw();
    const binding = createBinding(raw);

    const result = await binding.submitSnapshot(snapshot);

    expect(result).toEqual({ ok: true, value: undefined });
    expect(raw.submitSnapshot).toHaveBeenCalledWith(snapshot);
  });

  it("normalises a failed snapshot submission", async () => {
    const raw = fakeRaw({
      submitSnapshot: vi.fn(async () => {
        throw new Error("invalid stock code");
      }),
    });
    const binding = createBinding(raw);

    const result = await binding.submitSnapshot({ code: "bad", price: 1, at: "2026-12-01T02:00:00.000Z" });

    expect(result.ok).toBe(false);
    if (!result.ok) {
      expect(result.error).toMatchObject({ message: "invalid stock code" } satisfies Partial<BindingError>);
    }
  });

  it("passes watchlist and bar arguments through the facade", async () => {
    const raw = fakeRaw({
      getBars: vi.fn(async () => [{ code: "000001", date: "2026-01-05", open: 1, high: 2, low: 1, close: 2, volume: 3 }]),
    });
    const binding = createBinding(raw);

    await binding.addWatch("000001");
    await binding.removeWatch("000001");
    await binding.listWatch();
    const bars = await binding.getBars("000001", "2026-01-01", "2026-01-31");
    const signals = await binding.listSignals();

    expect(raw.addWatch).toHaveBeenCalledWith("000001");
    expect(raw.removeWatch).toHaveBeenCalledWith("000001");
    expect(raw.getBars).toHaveBeenCalledWith("000001", "2026-01-01", "2026-01-31");
    expect(bars.ok && bars.value[0]?.date).toBe("2026-01-05");
    expect(signals).toEqual({ ok: true, value: [] });
  });

  it("normalises failures from all new binding methods", async () => {
    const cases: Array<{
      name: string;
      message: string;
      overrides: Partial<RawBinding>;
      call: (binding: ReturnType<typeof createBinding>) => Promise<Result<unknown>>;
    }> = [
      {
        name: "addWatch",
        message: "add failed",
        overrides: { addWatch: vi.fn(async () => { throw new Error("add failed"); }) },
        call: (binding) => binding.addWatch("000001"),
      },
      {
        name: "removeWatch",
        message: "remove failed",
        overrides: { removeWatch: vi.fn(async () => { throw new Error("remove failed"); }) },
        call: (binding) => binding.removeWatch("000001"),
      },
      {
        name: "listWatch",
        message: "list failed",
        overrides: { listWatch: vi.fn(async () => { throw new Error("list failed"); }) },
        call: (binding) => binding.listWatch(),
      },
      {
        name: "getBars",
        message: "bars failed",
        overrides: { getBars: vi.fn(async () => { throw new Error("bars failed"); }) },
        call: (binding) => binding.getBars("000001", "2026-02-01", "2026-01-01"),
      },
      {
        name: "listSignals",
        message: "signals failed",
        overrides: { listSignals: vi.fn(async () => { throw new Error("signals failed"); }) },
        call: (binding) => binding.listSignals(),
      },
    ];

    for (const item of cases) {
      const result = await item.call(createBinding(fakeRaw(item.overrides)));
      expect(result.ok).toBe(false);
      if (!result.ok) {
        expect(result.error).toMatchObject({ message: item.message } satisfies Partial<BindingError>);
      }
    }
  });

  it("wraps events so callers never touch the generated event object", () => {
    const listeners = new Set<(value: string) => void>();
    const raw = fakeRaw({
      onTick: (listener) => {
        listeners.add(listener);
        return () => listeners.delete(listener);
      },
    });
    const binding = createBinding(raw);
    const seen: string[] = [];

    const unsubscribe = binding.onTick((value) => seen.push(value));
    for (const listener of listeners) listener("2026-12-01T10:00:00Z");
    unsubscribe();
    for (const listener of listeners) listener("2026-12-01T10:00:01Z");

    expect(seen).toEqual(["2026-12-01T10:00:00Z"]);
    expect(listeners.size).toBe(0);
  });
});

// Type-level assertion: Result is a discriminated union.
const _resultShape: Result<string> = { ok: true, value: "x" };
void _resultShape;
