import { useEffect, useState } from "react";
import { binding } from "../lib/binding";
import { useSelectionStore } from "../stores/useSelectionStore";
import { Button } from "./ui/button";
import { Card, CardContent, CardTitle } from "./ui/card";
import { Input } from "./ui/input";

export function StockList() {
  const [codes, setCodes] = useState<string[]>([]);
  const [draft, setDraft] = useState("");
  const [error, setError] = useState<string | null>(null);
  const selectedCode = useSelectionStore((state) => state.selectedCode);
  const setSelectedCode = useSelectionStore((state) => state.setSelectedCode);

  const reload = async () => {
    const result = await binding.listWatch();
    if (result.ok) {
      setCodes(result.value);
      setError(null);
    } else {
      setError(result.error.message);
    }
  };

  useEffect(() => {
    void reload();
  }, []);

  const add = async () => {
    const result = await binding.addWatch(draft.trim());
    if (!result.ok) {
      setError(result.error.message);
      return;
    }
    setDraft("");
    await reload();
  };

  const remove = async (code: string) => {
    const result = await binding.removeWatch(code);
    if (!result.ok) {
      setError(result.error.message);
      return;
    }
    if (selectedCode === code) setSelectedCode("");
    await reload();
  };

  return (
    <Card>
      <CardTitle>自选股</CardTitle>
      <CardContent className="flex flex-col gap-2">
        <div className="flex gap-2">
          <Input
            aria-label="新增股票代码"
            placeholder="6 位代码"
            value={draft}
            onChange={(event) => setDraft(event.target.value)}
          />
          <Button size="sm" onClick={() => void add()}>添加</Button>
        </div>
        {error ? <p role="alert" className="status-error text-xs">{error}</p> : null}
        <ul className="flex flex-col">
          {codes.length === 0 ? <li className="status-empty text-xs">暂无自选股</li> : null}
          {codes.map((code) => (
            <li key={code} className="flex items-center justify-between py-1">
              <Button
                variant="outline"
                size="sm"
                aria-label={`选择 ${code}`}
                className={selectedCode === code ? "text-[var(--accent)]" : undefined}
                onClick={() => setSelectedCode(code)}
              >
                {code}
              </Button>
              <Button variant="outline" size="sm" aria-label={`删除 ${code}`} onClick={() => void remove(code)}>
                删除
              </Button>
            </li>
          ))}
        </ul>
      </CardContent>
    </Card>
  );
}
