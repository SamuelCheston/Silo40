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

## 10. 八年对局走查（本轮）

### 10.1 走法

- 宿主：合并后的 `cmd/agenthost`（只构建，未跑全量测试），`SILO40_LLM_MODE=off`。
- 对局：种子 2401、IT、服务端预算开启，从 122 年 1 月打到 130 年 1 月（96 个月）；
  130 年 1 月 1 号地堡覆灭，再推进 1 个月触发 TIME 结局《无人裁决》。
- 两段节奏：
  - 主动段：脚本按引擎议程自动点选，优先分享、其次探查/建联；
  - 静置段：连续 24 个月只结束本月，不做任何大动作，单独观察议事桌与时间轴。
- 开发期 AP 放开（`DevPlayerInitialAP=10000`），所以主动段的动作密度高于人类手感：
  8 年共 72 次分享、1 次探查。这是压力走查，不是节奏样本；静置段才是“机械点按”样本。

### 10.2 四个问题的结论与已修部分

**1）连续 20+ 个月不做大动作：议事桌是否还有值得看的变化？**

- 引擎侧：四张局势卡的标题在静置段基本不变；24 个月里只出现两次实质换卡
  （123 年 12 月人脉 3→4 份、124 年 1 月墙外低档→中档）。仅看议事桌，确实会像空转。
- 界面侧原来更糟：`PendingConsequences` 把 91 条已结算的 `triggered` 条目一直返回，
  其中只有 10 个不同标题，且按楼层重复（停电级联 ×6、清洗反弹 ×3）。右栏既不是空，
  也不是有效信息，而是一面计数墙。
- 已修：
  - 活动条目按标题合并，显示 `×N`、最近到期与最少剩余月；
  - 已结算条目默认折叠成一行「已结算 N 条 · M 类 · 本月 X 条」，展开后按标题合并；
  - 新增「最近发生」事件流（最近 6 条，标题 + 来源 + 两行描述），静置月也能看到
    世界在推进（例如停电级联、谣言扩散、1 号地堡动向）；
  - 议事桌新增「本月没有新的局势卡」提示与逐卡「与上月相同」标签。比较只认
    标题，不认倒计时和选项文案，避免把数值漂移误报成新局势；
  - 换月后等引擎议程到位再比较，避免拿本地推导卡组和引擎卡组对不上。

**2）一次完整事件闭环（材料成熟 → 分享 → 外部反应）在界面上是否看得出因果？**

- 引擎里闭环是真实存在的：第一次分享会返回 `stories`（史实包袱觉醒、谣言等），
  随后几个月事件历史出现「档案清洗令」「清洗反弹」，并通过 `source_event_id`
  关联到排期后果。
- 界面侧原来只把 `stories` 渲染成标题小标签，回执里看不到描述；时间轴也不显示
  事件历史，更没有 `source_event_id` 的还原，所以只能看到计数跳动。
- 已修：
  - 回执的「连锁反应」改为标题 + 两行描述，优先展示前 2 条；
  - 待结算条目显示引擎 `description`，并用事件历史把 `source_event_id` 还原成
    「源自：档案清洗令」这类可读来源；
  - 「最近发生」用「你的分享 / 你的行动后续 / 世界推进」标注来源，分享后的
    传言与排期能在同一条时间线上接上；
  - 已结算的重复条目合并，避免真正的闭环被历史噪音淹没。

**3）结局页是否交代了“为什么是这个结局”？**

- 引擎 `victory_status.decision` 已包含 `selected / scores / excluded / score_share /
  contributions / action_types / recap`，原来的结局页只用了 `description / score /
  recap`，所以只有名字、分数和一段叙事。
- 已修，新增四块：
  - 「为什么是这个结局」：选中结局与分数、第二名及差距、未成立结局及引擎给出的
    原因（例如「共识」因部门公共事实不足被排除、「越轨」因无实体谱系被排除）；
  - 「推力构成」：结构推力 vs 玩家行动占比，以及把分数推给该结局的主体 top 6；
  - 「这一局的行动构成」：分享 / 探查 / 建联等动作次数；
  - 「结局候选得分」保留多主体加权，并高亮最终选中项；另展示引擎旁白。
