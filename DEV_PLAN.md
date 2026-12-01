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

- **目标**：前端用 `stock-sdk` 取 A股实时快照，经 MyGo binding 回传 Go 持久化；界面显示一只股票的实时价并定时刷新。不做多股票行情区、策略或历史数据改动。
- **前置条件与依赖**：
  - 阶段 2 已提交（`0fb7afe`），工作区干净；`bar_index` 与 Parquet 链路不变。
  - 前端新增 `stock-sdk` 依赖，版本不锁定（跟随最新；风险见下）；`package.json` 脚本保持 `dev:web` / `build:web` / `typecheck` 不变。
  - 保持 `mygo.Bind`；新增 binding 后跑 `mygo generate`，`src/mygo.ts` 仍是生成文件且禁止手改，只手动同步 `src/lib/binding.ts`。
  - 复用 `internal/domain.Quote`（Code / Price / At）与 `ParseStockCode`；前端类型取自 `src/mygo.ts` 的 `RealtimeSnapshot`，不手写第二份 DTO。
- **交付物**：
  - `src/lib/stock-sdk.ts`：封装 `StockSDK`，用 `quotes.cn([code])` 取数；映射 `code` / `price` / `timestamp`（转 ISO 字符串，`null` 视为失败）；统一 `StockSdkError`；5 秒轮询常量与卸载清理。
  - `main.go`：导出 `RealtimeSnapshot{Code string; Price float64; At string}`（仅基础类型，保证生成稳定）；新增 `SubmitSnapshot(s RealtimeSnapshot) error`，Go 侧用 `domain.ParseStockCode` 校验后转 `domain.Quote`。
  - `src/mygo.ts`（生成）与 `src/lib/binding.ts`：新增 `submitSnapshot(snapshot)` 门面，返回 `Result<void>`；同步扩展错误规范化与 fake raw 注入。
  - `internal/realtime/`：`RealtimeSink` 接口与 SQLite 实现；`internal/store` 的 `CreateSchema` 增加 `realtime_snapshot` 表（`code TEXT, at TEXT, price REAL, PRIMARY KEY(code, at)`）；重复快照忽略，不写空记录。
  - `src/app/App.tsx`：一个代码输入 + 价格/时间文本 + 加载态与失败态；SDK 结果直接显示，`submitSnapshot` 失败单独提示；完整实时行情区留给阶段 5。
- **任务与优先级**（P0 必做，P1 验收增强；工时为相对估算）：
  - P0 新增 `stock-sdk` 依赖与 `src/lib/stock-sdk.ts` 适配器（0.5d）
  - P0 `realtime_snapshot` 表与 `RealtimeSink` 落库（0.5d）
  - P0 Go binding `SubmitSnapshot` + `mygo generate` + wrapper 同步（0.5d）
  - P0 最小前端展示与 5 秒轮询（0.5d）
  - P1 三个 seam 的测试与错误态文案（0.5d）
  - P1 手工联调与查询验收记录（0.25d）
  - 里程碑：以上全部完成并通过六条验证命令后，产生**阶段 3 commit**（单个 commit）。
- **依赖关系**：`stock-sdk` 适配器 → binding 门面 → `RealtimeSink` 落库 → 前端展示；测试随各任务同批完成，不堆到最后。
- **验收标准**：
  - 输入一只 A股代码后界面显示实时价，5 秒内自动刷新，卸载后不再请求。
  - 每次成功快照在 `realtime_snapshot` 有一条对应记录；同一 `(code, at)` 重复提交不新增行。
  - 取数失败、代码非法、提交失败均有明确错误态；不崩溃、不写空快照。
- **测试要求**（三个 seam）：
  - `src/lib/stock-sdk.ts`：mock `StockSDK`，断言 `code` / `price` / `timestamp` 映射与 `timestamp=null` 报错。
  - `src/lib/binding.ts`：扩展 `fakeRaw`，断言 `submitSnapshot` 成功与错误规范化。
  - `internal/realtime`：临时 SQLite，断言写入、重复 `(code, at)` 不重复、非法代码不落库。
  - `CGO_ENABLED=0 go test ./...` 与 `bunx vitest run` 须覆盖上述 seam。
