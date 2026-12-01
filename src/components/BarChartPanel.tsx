import { CandlestickSeries, ColorType, createChart, type IChartApi, type ISeriesApi } from "lightweight-charts";
import { useEffect, useRef, useState } from "react";
import { binding } from "../lib/binding";
import { useSelectionStore } from "../stores/useSelectionStore";
import { Card, CardContent, CardTitle } from "./ui/card";
import { Input } from "./ui/input";

export function BarChartPanel() {
  const containerRef = useRef<HTMLDivElement>(null);
  const chartRef = useRef<IChartApi | null>(null);
  const seriesRef = useRef<ISeriesApi<"Candlestick"> | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [barCount, setBarCount] = useState(0);
  const selectedCode = useSelectionStore((state) => state.selectedCode);
  const start = useSelectionStore((state) => state.start);
  const end = useSelectionStore((state) => state.end);
  const setRange = useSelectionStore((state) => state.setRange);

  useEffect(() => {
    const node = containerRef.current;
    if (!node) return;
    const chart = createChart(node, {
      height: 320,
      width: node.clientWidth,
      layout: {
        background: { type: ColorType.Solid, color: "#10141a" },
        textColor: "#8b95a5",
        fontFamily: "ui-monospace, SFMono-Regular, Consolas, monospace",
        fontSize: 11,
      },
      grid: {
        vertLines: { color: "#1a2029" },
        horzLines: { color: "#1a2029" },
      },
      crosshair: {
        vertLine: { color: "#f2b134", labelBackgroundColor: "#f2b134" },
        horzLine: { color: "#f2b134", labelBackgroundColor: "#f2b134" },
      },
      rightPriceScale: { borderColor: "#222933" },
      timeScale: { borderColor: "#222933" },
    });
    seriesRef.current = chart.addSeries(CandlestickSeries, {
      upColor: "#e5484d",
      downColor: "#2ea043",
      borderUpColor: "#e5484d",
      borderDownColor: "#2ea043",
      wickUpColor: "#e5484d",
      wickDownColor: "#2ea043",
    });
    chartRef.current = chart;
    const resize = () => chart.applyOptions({ width: node.clientWidth });
    window.addEventListener("resize", resize);
    return () => {
      window.removeEventListener("resize", resize);
      chart.remove();
      chartRef.current = null;
      seriesRef.current = null;
    };
  }, []);

  useEffect(() => {
    if (!selectedCode || !start || !end) {
      setBarCount(0);
      setError(null);
      seriesRef.current?.setData([]);
      return;
    }
    let active = true;
    binding.getBars(selectedCode, start, end).then((result) => {
      if (!active) return;
      if (!result.ok) {
        setError(result.error.message);
        setBarCount(0);
        return;
      }
      setError(null);
      setBarCount(result.value.length);
      seriesRef.current?.setData(
        result.value.map((bar) => ({
          time: bar.date,
          open: bar.open,
          high: bar.high,
          low: bar.low,
          close: bar.close,
        })),
      );
      chartRef.current?.timeScale().fitContent();
    });
    return () => {
      active = false;
    };
  }, [selectedCode, start, end]);

  return (
    <Card className="flex min-h-0 flex-1 flex-col">
      <div className="flex items-center justify-between gap-3">
        <CardTitle>历史 K 线</CardTitle>
        <div className="flex items-center gap-2 text-xs">
          <label className="flex items-center gap-1">
            开始日期
            <Input type="date" value={start} onChange={(event) => setRange(event.target.value, end)} />
          </label>
          <label className="flex items-center gap-1">
            结束日期
            <Input type="date" value={end} onChange={(event) => setRange(start, event.target.value)} />
          </label>
        </div>
      </div>
      <CardContent className="flex min-h-0 flex-1 flex-col">
        {error ? <p role="alert" className="status-error text-xs">{error}</p> : null}
        {barCount === 0 && !error ? <p className="status-empty text-xs">选择股票与区间后显示 K 线</p> : null}
        <div ref={containerRef} className="w-full" aria-label="K 线容器" />
      </CardContent>
    </Card>
  );
}
