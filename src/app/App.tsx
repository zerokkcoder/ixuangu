import { useEffect, useState } from "react";
import { BarChartPanel } from "../components/BarChartPanel";
import { RealtimePanel } from "../components/RealtimePanel";
import { SignalTable } from "../components/SignalTable";
import { StockList } from "../components/StockList";
import { Input } from "../components/ui/input";
import { binding } from "../lib/binding";
import { useSelectionStore } from "../stores/useSelectionStore";

export function App() {
  const [ping, setPing] = useState<string>("...");
  const [pingError, setPingError] = useState<string | null>(null);
  const start = useSelectionStore((state) => state.start);
  const end = useSelectionStore((state) => state.end);
  const setRange = useSelectionStore((state) => state.setRange);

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

  return (
    <main className="mx-auto flex min-h-screen max-w-5xl flex-col gap-4 p-6">
      <header className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold">ixuangu</h1>
          <p className="text-sm opacity-70">A股短线选股 · 框架已打通</p>
        </div>
        {pingError ? (
          <p role="alert" className="text-sm text-red-600 dark:text-red-400">Go bridge 失败: {pingError}</p>
        ) : (
          <p className="text-sm opacity-70">Go bridge: {ping}</p>
        )}
      </header>

      <div className="flex gap-2">
        <label className="flex items-center gap-2 text-sm">
          开始日期
          <Input type="date" value={start} onChange={(event) => setRange(event.target.value, end)} />
        </label>
        <label className="flex items-center gap-2 text-sm">
          结束日期
          <Input type="date" value={end} onChange={(event) => setRange(start, event.target.value)} />
        </label>
      </div>

      <div className="grid gap-4 md:grid-cols-2">
        <StockList />
        <BarChartPanel />
        <RealtimePanel />
        <SignalTable />
      </div>
    </main>
  );
}
