# Silo 1 覆灭锚点复核（Y130M1 / 相对 Y8M1）

> 性质：**复核与选项分析**。不改代码、不改事件时间戳、不改测试、不动机制。
> 复核对象：[`events/histories/silo1_destroyed_signal.js`](../../events/histories/silo1_destroyed_signal.js) 的 `timestampAtOrAfter(130, 1)`，以及它与 18 号正典链 N9、`victory_check`、加权仲裁的合流关系。
> 上游裁决：[ADR-0022](../../knowledge/adr/0022-no-duration-window-settle-on-terminal-event.md) 把"锚点取值是否有剧情依据、还是被旧 96 口径带偏"列为待裁项，本篇回答该待裁项。
> 标注口径：【原著】= 小说明写；【改编】= 本项目的压缩/外推；【实测】= 第二轮可达性审计的矩阵读数；【现状】= 当前代码与测试事实。

## 0. 结论摘要

1. **正史没有"开局后第 8 年"这个日期。** 原著的 Silo 1 覆灭是 *Dust* 收尾的因果终点，紧随 2345 年正篇，由 Donald 引爆；它不是一个独立的日历事件。游戏里的 130/1 是【改编】"压缩后的正典弧段终点 + 旧 96 月跨度"的校准值，不是【原著】日期。
2. **现状不是单点触发，而是三条路径在 130/1 合流**：固定信号写玩家堡 `silo1_destroyed`；18 号链 N9 写 `world.Silo1.Alive = false`；`syncSilo1Peer` 把世界事实镜像回玩家堡。只改其中一条，会让不同配置（有无全模拟 1 号 / 有无 18 号链 / legacy 存档）行为分裂。
3. **【实测】第二轮可达性审计（5 种子 × 7 路线 × 2 口径 = 70 局，无时长上限）**：70 局全部结算，最晚第 98 月（多数在第 97–98 月，3 局 FRACTURE 分别在第 76/91/96 月提前结算）；**0 条内容事件属于"96 月截断"**；67 条在"轮换 + 跑到终局"后仍碰不到；默认结局为 `EXCLUSIONIST` 61 局、`FRACTURE` 6 局、`TIME` 3 局。**移锚点不会让这 67 条变可达**——它们卡在门槛/上游事实，不卡在月份。
4. **三种处理的判断**：
   - **B（纯剧情、不再触发结算）不可取**：要么只是删掉一条冗余信号（结算仍由 N9/peer-sync 触发），要么必须同时拆掉 N9/peer-sync，这会让 legacy/二堡配置失去 TIME 与默认终局，并把"无终止性事件"的风险重新引进来。
   - **C（推后到正史事件点）只有作为完整重设计才成立**：正史点即 *Dust* 收尾，默认 2301 开局下约相对 Y44；单改锚点不会让游戏变成"几十年"（其它八条线仍按自身事实早结算），也不增加内容可达性，却要把 N1–N9、所有锚点相对内容、测试地平线一起重定时。
   - **A（保持）是当前证据下唯一低风险、可验收的选择**：建议保留 130/1 作为结算时钟，同时把它的**定性**从"正史时点"改为"压缩弧段的结算校准点"；不把 96 月叫窗口，也不把 Y8 叫正史。

---

## 1. 复核对象与现状事实

### 1.1 事件本身

[`silo1_destroyed_signal.js`](../../events/histories/silo1_destroyed_signal.js)：

```js
trigger: timestampAtOrAfter(130, 1),
effects: [ siloFlagSet("silo1_destroyed", true) ],
```

- 代码起点为 `CurrentYear = 122 / Month 1`（默认年 [game_service.go:1219-1221](../../internal/service/game_service.go)，初始月 [initializer.go:21-22](../../internal/engine/initializer.go)），相对历 Y0＝代码 122；于是 130/1＝相对 Y8M1，约第 97 个月。
- 该事件写的是**玩家堡字段** `Silo.Silo1Destroyed`（[content_events.go:1896-1903](../../internal/engine/content_events.go)），`victory_check` 读的正是这个字段（[core_systems.js:398-407](../../events/mechanics/core_systems.js)；Go 降级副本 [engine.go:844-852](../../internal/engine/engine.go)）。

