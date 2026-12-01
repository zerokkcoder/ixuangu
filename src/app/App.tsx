import { useEffect, useState } from "react";
import { BarChartPanel } from "../components/BarChartPanel";
import { RealtimePanel } from "../components/RealtimePanel";
import { SignalTable } from "../components/SignalTable";
import { StockList } from "../components/StockList";
import { binding } from "../lib/binding";

export function App() {
  const [ping, setPing] = useState<string>("...");
  const [pingError, setPingError] = useState<string | null>(null);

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
    <div className="min-h-screen w-full overflow-x-auto">
      <main className="flex h-screen min-w-[1180px] flex-col gap-2 p-3">
        <header className="flex items-center justify-between border-b border-[var(--border)] pb-2">
          <h1 className="text-[13px] font-semibold tracking-[0.2em]">ixuangu</h1>
          {pingError ? (
            <p role="alert" className="status-error flex items-center gap-2 text-xs">
              <span aria-hidden="true" className="h-2 w-2 rounded-full bg-[var(--up)]" />
              Go bridge 失败: {pingError}
            </p>
          ) : (
            <p className="flex items-center gap-2 text-xs text-[var(--muted)]">
              <span aria-hidden="true" className="h-2 w-2 rounded-full bg-[var(--accent)]" />
              Go bridge: {ping}
            </p>
          )}
        </header>

        <div className="grid min-h-0 flex-1 grid-cols-[240px_minmax(0,1fr)_300px] gap-2">
          <aside className="min-h-0 overflow-y-auto">
            <StockList />
          </aside>
          <section className="flex min-h-0 min-w-0 flex-col gap-2">
            <RealtimePanel />
            <BarChartPanel />
          </section>
          <aside className="min-h-0 overflow-y-auto">
            <SignalTable />
          </aside>
        </div>
      </main>
    </div>
  );
}
