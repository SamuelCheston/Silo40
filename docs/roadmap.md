# Silo40 路线图 · 下次开工从哪开始

> **搁置点**：main `4e353c6`（2026-11-29 02:22），工作区干净、与 `origin/main` 同步，11 个 `archive/*` tag 已推送；全量 `go test ./... -timeout 40m` 绿（`internal/service` 540.7s，距默认 10 分钟只剩一分钟余量）。
> 本文件**只有一个清单**：G1–G9，编号、顺序与判据和 [HANDOVER.md](HANDOVER.md) 第 3 节逐条一致——**状态细节只写在 HANDOVER，本文件只写"从哪下手"**，两份文档不各立一份会互相矛盾的表。
> 想知道"已经有什么"看 [HANDOVER §2](HANDOVER.md)；想知道"哪些结论是旧的、哪些绿灯是假的"看 [HANDOVER §6](HANDOVER.md)；照抄不要重议的裁决看 [HANDOVER §4](HANDOVER.md)；长期产品缺口只在 [KNOWN_GAPS.md](../KNOWN_GAPS.md) 维护，本文件不重复。
> 动手前先读 [agents.md](../agents.md) 的长期约束与硬约束，以及 [knowledge/README.md 维护约定 5](../knowledge/README.md)：命令与验证失败要如实记录，**不得用跳过测试、删除断言或静默降级制造绿灯**。

## 0 一句话总纲

主线内容的机制与脚本都已落 main 且全量绿，**搁置期欠的不是功能而是证据**：验收门禁在 CI 里不可见、11-28 落地的中期事件零测试引用、共证可达性只在脚本层与固定种子上成立、三条 1 号侧新线生产不生效。下次开工按 G1→G9 先把证据补硬，再谈数值校准与接入；G9 纯文档债已于 2026-11-29 清账。

## 1 开工顺序（G1–G9）

| 序 | 项 | 为什么排这里 | 依赖 |
| --- | --- | --- | --- |
| G1 | A8 黑箱纪律验收（红）＋ A1 无实现 ＋ 门控进 CI | main 上唯一红的测试，且 CI 看不见；成本最低、卡住一切 1 号侧后续 | 无（A1 的比对依赖 G6 的新基线，可拆开先做 A8／CI） |
| G2 | 中期 12 事件 × 反制四档 联跑观测 | 内容 11-28 才落地、全仓按事件 id 零测试引用；越晚越难归因 | 无 |
| G3 | 共证线原型可达性的机制层余量 | 三原型现在绿在脚本层＋固定种子，反制／黑箱开启后未复跑 | G2（同一批长局账） |
| G4 | 反制四档之后的摊子（校准／呈现不对称／死代码／白盒测试账） | 功能闭环但 10 处 `TODO(balance)`、bedrock 观测账只记日志不断言 | G2 的长局夹具可复用 |
| G5 | 黑箱／守夜／盲区三线的生产接入 | 先要一个产品裁决，再谈动作与面板 | G1（纪律验收绿了才该往外开） |
| G6 | parity 基线重建 ＋ 结局权重分布验收 | 基线停在 11-16、无比对断言；是 G1 里 A1 的前置 | 与 G1 的 A1 互为前后件 |
| G7 | 外溢承载缺口（实体交接顺带携带；`Attention` 累积语义已裁决） | 投递侧已落；`Attention` 已定「当月观测读数、不承载累积」（00 卷裁决 14），剩实体交接 | 无 |
| G8 | 存档链收尾（死代码清理 ＋ 目标常量防越级） | 硬切断本身已裁决，欠的是两件小活；改动小、不阻塞任何人 | 无（可与 G1–G7 并做） |
| G9 | ~~时长窗口分册叙述复核~~ **已清（2026-11-29）**：18 份分册口径已改，公开扫描过 | 纯文档债已了结，判据与改动清单见 §1 G9 | — |

### G1 A8 黑箱纪律验收与门控常态化

