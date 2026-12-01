# ixuangu 开发规范（AI 必须遵守）

短线选股桌面端的唯一工程约束。与 `AGENTS.md` 冲突时以更严格者为准；未覆盖处沿用 `AGENTS.md` 和 `.agents/skills/mygo-maintenance/SKILL.md`。产品路线图见 `docs/plan/data-dashboard-roadmap.md`。动手前先读被改代码及其调用方。

## 1. 技术栈约束（不得替换）

| 层 | 锁定选择 |
|---|---|
| 桌面壳 | MyGo `0.10.0`（`github.com/egoist/mygo`），入口仅 `main.go` + `mygo.config.ts`，保留 `mygo.Bind` 的 Go↔TS 类型绑定 |
| Go | `1.27.4`；全程保持 `CGO_ENABLED=0` |
| 前端 | React + TypeScript 7 + Vite 8 + Bun + Tailwind CSS + shadcn/ui + Zustand + Lucide Icons；测试用 Vitest |
| 图表 | 首批 TradingView Lightweight Charts；后续新增图表库须先评估收益并更新本表 |
| 数据采集 | 前端 TS `stock-sdk` adapter：实时、批量、日线、分时、日历；Go 不 import 它；`adata-go` 仅保留为 `cmd/fetch` 调试与修复工具 |
| 结构化存储 | SQLite（`modernc.org/sqlite`）：universe、交易日历、实时快照、策略信号、per-code/per-period 水位、任务状态、质量告警、引擎状态 |
| 历史与分时 K 线存储 | Parquet（`github.com/parquet-go/parquet-go`）：日线 `data/bars/<code>/<year>.parquet`，分时 `data/intraday/<code>/<date>.parquet` |
| 市场范围 | 仅 A股 |

**禁止引入**：DuckDB、Python/akshare、Wails/Electron/Tauri、第二套 Web 框架 / UI 组件库 / 状态管理库。

## 2. 代码结构与命名约定

```
main.go                 Go 入口、mygo.Bind、窗口
internal/
  domain/               数据契约与校验（StockCode、Bar、Quote、Signal）
  history/              adata-go 适配器，实现 HistorySource
  realtime/             实时快照 binding 与落库
  store/                SQLite 与 Parquet 实现，只在此处 import 驱动
  strategy/             选股接口、注册表、信号落库
src/
  main.tsx              React 入口
  app/                  页面与布局
  components/           shadcn/ui 封装与业务组件
  stores/               Zustand store
  lib/
    binding.ts          唯一 binding adapter：强类型方法门面 + 事件 + Result<T> + BindingError
    stock-sdk.ts        实时数据 adapter（阶段 3）
  mygo.ts               生成文件，禁止手改、禁止被业务代码直接 import
data/                   本地 SQLite 文件与 Parquet 分片（不入库）
```

- Go：包名小写单词；导出类型/函数 PascalCase，非导出 lowerCamelCase；文件名 snake_case；接口用名词（`HistorySource`、`Store`、`BarStore`）。
- TS/React：组件与类型 PascalCase，文件名 kebab-case，hooks 以 `use` 开头，Zustand store 放 `stores/` 并以 `use` 命名。
- 数据契约只在 `internal/domain` 定义一次；前端类型由 `src/mygo.ts` 生成，不手写第二份 DTO。
- 不新建 `pkg/`、`utils/`、`common/` 兜底目录。

### binding adapter 约束

- `src/lib/binding.ts` 是 MyGo binding 的唯一 seam：业务代码只从此文件导入，禁止直接 import `src/mygo.ts`。
- interface 为强类型方法门面（如 `binding.greet(name)`、`binding.submitSnapshot(s)`）与事件封装（`binding.onTick(listener)`）；`Result<T>` / `BindingError` 类型定义在同文件内。
- implementation 吸收字符串键映射、参数打包、错误规范化与事件订阅；`mygo generate` 后手动同步 wrapper，不建生成脚本。
- Go 侧保持原生 `mygo.Bind`，不另建门面模块。

## 3. 数据源与存储的接入边界

- `domain` 只定义类型与校验，不 import 任何 SDK 或驱动。
- 业务与策略层只依赖接口：`HistorySource`、`RealtimeSink`、`Store`、`BarStore`；具体 SDK 只允许出现在 `internal/history/`、`internal/store/`。
- 历史链路：adata-go → `HistorySource` → Parquet 分片；SQLite 只记 `bar_index`（code / year / rows / updated_at），不重复存 K 线。
- 实时链路：`stock-sdk`（前端）→ MyGo binding → `realtime_snapshot` 表；Go 不抓取实时行情。
- 策略链路：只读 Parquet + SQLite，输出 `strategy_signal`，不改原始数据。
- 前端不得直接读写 SQLite/Parquet；所有持久化经 binding。
- 代码格式与交易日校验放在 binding 入口（`internal/domain`），不在 UI 层做。

## 4. 错误处理与测试要求

- Go：显式返回 error，用 `fmt.Errorf("...: %w", err)` 包装；禁止 `_ = err`、panic 兜业务流程；网络调用必须带 `context.Context` 和超时。
- 前端：binding 调用只允许经 `src/lib/binding.ts`，返回 `Result<T>`；禁止 `any`、`@ts-ignore`、空 catch；统一错误提示。
- 每个阶段提交前必须全部通过：
  - `bun run typecheck`
  - `bun run build:web`
  - `bunx vitest run`
  - `CGO_ENABLED=0 go test ./...`
  - `go tool mygo vet .`
  - `bun run dev`（人工确认窗口与关键交互）
- 新增非平凡逻辑（分支、循环、解析、指标计算、脚本）必须带一个小测试或 assert 自检。
- 数据源失败不得写半成品：Parquet 先写临时文件再原子改名；SQLite 用事务。

## 5. 禁止事项

1. 不引入 DuckDB、Python/akshare 或任何额外桌面壳。
2. 不在 `domain` / `strategy` 层 import 数据源 SDK 或数据库驱动。
3. 前端不直接访问数据库文件；Go 不调用 `stock-sdk`。
4. 不硬编码股票代码、日期、密钥、代理地址到逻辑中（走配置）。
5. 不修改 `src/mygo.ts`（生成文件）；业务代码不直接 import 它，只经 `src/lib/binding.ts`。
6. 不做"以后可能用"的抽象、选项、配置项或兼容层。
7. 不用 `any`、`//nolint`、空 catch 绕过类型与错误。
8. 不提交未通过上述验证命令的改动；每阶段一个 Git commit。
