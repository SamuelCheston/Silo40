# 时间颗粒度研究：按天推演与 10–15 年自然窗口

> 日期：2026-12-02
> 性质：研究文档，**不含任何实现代码改动**。
> 范围：回答四个问题——哪些机制该按天、哪些必须留在月/更粗；不写死年份时 10–15 年靠什么自然收敛；按天推演的确定性与性能代价；以及最小可行迁移路径。
> 上游约束：[ADR-0022 · 游戏不设时长窗口](../../knowledge/adr/0022-no-duration-window-settle-on-terminal-event.md)、[18 时间渗透设计](./18-time-permeation-design.md)、[29 Silo 1 覆灭锚点复核](./29-silo1-destruction-anchor-review.md)、[17 信息经济设计](./17-information-economy-design.md)、[ADR-0021 · 淡忘速率定标](../../knowledge/adr/0021-forgetting-rate-adjudication.md)。
> 实测基线：本仓 `5adf3f1`（detached HEAD），Go 1.26.4，linux/amd64，三堡请求（玩家堡 + 1 号，空邻堡），229 条内容事件定义，`GOGC=50 GOMEMLIMIT=4GiB`。
>
> **2026-12-02 更新：Y130 终局锚点已移除。** 本文 §0–§8 里所有「无操作 97 月结算 / 8 年」都是**移除前**的读数，保留作为对照；移除后的实测与新的自然收束见 **§11**。不要在引用本文时把旧读数当成现状。

---

## 0. 结论先行