### 1.2 三条合流路径

| 路径 | 位置 | 写什么 | 生效条件 |
| --- | --- | --- | --- |
| P1. 固定信号 | [silo1_destroyed_signal.js](../../events/histories/silo1_destroyed_signal.js) | 玩家堡 `Silo1Destroyed = true`，并截取覆灭前夕思潮快照 | 日历到达 130/1 |
| P2. 18 号正典链 N9 | [silo18_chain.go:163-172](../../internal/service/silo18_chain.go) | `world.Silo1.Alive = false` | 存在 18 号正典链；节点 N9 到期 |
| P3. peer-sync | [silo1.go:87-119](../../internal/service/silo1.go)；调用点 [world.go:417-423](../../internal/service/world.go) | 把世界事实镜像成玩家堡 `Silo1Destroyed = true`、`WorldFlagSilo1Destroyed`，并排一次决定性冲击 | **存在全模拟 1 号**（`IncludeSilo1: true` 或带 `silo1_full_simulation` 特质的 peer） |

要点：

- 在**可玩场景**（前端固定 `include_silo1: true` + `neighbor: {}`，[App.tsx:380-388](../../frontend/src/App.tsx)）里，P1 与 P2/P3 同月合流，P1 在结算意义上**冗余**；真正保证结算的是 P2 + P3。
- 在 **legacy 二堡**（`IncludeSilo1: false`，只有玩家堡 + 18 号）里，P2 只写世界事实，P3 不执行；`victory_check` 读玩家堡字段，所以**只有 P1 能把覆灭事实送到结算请求**。
- 因此"锚点"不是一条语句，而是**三条路径的同一时点约定**。任何"移动/降级/删除锚点"的方案，都必须同时回答这三条路径，否则就是配置间行为分裂。

### 1.3 现状审计读数【实测】

第二轮可达性审计（基线 `a5bdd2b`，[docs/reachability-audit.md](../reachability-audit.md) §17–19；5 种子 × 7 路线 × 2 口径）：

| 指标 | 读数 |
| --- | --- |
| 内容事件定义 | 213 |
| 双口径都触发 | 52 |
| 仅 normal 触发 | 93 |
| 双口径均未触发 | 68 |
| 无上限结算 | 70/70；最晚 98 月（多数 97–98 月；3 局 FRACTURE 在 76/91/96 月更早） |
| 结算分布 | `EXCLUSIONIST` 61 / `FRACTURE` 6 / `TIME` 3 |
| "96 月截断"条目 | **0** |
| 轮换 + 终局后仍不可达 | 67（其中 62 条卡在门槛/上游事实，5 条是策略 AP 预算） |

这组读数说明三件事：

1. 锚点确实是多数局的终局时钟（64/70 在第 97–98 月结算）；少数局（3 局 FRACTURE）在此前由失败事实提前结算。
2. 但它**没有藏住内容事件**：96 月上限与无上限口径的事件可达性几乎一样，只差两条 fracture 事件的 normal 局数各 +1。把锚点推后，不会让那 67 条变可达。
3. 默认结局不是 TIME，而是《深闭》（EXCLUSIONIST）：TIME 请求由覆灭触发，但权重/思潮让封闭结局主导；TIME 只在 3 局 normal 中胜出。

> 口径提醒：这 70 局是"通用 IT 主角 + 通用点击策略"的可达性普查，不是十条结局的资格证明；各线可达性以各自的 playable/验收测试为准（见 §3.1 的测试清单）。审计的作用是回答"锚点是否在遮内容"，答案是否定的。

---

## 2. 正史依据

### 2.1 原著时间线【原著】

[02-timeline.md](./02-timeline.md) 的关键节点：

