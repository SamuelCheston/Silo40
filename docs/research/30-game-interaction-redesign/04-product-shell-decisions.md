# 30 · 产品化重做：议事桌前端（L3）落地记录

日期：2026-12-02
基线：`origin/main` 2e25119（泳道分支 `lane/L3-table-shell`）
边界：只改 `frontend/`；未改任何 Go 文件、事件内容、门槛或随机源。

## 1. 做了什么

把原来的「信息面板拼盘」重做成一个可上桌的议事桌界面：

- **三栏结构**：左边是九个部门座位（谁在场、它现在多紧张、你留下了多少印记），中间是本月议程（四类议题卡，每个议题下是具体指令与目标），右边是后果时间轴（本月指令、跨月排期、外部风声）。
- **每月三枚指令**：界面层预算。指令写下去就结算、不能撤回；同一部门本月只能接一件事。第四条会被真实原因锁住，不是装饰性禁用。
- **就地回执**：动作结果不再出现在页面顶部，而是落在被点击的卡片里，直接给「执行前 → 执行后」的数值差（合法性、叛乱、补给、怀疑、部门戒备/恐慌等），并列出本次触发的事件。
- **散会页**：结束本月后按「资源 / 部门 / 危机与故事 / 外部风声 / 风险预警 / 议事桌」分组，不再是当月故事的一整段长句。重复故事按来源合并计数。
- **定性标签**：顶栏只保留 4 个核心读数（合法性、叛乱、补给、怀疑）+ 本月指令 + 年月/驻地/种子；能源、材料、人口、威望、宣传、1 号、主线、信息链、见证者树、事件记录全部收进「态势」抽屉。
- **不用教程弹窗**：空状态、禁用原因、动作意义都由界面本身说明；第一次分享前会直接显示「还没有可离手的材料，先用探查把同一份传闻问到确信 ≥ 0.30」。
- **全中文**：引擎里两条英文说明（`IT_SURVEILLANCE`、`IT_COVER_UP`）在展示层转写为中文；说明里的 `B ≥`、`（B）`、`AP` 统一改写为「确信 ≥」「（确信）」「行动点」。没有改引擎文本。
- **怀疑度预警**：怀疑 ≥ 0.60 时右栏常驻提示「IT 在重点观察你」，≥ 0.70 升级为「IT 已经盯上你」；月结的「风险预警」分组同时给出当前值。没有添加任何降低怀疑的玩家动作。

## 2. 六块旧界面的去留

| 旧块 | 决定 | 原因 | 现在在哪 |
|---|---|---|---|
| 顶栏 | 替换 | 指标太多，英文与缩写混排，玩家不知道先看什么 | 4 个核心读数 + 指令预算 + 年月/驻地/种子；其余进「态势」 |
| 结论式反馈（页面顶部一段结果） | 删除 | 与点击位置脱节，玩家不知道是哪条指令造成的 | 动作卡内就地回执 + 散会分组 |
| 左栏主线 / 见证者树 | 替换 | 静态下拉与长列表占据首屏，和「谁在场」无关 | 主线、见证者树收进「态势」抽屉；左栏改为部门座位 |
| 地堡剖面 | 替换 | 静态剖面只是装饰，不能点、不能解释 | 九个可点的部门座位，显示状态、人口、戒备、恐慌、你的印记 |
| 右侧行动台 | 替换 | 只是动作清单，没有「本月只能做三件事」的取舍 | 四张议程卡 + 三枚指令预算 + 后果时间轴 |
| 情报与故事记录 | 保留信息、替换呈现 | 信息本身有用，但一坨长句不可读 | 散会页按来源分组；外部风声进时间轴；完整记录进「态势」 |

## 3. 引擎接入（3b）

用的是既有接口，没有新增 Go 方法、DTO 或门槛：

- 生产：Wails 绑定 `HasActiveGame / GetGameState / CreateGame / ExecuteAction / PassTime / GetEventHistory / GetAllFragments / GetFragmentLibrary / SaveGame`。
- 浏览器验收：同一进程的调试 HTTP `/debug/game/{active,state,create,action,pass-time,events}`，CORS 已由既有 `withCORS` 支持。
- 没有使用 `BeginAction/ProcessNextEvent` 队列：同步 `ExecuteAction/PassTime` 是同一服务方法的阻塞形式，最终状态一致；界面不需要逐步播放中间队列，因此没有改变动作语义或结算顺序。
- **UI 层预算**：每月 3 条、同一部门不重复，是前端规则，用于防误操作与表达取舍；服务端目前没有对应限制。这一点在文档里写明，界面不声称它是引擎门槛。P1 若要落到服务端，需要 L1/L2 排期。