- 本局实例：2 个候选，《无人裁决》6.71 对《深闭》2.43；结构推力 100%、玩家 0%；
  1 号地堡贡献 4.18，机械部/农业部各 0.78。页面明确写出“结构票不替你署名”，
  不再把 TIME 结局伪装成玩家胜利。

**4）中段信息过载/过空的地方**

- 过载：待结算历史无限增长、同标题按楼层重复、事件流缺失、回执故事只有标题。
- 过空：静置月议事桌重复、右栏只有状态计数。
- 已按上面三项就地调整密度与折叠层级；没有新增任何引擎数据或虚构文案。

### 10.3 必须靠引擎改的体验问题单（本轮未改 Go）

1. **`PendingConsequences` 不区分是否已结算，也没有结算时间。**
   130 年 2 月一次返回 91 条，全部 `status=triggered`，只有 10 个标题；
   条目没有 `applied_year/applied_month`，界面只能拿 `due_*` 当“最近”。
   最小只读改动：增加 `include_resolved`（默认 false）或 `since_year/since_month`，
   并在条目上补 `applied_year/applied_month`。
2. **排期后果缺少 `source_action`。**
   `scheduled_event` 只带 `source_event_id`（如 `content#special:archive_purge_order#7`），
   不带触发它的玩家动作。界面只能反查事件历史标题，仍无法回答“这条后果是不是
   因为我那次分享”。最小改动：排期时写入 `source_action` / `source_action_id`，
   或在分享回执里返回 `spawned_consequence_ids[]`。
3. **议程没有“本月是否变化”的权威标记。**
   界面现在只能比较卡标题；标题不变但 severity、倒计时或选项变化时，玩家看到的
   颜色/按钮其实变了，却仍标“与上月相同”。最小改动：每张卡补
   `updated_year/updated_month` 或 `changed_since_last_month`。
4. **事件历史没有分页。**
   `getEventHistory(limit)` 固定截断，8 年局只能看到最近一段；审计“8 年因果链”
   需要 `before_event_id` / `since` 游标。界面目前只取最近 60 条，不影响对局。
5. **座位材料明细与“够格材料”计数不同源。**
   开局人脉卡已说“手里有 2 份够格材料”，但 `information_progress.departments[].facts[]`
   要到几个月后才列出成熟项；两者对不上时，座位抽屉会显得滞后。最小改动：
   让 `facts[]` 与议程计数共用同一份 `shareable` 判定，或返回 `shareable_count`。
6. **`facts[]` 混入内部键。**
   例如 `leak:Judicial_1`、`months_left=-1`，没有可读标题/类型。最小改动：补
   `kind: fact|leak` 与 `display_title`，或把 leak 单独放 `leaks[]`。
7. **结局归因文案有个别内部键。**
   `decision.excluded` 的原因里仍有 `Mayor=1 IT=0 ...` 这类计数式表达；界面原样展示，
   可读但生硬。最小改动：引擎侧输出完整中文句，或提供 `reason_code + params`
   让界面本地化。
8. **结局时点不可预告。**
   从 122 年 1 月起算的 96 个月走到 130 年 1 月仍未结算，130 年 2 月才触发 TIME；
   界面无法显示“还有几个月到结局/已进入结算窗口”。最小改动：state 暴露
   `ending_horizon_year/month` 或 `months_to_horizon`，让底栏能提前提示。

### 10.4 验证与截图

- `npm --prefix frontend run build` 通过；页面无未捕获异常。
- 八年对局：静置 24 个月 + 主动推进至 130 年 2 月结局；静置段截图里四张卡都带
  「与上月相同」，右栏同时显示活动后果、已结算折叠与最近事件。
