# 本地短线数据看板调研（一手来源）

> 范围：从"输入代码再获取数据"转向**本地短线数据看板**所需的功能类别与数据引擎要求。本文不是投资建议。
> 方法：能力断言优先核对其官方文档、包内类型定义（.d.ts）、SDK 源码与交易所接口原文；本地结论给出 `文件:行` 引用；未核实项单列，不冒充事实。
> 对齐：已按团队决策对齐——首批看板为总览、数据状态、自选、指数/市场宽度、全市场五榜；K 线/分时作为钻取；数据引擎目标为全 A 股 + 指数 universe、日线全量、分时先覆盖指数与 watchlist、日线 2 年 + 分时 20 交易日回补。

## 0. 结论摘要

1. **首批看板五个区域全部可由现有数据源支撑**，五榜可以纯本地从全市场快照排序得到，不需要新数据接口。
2. **两个硬限制必须写进路线图**：(a) 1 分钟分时不支持复权（stock-sdk 明文），分时应存不复权原始价 + 相对昨收涨跌幅；(b) 历史分钟线的可回补深度在 SDK 文档中**没有承诺**，"分时 20 交易日回补"需先做一次探测验证，不可得则降级为"逐日采集积累"。
3. **现有 Go 引擎离目标差四件事**：交易日历表、交易日水位/source_at、日线字段扩展（amount/pre_close/change_pct/turnover）、按交易日的增量 upsert（当前是按年整体替换）。
4. 前端图表用已装的 lightweight-charts 5.3 即可覆盖 K 线/分时/成交量/实时刷新，无需新增依赖。

---

## 1. 数据源能力核验：可支撑 vs 不可支撑

采集 adapter 为 TS 侧 `stock-sdk`（`package.json`，e:/zerokx/projects/ixuangu/package.json:23，实际安装 v2.5.0）。以下逐项给出包内类型定义（`node_modules/stock-sdk/dist/sdk.d-CxFt7FRl.d.ts`，下称 SDK 类型）的一手依据。

### 1.1 可支撑（有一手依据）

| 能力 | 数据源接口 | 一手依据 | 结论 |
|---|---|---|---|
| 交易日历 | `sdk.calendar.isTradingDay / nextTradingDay / prevTradingDay`、`sdk.reference.tradingCalendar()` | SDK 类型 e:/zerokx/projects/ixuangu/node_modules/stock-sdk/dist/sdk.d-CxFt7FRl.d.ts:2789-2800；日历上游为腾讯接口、带 12 小时缓存（同文件:2550-2551） | 支撑。备用：adata-go 的 `TradeCalendar(year)` 直接走深交所官方 API（见 1.3） |
| 全市场代码表 | `sdk.codes.cn(options)`，支持 `simple` 与 `sh/sz/bj/kc/cy` 过滤 | SDK 类型同文件:2655-2660 与 :2071-2085 | 支撑，可作 universe 起点 |
| 全市场批量行情 | `sdk.batch.cn({ batchSize, concurrency, onProgress })`，默认单批 500、并发 7；`sdk.batch.byCodes(codes)` | SDK 类型同文件:2662-2671 与 :2032-2046 | 支撑。`FullQuote` 含 price/prevClose/OHLC/volume/amount/turnoverRate/limitUp/limitDown/volumeRatio/avgPrice/流通与总市值（同文件:158-232），市场宽度与五榜可直接由快照本地计算 |
| 指数行情/K 线 | 符号模型统一容错（`sh000001` 等），`sdk.quotes.cn(['sh000001',…])`、`sdk.batch.byCodes`、`sdk.kline.cn` | SDK 类型同文件:2644-2653、:2673-2674；README 符号指南提及中证等指数（e:/zerokx/projects/ixuangu/node_modules/stock-sdk/README.md:63） | 支撑。指数代码表不在 `codes.cn`（其注释只列 A 股板块），需自维护指数清单 |
| 日线历史（含 qfq） | `sdk.kline.cn(symbol, { period:'daily', adjust:'qfq', startDate, endDate })` | SDK 类型同文件:2107-2126（复权三档与日期参数）、:2673-2674 | 支撑，2 年日线回补可行 |
| 分时 / 分钟 K 线 | `sdk.kline.cnMinute(symbol, { period:'1'/'5'/'15'/'30'/'60' })`；当日分时 `sdk.quotes.timeline(code)` | SDK 类型同文件:2675 与 :2127-2144、:2387 | 分时钻取支撑；历史回补深度未承诺，见 1.2 |
| 涨停 / 异动 / 榜单 | `sdk.marketEvent.ztPool(type, date)`（6 类池：zt/yesterday/strong/sub_new/broken/dt）、`stockChanges`、`boardChanges`、`unusualFluctuation`；`sdk.fundFlow.rank / sectorRank / market`；`sdk.dragonTiger.detail / stockStats` | SDK 类型同文件:2753-2769 与 :1073-1090、:2738-2744 | 涨停池、异动、资金流榜支撑。历史榜单回补能力未文档化，见 1.2 |
| 板块热力 | `sdk.board.industry.list/spot/constituents/kline`、`sdk.board.concept.*`（均含 minuteKline） | SDK 类型同文件:2689-2705 | 支撑行业/概念热榜与板块成分钻取 |
| 市场状态 | `sdk.calendar.marketStatus()` → `pre_market/open/lunch_break/after_hours/closed`；A 股午休定义为 11:30-13:00 | SDK 类型同文件:2789-2795 与 :2533-2543 | 支撑"数据状态"区的盘势状态显示 |