- **风险点与应对**：
  - `stock-sdk` 不锁版本：上游 v2 有破坏性变更史，字段或异常类型可能变化；应对：字段映射集中在 `stock-sdk.ts`，验证失败时先锁定当时版本再排查。
  - 浏览器直连行情源受 CORS / 网络限制：失败态明确提示，不写空快照；人工验证需联网。
  - SDK 字段口径（beta 阶段成交量/额可能非标准单位）：阶段 3 只用 `price` 与 `timestamp`，不使用成交量/额。
  - `timestamp=null`：跳过该快照并报错，不以客户端时间兜底。
  - 快照表随轮询增长：主键去重控制重复，阶段 3 不做清理策略。
  - `mygo generate` 漂移：生成后手动同步 wrapper，禁止手改 `src/mygo.ts`。
- **与其他阶段的衔接**：
  - 上游：阶段 2 的 `0fb7afe` 是本阶段回退点；不改历史数据与 Parquet 链路。
  - 下游：阶段 4 的 `Strategy` 读取 `realtime_snapshot` 最新快照；阶段 5 在本阶段最小展示上做完整实时行情区，不重复搭 binding；阶段 6 smoke 检查实时价刷新。
- **验证方式**：`bun run typecheck`、`bun run build:web`、`bunx vitest run`、`CGO_ENABLED=0 go test ./...`、`go tool mygo vet .`、`bun run dev`（人工确认刷新与失败态）；手工查询 `realtime_snapshot` 记录并与 binding 契约比对。
- **文档一致性**：本轮只改本节；阶段 4/6 的验证命令缺失不在本次范围。
- **回退**：`git reset --hard <阶段 2 commit>`；手工清理 `realtime_snapshot` 表数据。

---

## 阶段 4：选股策略雏形（只规划接口，不落地具体策略）

- **目标**：为短线选股建立可扩展的策略接入契约与信号存储；当前不指定、不实现任何具体指标公式。调研结果仅记录在 `docs/research/short-term-strategies.md`，不作为实现承诺。
- **前置条件与依赖**：
  - 阶段 3 已提交（`0336ffc`），工作区干净；不改动历史 Parquet、实时快照与 binding。
  - `domain.Signal` 扩展字段后，前端类型由阶段 5 的 binding 生成，本阶段不新增 binding。
  - 策略输入由调用方注入；阶段 6 负责从 `barstore` 与 `realtime_snapshot` 取数。
  - 一手调研未发现可核验的胜率数字；接口与验收不写胜率承诺。
- **交付物**：
  - `internal/domain/`：扩展 `Signal{Code, Name, Strategy, At, Strength}`；数据契约仍只在 domain 定义。
  - `internal/strategy/`：强类型 `Params{Window int; Threshold float64}`；`Input{Bars []domain.Bar; Quote domain.Quote; Params Params}`；`Strategy.Evaluate(ctx, Input) ([]domain.Signal, error)`。
  - `internal/strategy/registry.go`：`Register(name, factory(Params))` 与 `Resolve(name, Params) (Strategy, error)`；生产注册表为空，未注册名称返回明确错误；fake strategy 只在测试。
  - SQLite `strategy_signal` 表（code / strategy / at / name / strength，主键 `(code, strategy, at)`）与落库实现；重复信号忽略。
  - 测试替身：fake strategy / fake bars / fake quote。
  - 本节末尾「策略填入后需要满足的指标」空节，当前为空。
- **任务与优先级**（P0 必做，P1 验收增强；工时为相对估算）：
  - P0 扩展 `domain.Signal` 与 `strategy_signal` schema（0.25d）
  - P0 `Strategy` 接口、`Input` / `Params` 与空注册表（0.5d）
  - P0 信号落库与主键去重（0.5d）
  - P1 两个 seam 的契约测试与 fake 替身（0.5d）
  - P1 手工检查表结构与空节（0.25d）
  - 里程碑：全部通过六条验证命令后，产生**阶段 4 commit**（单个 commit）。
- **依赖关系**：domain 契约 → `Strategy` / 注册表 → 信号落库 → 测试替身；不依赖任何具体策略实现。
- **验收标准**：
  - 用 fake strategy 注入样本 bars / quote，`Evaluate` 返回结构化 `Signal` 并可落库。
  - 未注册名称 `Resolve` 返回明确错误；替换策略实现不需要改调用方。
  - 同一 `(code, strategy, at)` 重复落库不新增行。
  - 仓库中不存在任何具体选股指标实现代码。
