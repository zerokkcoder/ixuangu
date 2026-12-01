import { Greeter, events, type RealtimeSnapshot, type SystemInfo } from "../mygo";

export type { RealtimeSnapshot } from "../mygo";

/** BindingError is the normalised failure of any binding call. */
export interface BindingError {
  message: string;
  cause?: unknown;
}

/** Result is the explicit success/failure shape returned by every facade method. */
export type Result<T> = { ok: true; value: T } | { ok: false; error: BindingError };

export type RawBinding = {
  greet: (name: string) => Promise<string>;
  info: () => Promise<SystemInfo>;
  ping: () => Promise<string>;
  submitSnapshot: (snapshot: RealtimeSnapshot) => Promise<void>;
  onTick: (listener: (value: string) => void) => () => void;
};

const defaultRaw: RawBinding = {
  greet: Greeter.greet,
  info: Greeter.info,
  ping: Greeter.ping,
  submitSnapshot: Greeter.submitSnapshot,
  onTick: (listener) => events.tick.on(listener),
};

function normalise(error: unknown): BindingError {
  if (error instanceof Error) return { message: error.message, cause: error };
  return { message: String(error), cause: error };
}

async function call<T>(fn: () => Promise<T>): Promise<Result<T>> {
  try {
    return { ok: true, value: await fn() };
  } catch (error) {
    return { ok: false, error: normalise(error) };
  }
}

/**
 * createBinding builds the single binding adapter. Production passes nothing
 * (using generated bindings); tests pass a fake raw binding.
 */
export function createBinding(raw: RawBinding = defaultRaw) {
  return {
    greet: (name: string) => call(() => raw.greet(name)),
    info: () => call(() => raw.info()),
    ping: () => call(() => raw.ping()),
    submitSnapshot: (snapshot: RealtimeSnapshot) => call(() => raw.submitSnapshot(snapshot)),
    onTick: (listener: (value: string) => void) => raw.onTick(listener),
  };
}

export const binding = createBinding();
