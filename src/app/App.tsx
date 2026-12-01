import { useEffect, useState } from "react";
import { binding } from "../lib/binding";
import { fetchRealtimeSnapshot, REFRESH_INTERVAL_MS } from "../lib/stock-sdk";

export function App() {
  const [ping, setPing] = useState<string>("...");
  const [pingError, setPingError] = useState<string | null>(null);
  const [code, setCode] = useState("");
  const [price, setPrice] = useState<string>("...");
  const [at, setAt] = useState("");
  const [quoteError, setQuoteError] = useState<string | null>(null);
  const [submitError, setSubmitError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    let active = true;
    binding.ping().then((result) => {
      if (!active) return;
      if (result.ok) {
        setPing(result.value);
      } else {
        setPingError(result.error.message);
      }
    });
    return () => {
      active = false;
    };
  }, []);

  useEffect(() => {
    if (!code) {
      setPrice("...");
      setAt("");
      setQuoteError(null);
      setSubmitError(null);
      return;
    }

    let active = true;
    let inFlight = false;

    const refresh = async () => {
      setQuoteError(null);
      setSubmitError(null);
      if (inFlight) return;
      inFlight = true;
      setLoading(true);
      try {
        const snapshot = await fetchRealtimeSnapshot(code);
        if (!active) return;
        setPrice(snapshot.price.toFixed(2));
        setAt(snapshot.at);
        const result = await binding.submitSnapshot(snapshot);
        if (!active) return;
        if (!result.ok) setSubmitError(result.error.message);
      } catch (error) {
        if (active) setQuoteError(error instanceof Error ? error.message : String(error));
      } finally {
        inFlight = false;
        if (active) setLoading(false);
      }
    };

    void refresh();
    const timer = window.setInterval(() => void refresh(), REFRESH_INTERVAL_MS);
    return () => {
      active = false;
      window.clearInterval(timer);
    };
  }, [code]);

  return (
    <main className="mx-auto flex min-h-screen max-w-2xl flex-col items-center justify-center gap-4 p-8 text-center">
      <h1 className="text-3xl font-semibold">ixuangu</h1>
      <p className="text-sm opacity-70">A股短线选股 · 框架已打通</p>
      <div className="rounded-xl border border-black/10 px-6 py-4 dark:border-white/10">
        {pingError ? (
          <p role="alert" className="text-sm text-red-600 dark:text-red-400">Go bridge 失败: {pingError}</p>
        ) : (
          <p className="text-sm">Go bridge: {ping}</p>
        )}
      </div>
      <div className="flex flex-col gap-2 rounded-xl border border-black/10 px-6 py-4 dark:border-white/10">
        <label className="text-sm">
          股票代码
          <input
            className="ml-2 rounded border px-2 py-1"
            value={code}
            onChange={(event) => setCode(event.target.value)}
          />
        </label>
        <p className="text-lg font-medium">实时价: {price}</p>
        <p className="text-xs opacity-70">行情时间: {at || "-"}</p>
        {loading ? <p className="text-xs opacity-70">加载中…</p> : null}
        {quoteError ? (
          <p role="alert" className="text-sm text-red-600 dark:text-red-400">实时行情失败: {quoteError}</p>
        ) : null}
        {submitError ? (
          <p role="alert" className="text-sm text-red-600 dark:text-red-400">快照提交失败: {submitError}</p>
        ) : null}
      </div>
    </main>
  );
}
