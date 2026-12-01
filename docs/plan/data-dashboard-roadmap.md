# 短线数据看板路线图（Data Dashboard Roadmap）

> 本文件是当前唯一的产品/工程路线图。旧 `DEV_PLAN.md` 已删除，硬约束迁入 `DEV_RULES.md` 与 `AGENTS.md`。
> 调研依据见 `docs/research/short-term-dashboard.md`。本路线图继续排除策略信号产出与桌面端打包。

## 1. 定位

- 产品从「输入代码 → 抓数/取数」转为**本地短线数据看板**。
- 核心价值：本地优先、离线可复盘、数据可信度可见、交易日感知增量、日 K 与分时统一钻取。
- 首批不做策略信号、不做桌面打包；榜单/宽度是视图，不是「推荐」。

## 2. 首批看板结构

| 区块 | 内容 | 数据来源 |
|---|---|---|
| 总览 | 四条指数卡片：上证指数、深证成指、创业板指、科创 50；最新价、涨跌幅、成交额 | 指数快照 + 本地日线对照 |
| 数据状态 | 交易日状态、日线水位、分时新鲜度、失败任务、质量告警、回补进度 | Go 引擎状态读模型 |
| 自选 | watchlist 行情行与钻取入口 | `batch.byCodes` + 本地数据 |
| 指数 / 市场宽度 | 涨跌家数、涨停/跌停家数、涨停池规模、市场状态 | 全市场批量快照本地聚合 + `ztPool` |
| 全市场五榜 | 涨幅、跌幅、成交额、换手、振幅/量比/活跃度榜单 | `batch.cn` 全市场快照本地排序 |
| 附加 | 涨停池/异动单列，保留连板数等专属字段 | `marketEvent.ztPool` / `stockChanges` |
| 钻取 | 日 K（qfq）+ 分时原始价 + 回放 | 本地 Parquet + binding 查询 |

前端形态：单页看板 + 内部状态切换；不新增路由库。K 线/分时作为钻取能力，旧三栏入口直接替换。

## 3. 数据引擎目标

### 3.1 Universe 与回补

- Universe：全 A 股 + 指数。
- 回补顺序：
  1. universe + 交易日历 + 水位；
  2. 指数日线；
  3. 全 A 股日线；
  4. 指数 / watchlist 分时与 1 分钟 K。
- 回补窗口：
  - 日线：2 年；
  - 分时/1 分钟：20 个交易日，但须先做一次实际探测；上游不可得时降级为「从采集首日逐日积累」。

### 3.2 数据源与采集边界

- `stock-sdk` 作为 TS 采集 adapter，覆盖：
  - 全市场代码表、批量行情、指数快照、日 K、1 分钟 K、当日分时、交易日历、涨停池/异动、资金流等。
- Go 不 import `stock-sdk`；前端不得直接读写 SQLite/Parquet。
- 采集链路：TS `stock-sdk` → MyGo binding → Go 校验/落库/状态。
- `cmd/fetch`（adata-go）保留为调试与修复工具，不作为看板主采集通道。

### 3.3 存储布局

| 层 | 存储 | 内容 |
|---|---|---|
| SQLite | `modernc.org/sqlite` | universe、交易日历、per-code/per-period 水位、任务状态、质量告警、引擎状态索引 |
| 日线 Parquet | `data/bars/<code>/<year>.parquet` | OHLCV + `amount`、`pre_close`、`change_pct`、`turnover`，保持 qfq |
| 分时 Parquet | `data/intraday/<code>/<date>.parquet` | 原始价 OHLCV/timeline、`prev_close`、相对昨收涨跌幅、成交量额、`source_at` |

分时硬约束：1 分钟不支持复权；因此「qfq」只作用于日线，分时存原始价并单独记录相对昨收涨跌幅。

### 3.4 增量与质量

- 所有写入携带 `source_at`。
- 交易日历驱动增量；盘中轻量采集，收盘补齐完整性。
- 非交易日只显示「今日休市」，不自动采集。
- 每条流水线记录 per-code/per-period 水位与最近成功时间。
- OHLC、时间、重复、缺失交易日、源时间、价量校验失败时阻断写入并暴露状态。
- 幂等：自然键去重 + Parquet 原子改名；分片粒度细化为「交易日」与「code/date」。

## 4. Binding 与 API

