import { useEffect, useState } from "react";
import { binding } from "../lib/binding";
import { fetchRealtimeSnapshot, REFRESH_INTERVAL_MS } from "../lib/stock-sdk";
import { useSelectionStore } from "../stores/useSelectionStore";
import { Card, CardContent, CardTitle } from "./ui/card";

export function RealtimePanel() {
  const selectedCode = useSelectionStore((state) => state.selectedCode);
  const [price, setPrice] = useState("...");
  const [at, setAt] = useState("");
  const [loading, setLoading] = useState(false);
  const [quoteError, setQuoteError] = useState<string | null>(null);
  const [submitError, setSubmitError] = useState<string | null>(null);

  useEffect(() => {
    if (!selectedCode) {
      setPrice("...");
      setAt("");
      setQuoteError(null);
      setSubmitError(null);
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
      try {
        const snapshot = await fetchRealtimeSnapshot(selectedCode);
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
  }, [selectedCode]);

  return (
    <Card>
      <CardTitle>实时行情</CardTitle>
      <CardContent className="flex flex-col gap-1">
        <p className="text-lg font-medium">实时价: {price}</p>
        <p className="text-xs opacity-70">行情时间: {at || "-"}</p>
        {loading ? <p className="text-xs opacity-70">加载中…</p> : null}
        {quoteError ? <p role="alert" className="text-red-600 dark:text-red-400">实时行情失败: {quoteError}</p> : null}
        {submitError ? <p role="alert" className="text-red-600 dark:text-red-400">快照提交失败: {submitError}</p> : null}
      </CardContent>
    </Card>
  );
}
