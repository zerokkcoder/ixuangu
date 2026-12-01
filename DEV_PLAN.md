# ixuangu 小步迭代开发规划

核心目标：做一个围绕 **A股短线选股** 的桌面端，形成「历史数据 → 策略信号 → 实时行情 → 界面决策」的闭环。每一步都必须可运行、可测试、可回退。

## 全局约定

- 每阶段结束产生 **一个 Git commit**；回退用 `git reset --hard <上一阶段 commit>`。
- 数据库不做自动迁移或回滚，允许手工清理 `data/` 后由下一阶段重建（回退前先确认工作区无未提交改动）。
- 每阶段提交前必须通过 `DEV_RULES.md` 第 4 节的全部验证命令。
- 阶段依赖严格顺序：后一阶段不提前做前一阶段的事。

## 前置：基线提交

当前 Git 零提交。先把现有 MyGo 脚手架原样提交为基线 commit，作为阶段 1 的回退点。

- **交付物**：基线 commit（含 `AGENTS.md`、`DEV_RULES.md`、本文件与脚手架文件）。
- **验证**：`git status` 干净，`git log -1` 可见基线。
- **回退**：`git reset --hard <基线 commit>`。

---

## 阶段 1：项目骨架与数据层打通

- **目标**：把空脚手架变成可启动的 React 桌面端，并验证 SQLite + Parquet 两种存储都能在 `CGO_ENABLED=0` 下读写。
- **交付物**：
  - 前端依赖接入：React、Vite、Bun、Tailwind CSS、shadcn/ui、Zustand、TradingView Lightweight Charts、Lucide Icons、Vitest；`package.json` 脚本保持 `dev:web` / `build:web` / `typecheck` 不变。
  - `src/main.tsx` React 入口，替换示例 greet 页面为一个最小占位页。
  - `src/lib/binding.ts`：唯一 binding adapter，提供强类型方法门面（`greet` / `info` / `ping`）、`onTick` 事件封装、`Result<T>` + `BindingError`；实现内部吸收字符串键映射、参数打包与错误规范化；`mygo generate` 后手动同步 wrapper。
  - `src/lib/binding.test.ts`：Vitest 测试，用 fake binding 覆盖错误规范化与事件封装；业务代码测试 mock `src/lib/binding.ts`。
  - `internal/domain/`：`StockCode`（6 位数字校验）、`Bar`、`Quote`、`Signal` 契约。
  - `internal/store/`：SQLite 建表（含 `bar_index`）与 Parquet 写入/读回的最小实现；`CGO_ENABLED=0` 下可编译。
  - `main.go`：保留 `mygo.Bind`，新增一个 `Ping() string` 绑定供前端调用。
- **验收标准**：
  - `bun run dev` 打开桌面窗口并显示 React 占位页；前端经 `binding.ping()` 能显示返回值，失败时显示错误态。
  - 业务代码不直接 import `src/mygo.ts`；`src/mygo.ts` 仍是生成文件且未被手改。
  - Vitest 通过：Result 错误分支与 `onTick` 订阅行为均有断言。
  - Go 测试能创建 SQLite 表、写入一个 Parquet 文件并读回同样的数据。
- **验证方式**：`bun run typecheck`、`bun run build:web`、`bunx vitest run`、`CGO_ENABLED=0 go test ./...`、`go tool mygo vet .`、`bun run dev` 人工确认窗口与 Ping。
- **回退**：`git reset --hard <基线 commit>`；手工删除 `data/`。

---

## 阶段 2：历史数据接入与入库

- **目标**：用 adata-go 抓取 A股历史 K 线，按股票/年份写入 Parquet，SQLite 只保留索引。
- **交付物**：
  - `internal/domain/`：复用 `ParseStockCode`，新增日期区间校验；代码与日期校验统一在此入口。
  - `internal/history/`：`HistorySource` 接口（带 `context.Context` + 超时）+ adata-go 适配器（`Adjust: "qfq"`；代理从 `HTTPS_PROXY` / `HTTP_PROXY` / `NO_PROXY` 环境变量读取后走 `SetProxy`，不硬编码）。
  - `internal/store/barstore/`：按 `data/bars/<code>/<year>.parquet` 分片写入与读取；临时文件 + 原子改名；跨年区间逐年提交。
  - SQLite `bar_index` 更新逻辑（code / year / rows / updated_at）：每年文件先原子落盘，再在事务里 upsert；重写该年时重算 rows 自愈。
  - `cmd/fetch`：Go 命令入口，接受股票代码与起止日期；重复抓取按请求区间整体替换，使 qfq 复权价刷新。
  - 错误按类别给固定前缀并用 `%w` 包装原始错误：无效代码/日期区间、网络异常、Parquet 写入失败；不引入错误码枚举。
- **验收标准**：
  - 抓取一只股票 30 个交易日数据后，对应 Parquet 文件存在且可读回 30 行。
  - 同一区间重复抓取按区间整体替换，行数不增加且复权价刷新；`bar_index.rows` 与 Parquet 实际行数一致（测试断言）。
  - 失败时（错误代码 / 网络异常 / 写入失败）不留下半成品文件；跨年部分成功时已成功年份保留、失败年份清理临时文件并返回明确文案。
