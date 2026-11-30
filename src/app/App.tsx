import { useEffect, useState } from "react";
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
    </main>
  );
}