- **先读**：[22-silo1-stewardship-design.md §8](research/22-silo1-stewardship-design.md)、[HANDOVER §3 G1](HANDOVER.md)、[stewardship_acceptance_test.go](../internal/service/stewardship_acceptance_test.go)、[silo1_blackbox_test.go](../internal/service/silo1_blackbox_test.go)。
- **做**：定 A8 的性质（参数调偏 vs 判据口径写错）。参数路线按 [22-00 裁决 13](research/22-silo1-blackbox-learning/00-index.md) 与 [22-01 §1.2](research/22-silo1-blackbox-learning/01-dynamics-and-pseudocode.md) 重算伪装量（`q_fc=0.75`／`g_max=0.12`／`τ=15`）对后验指派偏离份额的实际影响；口径路线改 §8 判据表述。顺手把 AST 守卫的扫描面从 `silo1_blackbox.go` 扩到 `blackbox_behavior.go`／`blackbox_channels.go`／`silo1_stewardship.go`／`silo1_blackbox_audit.go`；把 `SILO40_STEWARD_ACCEPTANCE=1` 写进 [go.yml](../.github/workflows/go.yml)；A8 现在靠每月直设 `Theta=0.60` 造状态，重做时改成由真实动作链驱动。
- **判据**：开闸跑 `A2–A9` 全绿，且 A8 的偏离份额与平均偏离两项都过；CI job 里 A2–A9 不再 SKIP。
- **禁止**：放宽 `>0.30`／`<0.05` 阈值变绿。

### G2 中期事件 × 反制联跑观测

- **先读**：[20 §7.3](research/20-world-countermeasures-design.md)、[25 §13](research/25-v16-test-debt.md)、[内容手册·冷却、延迟与事件 ID](research/07-content-authoring-guide/04-cooldown-delay-id.md)、[06 卷 05 验证与回归](research/06-silo40-event-plan/05-validation-and-regression.md)。
- **做**：在现成 rift／bedrock 长局夹具上加一份共用的月度观测账（12 个事件 id 的出现月、同月同类计数、反制叙事条数、邻堡危机经谣言/信号到达玩家的条数），先跑 100 月读分布，再决定收紧 `once`／`cooldown`（如 `procedural_wall.js` 现值 once:true／cooldown:1／月窗 46–121）还是合并成带来源汇总的单条叙述。不新增机制、不新增随机源。
- **判据**：出现"同月同类多堡重复"即断言失败；12 个事件里至少各有一次由真实玩家动作点火的断言（不能只验加载）。

### G3 共证线原型可达性余量

- **先读**：[17 §3.2.1／§8](research/17-information-economy-design.md)、[26 全篇](research/26-information-route-redesign.md)、[25 §12](research/25-v16-test-debt.md)、[ADR-0011](../knowledge/adr/0011-opening-bias-needs-test-retuning.md)。
- **做**：在"反制四档开＋淡忘 0.005 生效＋部门覆盖不再靠冻结"的新参数下重跑三原型共证长局，取实测月；把荒年《共证》那条逐字复刻无声探查矩阵的路线（seed 2404，[archetype_famine_test.go:533-537](../internal/service/archetype_famine_test.go)）换成原型独有路线；按 [knowledge/06 §8 最低验收](../knowledge/06-extending.md) 扩种子（含 `-race` 与同 seed parity diff，优先改参数不新建文件）。要补难度只动原型旋钮（初始资源／部门构成／资源曲线），禁止新增随机源，同种子复现必须逐字节不变。
- **判据**：三原型各自在 ≥2 个种子上达成共证，且同种子双跑一致。

### G4 反制摊子

- **先读**：[20 §4／§7／§9](research/20-world-countermeasures-design.md)、[ADR-0012](../knowledge/adr/0012-world-countermeasures-read-public-facts-only.md)、[ADR-0014](../knowledge/adr/0014-countermeasures-cost-suspicion-org-only.md)。
- **做**：先删掉零调用方的 `engine.RelationCooling()` 或把它接成真实读路径（真实读路径是 [engine/mechanics.go:679](../internal/engine/mechanics.go) 的 `relation_cooldown` ctx 指标，且 [common_actions.js:159](../events/mechanics/common_actions.js) 带 `kind === "PLAYER"` 门）；把 [archetype_bedrock_test.go:1036-1037](../internal/service/archetype_bedrock_test.go) 里纯 `t.Logf` 的反制观测账升级成与 rift 同级的断言（`-1=未触发` 不该算通过），并把 25 §13 那张人工读出来的首触发月表变成测试里的常驻断言——注意 §13 已裁决**不调参**，别顺手改数值；按 [20 §7.3](research/20-world-countermeasures-design.md) 补齐缺账的两项（失败结局触发率；对无固定时钟宿主的结算漂移按口径只记实测月、不设断言）；处理"呈现不对称"——T1-3 与 T3-1b 在 `runCountermeasureMonth` 的 switch 里没有故事分支（只有 T3-2／T2-4 有，[service/countermeasures.go:37-46](../internal/service/countermeasures.go)），要么补可读的账、要么在 20 号卷写死"不给"；再单独评估要不要做反制面板（现仅 [LinesPanel.tsx:304-308](../frontend/src/components/LinesPanel.tsx) 两行先兆文案）——做面板属新增，先确认不违反 [ADR-0012](../knowledge/adr/0012-world-countermeasures-read-public-facts-only.md)。
- **判据**：`countermeasures.go` 的 `TODO(balance)` 有实测区间支撑；反制分布断言在不开 `SILO40_*` 时也进 CI。