- **测试要求**（两个 seam）：
  - `Strategy` 接口契约：fake strategy + fake bars / quote，断言输出结构化信号、错误传递与实现可替换。
  - SQLite 落库：临时 DB，断言字段一致、主键去重、schema 未初始化时明确报错。
  - `CGO_ENABLED=0 go test ./...` 须覆盖上述 seam。
- **风险点与应对**：
  - 调研只证明部分策略族有统计支持，无可核验胜率；应对：不把胜率写进接口或验收，具体策略待后续确认。
  - 生产注册表为空，阶段 4 无法端到端产出真实信号；应对：用 fake strategy 验证链路，具体策略注册另行安排。
  - `domain.Signal` 字段扩展会影响后续 binding；应对：阶段 5 再从生成类型消费，本阶段不新增 binding。
  - `Params` 当前字段是占位；具体策略可能需要新字段；应对：新增字段时只改 `Params` 与 factory，不改 `Strategy` 接口。
  - 调用方注入数据要求后续编排阶段正确组装 bars / quote；应对：契约测试固定输入形状。
- **与其他阶段的衔接**：
  - 上游：阶段 3 的 `0336ffc` 是本阶段回退点；复用 `realtime_snapshot` 的 Quote 形状与 `barstore` 读回能力。
  - 下游：阶段 5 读取 `strategy_signal` 做信号表格，不重复建 binding；策略编排与落库另行安排。
- **验证方式**：`bun run typecheck`、`bun run build:web`、`bunx vitest run`、`CGO_ENABLED=0 go test ./...`、`go tool mygo vet .`、`bun run dev`（人工确认窗口未破坏）；手工检查 `strategy_signal` 表写入结果。
- **回退**：`git reset --hard <阶段 3 commit>`；手工清理 `strategy_signal` 表数据。

### 策略填入后需要满足的指标（当前为空）

（待具体策略确认后填写）

---

## 阶段 5：桌面端界面集成

- **目标**：把自选股、历史 K 线、实时行情与策略信号串成可用的短线选股界面；不实现新策略逻辑，不新增指标计算。
- **前置条件与依赖**：
  - 阶段 4 已提交（`a07799d`），工作区干净；`strategy_signal` 表与 `store.StrategySignals` 已存在，`barstore.ReadYear` 与 `domain.ValidateDateRange` 可复用。
  - `src/mygo.ts` 仍是生成文件，禁止手改；新增 binding 后跑 `bun run generate`，再手动同步 `src/lib/binding.ts`。
  - 前端类型由 `src/mygo.ts` 生成；Go 侧用基础类型 DTO（如 `BarDTO` / `SignalDTO`）转换 `domain.Bar` / `domain.Signal`，避免生成器处理自定义别名。
  - 阶段 4 的生产注册表为空，`strategy_signal` 可能为空；界面必须支持空态，不伪造信号。
- **交付物**：
  - `internal/store`：新增 `watchlist(code TEXT PRIMARY KEY, added_at TEXT)` 表与 `AddWatch` / `RemoveWatch` / `ListWatchCodes` 方法。
  - `main.go`：新增 binding `AddWatch(code) error`、`RemoveWatch(code) error`、`ListWatch() ([]string, error)`、`GetBars(code, start, end) ([]BarDTO, error)`、`ListSignals() ([]SignalDTO, error)`；`GetBars` 经 `barstore.ReadRange` 按年分片读回并过滤区间，日期与代码校验走 `domain`，错误用 `%w` 包装。
  - `bun run generate` 生成的 `src/mygo.ts`；`src/lib/binding.ts` 同步扩展 `RawBinding`、`defaultRaw`、门面与 `fakeRaw`，所有返回仍为 `Result<T>` / `BindingError`。
  - `src/stores/useSelectionStore.ts`：Zustand store 保存 `selectedCode` 与 `start` / `end`，文件与命名符合 `DEV_RULES.md` §2。
  - `src/components/`：四个小组件 `StockList.tsx`、`BarChartPanel.tsx`、`RealtimePanel.tsx`、`SignalTable.tsx`；App 只负责布局与 store 接线。
  - 引入 shadcn/ui 的**最小范围**：`components.json` + Button / Input / Table / Card 四个组件复制进仓库及所需 Radix 依赖；保留 Tailwind 与 Lucide，不做主题生成器。
  - `src/app/App.tsx`：起止日期输入框（写入 store）、四个区域布局；把阶段 3 的单股票实时面板重构进 `RealtimePanel`，由 `selectedCode` 驱动，删除重复输入。