首轮只做最小闭环，不一次暴露全部市场能力：

- `GetEngineStatus`：交易日、水位、失败任务、质量告警、回补进度。
- `SubmitIntradayBatch`：分时/1 分钟批量采集结果写入。
- `GetDashboardSnapshot`：总览、自选、宽度、五榜、数据状态的读模型。
- 保留现有 `GetBars`、`AddWatch` / `RemoveWatch` / `ListWatch`、`SubmitSnapshot` 等能力，按新看板适配。
- 新增 binding 后必须 `mygo generate`，再手动同步 `src/lib/binding.ts` 与测试 seam。

## 5. 前端重构

- 直接替换旧三栏入口，改为新看板首页。
- 单页内部状态切换，不新增路由库。
- 继续使用 Tailwind + shadcn/ui 风格 + Zustand + Lucide。
- 图表首批继续使用 `lightweight-charts`：日 K + 成交量、分时 Line/Area + 昨收基线 + 均价线；实时尾随用 `series.update()`。
- 分时回放：时间轴拖拽 + 当前点详情；首批不做策略标注。
- 视觉保持深色交易终端、红涨绿跌、紧凑密度、等宽数字。
- 测试契约替换：旧 `App.test.tsx` 三栏断言删除，新增看板首屏、数据状态、榜单、钻取、adapter/binding seam 测试。

## 6. 里程碑

### M1：规则与路线图固化
- 目标：完成本文件、`docs/research/short-term-dashboard.md` 决策更新、`DEV_RULES.md` / `AGENTS.md` 约束迁移，删除旧 `DEV_PLAN.md`。
- 验证：文档一致性检查；不要求跑全部代码验证命令。

### M2：domain / store / 交易日历
- 目标：建立 universe、交易日历、per-code/per-period 水位、任务状态、质量告警表；扩展 `domain.Bar` 与日线 Parquet 字段；新增分时 Parquet 分片。
- 测试：Go 单测覆盖 schema、水位、原子写、去重、校验失败不落盘。
- 验证：六条命令。

### M3：TS 采集 adapter 与 binding 最小闭环
- 目标：扩展 `stock-sdk.ts` 采集 universe、日历、全市场快照、日线、分时；实现 `GetEngineStatus` / `SubmitIntradayBatch` / `GetDashboardSnapshot`。
- 测试：adapter mock、binding seam、Go 校验与落库。
- 验证：六条命令。

### M4：数据引擎增量管线
- 目标：交易日感知调度、盘中轮询、收盘补齐、失败重试、水位推进、质量校验。
- 测试：日历边界、休市日、部分失败、幂等重放、新鲜度。
- 验证：六条命令。

### M5：前端看板首屏与钻取
- 目标：替换旧三栏，落地总览、数据状态、自选、指数/市场宽度、五榜、涨停池、K 线/分时钻取与分时回放。
- 测试：替换 App 契约，新增组件与 seam 测试。
- 验证：六条命令。

### M6：端到端验收
- 目标：从空 `data/` 起步验证回补、增量、看板首屏、钻取与状态可信度。
- 验收记录落在本文件末尾。

## 7. 验证方式

每个代码里程碑提交前必须通过：

- `bun run typecheck`
- `bun run build:web`
- `bunx vitest run`
- `CGO_ENABLED=0 go test ./...`
- `go tool mygo vet .`
- `bun run dev`（人工确认窗口与关键交互）

数据失败不得写半成品；不伪造数据或信号。

## 8. 风险与回退

- 1 分钟历史回补深度未承诺：先探测，失败则降级为逐日积累。
- 全市场日线/分钟数据量大：分阶段回补，避免首轮请求与存储爆炸。
- 上游字段口径可能变化：SDK 字段映射集中在 `stock-sdk.ts`，缺字段显式标待补。
- 非交易日与节假日：以交易日历与状态区展示为准，不自动采集。
- 图表能力边界：首批只用 `lightweight-charts`；若后续需要热力图等，先评估依赖并更新 `DEV_RULES.md`。
- 回退：每个里程碑一个 commit，`git reset --hard <上一里程碑 commit>`；`data/` 变更需手工确认清理。

## 9. 验收记录（M1 已完成）

| 项 | 结果 | 日期 |
|---|---|---|
| 路线图与规则迁移 | 通过 | 2026-12-01 |