- 2049–2052：建堡前史，50 座人口堡 + 1 座指挥堡封闭。
- 2212：Silo 40 率 11 堡断联并被坍塌处置；Silo 18 大革命后被重置。
- 2312：Silo 17 陷落，Jimmy/Solo 独活。
- 2345：正篇（*Wool* + *Shift* Third Shift）——Holston 清洁、Jahns 与 Marnes 死亡、Juliette 拒洁翻山、机械起义、Donald 发现"只留一堡"的 Pact、毒杀 Anna、唤醒 Thurman、与 Silo 18 建立联络。
- **2345 之后**：*Dust*——Juliette 任市长、掘进机挖向 17 号；Anna 尸体被发现，Thurman 复醒重夺 Silo 1；Silo 18 暴乱被纳米虫终止，Lukas 死，约 200 人经隧道逃入 17 号；Darcy 掩护 Charlotte 出逃牺牲；Donald 中枪后**引爆，与 Silo 1、Thurman 同归于尽**；幸存者抵达 Seed。

原著没有给 Silo 1 的覆灭一个独立年份；它发生在 *Dust* 收尾，紧接 2345 年正篇的那条因果链。

### 2.2 它为什么"必须"在这个时点

"必须"是**因果顺序**上的必须，不是日历上的必须：

1. 必须先有 Donald 对 Pact 的发现（只有一座堡能活），他才可能选择炸掉指挥堡。
2. 必须先有 Thurman 复醒夺权与 Silo 18 被终止，Silo 1 内部才进入"可以同归于尽"的状态。
3. 必须发生在约 200 人经隧道逃入 17 号、Darcy 牺牲、Donald 中枪之后；它和"幸存者走向 Seed"是同一收尾的两面。
4. 在 2345 正篇之前，没有足够的信息与动机让人炸掉 Silo 1；所以它不能更早。

换句话说，正史给的是**"在哪些事之后"**，不是**"开局后第几年"**。

### 2.3 游戏的压缩与相对历【改编】

- [01-time-window-and-game-calendar.md](./06-silo40-event-plan/01-time-window-and-game-calendar.md) 明确："以开局为 Y0，不再对齐原著绝对年份；2301→2345 的四十余年只存在于前史，不在游戏中走过。"
- 18 号正典链把 2345 弧段压缩成 N1–N9（122/2 → 130/1），N9 就是 Donald 引爆的改编节点（[silo18_chain.go:163-172](../../internal/service/silo18_chain.go)）。
- 设计文档自己已经写明："**覆灭是结算动作，不是有日期的世界事件**"（[10-chain-foundation.md:43](../story/endings/10-chain-foundation.md)）；"覆灭没有时间表"（[33-time-nodes.md:41](../story/endings/33-time-nodes.md)）。

所以现状的 130/1 同时承担两个角色：

- **18 号正典链的终点 N9**（剧情节奏：警长中期、市长末期、覆灭结算）；
- **TIME/EXCLUSIONIST 的结算时钟**（覆灭锚点到达即仲裁）。

这两个角色都是【改编】设计，不是【原著】日期。

### 2.4 直接回答"正史里为什么必须在这个时点"

- **没有正史依据支持"第 8 年"**。Y8 是旧 96 月跨度 + 压缩弧段的校准值。
- 若按绝对纪年对齐，*Dust* 收尾在 2345 之后；默认开局约 2301（[09-opening-significance.md:7](../story/silo40-backstory/09-opening-significance.md)），即约相对 Y44。但游戏明确选择"不走过这段前史"，把正典弧段压缩进可玩跨度。
- 因此 **C 也不是"更忠于正史"**：把原著中在很短一段时间内收尾的 2345 弧段拉成 44 年，反而比现在的 8 年压缩更偏离原著的节奏。C 的真正理由是"想把 2301→2345 的空窗做成可玩内容"，这是产品/叙事选择，不是正史考据结论。

---

## 3. 三种处理方式的完整后果

### 3.1 A —— 保持现状（130/1，三路径不动）

**改动**：无。

**机制后果**：

- 三条路径继续在 130/1 合流；在可玩场景里，结算由 N9 + peer-sync 保证；在 legacy 二堡里，由固定信号保证。
- 它是当前**唯一跨配置保证的终止性事件**；也是默认结局（EXCLUSIONIST）的提供者。
- `silo1_fallout` 同月触发，给覆灭后的恐慌/叛乱/历史包袱叙事（[silo1_fallout.js](../../events/special/silo1_fallout.js)），但不参与结算。

**十条结局可达性**（资格口径不变）：