- **任务与优先级**（P0 必做，P1 验收增强；工时为相对估算）：
  - P0 watchlist 表 + 三个自选股 binding（0.5d）
  - P0 `GetBars` / `ListSignals` binding + DTO 转换 + `mygo generate` + wrapper 同步（1d）
  - P0 `useSelectionStore` 与四个组件骨架（0.5d）
  - P0 `BarChartPanel` 接入 Lightweight Charts、`RealtimePanel` 重构（1d）
  - P1 `SignalTable` 与空态、错误态（0.5d）
  - P1 两个 seam 的测试与手工联调（0.5d）
  - 里程碑：全部通过六条验证命令后，产生**阶段 5 commit**（单个 commit）。
- **依赖关系**：watchlist / binding → 生成类型与 wrapper → store → 四个组件 → App 布局；测试随各任务同批完成。
- **验收标准**：
  - 可通过界面添加、删除、列出自选股；点击列表项更新 `selectedCode`。
  - 选择代码与起止日期后，K 线图显示 `GetBars` 返回的对应区间数据；非法日期由 Go 侧返回明确错误。
  - `RealtimePanel` 跟随 `selectedCode` 每 5 秒刷新，保留阶段 3 的加载态与错误态。
  - `SignalTable` 只展示 `ListSignals` 返回的信号，并按 `selectedCode` 筛选；无匹配信号时显示空态。
  - 界面不直接读写 SQLite / Parquet，全部经 binding；前端不手写第二份数据契约。
- **测试要求**（两个 seam）：
  - `src/lib/binding.ts`：扩展 `fakeRaw`，断言五个新方法的参数透传、`Result<T>` 成功与错误规范化。
  - `src/app/App.tsx`：mock `binding`，断言自选股列表、K 线容器、实时面板、信号表格与空态/错误态渲染；DOM 测试加 `// @vitest-environment jsdom`。
  - `bunx vitest run` 与 `CGO_ENABLED=0 go test ./...` 均须通过；新增 Go binding 的日期/代码校验由 Go 单测覆盖。
- **风险点与应对**：
  - shadcn/ui 引入依赖与样板：应对：只取四个组件，不跑完整主题初始化；超出即停。
  - MyGo 对自定义类型别名支持未验证：应对：binding 入参/返回只用基础类型 DTO，Go 侧转换 domain 契约。
  - watchlist 中的股票可能尚未抓取：应对：`GetBars` 返回空数组与明确文案，图表显示空态，不报错崩溃。
  - `strategy_signal` 在阶段 5 仍为空：应对：表格显示空态；真实信号依赖具体策略，不在阶段 5 伪造或实现。
  - 重构阶段 3 实时面板可能引入回归：应对：保留原有错误态与轮询清理逻辑，并在 App 测试中覆盖。
- **与其他阶段的衔接**：
  - 上游：阶段 3 的 `0336ffc` 提供实时快照与最小面板；阶段 4 的 `a07799d` 提供信号契约与查询方法。
  - 下游：阶段 6 smoke 检查 K 线 / 实时等区域并从空 `data/` 重走全链路；信号空态不作为验收项，阶段 5 不实现策略注册。
- **验证方式**：`bun run typecheck`、`bun run build:web`、`bunx vitest run`、`CGO_ENABLED=0 go test ./...`、`go tool mygo vet .`、`bun run dev`（人工逐项确认列表 / K 线 / 实时 / 信号四个区域）。
- **回退**：`git reset --hard <阶段 4 commit>`；数据库数据可保留，watchlist 表会变成孤儿表，可按需手工清理。

## 阶段 5.5：前端布局与样式精炼（短线选股终端）

- **目标**：在不改数据契约、不新增依赖的前提下，把阶段 5 的四卡仪表盘改造成契合短线选股的深色三栏交易终端；只改布局、CSS、DOM 结构与 `main.go` 窗口初始配置。
- **前置条件与依赖**：
  - 阶段 5 已提交，工作区干净；阶段 4 注册表仍为空、`strategy_signal` 可为空，空态必须保留。
  - `DEV_RULES.md` 锁定技术栈：不得引入第二套 UI 库或图表库；本阶段不新增组件文件、不新增 binding、不新增依赖、不动 `src/mygo.ts`；唯一 Go 改动是 `main.go` 的窗口初始状态配置。
  - 现有 `src/app/App.test.tsx` 锁定的文案与行为视为契约，不得修改。