- **验证方式**：`bun run typecheck`、`bun run build:web`、`bunx vitest run`、`CGO_ENABLED=0 go test ./...`（含 mock 数据源单测 + Parquet 读写往返 + 幂等与索引一致性断言）、`go tool mygo vet .`、`bun run dev`（人工确认窗口）；手工跑一次 `cmd/fetch`（指定代码与日期区间）并用 SQLite 查询 `bar_index` 与 Parquet 读回结果比对。
- **回退**：`git reset --hard <阶段 1 commit>`；手工删除 `data/bars/` 与 SQLite 文件。

---

## 阶段 3：实时数据接入

- **目标**：前端用 `stock-sdk` 获取实时行情，经 MyGo binding 回传给 Go 持久化，界面可显示实时价。
- **交付物**：
  - 前端 `lib/stock-sdk.ts`：`stock-sdk` 封装与统一错误类型；A股代码格式校验复用 `domain` 契约。
  - MyGo binding：`SubmitRealtimeSnapshot(snapshot)`，Go 侧实现 `RealtimeSink` 并写入 `realtime_snapshot` 表。
  - 前端实时价展示（最小表格或卡片），带加载态与失败态。
- **验收标准**：
  - 前端能显示至少一只 A股的实时价并定时刷新。
  - 回传后 SQLite `realtime_snapshot` 表有对应记录，字段与 binding 契约一致。
  - 取数失败时显示错误状态，不崩溃、不写空快照。
- **验证方式**：`bun run typecheck`、`bun run build:web`、`CGO_ENABLED=0 go test ./...`、`bun run dev` 人工确认刷新与失败态；查询 SQLite 快照表。
- **回退**：`git reset --hard <阶段 2 commit>`；手工清理 `realtime_snapshot` 表数据。

---

## 阶段 4：选股策略雏形（只规划接口，不落地具体策略）

- **目标**：为短线选股建立可扩展的策略接入契约与信号存储，**当前不指定、不实现任何具体指标公式**；具体策略待后续单独确认后再填入。
- **交付物**：
  - `internal/strategy/`：`Strategy` 接口（输入：历史 K 线 + 实时快照；输出：候选列表 + 信号）、注册表与配置入口（参数不硬编码）。
  - SQLite `strategy_signal` 表结构与落库实现。
  - 接口契约测试用的测试替身（fake strategy / fake bars）。
  - 验收标准文档：预留「策略填入后需要满足的指标」一节，当前为空。
- **验收标准**：
  - 用测试替身注入样本数据，接口能返回结构化信号并落库。
  - 策略实现可替换而不改动调用方。
  - 仓库中不存在任何具体选股指标实现代码。
- **验证方式**：`CGO_ENABLED=0 go test ./...`（接口契约测试 + 落库测试）；检查 `strategy_signal` 表写入结果。
- **回退**：`git reset --hard <阶段 3 commit>`；手工清理 `strategy_signal` 表数据。

---

## 阶段 5：桌面端界面集成

- **目标**：把数据、实时行情、策略信号串成可用的短线选股界面。
- **交付物**：
  - 自选股列表（Zustand 管理选中状态）。
  - 历史 K 线图（TradingView Lightweight Charts，数据来自 Parquet 读回）。
  - 实时行情区与策略信号表格（shadcn/ui 组件 + Tailwind 样式 + Lucide 图标）。
  - 前端与 Go binding 的完整数据流封装。
- **验收标准**：
  - 列表可展示 SQLite 中的股票；点击某只股票显示对应 Parquet 历史 K 线图。
  - 实时价在界面刷新；有策略信号数据时表格正确展示。
  - 界面操作不直接触发数据库访问，全部经 binding。
- **验证方式**：`bun run typecheck`、`bun run build:web`、`go tool mygo vet .`、`bun run dev` 人工逐项确认列表 / K 线 / 实时 / 信号四个区域。
- **回退**：`git reset --hard <阶段 4 commit>`；数据库数据可保留，界面回退后仍可用。

---

## 阶段 6：端到端联调与交付

- **目标**：从空数据目录出发，跑通完整闭环并产出可打包的桌面端。
- **交付物**：
  - 端到端 smoke 清单（写进本文件末尾的「验收记录」节）。
  - `bun run build` 产出的 `build/` 目录。
  - 每阶段一个 commit 的完整 Git 记录。
- **验收标准**：
  - 从空 `data/` 启动 → 抓取历史 → 查看 K 线 → 查看实时价 → 产出策略信号 → 全程无需手工改代码。
  - 所有验证命令通过，桌面端可独立启动。
  - 任一阶段可按约定回退，回退后剩余阶段可被重新执行。
- **验证方式**：按 smoke 清单逐项执行；`bun run typecheck`、`bun run build:web`、`CGO_ENABLED=0 go test ./...`、`go tool mygo vet .`、`bun run build`。
- **回退**：`git reset --hard <阶段 5 commit>`；手工清理 `data/` 后重新走阶段 2。

---

## 验收记录（阶段 6 填写）

| 项 | 结果 | 日期 |
|---|---|---|
| 空数据目录启动 | 待填 | |
| 历史数据抓取与入库 | 待填 | |
| K 线展示 | 待填 | |
| 实时价刷新 | 待填 | |
| 策略信号产出 | 待填 | |
| 桌面端打包 | 待填 | |