1. **"把最小颗粒度统一改成天"是伪需求，对绝大多数机制是纯负担。** 当前每处理一次月度结算，固定开销约 **86 ms**，其中 **36.6 ms 是 229 条内容事件的全量触发评估**，而 89 条带 JS `canTrigger` 的定义平均 **342 µs/条**（每次评估都新建一个 goja Runtime）。把这些搬到每一天，等于每模拟一个月多花约 1 秒，15 年一局多花约 7 分钟 CPU，玩家侧收益为零。
2. **真正按天才有意义的只有"短时、决策密集、有可感知因果延迟"的窗口**：追捕/出逃移动、危机反应的前兆阶梯、少数跨日行动。这些应当做成**月结算之上的"活跃窗口"子时钟**，而不是把全局 tick 改成天。§8 的只读实测把范围量化了：229 条定义里只有 58 条属于日粒度候选，其中 52 条在出逃/交付链；一局出逃线只有 **3–5 个相位**，日级张力集中在"开窗→发射"约 3.5 个月与堡外 0–1 个月；约章/人治/信息线为 **0 个**日窗口。
3. **10–15 年这个量级，当前不是"缩短"，而是"延长"。** 移除前实测无操作 5 个种子全部在**第 97 月（Y130M2，约 8.1 年）**结算，因为 `silo1_destroyed_signal` 在 Y130M1 点火、下一 tick 仲裁必收局。**该锚点已于 2026-12-02 移除**（见 §11）：移除后同一无操作局的自然收束变成第 208–468 月的《断层》，不再有固定收局时钟。现有真实策略局的结算（移除前）落在第 13–64 月。把 tick 改成天**不会**让游戏变长；决定长度的是内容与结局链的事实，不是时钟。
4. **先做的事不是改时钟，而是建"时钟解剖"度量**：结算月分布、内容链利用率、AP 预算闭合度、终局诱因占比。用这些指标把 10–15 年做成"内容自然撑到的长度"，而不是写死 120–180 个月或调常数硬凑。
5. **最小可行切法**：内部时间戳**已经以天为单位**（`gameTimestamp = 月序 × 30`，[game_service.go:4220](../../internal/service/game_service.go#L4220)），缺的不是"天"，而是"天级评估"。建议顺序：① 只读度量 harness（§8 已完成决策面部分）→ ② 内容/锚点延长到 10–15 年（需所有者裁决）→ ③ 只给"开窗→发射→堡外最初 N 月"开日窗口 spike → ④ 危机链暂不扩（现有危机没有任何日级响应动作）。**永不**把资源、淡忘、渗透、NPC 决策改成日结算。

---

## 1. 口径与起点

### 1.1 ADR-0022 的硬约束

- 不存在"标准窗口/总时长"这个设计量；结算是事件驱动的，终局事件发生即请求仲裁。
- 不得用另一个总月数替换 96，也不得把"几十年"坐实成某个固定月数。
- 因此本研究的"10–15 年"只能作为**可观测的涌现区间**，不能作为新的 `MaxMonths` 或窗口常量。

### 1.2 "天"其实已经是内部时间基座

代码里已经有三处"天"的定义，只是**评估节奏**仍是月：

| 事实 | 位置 | 含义 |
| --- | --- | --- |
| `daysPerMonth = 30` | [game_service.go:46](../../internal/service/game_service.go#L46) | 服务层统一 30 天/月 |
| `contentDaysPerMonth = 30` | [content_events.go:20](../../internal/engine/content_events.go#L20) | 内容事件冷却、时长、时间戳的天基座 |
| `gameTimestamp` / `ContentGameTimestamp` | [game_service.go:4220](../../internal/service/game_service.go#L4220)、[content_events.go:1920](../../internal/engine/content_events.go#L1920) | 所有事件时间戳 = `(年差×12 + 月)×30` |

`Silo` 只有 `CurrentYear / CurrentMonth`（[models.go:800-801](../../internal/model/models.go#L800-L801)），没有 `Day` 字段；`engine.GameTime` 也只有 `Year / Month`（[types.go:6-9](../../internal/engine/types.go#L6-L9)）。

**结论**：需求里的"最小颗粒度改为天"在数据层已经部分成立——时间戳是天，但**没有任何机制按天推进或按天判定**。要讨论的是"天级 tick/天级评估"，不是"重新发明天"。

### 1.3 一个必须先纠正的前提

需求说"把游戏窗口缩短到 10–15 年"。实测现状：

- 无操作（只 `PassTime`）5 个种子 2300–2304：**全部第 97 月结算**，结局 `EXCLUSIONIST`（**锚点移除前**读数；移除后见 §11）。
- 审计文档第四组（无窗口、跑到终局）70 局全部在第 97–98 月结算（[reachability-audit.md](../reachability-audit.md)）。
- 真实策略局（信息线/约章线/越岭线）结算更早：第 13–64 月区间（[18 时间渗透设计](./18-time-permeation-design.md) 落地注记 4）。

所以当前实际是 **8 年左右**，10–15 年相对现状是**延长**。把这一点写清楚很重要：如果目标是"缩短"，那不该动 tick；如果目标是"延长到 10–15 年"，那要动的是内容锚点，而不是时钟。

---

## 2. 实测基线

### 2.1 测量方法

在独立 worktree（`5adf3f1`）里用临时测试跑真实服务栈，跑完即删（探针源码见附录 A，不属于仓库改动）：

- 单局：`newAcceptanceGame(t, seed)` + `PassTime(1)` × N 月。
- RNG 取样数：用 `rand.New(countingSource{src: rand.NewSource(seed)})` 包装同种子源，只计数不改序列（`engine.SetRNG`）。
- 引擎 vs 服务：分别测 `svc.engine.UpdateSiloState(...)` 与 `svc.PassTime(1)`。
- 内容扫描：测 `svc.queueSystemContentEvents(...)` 与逐定义 `engine.CanTriggerContentEvent(...)`。

### 2.2 数字

| 指标 | 实测值 | 说明 |
| --- | --- | --- |
| 完整月度 tick（三堡路径） | **mean 85.7 ms / p50 89.0 ms / p99 159.2 ms**（180 月） | `PassTime(1)`，含内容扫描、世界编排、信号/故事 |
| 仅引擎本地流水线 | **mean 45.1 ms / p50 44.8 ms / p99 51.1 ms**（180 月） | `UpdateSiloState`，单堡 |
| 内容事件全量扫描 | **36.6 ms/月**，229 条定义 | 占完整 tick 的 ~43% |
| 其中 JS `canTrigger` 定义 | **342.4 µs/条 × 89 条 ≈ 30.5 ms** | 每条评估新建 goja Runtime（[content_events_script.go:352](../../internal/engine/content_events_script.go#L352)） |
| 其中纯结构化触发器 | **162 ns/条 × 140 条 ≈ 0.02 ms** | 触发器是 Go 条件树，几乎免费 |
| crisis 组单条 | **463 µs/条 × 18 条 ≈ 8.3 ms** | 若只日评危机组，单日成本仍不低 |
| 单次 RNG 取样（平均值） | **123 次/月**（180 月共 22,178 次） | 月均 10.3 次/年·部门，含 NPC/黑箱/反制等 |
| 自然结算月（无操作，锚点移除前） | **97 月（5/5 种子）** | Y122M1 起算 = 8.08 年；移除后见 §11 |
| 15 年一局墙钟 | **15.4 s**（180 月） | 与 86 ms × 180 吻合 |

> 内容事件定义数 229 略高于审计文档的 213，因为当前 HEAD 新增了若干事件；量级不变。

### 2.3 关键归因

- **固定开销的大头不是"状态更新"，而是"每条内容事件重建 JS 运行时做 canTrigger"。** 这决定了任何"把所有事件每天评一遍"的方案都不可行。
- 引擎 45 ms 里主要是 4 个 JS 机制脚本（`agent_update` / `resource_update` / `ideology_update` / `metrics_update`）加 NPC 回合；这部分用 `deltaYears` 缩放，本身是月账本语义。
- 内容扫描里的**纯结构化触发器只占 0.02 ms**。这意味着"按天评估少量轻量条件"很便宜；贵的是 JS 钩子。

---

## 3. 哪些机制该按天，哪些必须留在月

### 3.1 判断标准

一条机制值得按天，需要**同时**满足：

1. **决策密度**：玩家在该时间尺度上真的有选择（追不追、走哪条路、今天回不回话），而不是只有"按月点一次"。
2. **因果延迟可感知**：结果在几天内出现才合理（追兵逼近、伤员恶化、窗口关闭），按月结算会把张力抹平。
3. **误差可归因**：玩家能把结果归因到某一天的选择；否则细粒度只是噪音。

反过来，只要满足"慢变量 + 账本式收支 + 整数取整 + 月计数器"中任意两条，就应留在月或更粗。

### 3.2 分层表

| # | 机制 | 现状位置 | 建议粒度 | 判断与理由 | 为什么不能"顺便按天" |
| --- | --- | --- | --- | --- | --- |
| 1 | 资源产消（能源/材料/补给） | [engine.go:323](../../internal/engine/engine.go#L323)、`events/mechanics/core_systems.js:70` | **月** | 账本式线性收支，月结足够；玩家按月规划 | 日结要把 `rate×deltaYears` 拆 30 次，整数死亡 `floor(pop×rate×δ)`（`core_systems.js:309`）被 floor 30 次，月末人口与月结不一致 |
| 2 | 思潮/指标/叛乱/凝聚力 | [engine.go:326](../../internal/engine/engine.go#L326)、[engine.go:357](../../internal/engine/engine.go#L357) | **月** | 慢变量，月级漂移是设计口径 | 同上，且 NPC/权威层读的是"本月状态"，日结会改变读取时点 |
| 3 | 人口自然死亡/衰减 | `core_systems.js:309` | **月** | 整数人口 + 月比率 | 每日 floor 会把"每月 0.15%"拆成大量 0，长期总量显著偏低 |
| 4 | 恒定淡忘 | [information.go:188](../../internal/engine/information.go#L188)、[information.go:564](../../internal/engine/information.go#L564) | **月** | `0.005/月`，与渗透同组定标（ADR-0021） | 若按天减 `0.005`，18 天就忘光；若改 `/30` 则全部信念经济与 47 项验收要重定标 |
| 5 | 部门渗透成熟 | [information.go:198](../../internal/engine/information.go#L198)、[information.go:611](../../internal/engine/information.go#L611) | **月** | `PermeationCounter` 是连续月计数，18 月是设计语义 | 日 tick 会让 18 月变 18 天；改成"连续天数"则 540 天，所有最早成立月推导作废 |
| 6 | 居民层渗透收敛 | [information.go:638](../../internal/engine/information.go#L638) | **月** | `0.12/月` 向 `0.80` 收敛 | 日结 0.12 会 30 倍速，11 个月变 11 天 |
| 7 | NPC 决策 | [npc.go:32](../../internal/engine/npc.go#L32) | **月** | `FREQUENCY_PER_YEAR = 1.2`，按 `deltaYears` 缩放 | 日决策要每天抽一次 RNG，年取样量 ×30；NPC 行为密度与当前平衡完全不同 |
| 8 | 部门戒备冷却 | [engine.go:379](../../internal/engine/engine.go#L379) | **月** | `0.015/次`，约 20 月消散 | 日结 20 天消散，反制窗口全部失效 |
| 9 | 权威/约章窗口 | [authority.go:66-69](../../internal/engine/authority.go#L66-L69)、[authority.go:242-268](../../internal/engine/authority.go#L242-L268) | **月** | `MayorEntryMonths=2`、`PactEntryMonths=3` 是"持续月数" | 日检查会让 2 天/3 天就开门；`MayorLowMonths++` 每 tick 加一会直接跳过门槛 |
| 10 | 谈判/反制/逃出响应 | [negotiation.go:100](../../internal/service/negotiation.go#L100)、[countermeasures.go:16](../../internal/service/countermeasures.go#L16)、[escape_response.go:18](../../internal/service/escape_response.go#L18) | **月** | 月度回合，含带权重随机与立场演化 | 日回合让 RNG 消耗 ×30，立场收敛速度与所有反制预算重算 |
| 11 | 延迟事件 | [game_service.go:2048](../../internal/service/game_service.go#L2048)、[game_service.go:2109](../../internal/service/game_service.go#L2109) | **月** | `DelayMonths--` 直到 0 | 日 tick 下若继续 `--`，所有延迟缩短 30 倍；应改成"到期日比较" |
| 12 | 行动时长 | [models.go:2149](../../internal/model/models.go#L2149)、[game_service.go:3966](../../internal/service/game_service.go#L3966) | **月**（绝大多数 =0/1） | 内容是 `duration_months` 整数 | 日化要改内容字段、重定价 AP，且现有动作几乎全是瞬时 |
| 13 | 18 号正典链 | [silo18_chain.go:41-164](../../internal/service/silo18_chain.go#L41-L164) | **固定月时点** | `DueYear/DueMonth` 权威覆写 | 日 tick 不改变节点，除非重新定时；提前/延后都属内容裁决 |
| 14 | 终局检查 | [engine.go:360](../../internal/engine/engine.go#L360) | **月**（或状态变化后） | 只在状态可能改变时才有必要 | 日检查浪费，且会把结算时点从"月边界"挪到月中，打乱仲裁与故事顺序 |
| 15 | 危机反应链（order_pressure） | [content_events.go:79-91](../../internal/engine/content_events.go#L79-L91) | **月**，可在活跃窗口内按天 | 前兆阶梯按月串联（+4/+10/+16） | 日化会把阶梯压缩/漂移；除非重写为"天级阶梯"并重定标 |
| 16 | 追捕/追踪/天气/损耗 | [escape_outside.go:31-55](../../internal/service/escape_outside.go#L31-L55)、[escape_outside.go:224](../../internal/service/escape_outside.go#L224) | **月**，是**最值得做日窗口**的一项 | 月比率 + 月天气函数；玩家对"被追着跑"有强感知 | 直接把月率当日率会 30 倍速；需把 `outsidePursuitRate=0.05/月` 换算成日率，并把月天气改为日插值 |
| 17 | 出逃移动/到达 | [escape_settlement.go](../../internal/service/escape_settlement.go) | **一次性结算** | 目前是出发结算 + 堡外逐月，没有"路上第几天"状态 | 要做日移动必须新增"行程"状态与到达事件，属新机制 |
| 18 | 每月随机事件 | [engine.go:414](../../internal/engine/engine.go#L414) | **月** | 每月一次抽取 | 日化会改变事件密度与 RNG 流；内容量并没有增加，只是摊薄 |
| 19 | 内容冷却/截止 | [content_events.go:803](../../internal/engine/content_events.go#L803)、[content_events.go:842](../../internal/engine/content_events.go#L842) | **数据已是天，评估按月** | 冷却/截止按天存储 | 若改为日评估，事件可在月中点火；这是想要的语义，但会改变触发顺序，必须显式开关 |
| 20 | 日志/快照/审计 | [game_service.go:753](../../internal/service/game_service.go#L753) | **月** | 无玩法意义 | 日化只增加存储与序列化成本 |

### 3.3 三层口径（天/周/月）

**天层（只在"活跃窗口"内启用）**

- 出逃路上的追捕、天气、损耗、路线安全（#16/#17）。
- 危机反应链的前兆阶梯与截止（#15/#19）——前提是重写成天级阶梯。
- 少数跨日行动（如果未来把 `duration_months` 改为 `duration_days`，见 #12）。

**周层（当前不需要，留作可选中间量）**

- 工程作业、转移、施工、谈判轮次。现状这些要么是月回合，要么是瞬时结算；没有"周"这个设计需求。若日窗口落地，"周"只是 7 天的倍数，不需要独立 tick。

**月层（必须保留，且是权威）**

- #1–#14、#18、#20。共同特征：慢变量、账本式、整数取整、月计数器、月度回合含 RNG。

### 3.4 "为什么不能顺便也按天算"——五种具体漂移

1. **计数器语义漂移**：`PermeationCounter++`、`MayorLowMonths++`、`DelayMonths--`、`MonthsOut++` 都是"每 tick 一次"。日 tick 会让它们快 30 倍。
2. **整数取整漂移**：`floor(pop × rate × δ)` 在日结下被调用 30 次，总死亡/损耗与月结不同。
3. **浮点累加漂移**：`x += rate × (1/12)` 与 `x += rate × (1/360)` 累加 30 次，末尾比特不同；同版本双跑仍一致，但跨版本基线全部作废。
4. **RNG 流漂移**：NPC/随机事件若每天抽签，年取样量 ×30；即使可复现，分布与现有验收完全不同。
5. **事件顺序漂移**：月结里"各堡本地结算 → 跨堡 → 时钟 → 后置"是严格阶段（[world.go:31](../../internal/service/world.go#L31)）。日循环若把跨堡阶段插进天内，必须重新定义全序，否则同种子也可能因状态读取时点不同而分叉。

---

## 4. 自然窗口怎么定义与验证

### 4.1 定义

**自然窗口不是参数，是一个分布。** 在没有时间上限、没有写死结束月的前提下，让终局由内容事件与结局资格共同决定，然后观测结算月的分布：

- 若 P50 落在 120–180 月、且没有一局是靠"跑满上限"结束，则可以说"典型一局自然落在 10–15 年"。
- 若大量局在第 60 月就把内容走完、之后空转，那不是 15 年，是"内容只有 5 年 + 10 年等待"。

### 4.2 移除前为什么是 8 年（历史读数）

- 终局时钟是 `silo1_destroyed_signal` 的 `timestampAtOrAfter(130, 1)`（[silo1_destroyed_signal.js](../../events/histories/silo1_destroyed_signal.js)），与 18 号正典链 N9 `DueYear:130, DueMonth:1`（[silo18_chain.go:164](../../internal/service/silo18_chain.go#L164)）合流。
- 覆灭标记置位后，下一次 `victory_check` 必收局；`EXCLUSIONIST` 资格在当前权重下恒真，所以无操作局 97 月必结算。
- 这不是"窗口"，是"锚点恰好落在第 96 月附近"（[29 锚点复核](./29-silo1-destruction-anchor-review.md)）。ADR-0022 明确：锚点取值需单独裁决，不能借 ADR 移动。

**所以：不改锚点，10–15 年不可能自然出现；改了锚点但不补内容，只是把空转变长。**

> 2026-12-02 更新：所有者已裁决**移除**该锚点且不设替代。移除后的自然收束不是「空转」，而是维生/叛乱机制把局面推向《断层》；读数见 §11。

### 4.3 四个可能的自然收敛杠杆

| 杠杆 | 现状 | 能否把 P50 推到 120–180 月 | 风险 |
| --- | --- | --- | --- |
| 内容/锚点地平线 | N9 在 Y8 | **能，且是主杠杆** | 需所有者裁决；不能写死新数字，只能按内容链自身长度铺 |
| 渗透成熟 | 18 月 × 逐事实 | 能提供下限（最早 ~42 月） | 只决定"最早"，不决定"典型" |
| AP 预算 | 开发期放开（ADR-0023） | 回收后 10 AP/年，10 年 = 100 AP | 回收后可能从"太短"变成"做不完"，需重测 |
| 淡忘维护 | 0.005/月 | 让长线必须持续投入 | 过快会熄火（ADR-0021 的 0.01 教训） |
| 人口/资源衰减 | 月曲线 | 可制造失败压力，但不应成为主时钟 | 容易变成"等死"而不是"玩到" |

### 4.4 验证"10–15 年是涌现的，不是调出来的"

建一个只读 harness（不改玩法），输出五个指标：

1. **无截断**：跑到结算，`acceptanceMaxMonths=1200` 护栏从不咬人；`censored = 0`。
2. **结算月分布**：≥58 局（种子 × 策略矩阵），报 P10/P50/P90。目标 P50 ∈ [120,180]，P10 ≥ 96，P90 ≤ 216；**任何单局不得因"到上限"结束**。
3. **内容利用率**：结算时统计各结局链已点亮的终局节点 / 可用节点。若中位局在第 60 月就走完所有终局节点、之后只是等锚点，说明长度是空转。
4. **AP 预算闭合度**：`获得 AP / 获胜线所需 AP`。若远大于 1，说明有大量"无事可做"的月份；若 < 1，说明线做不完。健康区间应让获胜线消耗大部分预算。
5. **常数敏感性**：任一速率 ±10% 时 P50 移动应小于约 5%。如果某个小常数一调 P50 就跳到 120–180，那是"调出来的"，不是"自然"。

另加一个**终局诱因占比**：结算中"由资格达成触发" vs "由锚点/时限触发"的比例。自然窗口下，多数局应由资格/内容终局触发，而不是被锚点一刀切。

**验证顺序**：先测当前基线（预期 P50≈97），再改内容锚点，再重跑同矩阵。不得先调常数再补文档。

---

## 5. 代价与风险

### 5.1 确定性

- **可以保持**：单例 RNG、固定 SiloID 顺序、日循环本身是确定性的；同种子双跑仍可逐字节一致。
- **但会破坏所有历史基线**：日结改变浮点累加、整数取整、RNG 取样次数与顺序；现有 47 项验收、58 局 sweep 分布、`SILO40_DETERMINISM=1` 的期望值全部要重测。
- **最危险的是"只在需要时抽样"**：如果某天条件不满足就不抽 RNG，虽然仍确定，但状态依赖的抽样跳过会让复现边界变脆；必须写成"无论是否触发都按固定顺序取样"或"日循环不引入新随机源"。
- **跨版本不保证一致**：ADR-0017 已说明上线前不承担向后兼容；但不能把"日结后同种子仍一致"误当成"与月结一致"。

### 5.2 tick 次数与耗时

代码按 30 天/月，故一年 = 360 天：

| 场景 | 月 tick 数 | 日 tick 数 | 倍数 |
| --- | --- | --- | --- |
| 10 年 | 120 | 3,600 | 30× |
| 15 年 | 180 | 5,400 | 30× |

按实测成本外推：

| 方案 | 单局 15 年成本 | 58 局 sweep（按单局 ×58 估算） | 说明 |
| --- | --- | --- | --- |
| 现状（月 tick，180 月） | **15.4 s（实测）** | **~8–15 min**（按 97 月/局 ×58 估算） | 基线；sweep 未在本轮单独计时 |
| 全量日 tick（完整流水线） | **~464 s（7.7 min）** | **~7.5 h** | 86 ms × 5,400；不可接受 |
| 仅引擎日 tick | ~246 s | ~4 h | 45 ms × 5,400；仍不可接受 |
| 月边界全量 + 日级轻检查 | **~16–20 s** | ~16–20 min | 只在月边界跑 86 ms；日 tick 做 O(1) 判定，开销 <5% |
| 月边界全量 + 少量活跃危机日评 | ~20–25 s | ~20–25 min | 若日评 1–3 条 JS 危机定义（~0.5–1.4 ms/天），+3–8 s/局 |

**关键数字**：日级"全量内容扫描"单独就是 36.6 ms/天 × 5,400 ≈ **198 s/局**；其中 89 条 JS `canTrigger` 占 ~165 s。所以"每天把所有事件评一遍"是性能红线的根因，不是状态结算。

### 5.3 每 tick 固定开销的构成

- 引擎本地流水线：4 个 JS 机制 + 权威/协议/黑箱/盲区/NPC/指标/胜负 ≈ 45 ms。
- 内容扫描：229 条定义 × 平均 134 µs ≈ 30.7 ms（其中 89 条 JS 342 µs）。
- 世界编排/跨堡/信号/故事：约 5–10 ms。
- **可优化但不应在本次研究里动**：缓存 goja 编译结果、复用 Runtime、按 SourceGroup 分桶评估。这些能把成本降一个量级，但属于实现优化，且不改变"日级全量评估语义不同"的问题。

### 5.4 事件调度与冷却的语义

| 数据 | 现状 | 日 tick 下的正确做法 | 错误做法 |
| --- | --- | --- | --- |
| `CooldownMonths` | 存成天（[content_events.go:803](../../internal/engine/content_events.go#L803)），按月评估 | 用天比较到期 | 把 `CooldownMonths--` 每日递减 |
| `DurationMonths` | 整数月（[models.go:2149](../../internal/model/models.go#L2149)） | 保留月；若改天需新增 `duration_days` | 把月数当日数 |
| `DelayMonths` | 每月 `--`（[game_service.go:2109](../../internal/service/game_service.go#L2109)） | 改成到期日比较，只在月边界递减 | 日递减 |
| `PermeationCounter` | 每次月 dispatch +1（[information.go:611](../../internal/engine/information.go#L611)） | 只在月边界 +1 | 日 +1 |
| `MayorLowMonths` / `PactLowMonths` | 每次权威月结算 +1（[authority.go:242-268](../../internal/engine/authority.go#L242-L268)） | 只在月边界 +1 | 日 +1 |
| `MonthsOut` | 每次堡外月结算 +1（[escape_outside.go:224](../../internal/service/escape_outside.go#L224)） | 若做日窗口，改成天数并重定标 | 保留月语义又日 +1 |
| `DeadlineMonth` / `ReviewIntervalMonths` | 月（[models.go](../../internal/model/models.go)） | 保留月或换算成天 | 混用 |

**一句话**：天基座只该用于"时间戳比较"和"活跃窗口内的短时结算"，不该用于"月计数器递增"。

### 5.5 测试与 sweep 影响

- `internal/service` 整包约 19–21 分钟（历史实测），其中重测试是逐月真实模拟。
- 58 局 sweep 当前约 8–15 分钟；全量日 tick 会到 **7.5 小时**，CI 不可接受。
- 月边界全量 + 日级轻检查约 +5–25%，可接受；但需要新增"日窗口"专项测试与确定性双跑。
- 所有现有以"月"为单位的断言（渗透成熟、宪章窗口、W 月计数、延迟事件）都必须显式标注"月语义"，否则日化后会出现假绿/假红。

---

## 6. 迁移路径

### 6.1 三个候选

| 方案 | 做法 | 能得到的 | 风险 | 回退 |
| --- | --- | --- | --- | --- |
| **A. 天作为内部基座，外部仍按月** | 加 `Day` 字段，月 tick 内推进 30 天；所有机制不变 | UI/事件可显示日期；为后续窗口铺路 | 低，但**本身不给玩法** | 删字段/不读即可 |
| **B. 双时钟：月权威 + 活跃窗口日循环** | 月结算不变；仅在追捕/出逃/危机窗口内跑短日循环 | 玩家可感知的日级张力，成本可控 | 中：需定义窗口状态、日序、与月结算的边界 | 开关关闭 → 逐位回到月行为 |
| **C. 全量日模拟** | 所有机制按 1/360 缩放，每天全跑 | 概念统一 | **高**：30× 成本、所有计数器/取整/RNG 重写、平衡全废 | 事实上不可回退，只能重做 |

**推荐 B，A 作为 B 的前置数据改动。**

### 6.2 最小可行切法

1. **Phase 0（只读，本次已做一半）**：时钟解剖 harness。
   - 输出：结算月分布、内容利用率、AP 闭合度、终局诱因占比、每子系统耗时。
   - 判据：先证明"当前 P50≈97、锚点是绑定时钟"，再谈延长。
2. **Phase 1（内容，需所有者裁决）**：把终局地平线从 Y8 延到内容自然支撑的 10–15 年。
   - 做法：按结局链自身长度铺节点/延迟，不新增 `MaxMonths`；同步更新 N9/覆灭锚点（ADR-0022 待裁项）。
   - 验证：用 Phase 0 harness 重跑，P50 进 120–180 且 censored=0。
3. **Phase 2（代码 spike）**：只给出逃/追捕做日窗口。
   - 范围：出发 → 到达的短窗口（数天到数十天），日结损耗/天气/追踪；月结算仍是权威。
   - 不碰：资源、淡忘、渗透、NPC、权威窗口。
   - 验收：同种子双跑逐字节一致；关开关后逐位等于现状；窗口内玩家能看懂"第几天发生了什么"。
4. **Phase 3（可选）**：危机链日窗口。
   - 仅当 Phase 2 证明"日级张力可被玩家感知且成本可控"再做；且必须先缓存 goja 编译结果，否则 18 条 crisis × 463 µs/天仍不便宜。

### 6.3 各方案的回退

- A：`Day` 字段只写不读，删掉即回到现状。
- B：窗口状态默认关闭；关闭时月路径逐位不变；存档字段可空。
- C：不建议启动；一旦启动，回退等于回滚整条分支与全部平衡基线。

---

## 7. 结论

### 7.1 值不值得做

| 子需求 | 判断 | 理由 |
| --- | --- | --- |
| 把所有机制的最小颗粒度改成天 | **伪需求 / 纯负担** | 30× tick、36.6 ms/月内容扫描、计数器/取整/RNG 全线漂移；玩家侧无收益 |
| 危机/追捕/出逃移动按天 | **值得做，但只给窄窗口** | §8 实测：一局出逃线只有 3–5 个相位，日级张力集中在"开窗→发射"约 3.5 月与堡外 0–1 月；约章/人治线为 0 个日窗口 |
| 国策/维护/渗透/传播/生产按天 | **明确不该做** | 月账本 + 慢变量 + 月计数器；日化只会把 18 月变 18 天、0.005 变 0.15 |
| 10–15 年自然窗口 | **真需求，但不是时钟问题** | 移除前 8 年由 Y130 锚点决定；锚点已移除，长度改由内容事实与维生/叛乱的自然压力决定（§11） |

### 7.2 先做哪一步

1. **先做 Phase 0 harness**（只读，不改玩法）。它同时回答"现在到底多长""长度被什么绑住""改成 10–15 年需要补多少内容"。§8 已完成前半：决策点分类与出逃线相位统计。
2. **再做 Phase 1 内容地平线**（需所有者裁决锚点）。这是唯一能把 P50 推到 120–180 的手段。
3. **最后才考虑 Phase 2 日窗口**。§8 已把范围缩到"开窗→发射→堡外最初 N 月"；若 Phase 0/1 发现这段没有玩家可做的日级选择，Phase 2 可以直接砍。

### 7.3 哪一步是伪需求

- **"全局日 tick"**：伪需求。数据层已经是天，缺的是"天级评估"；而天级评估只在少数窗口有意义。
- **"用日 tick 把游戏拉长"**：伪需求。日 tick 只增加模拟步数，不增加内容；游戏长度由锚点与结局链决定。
- **"按天重算资源/淡忘/渗透/NPC"**：纯负担。会同时破坏平衡、性能与验收基线，且不产生新的玩家决策。
- **"新增一个 180 个月窗口常量"**：直接违反 ADR-0022，不能做。

---

## 8. 时钟解剖 harness（只读补充实测，2026-12-02）

> 目的：量清楚"如果粒度变细，玩家的选择会不会因此改变"，以及真实对局里这些决策点出现几次、间隔多少。全部只读：不推进额外状态、不改模拟、不动常数；探针跑在独立 worktree，用完即删（源码见附录 B）。

### 8.1 定义分类（229 条）

分类规则（可复核的机械口径）：

- **D（日粒度会改变选择）**：属于出逃/路线/接应/出发/外溢/接收/保障链的定义；或 `player_action.duration_months > 0`（动作本身吃掉日历时间）。
- **M（月粒度即可）**：其余全部——资源、思潮、渗透、淡忘、维护、权威/约章、危机阶梯、叙事。

| 分组 | 总数 | D | M |
| --- | --- | --- | --- |
| crisis | 18 | 2 | 16 |
| histories | 4 | 0 | 4 |
| player_actions | 79 | 43 | 36 |
| rules | 4 | 0 | 4 |
| special | 124 | 13 | 111 |
| **合计** | **229** | **58（25.3%）** | **171（74.7%）** |

补充结构量：

- `player_actions` 共 79 条，**只有 7 条** `duration_months > 0`（且都是 1 月，唯一 2 月的是通用职业动作）。
- 带 `deadline_year` 的定义只有 **1 条**（`special:pre_fall_choice`）。
- 带 `cooldown_months` 的定义 **38 条**，带 `months_since_event_gte` 的 **33 条**——全部是月口径。
- 58 条 D 里，**52 条属于出逃/旅行/交付链**；其余 6 条是信息/司法线里"耗时 1 个月"的动作（取证、听证、发布核验等）。**约章、权威、资源、渗透、思潮、维护这些系统里 D = 0。**

**结论（分类层）**：日粒度在现有内容里没有"全局表面"，它只覆盖出逃线；连信息/司法线的 6 条耗时动作也仍是 1 月粒度，改成天只会把"下月完成"变成"第 30 天完成"，不产生新的日级选择。

### 8.2 出逃线的真实决策点（12 局）

用现有 `escapeRunner` 跑种子 2401–2406 × full/sparse，记录阶段月与追踪档切换（只读采样）：

| 局 | 开窗 | 地下 | 先遣派出 | 先遣回报 | 发射 | 堡外月数 | 结算月 | 结局 | 阶段数 | 窗→发射 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| full-2401 | 21 | 21 | — | — | 28 | 1 | 30 | REBELLION | 4 | 7 |
| sparse-2401 | 22 | 22 | — | — | 27 | 0 | 27 | REBELLION | 3 | 5 |
| full-2402 | 62 | 62 | 32 | 35 | 61 | 0 | 64 | FRACTURE | 5 | -1 |
| sparse-2402 | 25 | 25 | — | — | 25 | 1 | 27 | REBELLION | 3 | 0 |
| full-2403 | 21 | 21 | — | — | 28 | 1 | 30 | REBELLION | 4 | 7 |
| sparse-2403 | 22 | 22 | — | — | 24 | 0 | 96 | TIME | 3 | 2 |
| full-2404 | 58 | 58 | 21 | 23 | 58 | 0 | 97 | TIME | 4 | 0 |
| sparse-2404 | 25 | 25 | — | — | 29 | 0 | 96 | TIME | 3 | 4 |
| full-2405 | 25 | 25 | — | — | 28 | 0 | 97 | TIME | 3 | 3 |
| sparse-2405 | 23 | 23 | — | — | 27 | 0 | 97 | TIME | 3 | 4 |
| full-2406 | 94 | 94 | 56 | 58 | 94 | 1 | 95 | REBELLION | 5 | 0 |
| sparse-2406 | 22 | 22 | — | — | 27 | 0 | 96 | TIME | 3 | 5 |

聚合：

- **阶段数（去重后的月级相位）**：min 3 / median 3 / max 5。
- **窗→发射间隔**：−1 到 7 月，median ≈ 3.5 月；4 局 ≤1 月。
- **堡外月数**：8/12 局为 0，4/12 局为 1 月——当前平衡下"路上"几乎没有展开。
- **结算**：4/12 落在 95–97 月（锚点），8/12 落在 27–64 月。
- 另有 11 个"去重决策月"的中位数（含所有出逃相关节点点亮）：这些节点多数是**月度准备步骤**，不是日级选择；把它们当 D 会高估日粒度价值。

**结论（出逃层）**：真正值得按天的是 3–5 个相位，而不是整条链。其中"开窗→发射"是唯一的短窗口，中位约 3.5 个月；堡外追踪在当前平衡下只持续 0–1 个月。也就是说，日循环的正确形态是**给这 1–3 个月的发射/路上窗口开日循环**，而不是把 18–29 月的准备期也按天跑。

### 8.3 约章/人治线的对照（3 局，同种子 2401）

| 线 | 结算月 | 决策/节点出现的月份 | 日级窗口 |
| --- | --- | --- | --- |
| ruleoflaw | 22 | 1、4、5 | **0 个** |
| personalrule | 43 | 1、3 | **0 个** |
| contention | 26 | 1 | **0 个** |

这三条线的门槛全部是月计数：W 连续 2–3 月、约章 3 月锁定窗、渗透 18 月、约章守卫 +6 月。决策在开局 1–5 月就集中发生，之后是等日历。把它们按天跑不会多出任何玩家选择，只会把"等 18 个月"变成"等 540 天"。

### 8.4 判断

1. **日粒度能兑现的窗口很窄，且只在出逃线。** 一局出逃线只有 3–5 个相位、其中真正有日级张力的是"开窗→发射"及堡外最初 0–1 个月；约章/人治/信息线为 0。
2. **"全局按天"没有对应决策面。** 74.7% 的定义是 M；D 里 52/58 属于出逃链，6/58 是 1 月耗时动作。把全局 tick 改成天，等于为 0 个新决策付出 30× 成本。
3. **日窗口的形态已经清楚**：给 `window → launch → 堡外最初 N 月` 这一段开日循环，月结算仍是权威；准备期继续按月。如果 Phase 0/1 发现这段时间也没有玩家可做的日级选择（例如只有一个"发射"按钮），那 Phase 2 可以直接砍。
4. **本测的边界**：出逃局由固定策略驱动，换玩家会改变相位出现的月份与次数，但"相位只有 3–5 个、堡外只有 0–1 月、约章线为 0"是机制结构决定的，不随策略改变。12 局是 58 局 sweep 的前 6 个种子 × 2 档；未重跑全量 58 局。

---

## 9. 复现

临时探针（不属于仓库，跑完已删）的关键命令：

```bash
# 在独立 worktree（5adf3f1）内
GOGC=50 GOMEMLIMIT=4GiB go test ./internal/service \
  -run 'TestZZZ(TimeGranularity|EngineTick|ServiceOverhead|NaturalSettlement|ContentTriggerMicro)Probe' \
  -count=1 -v -timeout 20m
```

复现要点：

- `newAcceptanceGame(t, seed)` = 三堡真实会话 + 全部内容定义 + action gates。
- `PassTime(1)` 测完整月 tick；`svc.engine.UpdateSiloState(silo, 1.0/12.0, agent, "probe")` 测纯引擎。
- RNG 计数：`engine.SetRNG(rand.New(&countingSource{src: rand.NewSource(seed)}))`，`countingSource.Int63()` 自增。
- 内容成本拆分：对 `svc.contentDefinitions` 逐条调用 `engine.CanTriggerContentEvent(def, ctx)`，按 `def.ScriptHooks.CanTrigger` 与 `def.SourceGroup == "crisis"` 分组计时。
- 结算月：循环 `PassTime(1)` 直到 `res.GameOver`，记录首次为真的月份。

> 注意：不要在主工作树跑这些探针；它们会创建临时 SQLite 与快照，且会与并行会话的工作树互相干扰。

---

## 10. 参考

- [ADR-0022 · 游戏不设时长窗口](../../knowledge/adr/0022-no-duration-window-settle-on-terminal-event.md)
- [ADR-0021 · 恒定淡忘速率定标 0.005/月](../../knowledge/adr/0021-forgetting-rate-adjudication.md)
- [ADR-0023 · 开发期机制不得阻塞内容](../../knowledge/adr/0023-dev-stage-mechanics-must-not-block-content.md)
- [18 时间渗透设计](./18-time-permeation-design.md)
- [29 Silo 1 覆灭锚点复核](./29-silo1-destruction-anchor-review.md)
- [17 信息经济设计](./17-information-economy-design.md)
- [内容可达性审计](../reachability-audit.md)
- [06 事件计划 · 时间窗与游戏历](./06-silo40-event-plan/01-time-window-and-game-calendar.md)

---

## 11. Y130 锚点移除后的实测（2026-12-02）

> 本节是**移除后**的新读数，与 §0–§8 的「97 月 / 8 年」基线不可直接相减；旧读数保留作对照。
> 测试环境同 §2.1：`newAcceptanceGame` 三堡真实会话、固定种子、只 `PassTime(1)`，不白盒注入状态。

### 11.1 移除了什么（不新增任何窗口/锚点）

| 接线 | 原作用 | 处理 |
| --- | --- | --- |
| `events/histories/silo1_destroyed_signal.js` | Y130M1 置 `silo1_destroyed`，`victory_check` 当 tick 请求仲裁 | **删除** |
| 18 号链节点 N9 (`silo18_chain.go`) | Y130M1 写 `world.Silo1.Alive=false`（Donald 引爆），再由 `syncSilo1Peer` 镜像到玩家堡 | **随锚点一并删除**；同时移除该节点承载的「Donald 引爆」叙事 |
| `syncSilo1Peer` | 把世界事实镜像成玩家堡 `Silo1Destroyed` | **保留**，但不再被日历喂入；只有 1 号在全模拟中自己走到本地 DEATH 时才生效 |
| 新窗口 / 新锚点 | — | **不新增**（遵所有者裁决） |

> 内容代价如实记录：N9 的「Donald 引爆、与 Silo 1/Thurman 同归于尽、幸存者走向地表」是原 18 号链的终章叙事；移除锚点后该节点不再存在，18 号链收在 N8（Y128M6，18 号被终止）。这是移除固定收局的直接代价，不是顺手删内容。
>
> 同时留下两处**语义孤儿**，本轮不擅自改写（避免扩大改动）：`special:pre_fall_choice` / `pre_fall_echo` 仍在相对 Y7 按内容条件触发，但已没有「覆灭」可作前夜；`special:silo1_fallout` 仍绑定 `silo1_destroyed`，只在 1 号本地 DEATH 的偶发路径才会出现。是否重写这些内容，属后续内容裁决。

### 11.2 无操作 5 个种子（真实新局）

种子 2300–2304、每局只 `PassTime(1)`：

| 种子 | 结算月 | 结局 | `Silo1Destroyed` | `world.Silo1.Alive` |
| --- | --- | --- | --- | --- |
| 2300 | 468 | `FRACTURE` | false | true |
| 2301 | 323 | `FRACTURE` | false | true |
| 2302 | 229 | `FRACTURE` | false | true |
| 2303 | 208 | `FRACTURE` | false | true |
| 2304 | 257 | `FRACTURE` | false | true |

**不是「永不结束」**：无操作局不再被锚点收局，而是由既有维生/叛乱压力自然走向《断层》（P0：能源耗尽 + 叛乱到顶）。但收束月从固定的第 97 月拉长到 **第 208–468 月**，跨度差异由种子决定。

零输入原型（seed 2801）同样自然收束：bedrock 249 月、rift 479 月、famine 497 月，全部 `FRACTURE`。

### 11.3 58 条记录 sweep（真实新局，默认基础维护臂）

`SILO40_ESCAPE_ACCEPTANCE_DUMP=/tmp/esc.json go test ./internal/service -run TestEscapeAcceptanceDump`：

| 结局 | 移除前（§10.2.2 默认臂） | 移除后 |
| --- | --- | --- |
| 《越岭》`REBELLION` | 21 | 21 |
| 《断层》`FRACTURE` | 11 | **37** |
| 《无人裁决》`TIME` | 26 | **0** |
| 《深闭》`EXCLUSIONIST` | 0 | 0 |
| 未结算 | 0 | **0** |

- 58/58 仍在 1200 月护栏内结算，最晚 157 月；没有出现「跑满上限仍不结束」的记录。
- 原 26 局 `TIME` 的收束位置被 `FRACTURE` 接管：它们本来就未能组织出逃，过去靠锚点在 97 月被「交给时间」，现在只能由自然压力收束。
- 《越岭》21 局完全不变（出发/幸存/结算月逐条一致），说明移除锚点没有挤压反抗线。

### 11.4 十条结局可达性（移除后）

| 结局 | 移除后 | 证据 |
| --- | --- | --- |
| `INFORMATION` | **可达** | `TestInformationEndingPlayableFromNewGame` 三档 125-03 结算 |
| `REBELLION` | **可达** | `TestRebellionLinePlayableFromNewGame` 三档 + 58 sweep 21/58 |
| `RULE_OF_LAW` | **可达** | `TestRuleOfLawLinePlayableFromNewGame` 三档 127-04 |
| `PERSONAL_RULE` | **可达** | `TestPersonalRuleLinePlayableFromNewGame` 三档 |
| `EXCLUSIONIST` | **可达（玩家主动路径）** | 新增真实来路：`MAYOR_ALLY_BYPASS` → 6 月后 `mayor_bypass_drift` 点火 → `public_order_vacuum` + 封闭秩序主导 → `victory_check` 请求仲裁。真实新局实测 122-12 结算，pool=`[EXCLUSIONIST]`（`TestExclusionistReachableViaMayorBypass`）。无操作局没有这条事实，所以 0/5；58 sweep 不执行该动作，仍 0/58 |
| `RESET` | **可达** | `TestResetEndingPlayableFromNewGame` 三档 |
| `FRACTURE` | **可达** | `TestFractureEndingPlayableFromNewGame` 三档；移除后成为无操作局的自然收束 |
| `DEATH` | **可达** | `TestDeathPhysicalStrikePlayableFromNewGame` 125-01 / 129-01 / 128-11 |
| `AGENT_COMPROMISED` | **可达** | `TestCompromisedEndingPlayableFromNewGame` 123-09 / 128-01 / 126-07 |
| `TIME` | **不可达（可玩新局）** | `TestTimeLineUnreachableAfterAnchorRemoval`：真实路线 bedrock 在 131-09 被《除名》收束、rift/famine 到 138-07 仍未结算且 `Silo1Destroyed=false`；仲裁/加权语义仍由 fixture 级 `TestTimeEndingNarrativeAndOverlap` 覆盖 |

**权重是否失真**：`weighted_endings.go` 的权重一个未改。变化的是候选池结构——`TIME` 失去唯一的稳定事实来源，其权重变成惰性；`EXCLUSIONIST` 失去「1 号覆灭恒真」的兜底资格，只剩封闭秩序主导这一条。其余八线的资格与权重未受影响。

### 11.5 两条线的合法来路与孤儿处置（2026-12-02 第二轮）

**《深闭》EXCLUSIONIST 已有真实来路（不使用日历）：**
- 玩家执行 `MAYOR_ALLY_BYPASS`（需先完成 `legitimacy_survey` 门槛），6 个月后内容事件 `mayor_bypass_drift` 在真实链条上点火；服务端把这条内容事实映射成 `Silo.PublicOrderVacuum`。
- JS 主路径与 Go 兜底 `victory_check` 同口径读取 `public_order_vacuum` + 人口加权 `loyalty > pro_foreign`，满足才请求一次统一加权仲裁；资格不足则模拟继续（G9）。
- 真实新局实测（seed 4611）：动作链 `Gather(Mayor) → 3×BuildConnection(Mayor) → LEGITIMACY_SURVEY → MAYOR_ALLY_BYPASS`，122-12 结算 `EXCLUSIONIST`，候选择池 `[EXCLUSIONIST]`。这不是 fixture：门槛、动作、内容链与结局资格都由真实流程产生。
- 代价：这是一条**主动选择**的失败线（绕过唯一能公开承接秩序的人），不是零输入默认收束；无操作局仍走《断层》。

**《无人裁决》TIME 仍不可达，登记为结构性缺口：**
- 现有机制里唯一还能置 `Silo1Destroyed` 的是 1 号全模拟自己走到本地 DEATH；其 `SafeguardRisk` 被黑箱封顶 0.95，玩家也没有任何能损伤 1 号的通道，实测 1200 月内不发生。
- 因此 TIME 的资格（`Silo1Destroyed` + 覆灭前夕开放快照）保留，但可玩新局没有稳定来路；`TestTimeLineUnreachableAfterAnchorRemoval` 继续钉住这一点，不使用 fixture 冒充可达。
- 将来若要恢复，必须满足：① 有一条**非日历**的 1 号覆灭/失能事实来源（例如玩家把证据外溢进 1 号导致其内部失序，或一条可反制 1 号的反击链）；② 该事实成立时仍走同一 `PreFallSnapshot` 思潮闸；③ 同步 JS/Go 两条判据并补真实新局验收。**不能**用新的年份窗口或写死锚点替代。

**三个语义孤儿的处置：**
| 内容 | 处置 | 理由 |
| --- | --- | --- |
| `special:pre_fall_choice` | **dead content**：移除写死年份/截止月，`canTrigger` 恒 false，文件与三选一保留为档案 | 它只在"覆灭前夕"成立；TIME 无稳定来路，接不上任何真实事实 |
| `special:pre_fall_echo` | **dead content**：`canTrigger` 恒 false，分支结算代码保留 | 上游 `pre_fall_choice` 不会解锁三个动作，回声没有前夜 |
| `special:silo1_fallout` | **保留**（不是 dead） | `silo1_destroyed` 仍可由 1 号本地 DEATH 镜像产生；只是偶发，不再有日历来源 |

### 11.6 结论

1. 移除锚点后**没有出现永不结束的沙盒**：无操作与零输入原型都在实测月数内自然收束。
2. 自然收束是《断层》：没有外力时钟时，维生与叛乱的既有压力成为事实上的收束机制；它不是新写的窗口，也没有新增任何锚点。
3. 代价是《无人裁决》失去新局来路、18 号链失去 N9 终章叙事、`EXCLUSIONIST` 失去旧的「1 号覆灭恒真」默认来源；前两项保持，第三项已用玩家主动的 `MAYOR_ALLY_BYPASS` 惯性路径补上（§11.5），不通过补写新锚点掩盖。

## 12. L4 交接状态（2026-12-02）

> 给后续会话的续接状态。代码已 rebase 到 `242c352`（L1+L2 合入后），整仓 `verify-all` 已通过。

### 12.1 分支与提交

- 分支：`feat/y130-legal-paths`（worktree `/tmp/silo40-y130b`）
- 基点：`242c352`
- 代码 tip：`c2d1142`；其下依次为 `dc74e07`（L4 历法口径）、`6929e34`（文档同步）、`2b29b47`（孤儿处置）、`85f6b16`（《深闭》来路）

### 12.2 已验证什么

- 整仓 `./scripts/verify-all.sh`（`GOFLAGS=-buildvcs=false`）：build 3s / vet 1s / service 1321.586s / **ACCEPTANCE PASSED**。
- `internal/engine`、`internal/api` 全包通过。
- 定向 service：`TestExclusionistReachableViaMayorBypass`、`TestPreFallEchoIsDeadContent`、`TestTimeLineUnreachableAfterAnchorRemoval`、`TestTimeLineContentLoads`、`TestTimeChainFires`、`TestPreFallChoicesEffects`。
- `SILO40_DETERMINISM=1 go test ./internal/service -run '^TestDeterminismNewMonthlyBranches$' -count=1` 通过。
- 存档升级/往返测试通过。

### 12.3 TIME 为何仍不可达

- 唯一还能置 `Silo1Destroyed` 的是 1 号全模拟本地 DEATH；其 `SafeguardRisk` 被黑箱封顶 0.95，玩家没有任何能损伤 1 号的通道，实测 1200 月内不发生。
- `Silo1Destroyed` + `PreFallSnapshot` 的资格与仲裁语义保留，但可玩新局没有稳定来路；`TestTimeLineUnreachableAfterAnchorRemoval` 钉住这一点，不用 fixture 冒充可达。
- 恢复条件见 §11.5：必须新增非日历的 1 号覆灭/失能事实来源，并走同一思潮闸、JS/Go 同口径、真实新局验收。

### 12.4 EXCLUSIONIST 新来路复跑

```bash
GOGC=50 GOMEMLIMIT=4GiB go test ./internal/service \
  -run '^TestExclusionistReachableViaMayorBypass$' -count=1 -p 1 -v
```

动作链：`Gather(Mayor) → 3×BuildConnection(Mayor) → LEGITIMACY_SURVEY → MAYOR_ALLY_BYPASS`；6 月后 `mayor_bypass_drift` 点火，服务端写入 `Silo.PublicOrderVacuum`；封闭秩序仍主导时 JS/Go `victory_check` 请求一次统一加权仲裁。seed 4611 实测 122-12 结算，pool=`[EXCLUSIONIST]`。判据统一为 `public_order_vacuum + 人口加权 loyalty > pro_foreign`，不读日历。

### 12.5 dead content 清单

| 内容 | 状态 |
| --- | --- |
| `special:pre_fall_choice` | dead：trigger 只保留 `open_discourse_milestone`，无截止月/年份，`canTrigger` 恒 false |
| `special:pre_fall_echo` | dead：`canTrigger` 恒 false，分支结算代码留档 |
| `player_actions:pre_fall_loyalty_mobilization` / `pre_fall_open_inquiry` / `pre_fall_total_riot` | 定义保留但永不解锁（上游已 dead） |
| `special:silo1_fallout` | **不是 dead**：仍随 1 号本地 DEATH 的 `silo1_destroyed` 偶发触发 |

### 12.6 18 号链收在 N8

- 链条为 N1–N8；N8 在 Y128M6 终止 18 号，约 200 人经隧道出逃 17 号，Shirly 封死隧道。
- N8 文案补了一句「一号地堡的内乱没有等来引爆的终局——它仍在原处，只是不再有声音传下来」，把 N9 删除后的 1 号内乱线显式收为“未解”，不留悬空。
- N9 / Donald 引爆不再存在；N7 的“绿地”线由 N8 的“离开地表”收束，不依赖 N9。

## 附录 A · 探针源码（临时，已删除，仅存档方法）

```go
// 说明：以下代码只在独立 worktree 中跑过，用于本研究的实测；不属于任何实现改动。
type countingSource struct {
    src rand.Source
    n   int64
}
func (c *countingSource) Int63() int64 { c.n++; return c.src.Int63() }
func (c *countingSource) Seed(s int64) { c.src.Seed(s) }

// 月 tick 与 RNG
svc := newAcceptanceGame(t, 2309)
cs := &countingSource{src: rand.NewSource(2309)}
engine.SetRNG(rand.New(cs))
for m := 1; m <= 180; m++ { svc.PassTime(1) }

// 纯引擎
for m := 1; m <= 180; m++ {
    svc.engine.UpdateSiloState(svc.silo, 1.0/12.0, svc.agent, "probe")
}

// 内容扫描成本拆分
states := svc.contentRuntimeMap()
for _, def := range svc.contentDefinitions {
    ctx := engine.ContentEvaluationContext{Silo: svc.silo, States: states, Agent: svc.agent}
    _ = engine.CanTriggerContentEvent(def, ctx)
}
```

**探针输出（原始）**：

```
PROBE months=180 total=15.430410219s mean=85.724092ms p50=89.039932ms p90=139.436309ms p99=159.213791ms max=179.449302ms
PROBE rng_draws_month2=186 total_draws=22178 draws_per_month_avg=123.21
PROBE clock_end=137-1 gameover=true ending=EXCLUSIONIST
ENGINE months=180 total=8.113672029s mean=45.075615ms p50=44.848845ms p99=51.101168ms max=54.770853ms
OVERHEAD content_scan=36.621347ms defs=229
NATURAL seed=2300 settled_month=97 ending=EXCLUSIONIST wall=13.947090371s
NATURAL seed=2301 settled_month=97 ending=EXCLUSIONIST wall=13.690299809s
NATURAL seed=2302 settled_month=97 ending=EXCLUSIONIST wall=12.896041086s
NATURAL seed=2303 settled_month=97 ending=EXCLUSIONIST wall=12.730130175s
NATURAL seed=2304 settled_month=97 ending=EXCLUSIONIST wall=13.380144075s
MICRO can_trigger_all_defs=30.748401ms per_def=134.272µs defs=229
MICRO rebuild_state_map=825ns entries=4
MICRO per_def_js_cantrigger=342.376µs n=89
MICRO per_def_plain=162ns n=140
MICRO crisis_group_per_def=462.994µs n=18
```

---

## 附录 B · 时钟解剖探针（临时，已删除）

### B.1 分类探针（节选）

```go
func zzzIsDaySensitiveKey(key string) bool {
    if strings.Contains(key, "outside_signal") { return false }
    if strings.Contains(key, "charter_") { return false } // reroute 只是词根撞车
    for _, p := range []string{
        "escape", "route", "reception", "departure", "spillover",
        "advance_party", "receiver", "guarantee", "willingness",
        "underground_coordination",
    } {
        if strings.Contains(key, p) { return true }
    }
    return false
}

func zzzClassifyDef(def engine.ContentEventDefinition) string {
    key := strings.ToLower(def.SourceGroup + ":" + def.EventID)
    if def.PlayerAction != nil && def.PlayerAction.DurationMonths > 0 { return "D" }
    if zzzIsDaySensitiveKey(key) { return "D" }
    return "M"
}

svc := newAcceptanceGame(t, 2401) // 只读：真实三堡会话 + 全部内容定义
for _, def := range svc.contentDefinitions {
    cls := zzzClassifyDef(def)
    // 统计 byClass / groupCount；另统计 DeadlineYear、CooldownMonths、
    // months_since_event_gte 与 duration_months>0 的数量。
}
```

### B.2 出逃线计时探针（节选）

```go
r := newEscapeRunner(t, line, seed, level, "")
r.upkeep = true
prevTier := ""
r.monthHook = func() {
    tier := r.svc.silo.EscapedGroup.Outside.Tracking
    if tier != prevTier { flips = append(flips, r.month()); prevTier = tier }
}
r.playLine(level)
// 从 r.rec.Timeline 里筛选 "node lit: <key>" 且 zzzIsDaySensitiveKey(key) 的月份。
```

### B.3 原始输出（定义分类）

```
ANATOMY total_defs=229 D=58 M=171
ANATOMY group=crisis D=2 M=16
ANATOMY group=histories D=0 M=4
ANATOMY group=player_actions D=43 M=36
ANATOMY group=rules D=0 M=4
ANATOMY group=special D=13 M=111
ANATOMY player_actions_total=79 timed_duration_gt0=7
ANATOMY deadline_defs=1 cooldown_defs=38 months_since_defs=33
```

D 组的关键 ID（出逃/交付链）：

```
crisis:advance_party_report, crisis:escape_window_energy_floor
special:departure_willingness, special:escape_window_open,
special:escape_window_orderly_yield, special:escape_window_riot_bill,
special:first_receiver_verifies, special:independent_receivers_met,
special:receiver_backs_off, special:receiver_window_closes,
special:route_accept_cost_due, special:route_confirmed,
special:route_second_window, special:route_survey_step,
special:underground_coordination
player_actions:escape_* / route_survey_* / escape_spillover_* /
escape_prep_* / escape_plan_* / escape_drill / advance_party_dispatch /
receiver_verify_accompany（另有 6 条信息/司法线的 1 月耗时动作：
expose_execution_failure、hearing_closed_schedule、hearing_open_schedule、
investigate_dispatch、records_request_copy、verify_evidence）
```

### B.4 原始输出（出逃 12 局）

```
ESCAPE full-2401   window=21 underground=21 willingness=18 launch=28 months_out=1 settled=30 REBELLION
ESCAPE sparse-2401 window=22 underground=22 willingness=18 launch=27 months_out=0 settled=27 REBELLION
ESCAPE full-2402   window=62 underground=62 advance=32 report=35 launch=61 months_out=0 settled=64 FRACTURE
ESCAPE sparse-2402 window=25 underground=25 willingness=18 launch=25 months_out=1 settled=27 REBELLION
ESCAPE full-2403   window=21 underground=21 willingness=18 launch=28 months_out=1 settled=30 REBELLION
ESCAPE sparse-2403 window=22 underground=22 willingness=18 launch=24 months_out=0 settled=96 TIME
ESCAPE full-2404   window=58 underground=58 advance=21 report=23 launch=58 months_out=0 settled=97 TIME
ESCAPE sparse-2404 window=25 underground=25 willingness=19 launch=29 months_out=0 settled=96 TIME
ESCAPE full-2405   window=25 underground=25 willingness=18 launch=28 months_out=0 settled=97 TIME
ESCAPE sparse-2405 window=23 underground=23 willingness=18 launch=27 months_out=0 settled=97 TIME
ESCAPE full-2406   window=94 underground=94 advance=56 report=58 launch=94 months_out=1 settled=95 REBELLION
ESCAPE sparse-2406 window=22 underground=22 willingness=18 launch=27 months_out=0 settled=96 TIME
```

阶段数（去重后的月级相位）：`min=3 median=3 max=5`。
窗→发射间隔：`-1..7`，median ≈ 3.5。
堡外月数：8/12 局为 0，4/12 局为 1。

### B.5 原始输出（约章/人治对照，同种子 2401）

```
COVENANT ruleoflaw    ending=RULE_OF_LAW  settled=22 beats=69  # 决策集中在第 1/4/5 月
COVENANT personalrule ending=PERSONAL_RULE settled=43 beats=72  # 决策集中在第 1/3 月
COVENANT contention   ending=PERSONAL_RULE settled=26 beats=88  # 决策集中在第 1 月
```

三条线的门槛全部按月计数（W 2–3 月、约章 3 月窗、渗透 18 月、守卫 +6 月），日级窗口为 0。

## 12. Phase 2 日窗口裁决：砍掉（2026-12-02，L4）

**结论：判据 6 不成立——"开窗→发射→堡外最初 N 月"没有任何玩家日级选择，Phase 2 砍掉，不新增 `SILO40_DAY_WINDOW=1` spike。**

证据（代码 + Phase 0 实测）：

1. **时间颗粒度只有月，没有日推进入口。** 玩家侧唯一推进接口是
   `GameService.PassTime(months int)`（`internal/service/game_service.go`），
   `daysPerMonth=30` 只用于把月折算成内部时间戳；仓库内不存在 `AdvanceDay` /
   `PassDay` / 日 tick 接口，也没有"第几天"的玩家输入。
2. **该窗口内的全部玩家动作都是月级即时/月冷却动作**（`events/player_actions/`）：
   - `escape_negotiation_guarantee`：`duration_months: 0`；
   - `escape_window_orderly`：`duration_months: 0`；
   - `escape_prep_suit_warehouse`：`duration_months: 0`，`cooldown_months: 1`；
   - `escape_departure_launch`：`duration_months: 0`。
   `events/player_actions` 全量 `duration_months` 只有整数 0/1/2，没有日级子选择。
3. **Phase 0 实测的决策面本来就是月级相位。** §8.2：出逃局 3–5 个相位，
   "开窗→发射"中位 ≈3.5 月、4/12 局 ≤1 月；堡外 0–1 月。§8.3：约章/人治/
   竞争线各有 **0 个**日级窗口。决策点集中在"保障/有序/服库/发射"这些月级
   动作上，把月 tick 拆成天不会多出一次玩家选择。
4. **唯一可想象的日级张力不构成玩家选择**：窗口内所谓"等几个月再发射"是
   月计数决策（发射月由玩家在本月点不点 `ESCAPE_DEPARTURE_LAUNCH` 决定），
   堡外追踪也只有 0–1 个月且没有玩家日级输入。日循环只会把"等 1 个月"
   变成"等 30 天"，不改变可选动作集合。

因此按判据 6 的否定分支执行：写死"砍掉 Phase 2"，不做默认关闭 spike，也不做
资源/淡忘/渗透/NPC/权威日化。若未来内容真的引入窗口内按天分配行动的选择，
需重新裁决并另开任务，不在本次实现。

## 13. 时钟解剖矩阵实测（2026-12-02，L4；判据 5）

**口径**：`TestClockAnatomy`（`internal/service/clock_anatomy_test.go`，分支
`lane/L4-clock-anatomy` = a828e05，基线 main dd2adb0 + L2 内容合入）。种子集与
`TestEscapeAcceptanceDump` 一致：2401–2430 除 2410（29 种子）× 4 策略（idle /
click-v0 / click-v1 / click-v2）= **116 局，全量跑完（35.8 分钟，非部分矩阵）**。
click-* 复用 `anchorSpikeClickMonth` 确定性策略（互斥组按 variant 轮换）。censored
= 跑满 `acceptanceMaxMonths=1200` 仍未结算。逐局数据：
`/tmp/silo40-clock-anatomy-1202.jsonl`（116 行）。

命令：

```bash
SILO40_CLOCK_ANATOMY=1 SILO40_CLOCK_ANATOMY_OUT=/tmp/silo40-clock-anatomy-1202.jsonl \
  GOGC=50 GOMEMLIMIT=4GiB go test ./internal/service \
  -run '^TestClockAnatomy$' -count=1 -p 1 -timeout 40m -v
```

### 13.1 总表

| 策略 | 局数 | 结算 | censored | 结算月 P10/P50/P90 | min/max | 结局 |
|---|---|---|---|---|---|---|
| idle | 29 | 21 | **8** | 189 / 236 / 639 | 163 / 698 | 21× FRACTURE |
| click-v0 | 29 | 29 | 0 | 12 / 12 / 12 | 12 / 12 | 27 EXCLUSIONIST, 2 PERSONAL_RULE |
| click-v1 | 29 | 29 | 0 | 19 / 24 / 24 | 18 / 24 | 24 EXCLUSIONIST, 5 PERSONAL_RULE |
| click-v2 | 29 | 29 | 0 | 19 / 24 / 24 | 18 / 24 | 25 EXCLUSIONIST, 4 PERSONAL_RULE |
| **全体** | 116 | 108 | 8 | **12 / 24 / 236** | 12 / 698 | 76 EXCL, 21 FRACT, 11 P_RULE |

### 13.2 终局诱因（判据 5 核心，锚点移除验证）

```
qualification(资格达成) = 87  75.0%
hard_fact(硬失败事实)   = 21  18.1%
time(时限, TIME)        =  0   0.0%   ← Y130 锚点移除生效：时限线已不可达
```

censored 8 局种子（全部 idle）：2401 2407 2409 2414 2419 2425 2426 2429。

### 13.3 内容利用率（已触发定义 / 已加载定义，跨堡）

- 全体 mean 24.0%，p50 24.8%；分策略：idle 24.3% / click-v0 17.6% /
  click-v1 26.4% / click-v2 27.8%。
- by source-group：rules 316/464=68.1%、histories 174/348=50.0%、
  crisis 927/2088=44.4%、special 3470/14616=23.7%、
  player_actions 1522/9164=16.6%（后者量大但单局极少触发）。
- 空转月（结算月 − 最后内容点火月）：p50=0，p90=1，max=1，88% 为 0——
  内容持续点亮到结局，不存在"内容烧完后的长空转尾巴"。

### 13.4 AP 闭合度

click 局 87 局合计 479.0 / 2,690,000.0 = **0.02%**（单局中位同为 0.02%）。
ADR-0023 开发期玩家 AP=10000/月，此为**结构读数，非平衡结论**：当前动作
消耗量级远小于月预算，闭合度读数在平衡改 AP 前不具备平衡含义。

### 13.5 已知风险（如实登记，不回滚锚点移除）

1. **8/29 idle 局在 1200 月护栏内永不结算**（约 28%）。这 8 局
   `last_content_month=1200`：内容链仍在持续点火，但资格线永不达成、硬事实
   也未发生——世界进入"内容仍活着、时钟死了"的稳态。SPEC §10 已知风险应
   登记"部分 idle 种子无自然收束"；若需要 idle 局有保证结局，属内容侧/平衡侧
   补法（L2/L5），不恢复 Y130 锚点。
2. idle 结算的 21 局全部 FRACTURE（P90 达 639 月）：移除锚点后 idle 的自然
   收束要么是迟到的硬事实，要么没有收束；"第 97 月 TIME"已不可达（13.2）。
3. 点击策略把结局压缩到 12–24 月的 EXCLUSIONIST/PERSONAL_RULE 资格线：
   资格线对"每月点满动作"极其敏感，属平衡侧观察（L5），本节只记录。