### 只读 DTO 清单

只读取以下字段，不写回、不推导隐藏值：

- `silo`：`name / archetype / current_year / current_month / legitimacy / rebellion / total_population / cohesion / dept_tension / history_burden / resources[] / professions[] / victory_status`
- `professions[]`：`name / class_type / population / alertness / panic_value / productivity / suspicion_level / player_imprint / channel_imprint`
- `agent`：`known_fragments / beliefs[].{fact_id,b} / suspicion_level`
- `agent_stats`：`political_prestige / propaganda_level`
- `available_actions[]`：`id / action_type / target_type / label / description / ap_cost / duration_months / enabled / disabled_reason`
- `information_progress`：`departments[].{name,above_floor,matured} / resident / nodes / gate_fact_count / permeation_months`
- `lines_progress`：`main_line / lines[].{line,title,depth,qualified,regressed,qual_note} / omens`
- `witness_tree`：`branches[].{branch,title,nodes[].{id,title,lit,count}}`
- `world`：`seed / neighbors[] / silo1_alive / silo1_exposure / silo1_counterintel_stage / station_exposure / station_counterintel_stage`
- `ActionOutcome`：`result.{executed,failed,message} / stories[]`
- `TickResult`：`stories[]`
- `EventHistory`：`events[].{year,month,title,description,category}`

## 4. 验证（3a）

构建：

```bash
npm --prefix frontend install
npm --prefix frontend run build
```

无头引擎（同进程、真实数据，不是假数据）：

```bash
go build -o /tmp/silo40-agenthost ./cmd/agenthost
SILO40_LLM_MODE=off /tmp/silo40-agenthost -addr 127.0.0.1:18091 -db /tmp/silo40-l3-agenthost.db
python3 -m http.server 8091 --bind 127.0.0.1 -d frontend/dist
```

浏览器（Playwright + 本机 Chromium，1280×720）打开
`http://127.0.0.1:8091/?api=127.0.0.1:18091`，从种子 2401 的新局开始，
按时序点击「探查 / 建立人脉 / 结束本月 / 继续议事」共 12 轮：

- 覆盖 122 年 1 月 → 124 年 1 月（含耗时 1 月的动作自动推进时间）。
- 浏览器控制台错误：0；页面未捕获异常：0。
- 每轮都能真实写入指令、得到回执、进入散会页并继续。
- 分享链路单独验证：先探查解锁分享卡，选择「解码参考书的批注 · 确信 0.65」，
  交给警察局，得到「已向警察局转交 1 份材料」回执；未核实传闻需要展开后才会出现，
  且以红色「（未核实）」标识。
- 截图（`screenshots/`）：
  - `1280x720-table.png`：三栏与指令预算
  - `1280x720-action-receipt.png`：就地回执与执行前后差值
  - `1280x720-settlement.png`：散会分组
  - `1280x720-seat.png`：部门座位详情
  - `1280x720-situation.png`：态势/主线/信息链
  - `1280x720-share.png`、`1280x720-share-fake.png`、`1280x720-share-receipt.png`：材料三态、未核实传闻、分享回执
  - `1920x1080-table.png`、`1920x1080-situation.png`、`1920x1080-settlement.png`
  - `smoke-report.json`：每轮起止月份、槽位读数、最终时间、控制台错误

说明：`smoke-report.json` 里的 `slots` 多数是 `0/3`，因为「建立人脉」耗时 1 月，
动作会在引擎里自动推进月份并把本月账本清零；这不是没有执行指令。分享探测的回执
和最终局面里的部门印记（如市长办公室 15%、补给部 15%）可以反证动作真实落地。

## 5. G5 裁决

**不进正式发布；标为实验轨、默认关闭。**

理由：

- 当前 G5 三线（黑箱 / 守夜 / 盲区）没有玩家可感知的体验设计，HANDOVER 的口径是
  「只有日志与 debug 端点可证」。把没有体验的东西做进产品壳，等于让玩家以为自己
  在玩一个还没做出来的系统。