| 结局 | A 下的状态 | 说明 |
| --- | --- | --- |
| `INFORMATION`《共证》 | 不变 | 资格读部门成熟事实（≈36–48 月可成立），自足请求；与锚点无直接关系 |
| `REBELLION`《越岭》 | 不变 | 资格读逃出群体存续，自足请求；与锚点无直接关系 |
| `RULE_OF_LAW`《公议》 | 不变 | `PactLocked` 即自足请求；锚点不是其资格条件 |
| `TIME`《无人裁决》 | 不变 | 锚点到达 + 覆灭前夕开放快照；当前 3/70 默认局胜出；该线由 `TestTimeLinePlayableFromNewGame` 覆盖 |
| `PERSONAL_RULE`《人治》 | 不变 | 自理请求；验收宿主把 Y129 当收尾地平线，A 下时序成立 |
| `EXCLUSIONIST`《深闭》 | 不变 | 锚点使"1 号覆灭"恒真，成为默认兜底；当前 61/70 |
| `RESET`《遗忘》 | 不变 | 内容事实键自足进入仲裁；与锚点无直接关系 |
| `FRACTURE`《断层》 | 不变 | 内容事实键/社会崩溃；与锚点无直接关系 |
| `AGENT_COMPROMISED`《除名》 | 不变 | 怀疑封顶；与锚点无直接关系 |
| `DEATH`《寂堡》 | 不变 | safeguard/人口/终止/投送事实；与锚点无直接关系 |

**"几十年跨度"目标**：

- 不满足字面意义：可玩跨度约 8 年。
- 但按 ADR-0022 的口径，"几十年"是**叙事尺度**，不是窗口参数；A 不把 96 月叫窗口，也不把 Y8 叫正史，逻辑上自洽。
- 如果所有者要的是**字面几十年**，A 明确不达标——这一点不能靠改文档措辞掩盖。

**现有验收测试**：

- 全部保持绿；不需要重调。直接依赖 130/1 的测试至少包括：
  - [time_chain_test.go:382-420](../../internal/service/time_chain_test.go)（真实 TIME 路线跑到锚点结算）；
  - [silo18_chain_test.go:25-35](../../internal/service/silo18_chain_test.go)（N1–N9 期望表）与 `:84-87`（N9 后 `world.Silo1.Alive=false`）；
  - [ending_acceptance_harness_test.go:520-525](../../internal/service/ending_acceptance_harness_test.go)（`acceptanceMaxMonths = 1200` 是护栏，实测各线在 97 月前/当点结算）；
  - [ending_acceptance_harness_test.go:737-801](../../internal/service/ending_acceptance_harness_test.go)（《人治》收尾段按 Y130M1 倒排 expose 时点）；
  - [stewardship_experiment.go:34-37](../../internal/service/stewardship_experiment.go)（实验结束参照 = 130/1）及其测试（Y122 开局归一跨度 = 96）。
- 同种子双跑逐字节一致不受影响。

**代价/风险**：

- 锚点取值仍带着 96 月痕迹；文档必须**如实标注**它是校准值，不能写成"正史时点"。
- 默认结局是《深闭》，TIME 稀少；这是当前权重/思潮校准的结果，不是锚点的错，但会被误读为"锚点偏爱封闭结局"。

---

### 3.2 B —— 改成纯剧情事件，不再触发结算

**改动**（如果只改事件文件）：删掉 `siloFlagSet("silo1_destroyed", true)`，让事件只叙事。**但这不足以"不再触发结算"**，因为：

- 在可玩场景（全模拟 1 号 + 18 号链）里，N9 仍在 130/1 写 `world.Silo1.Alive = false`，`syncSilo1Peer` 仍把它镜像成玩家堡 `Silo1Destroyed = true`；下一 tick `victory_check` 仍请求 TIME。**结算照旧发生，只是触发源从"固定信号"换成"N9 + peer-sync"。**
- 在 legacy 二堡里，N9 只写世界事实，P3 不执行；玩家堡字段不再被写，`victory_check` 不会请求 TIME，`EXCLUSIONIST` 也失去"1 号覆灭"恒真路径。**TIME 与默认《深闭》都会失去来源。**