- 分享闭环：第一份分享的回执出现「连锁反应」两条描述；右栏同时出现
  「你的分享 / 你的行动后续 / 世界推进」。
- 结局页：选中/第二名、未成立结局、推力构成、行动构成、候选得分、引擎旁白、
  关键抉择回读全部可见。
- 截图（`screenshots/`）：
  - `1280x720-calm-month.png`、`1920x1080-calm-month.png`：静置月议事桌与整栏
  - `1280x720-timeline-grouped.png`、`1920x1080-timeline-grouped.png`：右栏完整密度
  - `1280x720-share-receipt-chain.png`、`1920x1080-share-receipt-chain.png`：回执 + 右栏因果
  - `1280x720-share-receipt-block.png`、`1920x1080-share-receipt-block.png`：连锁反应特写
  - `1280x720-ending-why.png`、`1920x1080-ending-why.png`：结局页首屏
  - `1280x720-ending-why-full.png`、`1920x1080-ending-why-full.png`：结局页全页

### 10.5 本轮边界

- 只改 `frontend/src/App.tsx`、`App.css`、
  `components/{AgendaColumn,TimelineColumn,VictoryScreen}.tsx` 与 30 号卷记录。
- 未改 Go、未跑全量 Go 测试、未改 Wails 绑定；所有新增内容都来自已有只读投影。
- 桌面壳重打包仍未验证，浏览器验收走调试 HTTP，与第 9 节一致。

## 11. 接引擎第二次只读补丁（c2f3f33）

### 11.1 合并与边界

- 合并 `origin/feat/l3-engine-readonly`（`c2f3f33`）到 `lane/L3-table-shell`，
  合并提交 `cef94ea`；Go 侧代码原样带入，未做任何修改。
- 本轮只改 `frontend/src/**`、`frontend/wailsjs/**` 与 30 号卷记录；只构建
  `cmd/agenthost` 与前端，未跑全量 Go 测试。
- Wails 绑定只补了两个方法：`GetPendingConsequencesFiltered` 与
  `GetEventHistoryBefore`。

### 11.2 逐条替换

1. **待结算后果**
   - `GetPendingConsequences()` 默认只返回未结算项；界面活动列表直接用 `items`，
     不再在前端按 `status` 过滤。
   - `active_count` / `resolved_count` 直接用；折叠行显示引擎计数，不再累计本地数组。
   - 展开「查看最近 12 月」时调用 `GetPendingConsequencesFiltered({include_resolved:
     true, since_year, since_month})`，按标题合并已结算条目；`applied_year/month`
     直接显示，不再拿 `due_*` 代替。
2. **分享 → 排期因果**
   - `ActionResult.spawned_consequence_ids` 已接进回执：有值时显示
     「因此排期 N 条后续后果」。
   - 排期条目上的 `source_action` 已接进「来自：…」；没有 `source_action` 的
     内容事件仍用 `source_event_id` 反查事件标题（如「源自：档案清洗令」）。
3. **议程变化标记**
   - 删除按标题比对的 `prevCards`/`calmState` 逻辑。
   - 换月后的第一份议程采样 `changed_since_last_view` 与 `changed_card_ids`：
     - `changed=false`：显示「本月没有新的局势卡」，非目录卡逐张标
       「与上月相同」；
     - `changed=true`：`changed_card_ids` 里的卡标「本月有变化」，其余标
       「与上月相同」。
   - 同月内动作触发的议程刷新不覆盖这份采样，避免把「你的动作改变了选项」
     误当成跨月变化。
4. **事件历史翻页**
   - 初始 `GetEventHistory(8)`，右栏「最近发生」展示返回的全部条目；
   - `has_more` 时显示「再往前看 12 条」，调用
     `GetEventHistoryBefore(12, next_before_event_id)` 追加；
   - 已加载列表放进限高滚动区，避免把「结束本月」推到很远。