- 三线会改变世界语义与 AI 行为，不属于「换界面」；在交互范式与播放/重放入口稳定前
  打开，会把未完成的状态混进正常对局。
- 决定可逆：配置开关保留，等三线有内容、有界面、有验收剧本后再单独排期打开。

给协调会话的回报块（`docs/roadmap.md` / `docs/HANDOVER.md` 由协调方维护，本泳道未改）：

> L3：G5 三线不进正式发布，标为实验轨、默认关闭；等有可感知内容与验收剧本后再单独排期。

## 6. 已知缺口与接口请求（历史记录；1–4 已在第 9 节接入）

1. **议程策展数据**：本轮已把前端议程从「按动作用途分组」改成「当前局势 + 四个选项」，
   只用现有快照字段（资源净耗、部门戒备、`agent.connections`、`agent.known_fragments`、
   `world.neighbors/silo1_exposure/station_exposure`、`agent.profession`）。这是前端推导，
   不是引擎叙事。若要引擎直接策展（更贴合事件、能给出真正的到期压力），建议新增只读
   `GetAgendaView`：每张局势卡的 `id / kicker / title / note / severity / deadline`，
   四个选项的 `action_id / label / preset_target / preset_fragments / expected_effect /
   known_risk / enabled / disabled_reason`，以及本局 `catalog` 长尾动作的归属卡。
   没有它界面也能玩，但局势文案会停留在「从数值反推」。
2. **跨月回执**：时间轴里的「预计回执」目前由 `duration_months` 推算，已在界面标注
   「按动作耗时推算」。建议新增只读 `PendingConsequences`：`id / source_action /
   due_year / due_month / status / expected_effects[] / applied_year / applied_month`；
   到位后把「预计」换成实值，并区分「已排期 / 已结算 / 被事件改写」。
3. **部门信念明细**：公开快照里 `professions[].beliefs` 为空/未下发，座位详情只能报
   `above_floor/matured` 计数。若产品需要逐条展示，需要只读下发材料标题或事实摘要。
4. **服务端指令预算**：`每月 3 条 / 同部门不重复` 目前只在界面生效。若要做成真门槛，
   需要 L1 在服务端加同语义限制；否则应在设计上明确「这是玩家自律的议事规矩」。
5. **动作预览**：引擎不暴露成功率，界面只显示目标戒备与定性风险，不编造百分比。
   若后续要「把握」预览，需要引擎下发成功率档位；不接受前端自算。

## 7. 未验证项

- ~~12 轮内没有触发任何结局~~ 本轮已补：种子 2401 的快进局跑到《深闭》
  （`EXCLUSIONIST`，`is_won: true`）与《除名》（`AGENT_COMPROMISED`，`is_won: false`），
  两种结局页均有 1280×720 / 1920×1080 截图，见第 8 节。
- 桌面 Wails 壳未在本机重打包验证；只验证了 `npm run build` 与浏览器同引擎联调。
  生产绑定代码路径已接好，打包验证属于 L6。
- 移动端不是产品目标，只做了 1020px 以下的可用性降级，未做手机截图。

## 8. 本轮增量（策展议程 / 预计回执 / 结局验收）

### 8.1 策展式议程

不再按「取材料 / 分享 / 关系 / 职务」分组，而是从当前快照推导「这个月真正摆在桌上的局势」：

- **开局只有一张 `opening` 卡**：当可用动作只有探查时，给三个「先向司法部 / 警察局 /
  补给部开口」和一个「按住不动」，避免一上来就是动作清单。
- **四张局势卡**（按顺序）：
  - `ground` 底盘：标题按补给/能源净耗推算「还能撑 N 个月」，否则「底盘暂时稳住了」；
    选项含 `BASIC_ENERGY_MAINTENANCE`、资源维护、探查或建联补给部。
  - `people` 人：标题按「够格材料份数 / 最高戒备部门 / 你的怀疑度」生成；
    选项含把最强材料交给低戒备部门、换接收方、建联。
  - `wall` 墙外：按邻近地堡、1 号曝光、驻地曝光生成；选项含 `ESCAPE_SPILLOVER_IT_LINE`、
    `CROSS_SIGNAL`、`PHYSICAL`、`STATION_INTEL`、探查 IT。
  - `office` 职务：按 `agent.profession` 的职务窗口生成（IT 时含 `IT_SURVEILLANCE`、
    `IT_COVER_UP`），目标预置为最高戒备部门、次高戒备部门、最稳部门。