要让 B 真正成立，必须同时做三件事：删/降级固定信号、拆掉 N9 对 `world.Silo1.Alive` 的写、拆掉 peer-sync 的镜像；这已经是机制改动，且会破坏"18 号链以 N9 为终局"的正典语义。**因此 B 不是一个事件编辑，而是一次跨层改造。**

**正史依据**：不改善。删掉结算触发器不会让 130/1 变成正史日期；它只是让"覆灭"从结算事实退回叙事事实。

**十条结局可达性**：

| 结局 | B 下的状态 | 说明 |
| --- | --- | --- |
| `TIME`《无人裁决》 | **受损/配置相关** | 可玩场景仍会由 N9 + peer-sync 触发（前提是 18 号链与全模拟 1 号都在）；legacy/无全模拟 1 号的配置失去唯一触发器 → 不可达 |
| `EXCLUSIONIST`《深闭》 | **受损/配置相关** | legacy 下失去"1 号覆灭"恒真；且它没有自足请求，零输入局可能永不进入仲裁 |
| `INFORMATION` / `REBELLION` / `RULE_OF_LAW` / `PERSONAL_RULE` | 资格不变 | 自理请求/事实键不依赖锚点；但验收宿主的收尾时序会变（见下） |
| `RESET` / `FRACTURE` / `AGENT_COMPROMISED` / `DEATH` | 资格不变 | 事实键/硬失败自足；与锚点无直接关系 |

**"几十年跨度"目标**：

- 没有强制终止事件，游戏可能：
  - 在可玩场景里靠 N9/peer-sync 仍于 97 月结束（跨度不变）；
  - 在 legacy 里一直不结束（生产侧没有月数上限），或靠失败结局提前结束。
- 这会把 `acceptanceMaxMonths` 从"护栏"变成**实际承担终止职责的常量**，与 ADR-0022 的口径直接冲突；也重新引入"单局可能不终止"的风险。
- 因此 B 不是"几十年"的受控路径，而是"把终止性交给偶然"的路径。

**现有验收测试**：

- [time_chain_test.go:382-420](../../internal/service/time_chain_test.go) 会失败（它断言 `silo1_destroyed_signal` 把局面结算）；
- 结局验收宿主的《人治》收尾段（[ending_acceptance_harness_test.go:737-801](../../internal/service/ending_acceptance_harness_test.go)）以 Y130M1 为强制结算点倒排动作，失去锚点后时序失效；
- 普查/审计会出现 `censored > 0`（到 1200 月仍未结算），而 ADR-0022 明确"到上限仍未结算"是缺陷而不是窗口不够长；
- 默认结局分布消失或改写，`TestExclusionist...` 一类默认路径证据失效。

**结论：拒绝 B。** 它既没有正史收益，也没有可达性收益，却拿掉了跨配置的终止性与默认终局。

---

### 3.3 C —— 把锚点推后到某个正史事件点

**"正史事件点"是哪一个**：Silo 1 的覆灭在原著里就是 *Dust* 收尾（2345 之后），没有第二个候选。按默认 2301 开局，它约是相对 **Y44**。所以 C 实际上有两种写法，结局相同：

- **C1 绝对对齐**：把游戏历对齐到 2301→2345，让玩家走过约 44 年；
- **C2 相对后移**：保持相对历，把代码锚点后移到正史事件在相对历上的位置（默认 122 开局下约 166/1），并重定时 18 号链与全部锚点相对内容。

两者都是"把 44 年空窗做成可玩内容"，不是改一个数字。

> **口径约束**：44 年只是正史事件相对开局的位置，**不是新的"总时长"参数**。按 ADR-0022 与项目约束，不得把任何月数（包括 44 年 / 528 月）立为新窗口或新的总时长；C 的正确表述是"让锚点跟随正史事件/内容时钟"，不是"把 96 换成 528"。

**必须一起改的东西**（仅列设计层，不代表本次要改）：