5. **材料账本**
   - 「足够材料」计数改读 `InformationProgress.shareable_fact_count`；
     材料标题/强度改读 `player_facts[]` 的 `display_title` / `b`。
   - 议事桌新增「你的材料」条：份数 + 前三条可分享材料。
   - 分享选项的已知材料也改从 `player_facts` 构建，`known_fragments` 只作旧档兜底。
6. **座位信念层**
   - 座位抽屉只展示 `departments[].facts[]`，使用 `kind` / `display_title` /
     `permeating` / `months_left`：
     - `normal` → 部门事实，`leak` → 泄漏情报，`faction` → 派系情报；
     - 只有 `permeating=true` 才显示「渗透中，还差 N 月」，不再出现 `-1`；
     - 去掉座位里的「可分享」标签，避免与玩家材料账本混淆。
7. **结局归因**
   - 优先使用 `decision.excluded_details[].text`，旧字段 `excluded` 仅兜底；
     「没有成立的结局」现在是完整中文句，不再出现 `Mayor=1`、`gate=2` 这类内部计数。
8. **收束时点**
   - 顶栏接 `GameState.ending_horizon`：
     - `source=none` 或已有 `victory_status` 时不显示；
     - `months_to_horizon > 0` 显示「还剩 N 月自然收束」；
     - `months_to_horizon = 0` 显示「本月可能自然收束」；
     - `estimated=true` 统一追加「（估算）」；
     - `title` 使用引擎 `ending_horizon_label`。

### 11.3 浏览器验收

- 开局：`ending_horizon.source=none`，顶栏不显示收束提示；「你的材料」显示
  「2 份够格」：《解码参考书的批注》《空白门禁日志》，各 0.7。
- 推进 1 月：顶栏出现「本月可能自然收束（估算）」；引擎标签为
  「按当前净变化，能源约 0 个月后见底」。
- 页内结束 1 月：引擎返回 `changed_since_last_view=true`，`changed_card_ids`
  含 2 张卡；界面出现 2 个「本月有变化」、1 个「与上月相同」（目录卡不显示）。
- 已结算：引擎 `resolved_count=8`；展开后按 12 个月窗口载入 8 条，分组为
  「停电级联 ×3 / 底层结构事故 ×3 / 清洗反弹 ×2」，最近结算时间分别为
  122 年 12 / 7 / 6 月。
- 座位：司法部抽屉显示「越区执法的法警 · 部门事实 · 确信 0.77 · 渗透中，还差
  18 月」，没有 `leak:` 前缀，也没有 `-1`。
- 分享：回执显示「连锁反应：复制推进」及描述；本种子这次分享没有返回
  `spawned_consequence_ids`，回执的排期提示未出现；当前 6 条活动后果
  `source_action` 均为空，只能靠 `source_event_id` 溯源。
- 结局：静置到 130 年 2 月触发《深闭》（2.54 分，1 个候选）；「没有成立的
  结局」列出《共证》《人治》《越岭》《公议》《无人裁决》，原因均为完整中文句。
  2026-12-02 移除 Y130 终局锚点后，同一快进种子改为零输入自然走向《断层》
  （P0 硬失败，无加权候选），结局页仍须交代原因，见 §13.4。
- 截图：
  - `1280x720-round5-table.png`、`1920x1080-round5-table.png`：顶栏收束提示、
    材料条、待结算计数、最近发生
  - `1280x720-resolved-loaded.png`、`1920x1080-resolved-loaded.png`：已结算按 12 月窗加载
  - `1280x720-seat-facts.png`：座位 `kind/display_title/permeating`
  - `1280x720-share-spawned.png`：真实分享回执（本种子无排期提示）
  - `1280x720-history-expanded.png`：一次取回更多记录后的限高滚动区
  - `1280x720-ending-excluded-details*.png`、`1920x1080-ending-excluded-details*.png`：
    中文「没有成立的结局」

### 11.4 新发现、仍需引擎侧处理