### G5 三线生产接入

- **先读**：[22-silo1-stewardship-design.md §3／§8](research/22-silo1-stewardship-design.md)、[22-00 §5.4](research/22-silo1-blackbox-learning/00-index.md)、[22-03 卷](research/22-silo1-blackbox-learning/03-exploration-and-cost.md)、[23-00](research/23-it-blindspot-cultivation/00-index.md)、[ADR-0015](../knowledge/adr/0015-silo1-blackbox-learning.md)／[ADR-0016](../knowledge/adr/0016-it-blindspot-cultivation.md)。
- **先问**：这三线要不要进正式发布？现在生产路径默认关，且**没有环境变量入口**（开关只在建档请求 `silo1_black_box`，GUI 传不进去，只有 `POST /debug/game/create` 能带）。要进：按 22-03 卷排玩家主动稽查动作与 parent-only 扩展，并在开局流程加开关落点＋界面呈现；不进：把三线在 HANDOVER §2 标成"实验轨、默认关"，别让玩家以为在玩。
- **判据**：要么有玩家动作＋界面证据，要么有明确的"默认关"裁决记录。

### G6 parity 基线与结局权重

- **先读**：[knowledge/08 §5](../knowledge/08-determinism-known-issues.md)、[references/known-issues.md KI-3](../references/known-issues.md)、[12 §7.2／§7.3](research/12-ending-system-design.md)。
- **做**：按 §5 的重建口径重出三堡基线（`SILO40_PARITY_DUMP` 给绝对路径、跑完核对 SHA），固定名覆盖并 `git add -f`，同步改 [knowledge/08 §5](../knowledge/08-determinism-known-issues.md) 与 [references/known-issues.md](../references/known-issues.md) 里的文件名＋SHA＋基准提交三处；然后给 [parity_harness_test.go](../internal/service/parity_harness_test.go) 加真正的比对断言（这条就是 G1 的 A1）。结局权重分布另开一轨，不与基线混一个提交。
- **判据**：基线 SHA 与文件同批入库、断言失败可见；[weighted_endings.go:50-106](../internal/service/weighted_endings.go) 那 8 处 `TODO(balance)` 至少有一批同 seed 实测读数可对账（读数记进 25 号卷新节——12 号卷 §7 只有四类主体的定性口径，全篇没有验收小节）。

### G7 外溢承载缺口

- **先读**：[16 §3.5／§6.4／§6.5](research/16-preparation-outcome-design.md)、[ADR-0006](../knowledge/adr/0006-spillover-as-fallback.md)、[KNOWN_GAPS §1.2](../KNOWN_GAPS.md)。
- **做**：实体交接与逃出群体的"顺带携带"耦合落在出发结算（[escape_settlement.go](../internal/service/escape_settlement.go)）而不是投递侧。`Silo1State.Attention` 已裁决按「不承载累积」结案（[00 卷裁决 14](research/22-silo1-blackbox-learning/00-index.md)）：逐月覆写是设计，字段只作当月观测读数，暴露走 `Silo1.Exposure` 与组织怀疑度；不再新增累积字段、不升存档版本。
- **判据**：实体交接落地后不留半个字段；同种子双跑仍逐字节一致。

### G8 存档链收尾

- **先读**：[knowledge/07 §2／§3／§8](../knowledge/07-save-compatibility.md)、[ADR-0017](../knowledge/adr/0017-no-backward-compat-before-release.md)、[save_upgrade.go](../internal/service/save_upgrade.go)、[models.go](../internal/model/models.go)。
- **做**：**不要重开"要不要补 v15→v16→v17 迁移步"这个已裁过的口子**（ADR-0017 已裁决：上线前硬切断不是义务）。欠的只有两件：① v7–v14 逐级迁移链的链尾已被 v17 闸拒绝＝死代码，要么删干净并同步改 knowledge/07 §2 与对应测试，要么留一句"仅服务调试复现"的注释；② 给"每步写自己的固定版本、不得直接顶 `CurrentSaveVersion`"这条口径加一条断言型测试（现有测试是否覆盖越级顶替要现场确认）。
- **判据**：死链要么消失要么有名分；越级顶替会被测试挡下。