| 类别 | 现状位置 | 为什么必须一起改 |
| --- | --- | --- |
| 固定信号 | [silo1_destroyed_signal.js](../../events/histories/silo1_destroyed_signal.js) | 锚点本体 |
| 18 号链 N9 | [silo18_chain.go:163-172](../../internal/service/silo18_chain.go) | N9 与锚点同月合流；只改一个会分裂"剧情终点"与"结算时钟" |
| 覆灭前夕抉择 | [pre_fall_choice.js](../../events/special/pre_fall_choice.js)（129/1 + 兜底 129/10） | 现在是"覆灭前一个月"；锚点后移后它会在覆灭前几十年点火，语义失真 |
| 约章锁定日 | [charter_lock_day.js](../../events/special/charter_lock_day.js)（127/1） | 相对 Y5 的末期事件；锚点后移后不再是"末期" |
| 通牒/协调/常态硬化等 | `silo1_ultimatum` 126/1、`underground_coordination` 126/1、`normalcy_hardens` 125/1 等 | 全部按旧 8 年节奏铺点；后移后要么过早，要么需要重新分配 |
| 实验结束参照 | [stewardship_experiment.go:34-37](../../internal/service/stewardship_experiment.go) | 归一跨度按 130/1 计算；不改会静默改变"多样性损耗接近度"的语义 |
| 验收宿主地平线 | [ending_acceptance_harness_test.go:737-801](../../internal/service/ending_acceptance_harness_test.go) | 《人治》收尾段按 Y129 起倒排；锚点后移后必须重排 |
| 18 号链期望表 | [silo18_chain_test.go:25-35](../../internal/service/silo18_chain_test.go) | N1–N9 的期望月会全部变化 |
| 普查/审计上限 | [long_horizon_test.go:653-666](../../internal/service/long_horizon_test.go) | 默认 cap=1200 只是防死循环护栏，不是游戏长度；审计矩阵的 96 月档需要按新锚点重跑/重述，但不得把 1200 当成新窗口 |
| 所有 130/129/127/126/125 常量与注释 | 测试与文档多处 | 重定时后必须逐条核对，不能只改生产代码 |

**正史依据**：**表面更对齐，实际更失真**。原著的 2345 弧段在很短一段时间内收尾（以月计，而非几十年）；把它拉成 44 年，是把一段紧凑收尾摊成"几十年"的等待。C 的正当理由只能是"产品上想玩这段几十年空窗"，不能包装成"正史要求"。

**十条结局可达性**：

| 结局 | C 下的状态 | 说明 |
| --- | --- | --- |
| `TIME`《无人裁决》 | **更难，可能不可达** | 需要存活约 44 年并维持开放快照；[35-time-endgame.md:74](../story/endings/35-time-endgame.md) 已实测 8 年漂移下开放快照就已稀少（默认局忠诚 ≈0.87–0.94），44 年只会更差；除非同步改恐慌/漂移/资源曲线 |
| `EXCLUSIONIST`《深闭》 | **仍可达但后移/变稀** | 兜底仍在，但多数局会先死于 FRACTURE/DEATH；默认 61/70 的分布不会保留 |
| `INFORMATION`《共证》 | 资格不变 | 成熟事实 ≈36–48 月即可成立；仍会早结算，不会被拉成几十年 |
| `REBELLION`《越岭》 | 资格不变 | 逃出群体存续即可；仍按开窗/出发链早结算 |
| `RULE_OF_LAW`《公议》 | 资格不变 | `PactLocked` 自理请求；但验收宿主的锁定后收尾窗口改变 |
| `PERSONAL_RULE`《人治》 | 资格不变 | 自理请求；验收宿主需重定时 |
| `RESET` / `FRACTURE` / `AGENT_COMPROMISED` / `DEATH` | 资格不变，实际触发率上升 | 跨度越长，资源危机/终止/投送/怀疑的暴露机会越多；多数局会更早、不是更晚结束 |

**"几十年跨度"目标**：

- **只有极少数"能稳住"的局**会真的走到新锚点；多数局会在资源/维生/失败链上提前结束。
- 因此 C 不是"所有局变成几十年"，而是"把上限从 8 年抬到 44 年，实际中位数可能仍很短"。
- 如果目标是"大多数局都跨几十年"，C 必须伴随**完整的内容与数值重做**：资源再生、危机节奏、恐慌→忠诚漂移、开放快照的长期维持、失败链的密度。这不是锚点改动的范围。