- 每张卡固定 **3 个真实动作 + 1 个「按住不动」**；按住不消耗指令、不调用引擎，
  只是玩家对这张局势的显式选择。长尾动作收进默认折叠的「案卷」卡，可展开。
- 顶部 `agenda-nav` 显示「底盘 / 人 / 墙外 / 职务」，可跳到对应卡；卡组重排导致原卡消失时，
  回执置顶为「刚刚的指令」，避免第一次探查后看不到结果。
- 选项可预置目标与材料（`presetTarget / presetFragments`），执行后按 `actionKey` 去重，
  同一条指令本月不会重复写入。

### 8.2 预计回执

右栏「预计回执」明确写出「回执月份按动作耗时推算；引擎尚未下发待结算后果」，
条目显示「预计 X 年 X 月 · 按动作耗时推算」。这不是引擎实值，等 `PendingConsequences`
到位后替换。

### 8.3 结局与失败画面

- 胜利：种子 2401、IT、从 122 年开局，高调快进至 **130 年 2 月**，
  《深闭》`EXCLUSIONIST`，`is_won: true`，总分 2122，结局倍率 0.5。
- 失败：种子 2401、司法部职业，连续 `JUDICIAL_ARREST` 把怀疑度推到 1.00，
  **127 年 12 月**触发《除名》`AGENT_COMPROMISED`，`is_won: false`，总分 0。
  回读里能看到每条「征兆已点亮 1 次；怀疑度 1.00」。
- 截图：
  - `1280x720-ending-won.png`、`1920x1080-ending-won.png`
  - `1280x720-ending-lost.png`、`1920x1080-ending-lost.png`

### 8.4 策展议程冒烟（12 轮）

- 种子 2401、IT，新局从 122 年 1 月开始，用新 testid 逐月点通真实指令并结束本月。
- 12/12 轮均成功写入指令；页面推进到 **123 年 1 月**；浏览器控制台错误 0。
- 截图：`1280x720-curated-opening.png`、`1280x720-curated-situation.png`、
  `1280x720-curated-12-round.png`、`1920x1080-curated-opening.png`、
  `1920x1080-curated-situation.png`；报告：`curated-smoke-report.json`。
- 说明：12 轮不足以触到结局，这是预期；结局证据由 8.3 的长局提供。

### 8.5 仍必须等引擎只读接口的几处

1. `PendingConsequences`：把「预计回执」换成实值（到期、来源、状态、被改写）。
2. `GetAgendaView`：让局势标题/风险/到期由引擎策展，而不是前端从数值反推。
3. 部门信念明细：公开快照 `professions[].beliefs` 不下发，座位只能报计数。
4. 服务端指令预算：`每月 3 条 / 同部门不重复` 仍只在前端生效。
5. 动作成功率/把握：引擎不下发，界面不编造百分比。

> 以上 1–4 已在 `feat/l3-engine-readonly` 下发，本轮（第 9 节）已接入；5 保持
> 「引擎不建模成功率」的设计约束。

## 9. 引擎只读接口接入（本轮）

基线：把 `feat/l3-engine-readonly`（`105a249`，基于 `5adf3f1`）合入
`lane/L3-table-shell`；本泳道仍只改 `frontend/` 与 30 号卷记录，未改 Go。

### 9.1 后果时间轴改为实值

- 新边界方法：`GetPendingConsequences()` / `GET /debug/game/pending-consequences`。
- 右栏「预计回执」改为「待结算后果」：显示引擎下发的 `status`、`due_year/due_month`、
  `remaining_months`、`expected_effects`、`rewritten/rewritten_by`、`resolution`。
- `effects_known=false` 的条目只显示「效果在结算时决定」，不预填效果。
- 效果文案里的内部指标键（`rebellion`、`panic_value`、`silo_population_delta` 等）
  只做展示层中文替换，不改引擎文本。
- 接口不可用时（例如未重新生成 Wails 绑定的旧桌面壳）回退到本月指令的耗时参考，
  并在标题旁说明；不会伪造引擎排期。

