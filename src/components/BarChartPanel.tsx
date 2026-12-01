import { CandlestickSeries, createChart, type IChartApi, type ISeriesApi } from "lightweight-charts";
import { useEffect, useRef, useState } from "react";
import { binding } from "../lib/binding";
import { useSelectionStore } from "../stores/useSelectionStore";
import { Card, CardContent, CardTitle } from "./ui/card";

export function BarChartPanel() {
  const containerRef = useRef<HTMLDivElement>(null);
  const chartRef = useRef<IChartApi | null>(null);
  const seriesRef = useRef<ISeriesApi<"Candlestick"> | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [count, setCount] = useState(0);
  const selectedCode = useSelectionStore((state) => state.selectedCode);
  const start = useSelectionStore((state) => state.start);
  const end = useSelectionStore((state) => state.end);

  useEffect(() => {
    const node = containerRef.current;
    if (!node) return;
    const chart = createChart(node, { height: 240, width: node.clientWidth });
    seriesRef.current = chart.addSeries(CandlestickSeries);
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
      setCount(0);
      setError(null);
      seriesRef.current?.setData([]);
      return;
    }
    let active = true;
    binding.getBars(selectedCode, start, end).then((result) => {
      if (!active) return;
      if (!result.ok) {
        setError(result.error.message);
        setCount(0);
        return;
      }
      setError(null);
      setCount(result.value.length);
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
    <Card>
      <CardTitle>历史 K 线</CardTitle>
      <CardContent>
        {error ? <p role="alert" className="text-red-600 dark:text-red-400">{error}</p> : null}
        {count === 0 && !error ? <p className="opacity-70">选择股票与区间后显示 K 线</p> : null}
        <div ref={containerRef} aria-label="K 线容器" />
      </CardContent>
    </Card>
  );
}