- **设计决策（grilling 已确认）**：
  - **视觉**：专业交易终端；强制深色并移除 `prefers-color-scheme` 浅色分支；近黑平底 + 1px 细边框面板 + 极淡网格背景；琥珀金为唯一强调色；红涨绿跌遵循 A 股习惯。
  - **排版**：系统字体 + 等宽数字 + `tabular-nums`；正文 12–13px，表格行高约 28px；紧凑内边距。
  - **布局**：三栏工作站——左轨自选股 / 中栏 K 线主舞台 / 右轨信号；中栏顶部为实时条（代码 + 大字最新价 + 时间 + 提交状态）；日期输入移到中栏图表标题行；header 压缩为单行状态栏并加 Go bridge 状态点。
  - **滚动**：左右轨 `overflow-y-auto` 独立滚动，中栏固定；窄窗设最小宽度并横向滚动，不重排三栏。
  - **图表**：`lightweight-charts` 用深色背景、细网格、红涨绿跌，高度约 320；不加成交量 series。
  - **状态**：空态低对比虚线细框，错误态左侧竖条；所有文案不变。
  - **动效**：仅 hover/focus 过渡，无入场动画。
  - **装饰边界**：只新增 Go bridge 状态点；不新增面板计数徽章、信号强度条、选中行左边框。
  - **窗口**：首次启动默认全屏；`main.go` 设置 `FullScreen: true` 并保留 `StateKey: "main"`，用户退出全屏后下次保持退出状态。
- **任务与优先级**：
  - P0 `src/style.css` 建立深色 token、网格背景、紧凑排版与通用空态/错误态样式。
  - P0 `src/app/App.tsx` 重排为三栏骨架，header 压缩，日期输入迁入中栏图表标题行。
  - P0 四个业务组件调整 className 与 DOM 顺序以适配三栏；`BarChartPanel` 同步图表主题与高度。
  - P0 `main.go` 设置 `FullScreen: true` 并保留 `StateKey: "main"`。
  - P1 纯 CSS 装饰节点（仅 Go bridge 状态点）与窄窗横向滚动处理。
  - 里程碑：六条验证命令全绿后产生单个 **阶段 5.5 commit**。
- **验收标准**：
  - 首屏为三栏；左轨自选股、中栏 K 线 + 实时条、右轨信号，层级明确。
  - 首次启动窗口默认全屏；用户退出全屏后，下次启动保持退出状态。
  - 深色终端视觉统一，无浅色分支；红涨绿跌一致；强调色仅用于选中/焦点/状态点。
  - 日期输入位于中栏图表标题行，仍更新 store 的 `start` / `end`。
  - 左右轨独立滚动且中栏不被带跑；窗口变窄时出现横向滚动而非错乱。
  - 空态/错误态文案、面板标题、`aria-label="K 线容器"` 与现有接口行为完全不变。
  - 无新增依赖、无新增组件文件、无 binding / `src/mygo.ts` 改动；Go 仅 `main.go` 窗口初始配置有改动。
- **测试要求**：
  - 不修改现有断言；`bunx vitest run` 必须通过，`App.test.tsx` 的四个面板标题、K 线容器、空态/错误态、日期输入行为继续有效。
  - 新增纯 CSS 装饰节点不得引入新的 `role` 或可访问名称冲突。
- **风险点与应对**：
  - 强制深色后系统浅色偏好用户无法切换：本阶段接受；如后续需要再另立主题阶段。
  - 极小窗口三栏仍可能拥挤：以最小宽度 + 横向滚动兜底。
  - 样式改动可能误触测试锁定的文案/结构：只改 className 与容器结构，不改文案与标签。
  - `StateKey` 会覆盖 `FullScreen`：已有 `window-state.json` 时不会再次强制全屏；首次全屏仅对无历史状态的新用户生效。
- **验证方式**：`bun run typecheck`、`bun run build:web`、`bunx vitest run`、`CGO_ENABLED=0 go test ./...`、`go tool mygo vet .`、`bun run dev`（人工确认首次全屏、三栏、滚动、空态与错误态）。
- **回退**：`git reset --hard <阶段 5 commit>`；本阶段无 schema / 数据变更。

---

## 阶段 6：端到端验收（不含信号与打包）