### G9 时长窗口分册叙述复核 —— ✅ 已清（2026-11-29）

- **裁决已定，不要重开**：[ADR-0022](../knowledge/adr/0022-no-duration-window-settle-on-terminal-event.md) 已落 `knowledge/adr/` 并进 [README 索引](../knowledge/adr/README.md)——不设时长窗口、终局事件发生即结算、96 月不是标准窗口、也不以别的月数顶替。落库前已逐个核过草案引用的锚点与常量，全部对得上现网代码（`silo1_destroyed_signal` Y130M1、N9 Y130M1、`pre_fall_choice` 代码 129/1＋兜底 129/10、`charter_lock_day` 代码 127/1、`acceptanceMaxMonths = 1200` 已标注为防死循环护栏）。
- **已做**：`docs/` **叙述口径**复核完成——旧 HANDOVER/roadmap 清单写"16 份"，实际按当前内容扫出 **18 份**分册仍以"96 个月窗口／标准窗口／窗口走完"作前提（原"16 份"清单实列 17 份含 endings 34，另补 [research/26 号卷](research/26-information-route-redesign.md)，合计 18），全部改完：**research/06 卷 [01](research/06-silo40-event-plan/01-time-window-and-game-calendar.md)、[18 号卷](research/18-time-permeation-design.md)、[26 号卷](research/26-information-route-redesign.md)、endings [08](story/endings/08-cross-lines.md)／[09](story/endings/09-setting-self-check.md)／[10](story/endings/10-chain-foundation.md)／[11](story/endings/11-chain-common-trunk.md)／[14](story/endings/14-chain-time.md)／[22](story/endings/22-chain-cross-arbitration.md)／[25](story/endings/25-information-endgame.md)／[26](story/endings/26-rule-of-law-nodes.md)／[33](story/endings/33-time-nodes.md)／[34](story/endings/34-time-event-spec.md)／[35](story/endings/35-time-endgame.md)、good-endings [00](story/good-endings/00-common.md)／[03](story/good-endings/03-time.md)、[silo40-endings.md](story/silo40-endings.md)、[silo40-good-endings.md](story/silo40-good-endings.md)**。改法：把"窗口走完"统一改写为"覆灭锚点到达"一类事件口径、涉及窗口前提处改为引用 [ADR-0022](../knowledge/adr/0022-no-duration-window-settle-on-terminal-event.md)；机制描述、数值、锚点与相对历映射（Y0＝代码 122 … Y8＝代码 130）一律未动，26 号卷的 AP/日历预算月数保留为"锚点跨度账"并挂 ADR 引用。未动的一处说明：[06 卷 05 §5](research/06-silo40-event-plan/05-validation-and-regression.md) 的"96+1 个月推进"是 11-12 批次一次性无头探针的历史执行记录、非规范前提，按"不顺手重写内容"保留。tag `archive/docs/duration-window-adr` 的旧改写未参考、未 cherry-pick。
- **禁止**：因本条改动固定时点仲裁、`acceptanceMaxMonths`、事件时间戳等任何实际数值与结算时序；不得借裁决移动锚点（锚点取值复核是 ADR-0022 内另立的待裁项）；不得另发明一个总月数当新窗口。
- **判据**：全仓不再有"96 月＝标准窗口"与"另发明的总时长数字"两种写法并存——**已满足**：`docs/` 下"窗口走完／标准窗口"零命中（余命中均为"不留内容窗口／撤离窗口"一类机制窗口或否定式引用），`python3 scripts/check_public_content.py` 通过（707 文件，PASS）。

## 2 已关闭、不要重开（只留指针，细节在 HANDOVER 与设计卷）