1. **事件日志在同一进程里没有 ID，翻页游标失效。**
   实测 8 年局里 `s.eventLogs` 有 43 条原始记录，但 `limit=5/8/20/50` 分别只
   返回 5/7/16/43 条，且 `has_more=false`、`next_before_event_id=0`。原因是新建
   对局后内存日志以 `ID=0` 追加，`eventHistoryPage` 的 `minID > 0` 判断永远不
   成立。界面已加「一次取回更多记录」兜底（7 → 83 条），但真正的分页要等
   引擎在 append 时分配稳定 ID（或改用时间戳/序号游标）。
2. **`ending_horizon` 的 `months_to_horizon=0` 会长期停留。**
   本局从 122 年 2 月到 130 年 2 月都报 `resource_depletion`、0 月，但并没有
   自然收束。界面按契约显示「本月可能自然收束（估算）」，连续八年会变成噪音。
   建议引擎区分「已越过阈值、等待结算」与「预计还有 N 月」，或补
   `actionable/confidence`；`source=none` 的隐藏规则保持不变。
3. **分享→排期的真实样本仍缺。**
   `spawned_consequence_ids` 只在同步 `ExecuteAction` 里出现，本种子多次分享都
   没有延迟排期；`scheduled_event` 的 `source_action` 也仍为空。建议补一个
   确定的「分享触发延迟后果」内容夹具，或在排期条目上补 `source_action`，
   让界面不依赖 `source_event_id` 反查。
4. **`player_facts` 与部门 `facts[]` 已分源，开局 IT 座位为空是预期。**
   玩家有 2 份材料，但 IT 部门信念层尚未持有同名事实；界面已按「玩家材料 /
   部门信念」分开展示，不再互相冒充。

### 11.5 本轮边界

- 未改 Go、未跑全量 Go 测试；Wails 绑定为手工补齐，桌面壳重打包仍未验证。
- 所有新展示都来自引擎只读投影；没有在前端生成局势、后果或结局原因。

## 12. 接引擎第三次只读补丁（9176b1e）

### 12.1 合并与范围

- `git merge origin/feat/l3-engine-readonly`（`9176b1e`），合并提交 `b4faec9`。
- 只改 `frontend/` 与本文档，未改 Go、未跑全量 Go 测试。

### 12.2 结局地平线：confidence / overdue

`EndingHorizon` 新增两个字段：

- `ending_horizon_confidence`：`hard` | `estimated` | `none`。
- `ending_horizon_overdue`：阈值已越过但引擎尚未结算；此时
  `months_to_horizon=-1`，不再把 0 当倒计时。

顶栏（`data-testid="ending-horizon"`）改为：

- `overdue=true` → 「已越过收束阈值，等待结算」，不显示任何月份。
- `months_to_horizon>0` → 「还剩 N 月自然收束」；仅
  `confidence=estimated` 追加「（估算）」，`hard` 不追加。
- `source=none/resolved`、`months_to_horizon<=0` 且非 overdue 时隐藏。
- 旧快照缺 `confidence` 时回退到 `ending_horizon_estimated`。

### 12.3 事件历史：恢复真实翻页

新局事件 ID 现在由引擎在 append 时分配、严格递增，`has_more` 与
`next_before_event_id` 可用。前端已删除「一次取回更多记录」兜底按钮与
`loadAllHistory`，只保留「再往前看 12 条」的正常游标翻页。

### 12.4 浏览器验收

- 正数：`months_to_horizon=1`、`confidence=estimated` →
  「还剩 1 月自然收束（估算）」。
- 越过阈值：`months_to_horizon=-1`、`overdue=true` →
  「已越过收束阈值，等待结算」；不再出现「本月可能自然收束」。
- 分页：首屏 8 条（`has_more=true`、`next_before_event_id=7`），点击后
  8 → 16 条；接口侧 `before_event_id=7&limit=12` 返回 6 条且
  `has_more=false`，无重复、无丢条。
- 页面无 `load-all-history` 按钮，翻页过程无报错 toast。

### 12.5 对 11.4 问题单的收敛