### 9.2 议程改用 GetAgendaView

- 新边界方法：`GetAgendaView()` / `GET /debug/game/agenda`。
- 四张局势卡（ground / people / wall / office）的 `title / note / severity /
  deadline_* / deadline_note / options[]` 全部来自引擎；选项的
  `enabled / disabled_reason / ap_cost / duration_months / preset_target /
  preset_fragments / expected_effect / known_risk` 覆盖前端默认值。
- 接口按 `id` 对齐卡组；执行后卡组重排不会串卡，回执仍落在原选项上，
  原选项消失时置顶为「刚刚的指令」。
- 前端只补两件界面自己的事：每卡「按住不动」（不耗指令、不调引擎）与
  默认折叠的「案卷」（引擎未排进局势卡的长尾动作）。
- `success_rate` 恒为 `null`，`success_rate_available=false`；界面不显示任何成功率百分比，
  只显示门槛与引擎下发的已知风险。

### 9.3 座位信念明细

- `information_progress.departments[].facts[]`（`fact_id/title/b/matured/shareable/
  months_left/leak/faction`）接入座位抽屉；优先用明细，字段缺失时回退旧的
  `professions[].beliefs` 与计数。
- 抽屉逐条显示材料标题、确信、是否成熟/还差几个月、可分享、泄漏/派系标记。

### 9.4 服务端指令预算

- 开局请求新增 `enforce_directive_budget`，开始页提供开关，默认开启；关闭后只剩界面约束。
- 顶栏与议程标题使用 `directive_budget.limit/used/remaining/enforced`；
  被引擎拒绝时，回执标题为「引擎拒绝这条指令」，正文直接展示引擎返回的中文原因，
  同时弹出 toast。
- 已验证并发/陈旧页面场景：两个标签页同时打开，A 页写入某部门后，B 页仍用旧账本
  写入同一部门，引擎返回「本月已向…写入过指令：同一部门每月只能接一件指令」，
  B 页原样展示。该场景浏览器会记录一条预期的 400 网络日志，不是页面异常。
- 服务端拒绝发生在 `ExecuteAction` 发放前，不改变任何已执行动作的结算。

### 9.5 验证

- `npm --prefix frontend run build` 通过。
- 用合并后的 `cmd/agenthost` 构建无头宿主（只构建、未跑全量测试），种子 2401、IT、
  服务端预算开启：
  - 开始页默认勾选服务端预算；开局顶栏显示「本月指令 · 服务端 0/3」。
  - 议程标题/倒计时来自引擎，例如「能源按当前速度还能撑 0 个月」
    「按当前能源净变化外推 · 122 年 2 月到期」。
  - 写入一条真实指令后账本变为 1/3；耗时动作推进到 122 年 2 月后账本归零。
  - 待结算后果显示真实条目（清洗反弹、底层结构事故）与到期月/剩余月/预计效果。
  - 司法部抽屉显示「越区执法的法警 · 确信 0.77 · 还差 18 月 · 可分享」。
  - 浏览器页面控制台无未捕获异常；拒绝场景仅有一条预期的 400 网络日志。
- 截图（`screenshots/`）：
  - `1280x720-engine-agenda.png`：开局引擎议程 + 服务端预算
  - `1280x720-engine-receipt.png`：写入后的就地回执与 1/3
  - `1280x720-pending-real.png`：真实待结算后果与引擎倒计时
  - `1920x1080-engine-agenda.png`、`1920x1080-pending-real.png`
  - `1280x720-seat-facts.png`：部门信念明细
  - `1280x720-engine-reject.png`：陈旧页面被引擎拒绝时的中文原因

### 9.6 仍需注意

- `frontend/wailsjs/go/main/App.{js,d.ts}` 是 Wails 生成物；本轮为让 Vite 构建先通过，
  手工补了 `GetPendingConsequences / GetAgendaView` 两个导出。桌面壳重新执行
  `wails generate module` / `wails build` 会以生成结果覆盖，方法签名一致。
- 生产 Wails 路径未重打包验证；浏览器验收走的是同进程调试 HTTP。打包验证仍属 L6。
- 成功率不是缺口而是设计约束：引擎明确不建模，界面继续不显示百分比。