| 议题 | 结论落点 |
| --- | --- |
| 淡忘速率 | **0.005／月已定**，依据与实测表在 [ADR-0021](../knowledge/adr/0021-forgetting-rate-adjudication.md)；0.01 落选轨**只有 11 个不可整打的 patch**（档案仓无 tag、无全源码快照）与失效原因见同一篇与 [HANDOVER §4](HANDOVER.md) |
| 存档向后兼容 | [ADR-0017](../knowledge/adr/0017-no-backward-compat-before-release.md)：上线前不承担兼容义务，v15／v16 硬切断是有意的。**只剩 G8 那两件收尾活**，别再提"补迁移步" |
| 开局可变性"原型 × 结局线矩阵仍红（10 组）" | 已清账（[25 §12](research/25-v16-test-debt.md)），`retune/*` 两分支已删、末端只在 tag `archive/feat/ov-matrix-retune`（`5aae3d8`）。剩余真问题是 G3 |
| 单局时长窗口 | **裁决已定并已入库**——[ADR-0022](../knowledge/adr/0022-no-duration-window-settle-on-terminal-event.md)：不设时长窗口，终局事件发生即结算；96 月不是标准窗口，也不以别的月数顶替。代码侧常数已删、`acceptanceMaxMonths = 1200` 是纯防死循环护栏。剩的只是 `docs/` 分册的叙述复核（G9），**不是待裁决项，别再重开口径讨论**；详见 [HANDOVER §4 第 5 条](HANDOVER.md) |
| 《越岭》「逃出群体与原驻地后续关系」「散逃者尾声」 | 设计者裁决移除，不再排期（理由：逃出时原堡已毁、没赶上的人必死），口径见 [16 §3.2 裁决 3](research/16-preparation-outcome-design.md)、[36 §5／§8](story/endings/36-rebellion-nodes.md)、[37 §3](story/endings/37-rebellion-event-spec.md) |
| 二次勘察／窗口稀缺 | 已作为内容落地（`b301d88` 批的 `3441a26`／`d4432dd`／`884ae0c`，11-29 由 `4350be0` 收账），窗口稀缺是既定方向、不是本轮改动；**没有对应的 ADR**，别去 `knowledge/adr/` 找 |
| 不做的方向 | 赛季功能、Elo 结算参数、匹配核心语义、把世界观设定里的小队规模/流散后代/内应规则写进机制 |

## 3 搁置期留下的卫生活（不排号，接续当天顺手做）

1. ~~4 个 stash 未清~~ **已清账（2026-11-29）**：逐条打开判定后全部 drop，完整导出（含 untracked）入备份仓 `local-archive/patches/stash-triage-2026-11-29/`。4 条对现网 main 正反向 `git apply --check` 都失败（main 领先 239 提交），故逐行核对而非整份 pop。结论：`stash@{0}`≡`{1}` 是 G9 文档债的早期改写尝试、main 未采纳（唯一可复用的线索）；`stash@{2}` 所记 `IsFinishing` 机制已随 `2fac67e` 删除、只剩入侵留档；`stash@{3}` 实质内容**已在 HEAD**（`weighted_endings.go:70/76/113` 的 TODO(balance) 注释与取值形态均可检出），余下只是 gofmt 对齐漂移——注意这是**全仓 42 文件**的既有状态、门禁里没有 gofmt 检查，不是那批 stash 独有的欠账。详见 [HANDOVER §6.1](HANDOVER.md) 末行。
2. 顺手修过期文档：[KNOWN_GAPS.md](../KNOWN_GAPS.md) §1.2 仍写"剩余反制档待做"、[docs/features.md](features.md) 停在 11-16、[knowledge/08 §5](../knowledge/08-determinism-known-issues.md) 基线 SHA 与实际文件不符、[README.md](../README.md) 配置表缺黑箱口径、[20 §4.3.2 状态行](research/20-world-countermeasures-design.md) 仍写"T3-1b／T2-2／T2-4 待做"——一律以代码为准，改前用 [HANDOVER §6](HANDOVER.md) 对照。
3. 档案仓 `~/Silo40-Backup`（远端 `SamuelCheston/Silo40-backup`，main＝`d56b246`）**只有敏感资料与 patch 存档、零 tag、零全源码快照**——别指望从那里回滚 0.01；要复现对照只能逐条人工移植，规则见 [ADR-0021](../knowledge/adr/0021-forgetting-rate-adjudication.md) 与该仓 `local-archive/patches/adr-0021-forgetting-0.01-track/README.md`。档案仓只追加、禁止 force-push。
4. 本文件与 [HANDOVER.md](HANDOVER.md) 同批入库；将来状态变了**只改 HANDOVER**，本文件只调 G 序与判据。