- 11.4 第 1 条（事件 ID=0 / 游标失效）与第 2 条（0 月倒计时噪音）已由
  `9176b1e` 修复，本节验收通过。
- 11.4 第 3 条（分享→延迟排期的真实夹具与 `source_action` 传播）仍待
  引擎侧补样本；界面侧接入代码已就位，不再用前端推算替代。

## 13. 第六轮：把关键路径固化成自动验收

### 13.1 一条命令

```bash
npm --prefix frontend run test:acceptance
```

脚本是 `frontend/e2e/acceptance.mjs`，会自己：

1. 从仓库根目录 `go build` 无头宿主 `cmd/agenthost`（不改 Go、不跑 Go 测试）；
2. 在随机空闲端口 + 临时 SQLite 上启动宿主，另起静态服务托管 `frontend/dist`；
3. 用 Playwright 无头 Chromium 走完五步；
4. 无论成功失败都关闭浏览器/静态服务/宿主，并删除临时目录。

可选环境变量：

- `SILO40_HOST_URL=http://127.0.0.1:18091`：复用已启动的宿主，跳过 build/拉起；
- `PLAYWRIGHT_CHROMIUM_EXECUTABLE=/path/to/chrome`：指定 Chromium；
- 不指定时优先使用 `~/.cache/ms-playwright/chromium-*/chrome-linux64/chrome`。

### 13.2 五步与断言

1. **开局**：在开局页填种子 `2401`、勾选服务端预算、选 IT。断言页面显示
   `种子 2401`、顶栏 `0/3`，并与宿主 `world.seed=2401`、
   `directive_budget.enforced=true`、`limit=3` 对照。
2. **写入 3 条**：从真实议程逐个点选零耗时指令，避开已占用部门；每一步都
   等宿主 `directive_budget.used` 递增，再断言顶栏出现 `1/3`、`2/3`、`3/3`。
3. **结束本月**：截获页面实际消费的那份 `/debug/game/agenda` 响应，按
   `changed_since_last_view` / `changed_card_ids` 对照页面「本月有变化」标记；
   再从宿主取 `/debug/game/events?limit=8`，对照事件流条数与每条标题。
4. **已结算 + 翻页**：需要时继续结束本月，直到宿主出现已结算条目且
   `has_more=true`；展开后断言「已结算 N 条」与 `resolved_count` 一致、
   首条标题可见；再点「再往前看 12 条」，断言请求带正数 `before_event_id`、
   返回事件 ID 全部小于游标，且事件流按返回条数追加。
5. **结局**：用同一快进种子 `2401` 重建对局，按 12 个月批量推进到
   `victory_status`；断言宿主 `decision` 至少有正分候选或排除原因、`excluded_details`
   每项都有中文 `text`，页面「为什么是这个结局」「没有成立的结局」都有内容，
   候选数（有候选时）与宿主一致，排除原因逐条出现且不再含内部计数键。

### 13.3 失败可定位

每一步有编号与名称；失败时输出当前步骤、页面 URL、宿主年月/指令数/结局、
页面可见文本尾部，并以退出码 1 结束。脚本同时监听 `unhandledRejection`
与 `SIGINT`，异常退出前也会清理临时宿主和数据库。

### 13.4 本轮验证

- 完整运行通过：
  `开局 → 3 条指令 → 结束本月（2 张变化卡 / 5 条事件）→ 已结算 4 条 + 事件 7→16 → 结局《FRACTURE》（0 候选 / 6 条排除原因）`。
- Y130 锚点移除前，同一快进种子在 130 年 2 月以《深闭》收束（1 候选 / 5 条排除
  原因）；移除后零输入由维生压力自然走向《断层》，因此结局页新增「没有达标的
  加权候选」一行，渲染条件从「有候选」放宽到「存在 decision」，排除原因照旧逐条展示。
- 仍然只改 `frontend/` 与本文档，未改 Go、未跑全量 Go 测试、未做截图比对。
