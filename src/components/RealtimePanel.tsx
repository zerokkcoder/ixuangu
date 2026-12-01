import { useEffect, useState } from "react";
import { binding } from "../lib/binding";
import { fetchRealtimeSnapshot, REFRESH_INTERVAL_MS } from "../lib/stock-sdk";
import { useSelectionStore } from "../stores/useSelectionStore";
import { Card, CardTitle } from "./ui/card";

export function RealtimePanel() {
  const selectedCode = useSelectionStore((state) => state.selectedCode);
  const [price, setPrice] = useState("...");
  const [at, setAt] = useState("");
  const [loading, setLoading] = useState(false);
  const [quoteError, setQuoteError] = useState<string | null>(null);
  const [submitError, setSubmitError] = useState<string | null>(null);
  const [submitOk, setSubmitOk] = useState(false);

  useEffect(() => {
    if (!selectedCode) {
      setPrice("...");
      setAt("");
      setQuoteError(null);
      setSubmitError(null);
      setSubmitOk(false);
      return;
    }
    let active = true;
    let inFlight = false;

    const refresh = async () => {
      if (inFlight) return;
      inFlight = true;
      setLoading(true);
      setQuoteError(null);
      setSubmitError(null);
      setSubmitOk(false);
      try {
        const snapshot = await fetchRealtimeSnapshot(selectedCode);
        if (!active) return;
        setPrice(snapshot.price.toFixed(2));
        setAt(snapshot.at);
        const result = await binding.submitSnapshot(snapshot);
        if (!active) return;
        if (result.ok) setSubmitOk(true);
        else setSubmitError(result.error.message);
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
  }, [selectedCode]);

  return (
    <Card className="flex items-center justify-between gap-4">
      <div className="flex items-center gap-3">
        <CardTitle>实时行情</CardTitle>
        <span className="mono-num text-xs text-[var(--muted)]">{selectedCode || "----"}</span>
      </div>
      <div className="flex items-center gap-4">
        <span className="mono-num text-xl">实时价: {price}</span>
        <span className="mono-num text-xs text-[var(--muted)]">行情时间: {at || "-"}</span>
        {loading ? <span className="text-xs text-[var(--muted)]">加载中…</span> : null}
        {submitOk ? <span className="text-xs text-[var(--muted)]">快照已提交</span> : null}
        {quoteError ? <span role="alert" className="status-error text-xs">实时行情失败: {quoteError}</span> : null}
        {submitError ? <span role="alert" className="status-error text-xs">快照提交失败: {submitError}</span> : null}
      </div>
    </Card>
  );
}
