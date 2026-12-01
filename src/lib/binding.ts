import {
  Greeter,
  events,
  type BarDTO,
  type DashboardSnapshotDTO,
  type EngineStatusDTO,
  type RealtimeSnapshot,
  type SignalDTO,
  type SubmitDailyRequest,
  type SubmitIntradayRequest,
  type SystemInfo,
  type TradingDayDTO,
} from "../mygo";

export type {
  BarDTO,
  DashboardSnapshotDTO,
  EngineStatusDTO,
  RealtimeSnapshot,
  SignalDTO,
  SubmitDailyRequest,
  SubmitIntradayRequest,
  TradingDayDTO,
} from "../mygo";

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
  addWatch: (code: string) => Promise<void>;
  removeWatch: (code: string) => Promise<void>;
  listWatch: () => Promise<string[]>;
  getBars: (code: string, start: string, end: string) => Promise<BarDTO[]>;
  listSignals: () => Promise<SignalDTO[]>;
  getEngineStatus: () => Promise<EngineStatusDTO>;
  getDashboardSnapshot: () => Promise<DashboardSnapshotDTO>;
  submitTradingCalendar: (days: TradingDayDTO[]) => Promise<void>;
  submitDailyBars: (request: SubmitDailyRequest) => Promise<void>;
  submitIntradayBatch: (request: SubmitIntradayRequest) => Promise<void>;
  onTick: (listener: (value: string) => void) => () => void;
};

const defaultRaw: RawBinding = {
  greet: Greeter.greet,
  info: Greeter.info,
  ping: Greeter.ping,
  submitSnapshot: Greeter.submitSnapshot,
  addWatch: Greeter.addWatch,
  removeWatch: Greeter.removeWatch,
  listWatch: Greeter.listWatch,
  getBars: Greeter.getBars,
  listSignals: Greeter.listSignals,
  getEngineStatus: Greeter.getEngineStatus,
  getDashboardSnapshot: Greeter.getDashboardSnapshot,
  submitTradingCalendar: Greeter.submitTradingCalendar,
  submitDailyBars: Greeter.submitDailyBars,
  submitIntradayBatch: Greeter.submitIntradayBatch,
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
    addWatch: (code: string) => call(() => raw.addWatch(code)),
    removeWatch: (code: string) => call(() => raw.removeWatch(code)),
    listWatch: () => call(() => raw.listWatch()),
    getBars: (code: string, start: string, end: string) => call(() => raw.getBars(code, start, end)),
    listSignals: () => call(() => raw.listSignals()),
    getEngineStatus: () => call(() => raw.getEngineStatus()),
    getDashboardSnapshot: () => call(() => raw.getDashboardSnapshot()),
    submitTradingCalendar: (days: TradingDayDTO[]) => call(() => raw.submitTradingCalendar(days)),
    submitDailyBars: (request: SubmitDailyRequest) => call(() => raw.submitDailyBars(request)),
    submitIntradayBatch: (request: SubmitIntradayRequest) => call(() => raw.submitIntradayBatch(request)),
    onTick: (listener: (value: string) => void) => raw.onTick(listener),
  };
}

export const binding = createBinding();
