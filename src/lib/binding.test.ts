import { describe, expect, it, vi } from "vitest";
import type { SystemInfo } from "../mygo";
import { createBinding, type BindingError, type RawBinding, type Result } from "./binding";

function fakeRaw(overrides: Partial<RawBinding> = {}): RawBinding {
  const info: SystemInfo = { os: "windows", arch: "amd64", goVersion: "go1.27.4" };
  return {
    greet: vi.fn(async (name: string) => `Hello, ${name}!`),
    info: vi.fn(async () => info),
    ping: vi.fn(async () => "pong"),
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
