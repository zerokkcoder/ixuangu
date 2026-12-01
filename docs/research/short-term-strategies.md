# 短线选股策略调研（一手来源）

> 范围：A股短线选股，输入限定为日 K 线（前复权 OHLCV）+ 实时快照。本文不是投资建议。
> 方法：优先使用论文原文、期刊/机构页面与工作论文原文；不用博客、公众号或推广材料作事实来源。
> 重要限制：**一手研究大多报告统计显著性或平均收益，不报告可直接复现的“胜率数字”**。本文不编造胜率，不把回测结果当作未来收益保证。

## 策略族 1：均线趋势（Moving Average）

- **机制**：短周期均线上穿长周期均线产生买入信号，下穿产生卖出信号（Brock 等论文中的 moving average 规则族）。
- **来源**：Brock, Lakonishok & LeBaron (1992), *Simple Technical Trading Rules and the Stochastic Properties of Stock Returns*, Journal of Finance 47(5):1731–1764, DOI 10.1111/j.1540-6261.1992.tb04681.x。RePEc 摘要页：<https://ideas.repec.org/a/bla/jfinan/v47y1992i5p1731-64.html>
- **一手结论**：在道琼斯指数 1897–1986 样本上，买入信号后的收益持续高于卖出信号后的收益，且买入信号后的收益波动更低；结果不能用 random walk、AR(1)、GARCH-M、EGARCH 四个零模型解释。论文使用 bootstrap 检验。
- **胜率证据**：摘要未给胜率百分比；只有“buy signals consistently generate higher returns than sell signals”的定性结论。
- **失效/风险**：样本是美国道琼斯指数且跨度近百年，不能直接外推到 A股个股；论文页面未提供交易成本、税费或样本外细节。

## 策略族 2：交易区间突破（Trading Range Break）

- **机制**：价格突破前期区间上沿买入、跌破下沿卖出，是 Brock 等论文检验的另一类最简单规则。
- **来源**：同上，Brock, Lakonishok & LeBaron (1992)。
- **一手结论**：与均线规则一起被检验，整体结论为技术策略获得强支持（"strong support for the technical strategies"）。
- **胜率证据**：摘要未单独报告突破规则的胜率或收益数字。
- **失效/风险**：摘要未给参数、成本或 A股验证；区间定义与突破阈值需由后续具体策略设计决定，本文不推荐数值。

## 策略族 3：日度动量（Daily Momentum）

- **机制**：用日频收益的动量信号做短周期持仓/选股。
- **来源**：Gao, Jiang, Xiong & Xiong (2023), *Daily Momentum and New Investors in an Emerging Stock Market*, NBER Working Paper 31839, DOI 10.3386/w31839。官方页面：<https://www.nber.org/papers/w31839>
- **一手结论**：中国股票市场在周度和月度收益中没有明显价格动量，但在**日度收益**中存在价格动量；该现象与新投资者的注意力和交易活动相关，并在多个新兴市场出现，在发达市场相对少见。
- **胜率证据**：NBER 官方摘要未给组合收益率、t 统计量或胜率数字；需要全文才能量化。
- **失效/风险**：机制依赖新投资者行为，市场结构或投资者构成变化可能削弱效应；摘要未披露样本期与成本口径。

## 策略族 4：短期反转 / 均值回归（Contrarian / Reversal）

- **机制**：对短期过度反应后的价格做反向选择。
- **来源 1**：中国社会科学院金融研究所论文《中国 A 股市场动量效应和反转效应：实证研究及其理论解释》，PDF：<http://ifb.cass.cn/webpic/web/ifb/manager/images/pic/201279152935.pdf>（镜像：<http://ifb.cssn.cn/newpc/cbkw/jrpl/202012/W020201227445903010787.pdf>）。检索摘要显示其结论涉及 A股“超短期动量特征”及大盘/小盘股差异。
- **核验状态**：两个链接抓取到的都是 PDF 二进制流，正文未能解析；**具体样本、显著性与数值结论待一手全文核验**，本文不引用其数字。
- **来源 2**：Wu (2004/2006), *Momentum Trading, Mean Reversal and Overreaction in Chinese Stock Market*, HKIMR Research Paper 23/2004，后发表于 Journal of Empirical Finance 13(1)。SSRN 页面：<https://papers.ssrn.com/sol3/papers.cfm?abstract_id=1009054>（页面 403，未取得摘要全文）。
- **胜率证据**：**未找到可核验的一手胜率数字**。
- **失效/风险**：A股大盘股与小盘股的动量/反转表现可能不同；学术论文中的组合收益不等于单票短线胜率。

## 对阶段 4 的启示（接口设计相关）

- 上述策略都至少需要一段历史窗口与最新价格；这与阶段 4 计划的“历史 K 线 + 实时快照”输入一致。
- 策略族普遍涉及窗口长度、阈值等参数；参数应由配置入口注入，不硬编码在策略实现里。
- 信号需要可追溯到策略来源与输入时间，否则后续无法判断某个信号属于哪种策略族。
- 本文没有找到任何可核验的一手“胜率数字”，因此阶段 4 不应把胜率写进接口契约或验收标准。
- 交易成本、T+1、涨跌停等约束会影响可执行性；本次未取得这些规则的一手来源，阶段 4 接口不为它们预设字段。