- **目标**：从空 `data/` 出发，跑通 bootstrap → 自选股 → 历史抓取 → K 线 → 实时价 → 快照落库的闭环；不处理策略信号产出，不产出桌面端安装包。
- **前置条件与依赖**：
  - 阶段 5.5 已提交（`5d3c986`），工作区干净；阶段 5 的四个 binding 与阶段 5.5 的三栏界面可用。
  - `data/` 当前非空（`ixuangu.db` 与 `bars/000001/2026.parquet`）；执行前必须取得用户对清空 `data/` 的明确确认，执行后保留空库。
  - `cmd/fetch` 支持 `-code/-start/-end`；`src/mygo.ts` 为生成文件，本阶段不手改、不新增依赖/组件/binding。
- **交付物**：
  - 规划轮只改写本文件阶段 6 与末尾「验收记录」表；执行轮按清单执行并填表。
  - 阶段 6 执行后按验收记录表逐项填写结果与日期，并产生单个阶段 6 commit。
- **Smoke 清单（执行顺序）**：
  1. 确认 `data/` 将被清空且现有样本不恢复；取得明确确认后清空 `data/`。
  2. `bun run dev` 启动桌面窗口：确认首次全屏、三栏布局、四个面板空态正常，无 `role="alert"` 错误。
  3. 在自选股面板添加 `000001` 并点击选择，确认 `selectedCode` 生效。
  4. 抓取历史：`go run ./cmd/fetch -code 000001 -start 2026-01-01 -end 2026-01-31`，确认返回 `fetched N bars` 且 `data/bars/000001/2026.parquet` 与 `bar_index` 有数据。
  5. 在图表标题行设置 `2026-01-01` / `2026-01-31`，确认 K 线显示对应区间。
  6. 实时面板每 5 秒刷新，显示代码/大字价格/时间/提交状态；无错误态。
  7. 用临时 Go 脚本（复用 `modernc/sqlite`）只读查询 `realtime_snapshot` 中 `code='000001'` 的记录，确认 `at`/`price` 与界面一致；若 UI 不可用，可降级为脚本写入样例快照后只读查询，并在验收记录中标注 UI 未验证；脚本执行后删除，不改仓库。
- **验收标准**：
  - 从空 `data/` 启动 → 加自选股 → 抓取历史 → 查看 K 线 → 查看实时价 → 核对快照落库，全程无需手工改代码。
  - 首次全屏与三栏布局生效；四个面板标题、空态/错误态文案与 `aria-label="K 线容器"` 保持阶段 5.5 契约。
  - 快照核对通过；策略信号为空时只显示空态，不作为本阶段验收项；不执行桌面打包。
  - 自动化验证命令与 `bun run dev` 均须通过；未验证项必须在验收记录中明确标注，不得记为通过；任一阶段可按约定回退。
- **验证方式**：`bun run typecheck`、`bun run build:web`、`bunx vitest run`、`CGO_ENABLED=0 go test ./...`、`go tool mygo vet .`、`bun run dev`（人工逐项确认全屏、三栏、空态、日期区间与实时刷新）。
- **风险点与应对**：
  - 清空 `data/` 会丢失现有 `000001` 样本：执行前必须再次明确确认；验收后保留空库。
  - 环境无 `sqlite3` CLI：用临时 Go 脚本只读查询并删除；若 UI 不可用，脚本可写入样例快照并标注降级，避免新增依赖或仓库改动。
  - `cmd/fetch` 依赖 adata-go 与代理配置：若抓取失败，记录错误并停在抓取步骤，不伪造数据。
- **回退**：`git reset --hard <阶段 5.5 commit>`；`data/` 已按本阶段清空则保持空库，重新走阶段 2 前再确认数据。

---

## 验收记录（阶段 6 填写）

| 项 | 结果 | 日期 |
|---|---|---|
| 空数据目录启动 | 通过 | 2026-12-01 |
| 首次全屏与三栏布局 | 未验证（浏览器自动化取消） | 2026-12-01 |
| 自选股添加与选择 | 部分通过（存储层写入，UI 未验证） | 2026-12-01 |
| 历史数据抓取与入库 | 通过（fetched 20 bars） | 2026-12-01 |
| K 线展示 | 未验证（浏览器自动化取消） | 2026-12-01 |
| 实时价刷新 | 未验证（浏览器自动化取消） | 2026-12-01 |
| 实时快照落库核对 | 部分通过（脚本写入样例快照后只读查得；UI→binding 链路未验证） | 2026-12-01 |