### 1.2 不可支撑 / 有限制（有一手依据或明确标注未核实）

1. **1 分钟分时不支持复权**："仅 5/15/30/60 分钟有效;1 分钟分时不支持复权"——SDK 类型 e:/zerokx/projects/ixuangu/node_modules/stock-sdk/dist/sdk.d-CxFt7FRl.d.ts:2131。**推论**：分时存储应为不复权原始价 + 相对昨收的涨跌幅；qfq 口径只对日线与 ≥5 分钟 K 成立。路线图中"字段 OHLCV + amount/pre_close/change_pct/turnover，保持 qfq"应修订为**日线保持 qfq、分时存原始价**。
2. **历史分钟线回补深度未承诺（未核实）**：`MinuteKlineOptions` 提供 startDate/endDate（同文件:2127-2144），但 SDK 文档与类型注释均未说明 1 分钟线可回溯多少个交易日；港美分钟分时注释只承诺"最近 N 个交易日，默认 1，可设 5"（同文件:2193、:2218），A 股未给等价承诺。**"分时 20 交易日回补"必须先做一次实际探测**；若上游不可得，回补目标降级为自采集首日起积累。
3. **旧 Go 路径只能取当日分时**：adata-go `GetMarketMin` 硬编码东财 trends2 接口 `ndays:"1"`——E:/zerokx/codes/gocodes/pkg/mod/github.com/onepiecelover/adata-go@v0.0.0-20250910171811-a0a9f2181096/pkg/stock/market/market.go:262-278。按团队决策采集已移交 stock-sdk，此限制仅影响是否保留 adata-go 分时通道的取舍。
4. **涨跌停价格依赖上游计算**：`FullQuote.limitUp/limitDown` 字段可空（SDK 类型同文件:217-220），可支撑显示；**本地不复述 10%/20%/5% 等规则数值**（本次未取得交易所规则原文，标注未核实）。
5. **榜单的历史回补未文档化**：`ztPool(type, date)` 带日期参数（同文件:2755）暗示可查历史，但可回溯范围未承诺（未核实）；路线图如需"涨停历史"应按交易日逐日落盘积累，而非依赖接口回补。
6. **指数代码表需自维护**：`GetAShareCodeListOptions` 注释只列 A 股交易所/板块（同文件:2071-2085），指数代码不在其中；建议指数清单（上证/深证/创业板指/科创 50 等）写死在配置或落 SQLite 参考表。

### 1.3 交易日历的交易所一手来源

- 深交所官方 API：`http://www.szse.cn/api/report/exchange/onepersistenthour/monthList?month=YYYY-MM`。本次实测 2026-01 返回字段：`jyrq`（YYYY-MM-DD 交易日期）、`jybz`（字符串，"1"=交易日，"0"=非交易日）、`zrxh`（星期序号 1-7）。实测核验于 2026-12-01。
- adata-go 的 `TradeCalendar(year)` 正是调该接口（12 个月循环）：E:/zerokx/codes/gocodes/pkg/mod/github.com/onepiecelover/adata-go@v0.0.0-20250910171811-a0a9f2181096/pkg/stock/info/info.go:576-612；类型 `TradeCalendar{TradeDate, TradeStatus, DayWeek}` 同目录 pkg/types/types.go:135-140。
- 采集侧 stock-sdk 用腾讯上游日历（SDK 类型:2550）。**建议**：Go 存储层日历以深交所接口为准落表，stock-sdk 日历仅作采集期临时判断，两源不一致时以深交所为准并打质量标记。