**现有验收测试**：

- 影响面最大：所有 130/129/127/126/125 常量、18 号链期望表、stewardship 参照、验收宿主地平线、审计矩阵的 96 月档、TIME playable 路线都要重做；普查护栏 `1200` 本身不必改，也不得当成新窗口。
- ADR-0022 明确禁止"用抬高上限/放宽断言"让测试变绿；C 必须**重定时内容 + 重新证明可达性**，不能只改测试循环。
- 这应作为多批次项目立项，而不是一次锚点补丁。

**结论：C 只在"把 44 年空窗做成可玩内容"的完整重设计里成立；单改锚点不成立。**

---

### 3.4 三方案对照

| 维度 | A 保持 | B 纯剧情 | C 推后到正史点 |
| --- | --- | --- | --- |
| 正史依据 | 无正史日期；是压缩弧段校准值 | 同样无正史日期 | 日期对上 *Dust* 收尾，但节奏失真更大 |
| 终止性 | 跨配置保证 | legacy 可能失去终止 | 有终止，但多数局提前死于失败链 |
| TIME 可达性 | 不变 | 配置相关/legacy 不可达 | 更难，可能不可达 |
| EXCLUSIONIST 兜底 | 不变（默认 61/70） | legacy 失去恒真路径 | 后移/变稀 |
| 其余八线 | 不变 | 资格不变，收尾时序变 | 资格不变，实际触发率变 |
| "几十年" | 8 年，不达标 | 不可控，可能不终止 | 只有少数局达标；需完整重做 |
| 验收测试 | 全绿，零重调 | time/harness/census 红 | 全面重定时，最大成本 |
| 风险 | 低 | 高（终止性/配置分裂） | 高（重设计/平衡） |
| 工作量 | 零 | 中（但收益为负） | 大（多批次项目） |

---

## 4. 建议与理由

### 4.1 建议

**本轮建议 A：保留 130/1 作为结算时钟，三条路径不动；同时把锚点的定性改成"压缩弧段的结算校准点"，不再声称它是正史时点。拒绝 B。C 作为独立项目立项，不并入本次锚点复核。**

如果"几十年"是硬性产品指标（项目约束如此表述），那么 A 只能作为**本轮稳定现状的临时裁决**；中期应把 C 立为下一个项目，而不是把 8 年当成终局形态。但 C 的前置条件是 §4.3 的四道门，不能以"先把数字改大"代替。

### 4.2 理由

1. **没有可达性收益。** 第二轮审计 0 条"96 月截断"，67 条仍不可达的根因是门槛/上游事实，不是月份。移锚点不会让它们变可达；这是 C 最容易被忽略的成本/收益差。
2. **锚点是跨配置的唯一终止保证。** 可玩场景靠 N9 + peer-sync，legacy 靠固定信号；B 要么只是删冗余（结算仍发生），要么拆掉 N9/peer-sync（legacy 失去 TIME 与默认《深闭》）。B 的收益为负。
3. **C 不是"单点后移"，而是全内容重定时。** `pre_fall_choice`、`charter_lock_day`、通牒、协调、常态硬化、stewardship 参照、验收宿主地平线、18 号链期望表全部挂在旧 8 年节奏上；只改锚点会让"覆灭前夕"变成"覆灭前几十年"，语义先坏。
4. **C 不保证"几十年"。** 其它八线的资格事实仍在 36–48 月或更早成立；多数局会在失败链上提前结束。要让大多数局跨几十年，必须重做资源/危机/思潮漂移/失败密度，这是内容与数值项目，不是锚点裁决。
5. **ADR-0022 的口径已给出正确框架。** "几十年"是叙事尺度，不是窗口参数；A 只要如实标注锚点来源，就不与 ADR 冲突。把"几十年"坐实成 44 年总月数，反而会重犯 ADR 否掉的"用固定月数定义整局长度"。

### 4.3 如果所有者把"字面几十年"列为硬要求

那么正确的选择是 C，但必须按项目立项，至少包含四道门：

