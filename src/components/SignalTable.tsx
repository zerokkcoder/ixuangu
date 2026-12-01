import { useEffect, useState } from "react";
import { binding, type SignalDTO } from "../lib/binding";
import { useSelectionStore } from "../stores/useSelectionStore";
import { Card, CardContent, CardTitle } from "./ui/card";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "./ui/table";

export function SignalTable() {
  const [signals, setSignals] = useState<SignalDTO[]>([]);
  const [error, setError] = useState<string | null>(null);
  const selectedCode = useSelectionStore((state) => state.selectedCode);

  useEffect(() => {
    let active = true;
    binding.listSignals().then((result) => {
      if (!active) return;
      if (result.ok) {
        setSignals(result.value);
        setError(null);
      } else {
        setError(result.error.message);
      }
    });
    return () => {
      active = false;
    };
  }, []);

  const visible = selectedCode ? signals.filter((signal) => signal.code === selectedCode) : signals;

  return (
    <Card>
      <CardTitle>策略信号</CardTitle>
      <CardContent>
        {error ? <p role="alert" className="status-error text-xs">{error}</p> : null}
        {visible.length === 0 && !error ? <p className="status-empty text-xs">暂无策略信号</p> : null}
        {visible.length > 0 ? (
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>代码</TableHead>
                <TableHead>策略</TableHead>
                <TableHead>时间</TableHead>
                <TableHead>强度</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {visible.map((signal) => (
                <TableRow key={`${signal.code}-${signal.strategy}-${signal.at}`}>
                  <TableCell>{signal.code}</TableCell>
                  <TableCell>{signal.name || signal.strategy}</TableCell>
                  <TableCell>{signal.at}</TableCell>
                  <TableCell className="mono-num">{signal.strength.toFixed(2)}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        ) : null}
      </CardContent>
    </Card>
  );
}