### 1.4 图表库能力（lightweight-charts 5.3，已安装）

官方文档 https://tradingview.github.io/lightweight-charts/docs ：内置系列含 Candlestick/Line/Area/Histogram/Bar/Baseline，足够覆盖日 K（Candlestick+Histogram 成交量）、分时（Line/Area + 均价线）；`series.update(bar)` 官方指定用于实时追加/更新最后一根，`setData` 整体替换不推荐做增量（同一页面）；Panes 支持同图表垂直分层（价格+成交量）。数据由调用方以 `{time,…}` 数组提供，无内置请求逻辑——与"Go 出快照、前端纯渲染"的单页架构吻合。许可证要求公开页面保留 TradingView 署名链接。

### 1.5 存储选型依据（沿用既有 SQLite + Parquet，go.mod:8-9）

- SQLite 官方 WAL 文档 https://www.sqlite.org/wal.html ：读写互不阻塞、读事务持快照，适配"采集进程写 + 看板读"；限制为单写者、需处理偶发 SQLITE_BUSY、长读事务可致 checkpoint 饥饿。看板查询应短促（分页、LIMIT），采集用单写连接。
- Parquet 官方格式文档 https://parquet.apache.org/docs/file-format/ ：列式 + 行组 + min/max 统计支撑谓词下推，适配按 code/年份切片的本地扫描；现引擎已按年分片（cmd/fetch/fetch.go:40-66）。
- 现有原子写模式（tmp + rename）可复用：internal/store/store.go:244-256。

---

## 2. 现有引擎与目标的差距

（以下均为本地一手事实）

| 目标 | 现状 | 差距 |
|---|---|---|
| 交易日感知增量 | `internal/domain/date.go:9-31` 只解析/校验日期，无日历；`cmd/fetch/fetch.go:53-66` 按 `barstore.Years()` 整年 `ReplaceYear` | 需交易日历表 + "最后已落盘交易日"水位 + 按交易日 upsert（而非整年替换） |
| source_at / 质量标记 | `bar_index` 只有 (code, year, rows, updated_at)（internal/store/store.go:41-47），快照表只有 (code, at, price)（同文件:51-59） | 需 per-code 维度水位与 source_at、质量标记字段 |
| 日线字段 | `domain.Bar` 只有 OHLCV（internal/domain/domain.go:23-31）；Parquet `barRow` 同（store.go:222-230） | 补 amount/pre_close/change_pct/turnover；adata-go 上游字段本就齐（pkg/types/types.go:44-57） |
| 分时数据模型 | 无。`realtime_snapshot` 只存单点 price | 新建分时 Parquet 分片（按 code/date）与采集通道（stock-sdk `quotes.timeline` / `kline.cnMinute`） |
| Universe 规模 | fetch 单票单次运行（cmd/fetch/main.go:12-26） | 全 A 批量采集（stock-sdk `batch.cn` 自带并发/批量），约 5000+ 只（node_modules/stock-sdk/README.md:107） |
| 校验失败不落盘 | 日线有日期/范围校验（cmd/fetch/fetch.go:42-50）；快照有 price>0/at 非空校验（internal/realtime/realtime.go:13-25） | 校验失败的批直接拒绝落盘并计入状态，扩展到分时与榜单通道 |

幂等性现状是可复用的正面资产：`InsertRealtimeSnapshot`/`InsertStrategySignal` 用 `INSERT OR IGNORE` 以自然键去重（store.go:95、:113）；Parquet 原子替换（tmp+rename）保证分片级幂等。增量设计应延续"自然键去重 + 分片原子替换"，把分片粒度从"年"细化到"交易日"（日线）与"code/date"（分时）。

---

## 3. 看板功能类别建议（推荐项 C）

首批五区按已对齐决策落地；每项标注所需数据与数据源支撑状态（依据见第 1 节）。