1. **重定时**：N1–N9、`pre_fall_choice`、`charter_lock_day`、通牒/协调/常态硬化、stewardship 参照、所有锚点相对内容；
2. **可达性证明**：在新跨度下重新证明 TIME / EXCLUSIONIST / 其余八线的真实可达，不允许用"这条线本来就不该赢"解释塌缩；
3. **验收重建**：验收宿主、普查、审计矩阵按新跨度重建；不得抬高 cap 或放宽断言；
4. **平衡重做**：资源再生/危机节奏/恐慌→忠诚漂移/开放快照长期维持；否则 C 只会把默认结局从《深闭》换成《断层》/《寂堡》。

在这四道门完成之前，不建议把 130/1 改成任何新数字。**同时不得把 Y44 / 528 月写成新的"总时长"**：锚点必须由正史事件与内容时钟决定，不能用一个新数字替换旧数字来重犯"固定总时长"的错误。

### 4.4 明确不做

- 不把 B 当作"最小改动"：它不是。
- 不只改 `silo1_destroyed_signal.js` 一个时间戳而不动 N9/peer-sync/锚点相对内容。
- 不把 `acceptanceMaxMonths` 当成游戏长度或新窗口。
- 不把 44 年 / 528 月立为新窗口或新的总时长。
- 不用"锚点后移"来掩盖内容可达性问题；审计已证明两者无关。

---

## 5. 本次复核的边界

- 本篇只产出复核与选项，不改代码、事件、配置、测试与数值。
- 在 [ADR-0022](../../knowledge/adr/0022-no-duration-window-settle-on-terminal-event.md) 的参考区加一条指针，使"锚点取值另行裁决"的待裁项可追溯；ADR 正文不改。
- 若所有者采纳 A：只需文档层把锚点定性写清，不动任何数值。
- 若所有者采纳 C：按 §4.3 另立项目，不把本篇当作实施计划。

## 6. 未验证项与限制

1. 第二轮审计是"通用 IT 主角 + 通用点击策略"的矩阵，不是十条结局的资格证明；各线以 playable/验收测试为准。
2. 本篇没有新跑 sim；§1.3 的读数来自任务给出的第二轮审计前提与该文档 [docs/reachability-audit.md](../reachability-audit.md) §17–19。
3. 原著 *Dust* 收尾的具体年份没有被小说单独标注；本篇按仓库 [02-timeline.md](./02-timeline.md) 的"2345 之后"口径表述，不虚构精确年份。
4. §3.2/§3.3 对非 TIME/EXCLUSIONIST 八线的影响是**基于触发器逻辑的推导**，不是在 B/C 配置下重跑的实测；若采纳 B/C，必须补真实矩阵。

## 7. 依据

- 锚点与合流：[silo1_destroyed_signal.js](../../events/histories/silo1_destroyed_signal.js)、[silo18_chain.go](../../internal/service/silo18_chain.go)、[silo1.go](../../internal/service/silo1.go)、[world.go](../../internal/service/world.go)
- 结算与仲裁：[core_systems.js](../../events/mechanics/core_systems.js)、[engine.go](../../internal/engine/engine.go)、[weighted_endings.go](../../internal/service/weighted_endings.go)
- 时序与口径：[ADR-0022](../../knowledge/adr/0022-no-duration-window-settle-on-terminal-event.md)、[10-chain-foundation.md](../story/endings/10-chain-foundation.md)、[33-time-nodes.md](../story/endings/33-time-nodes.md)、[35-time-endgame.md](../story/endings/35-time-endgame.md)
- 正史与开局：[02-timeline.md](./02-timeline.md)、[01-time-window-and-game-calendar.md](./06-silo40-event-plan/01-time-window-and-game-calendar.md)、[09-opening-significance.md](../story/silo40-backstory/09-opening-significance.md)
- 测试地平线：[ending_acceptance_harness_test.go](../../internal/service/ending_acceptance_harness_test.go)、[time_chain_test.go](../../internal/service/time_chain_test.go)、[silo18_chain_test.go](../../internal/service/silo18_chain_test.go)、[stewardship_experiment.go](../../internal/service/stewardship_experiment.go)
- 可达性审计：[docs/reachability-audit.md](../reachability-audit.md) §17–19（基线 `a5bdd2b`；5 种子 × 7 路线 × 2 口径）