### 3.1 总览区
指数卡片行（上证/深证/创业板指/科创 50 等自维护清单）：最新价、涨跌幅、成交额。数据：`quotes.cn` 或 `batch.byCodes` + 历史对照 `kline.cn`。本地短线看板需要它做"今天是哪种市场"的第一判断；本地化意义在于开盘即见、不依赖网络往返。

### 3.2 数据状态区（差异化核心）
交易日/水位/新鲜度面板：当前交易日历状态（`calendar.marketStatus`）、日线水位（最后落盘交易日）、分时新鲜度（最后 source_at）、今日采集失败计数。**这是"本地优先"承诺的可见化**：用户能看到数据是否可信、是否过期，而不是盲信界面数字。数据全部来自 Go 存储层，零外部依赖。

### 3.3 自选区
watchlist 行情行 + 钻取入口。数据：现有 watchlist 表（store.go:71-77）+ `batch.byCodes`。已有本地表结构可直接沿用。

### 3.4 指数/市场宽度区
涨跌家数、涨跌停家数、涨停池规模。宽度由全市场快照本地聚合（`changePercent` 分桶）；涨跌停家数也可由快照与 limitUp/limitDown 字段对齐计算，涨停池明细走 `marketEvent.ztPool`。本地短线看板需要宽度而非只有指数涨跌——指数失真时宽度是唯一可信的盘面温度计。

### 3.5 全市场五榜区
涨幅/跌幅/成交额/换手/振幅五榜，**纯本地排序**：一次 `batch.cn` 全市场快照即含全部排序字段（FullQuote: changePercent、amount、turnoverRate、amplitude，SDK 类型:158-232），无需五个上游榜单接口。这是本地优先架构的结构性优势：榜单是视图，不是数据源。

### 3.6 钻取能力（非首批独立区）
选中标的 → 日 K（Candlestick + 成交量 Histogram，qfq）与当日分时（Line + 均价线 + 昨收基线，原始价口径）。数据：本地 Parquet 日线 + SQLite/Parquet 分时；实时尾随用 lightweight-charts `update()`。watchlist 之外标的首次钻取需按需回补拉取（`kline.cn`）。

### 3.7 差异化特性清单（相对"输入代码取数"旧形态与在线看板）
1. 本地优先/离线可用：盘面五榜、宽度、自选全部出自本地库，断网仍可复盘。
2. 可审计的新鲜度：source_at + 交易日水位 + 质量标记，每个数字可回答"这是哪次采集的"。
3. 交易日感知增量管线：日历驱动、收盘补齐、幂等 upsert，不重复不遗漏。
4. 日线 + 分时统一时间轴：同一标的日线与分时出自同一水位体系，钻取无缝。
5. 校验失败不落盘：宁缺勿错，配合状态区显式暴露缺口。
6. 紧凑终端密度 + A 股红涨绿跌配色（现有 CSS 已有 `--up` 变量，src/app/App.tsx:34）。
7. 无假信号：不产策略信号（按决策继续排除 strategy 通道），榜单即榜单，不加"推荐"话术。

---

## 4. 已拍板决策（2026-12-01）

1. **分时 20 日回补可行性**：先做一次探测脚本验证 `kline.cnMinute(period:'1')` 可回溯深度；不可得则接受"逐日积累"。影响路线图验收标准。
2. **五榜口径**：涨幅/跌幅/成交额/换手/振幅/量比/活跃度由全市场快照本地排序；涨停池/异动作为附加模块单列，保留连板数等专属信息。
3. **指数清单**：上证指数、深证成指、创业板指、科创 50。
4. **adata-go 去留**：保留为 `cmd/fetch` 调试与修复工具；看板主采集通道交给 stock-sdk。
5. **非交易日采集策略**：休市日"数据状态区"显示"今日休市"，不自动采集。
6. **图表库**：首批不新增图表库，继续使用 lightweight-charts；若后续需要热力图等复杂可视化，再评估依赖并更新 `DEV_RULES.md`。

---

## 5. 未核实项清单

- A 股 1 分钟线在 stock-sdk/东财上游的可回溯交易日数（1.2 条 2）。
- `ztPool(date)` 可回查的历史日期范围（1.2 条 5）。
- 涨跌停幅度规则数值（未取得交易所规则原文，本地不硬编码，依赖上游 limitUp/limitDown 字段）。
- 上证所官方交易日历接口（本次仅核验深交所接口；沪市按惯例同步休市，未独立核验）。
