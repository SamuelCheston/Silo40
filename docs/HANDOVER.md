# Silo40 搁置交班（HANDOVER）

> 生成于 2026-11-29，基准 `main` = `e1c67d1`（ADR-0022 时长窗口裁决落库，本次交班更新即在其后一提交），工作区干净、与 `origin/main` 同步，11 个 `archive/*` tag 已推送。
> 第 3 节的未完成项编号 **G1–G9** 与 [roadmap.md](roadmap.md) 的开工顺序**一一对应**，两份文档不各自另立清单；长期产品缺口只在 [KNOWN_GAPS.md](../KNOWN_GAPS.md) 维护，本文不复述。
> 本文所有结论按当前代码与实跑核实，与旧文档冲突处以本文为准并在第 6 节登记。

## 1. 一句话状态

**能玩到**：新建一局（三档驻地原型随号数确定性写入、不可选）后，靠 79 条门控动作与 180 个事件脚本沿十条结局线（共证／越岭／守夜／公议／人治／断隔／寂灭／断层／亡堡／棋子）推到固定时点结算，五正向与五条失败结局都有无头固定种子的真实跑通验收；三资源、信念/事实渗透、正统性与约章附着、谈判妥协、世界反制四档、《共证》外溢三渠道投递、12 条中期事件、12 遗物＋26 碎片、见证者成就树与结局回读都在链路上真实生效。
**不能玩到**：1 号黑箱／守夜管家／IT 盲区三线**在正常 GUI 开局默认不生效**——开关是建档请求字段 `silo1_black_box`（[models.go](../internal/model/models.go#L1635)），前端无入口、只有 `/debug/game/create` 能传；反制与外溢没有面板；反制起点值与结局权重全是 `TODO(balance)`、25~85 月触发窗口从未实测；`internal/service` 全量 540.7s 离 `go test` 默认 10 分钟只剩一分钟余量。
**门禁现状**：`go test ./... -timeout 40m` 全绿（EXIT=0，实跑于本轮）；唯一红的 `TestStewardshipAcceptanceA8BlackBoxDiscipline` 在默认运行里是 SKIP，CI 看不见（G1）。

## 2. 已落地清单（只列已合入 main 的）

### 2.1 机制

| 项 | 实现文件 | 合入 main |
| --- | --- | --- |
| 月度结算流水线与内容事件引擎 | [engine.go](../internal/engine/engine.go) `RunLocalPhase`、[mechanics.go](../internal/engine/mechanics.go)、[content_events.go](../internal/engine/content_events.go)／`content_events_script.go` | 基线 `31a11d3` |
| 正统性／约章条款／IT 二元权威／时间渗透 | [authority.go](../internal/engine/authority.go)、[protocol.go](../internal/engine/protocol.go)、[it_authority.go](../internal/engine/it_authority.go)、[information.go](../internal/engine/information.go) | `b9d389c`、`55f2d74`、`8ce5ef2`（v14） |
| 加权顶层立场＋谈判妥协层 | [top_stance.go](../internal/engine/top_stance.go)、[negotiation.go](../internal/engine/negotiation.go)＋[service/negotiation.go](../internal/service/negotiation.go) | `2b009f3`、`139d63c` |
| 《越岭》逃离模型 Layer 0/1/2（准备账本、出发级联、堡外段） | [preparation.go](../internal/engine/preparation.go)、[escape_response.go](../internal/engine/escape_response.go)、[escape_settlement.go](../internal/service/escape_settlement.go)、[escape_outside.go](../internal/service/escape_outside.go) | `bc9a785` 等 |
| 世界反制：T1-3 关系冷却／T2-4 谈判可信度侵蚀／T3-1b 身份线三级绑定／T3-2 联系人被盯上 | [engine/countermeasures.go](../internal/engine/countermeasures.go) `AdvanceCountermeasures`、[service/countermeasures.go](../internal/service/countermeasures.go) `runCountermeasureMonth`（挂点 [game_service.go:2159](../internal/service/game_service.go)、[world.go:84](../internal/service/world.go)） | `9ad8025`（四档，含 `f2e7b22`/`7c695e8`/`034e6ac`/`d5108d7`）、`8c28200`（第 5 批清账）、`c827094`（缺口 A–D） |
| T2-2 信道审计＋《共证》外溢投递侧 Layer 3（三渠道投递／独立核验／再复制一代） | [spillover.go](../internal/service/spillover.go)、[blackbox_channels.go](../internal/service/blackbox_channels.go) | `e99865f`（11-15 合入投递侧 Layer 3，主体 `5ee88c2`，T2-2 审计随批）、`Attention` 替换随 `32c62a3` |
| 22 号 1 号黑箱：物理（Θ/E）／观测管线／后验指派／信道缺口 | [blackbox_physics.go](../internal/engine/blackbox_physics.go)、[blackbox_observations.go](../internal/engine/blackbox_observations.go)（挂点 4.55／4.65）、[silo1_blackbox.go](../internal/service/silo1_blackbox.go) | `bd5e9e8` 主线、`499cf14`（W1）、`32c62a3`（W2） |
| 23 号 底下 IT 盲区经营（最小真实版，被经营偏置注入 22 观测管线） | [blindspot_cultivation.go](../internal/engine/blindspot_cultivation.go)（挂点 4.62） | `46902c4` |
| 三档驻地原型与开局可变性 | [archetype.go](../internal/engine/archetype.go)、[initializer.go](../internal/engine/initializer.go) | `5c59842`、`f29cf2d`（v16 硬切断） |
| 碎片库／遗物目录／见证者成就树／LLM 上下文档位／主线进度／结局回读 | [fragment_library.go](../internal/service/fragment_library.go)、[relic_catalog.go](../internal/service/relic_catalog.go)、[witness_tree.go](../internal/service/witness_tree.go)、[llm_context.go](../internal/service/llm_context.go)、[lines_progress.go](../internal/service/lines_progress.go)、[ending_recap.go](../internal/service/ending_recap.go) | `fa2628b`、`88120a4`、`81b2adf`、`96d6281`、`23a61a0`、`9993b56` |
| 行动门控（5 stage／79 条动作） | [action_gates.json](../events/action_gates.json)、[action_gates.go](../internal/service/action_gates.go) | 基线；T3-1b 新增门随 `9ad8025` |
| 存档版本 | [models.go:86](../internal/model/models.go) `CurrentSaveVersion = 17`；升级步止于 v14→15（[save_upgrade.go](../internal/service/save_upgrade.go)），v15/v16 一律显式拒载并给中文提示（[game_service.go:1018-1025](../internal/service/game_service.go)） | v16 `f29cf2d`、v17 `646d8a3`（派系语义硬切断）；硬切断本身是 [ADR-0017](../knowledge/adr/0017-no-backward-compat-before-release.md) 的既有裁决，不是待办 |

### 2.2 剧情内容

| 项 | 位置 | 合入 main |
| --- | --- | --- |
| 事件脚本总量 | `events/`：180 个 `.js`（special 88／player_actions 63／crisis 17／histories 4／mechanics 4／rules 4）＋ 4 个 `.json` | 基线累加 |
| 中期 12 事件（共证 8＋约章 4） | [events/special/](../events/special) 下 12 个新文件（`archive_access_trail`／`clause_copies_circulate`／`fact_cited_absent`／`first_receiver_verifies`／`info_fact_fading`／`judicial_crosscheck`／`line_routine_checksum`／`procedural_wall`／`retelling_distortion`／`verification_receipt`／`charter_supporter_accused`／`evidence_custody_delay`） | `ca1f73f`（2026-11-28） |
| 抉择延迟回访 12 事件＋六空键后果 | `events/special/`、`events/mechanics/common_actions.js` | `215c3af` |
| 勘察拒绝／暂缓／绕过分支的即时真实后果与拖延账，二次接触链口径 | `events/`（`3441a26`／`d4432dd`／`884ae0c`）＋ [26／27 号卷](research/)与 [37 号卷](story/endings/37-rebellion-event-spec.md)口径（`dafb3cb`／`0f8e2d2`） | `b301d88`（11-25 批）、`4350be0`（11-29 收账） |
| 正典冲突修正（fallout 受限层感知／DEATH 归因／前史时间线／原著毒杀目标／ADR-0015 例外） | `docs/story/` 与对应事件文案 | `d524fd0` |
| 遗物与碎片内容 | [relics.json](../events/relics.json)（12 遗物＋10 地点＋spawn）、[fragments.json](../events/fragments.json)（26 碎片） | `d1d8d0c`、`fa2628b`、`88120a4` |

### 2.3 界面

| 项 | 实现文件 | 合入 main |
| --- | --- | --- |
| 结局线信息架构主面板（主线／里程碑／改道回摆／还开着的路／《见证》教义卡／成就树内嵌／碎片可读化） | [LinesPanel.tsx](../frontend/src/components/LinesPanel.tsx) | `23a61a0`、`81b2adf`、`88120a4` |
| 顶栏三资源＋人口死因归因＋驻地原型徽标 | [HeaderStats.tsx](../frontend/src/components/HeaderStats.tsx)、[ResourcePanel.tsx](../frontend/src/components/ResourcePanel.tsx) | `42d33a3`、`5c59842` |
| 开局设置（职业／特质／LLM 参与度与上下文档位） | [SetupPanel.tsx](../frontend/src/components/SetupPanel.tsx) | `96d6281`（**不含**原型选择） |
| 《共证》链节点与部门事实覆盖 | [InformationProgressPanel.tsx](../frontend/src/components/InformationProgressPanel.tsx) | `23a61a0` 系列 |
| 跨堡世界态与阶段名（不显裸键） | [WorldPanel.tsx](../frontend/src/components/WorldPanel.tsx) | 基线 |
| UI 原语（tooltip／slider／toggle-tip／progress／tabs／provider／color-mode） | `frontend/src/components/ui/` | 基线 |

**界面上确定没有的东西**（别去找）：反制面板（只有 LinesPanel 两行先兆文案，[LinesPanel.tsx:305/307](../frontend/src/components/LinesPanel.tsx)）、外溢投递链、黑箱 Θ/E、盲区经营、守夜管家层——后四者只有日志与 `/debug/silo1/blackbox` 等 debug 端点可证。

### 2.4 文档

| 项 | 位置 | 最后提交 |
| --- | --- | --- |
| 设计卷（顶层 28 篇＋12 个系列子目录） | [docs/research/](research/)；近期关键：[20-world-countermeasures-design.md](research/20-world-countermeasures-design.md)、[22-silo1-stewardship-design.md](research/22-silo1-stewardship-design.md)、[25-v16-test-debt.md](research/25-v16-test-debt.md) §11–13、[26-information-route-redesign.md](research/26-information-route-redesign.md) | 反制 §7 对账随 `ca1f73f`；26 篇随 `f7d394a` |
| 结局线与内容分册 | [docs/story/endings/](story/endings/)（37 卷：01–09 分线设定、10–22 链层、23–37 各线 nodes/event-spec/endgame；失败结局口径在 [29-failure-endings.md](story/endings/29-failure-endings.md)，37 号卷含"第二扇窗"字段级规格）；正向线另册 [docs/story/good-endings/](story/good-endings/)（7 卷，11-23） | `7c233d0`；good-endings `4845604` |
| 内容创作手册七卷（01–07）对账 | [07-content-authoring-guide.md](research/07-content-authoring-guide.md)＋子目录 [07-content-authoring-guide/](research/07-content-authoring-guide/) | `4e353c6` |
| ADR 全集（0001–0022，22 篇） | [knowledge/adr/](../knowledge/adr/)：0017 上线前不担向后兼容／0018 统一 Actor／0019 safeguard 改指派基线／0020 上线前消耗品不承担即时重调义务／0021 淡忘速率裁决与落选档案／**0022 游戏不设时长窗口**（裁决作出于 11-16，11-29 落库） | `2fac67e`；0022 本篇 |
| 上手与验收口径 | [README.md](../README.md)、[PLAYTEST.md](../PLAYTEST.md)、[KNOWN_GAPS.md](../KNOWN_GAPS.md)、[agents.md](../agents.md)、[knowledge/05-build-run-debug.md](../knowledge/05-build-run-debug.md) | 11-19／11-19／11-20／11-19（**KNOWN_GAPS 与 features.md 已过期，见 §6**） |

## 3. 未完成清单（G1–G9＝下次开工顺序）

### G1 A8 黑箱纪律验收是红的，且 A1 没有实现

- **卡在哪**：开闸实跑 `A2–A7`＋`A9` 全绿，只有 A8 红：`stewardship_acceptance_test.go:490`「Θ 在 0.60 保持 24 月时，1 号的指派偏离份额 0.08 ≤ 0.30」——伪装观测量（`q_fc=0.75`／`g_max=0.12`／`τ=15`，22-00 裁决 13）不足以让后验指派干净地错下去；同断言的「平均偏离 <0.05 视为常数偏差」也未满足。CI 用裸 `go test ./...`（[go.yml](../.github/workflows/go.yml)），不设 `SILO40_STEWARD_ACCEPTANCE`，A2–A9 每次 SKIP，所以这条红永远不上门禁。A1（与 v8 基线逐位比对）没有任何测试实现——`references/parity-v8-three-silo.json` 存在但无人读它比对，[parity_harness_test.go](../internal/service/parity_harness_test.go) 只在 `SILO40_PARITY_DUMP=1` 时导出、只 dump 不断言。
- **下一步从哪下手**：先定性质——A8 要的是"参数调偏"还是"断言口径写错"。走参数路线就读 22-00 卷裁决 13 的重算依据（22-01 §1.2），对照 `blackbox_observations.go` 里伪装量的实际生成幅度；走口径路线就改 §8 判据表述。**两条都禁止靠放宽断言变绿**（[knowledge/README.md 维护约定 5](../knowledge/README.md)：不得用跳测试、删断言或静默降级制造绿灯）。随后补 A1 的比对断言（复用 G6 的新基线），并把 `SILO40_STEWARD_ACCEPTANCE=1` 写进 CI 第二 job。
- **相关文件**：[stewardship_acceptance_test.go:459-530](../internal/service/stewardship_acceptance_test.go)、[silo1_blackbox_test.go:527-590](../internal/service/silo1_blackbox_test.go)（AST 守卫目前只扫 `silo1_blackbox.go`，`blackbox_behavior.go`／`blackbox_channels.go`／`silo1_stewardship.go`／`silo1_blackbox_audit.go` 不在扫描范围，现无违规但无防护）、`blackbox_observations.go`。
- **设计文档**：[22-silo1-stewardship-design.md §8](research/22-silo1-stewardship-design.md)。
- 另注：A8 自己每月直设 `target.BlackBox.Theta = 0.60`（白盒造状态），与"结局验收不得直设状态"的既有约束相冲，重做时一并处理。

### G2 中期 12 事件与反制四档没有任何联跑观测

- **卡在哪**：`ca1f73f`（11-28）落地的 12 个事件，**全仓测试按 id grep 零命中**——只有 [content_guard_test.go:47](../internal/service/content_guard_test.go)、[rules_loading_test.go:67](../internal/service/rules_loading_test.go)、`batch_validation_test.go` 这类通用加载/世界观守卫，从不断言触发与后果。反制四档各有独立测试（`[Countermeasure]` 前缀账），但"中期事件 × 反制"同时在场时会不会出现同月同类重复堆叠、文本墙、谣言通道是否真把危机传到玩家，**一条断言都没有**。
- **下一步从哪下手**：不要新写机制，先加观测。取现成的 rift 长局夹具（[archetype_rift_test.go:1049-1058](../internal/service/archetype_rift_test.go) 已有反制首触发硬断言）当骨架，把 12 个事件的 id 出现月、同月同类计数、反制叙事条数打进同一份月度账，先跑 100 月看分布，再决定是收紧 `once`／`cooldown`（如 `procedural_wall.js` 现值 once:true／cooldown:1／月窗 46–121）还是合并叙述。口径必须守住[内容手册·冷却、延迟与事件 ID](research/07-content-authoring-guide/04-cooldown-delay-id.md) 与 [ADR-0012](../knowledge/adr/0012-world-countermeasures-read-public-facts-only.md)（反制只读公开事实、藏在日常小动作里）。
- **相关文件**：`events/special/`（12 个新文件）、[engine/content_events.go](../internal/engine/content_events.go)、`silo1_reaction_chain_test.go`、`countermeasure_info_side_test.go`。
- **设计文档**：[20 §7.3](research/20-world-countermeasures-design.md)、[25 §13 第 462-477 行](research/25-v16-test-debt.md)、[06 卷 05 验证与回归](research/06-silo40-event-plan/05-validation-and-regression.md)。

### G3 共证线原型可达性：绿在脚本层，机制层余量仍未证

- **卡在哪**：三原型共证线确实全绿（`TestInformationEndingPlayableFromNewGame` 三档、`TestBedrock/Rift/InformationLinePlayable`、`TestRiftInformationReachable`、`TestFamineReachabilityInformationLine`，本轮全量跑通过），但绿是 [26 号路线重调](research/26-information-route-redesign.md)（`f7d394a`→`803998c`）在**脚本时序/门控/种子**上凑出来的，同批还顺手放宽了 `victory_check` 的部门信念门（三原型统一 0.70）；[25 §12](research/25-v16-test-debt.md) 明写"全部修复走测试路线层，不改服务端机制"。三处余量因此没底：① 每档只钉少数固定种子（bedrock 全程 2401；famine `2401/2402/4301/2404`），且荒年《共证》可达性的跑法函数 [archetype_famine_test.go:533-537](../internal/service/archetype_famine_test.go) 自己写明"**逐字复刻** `runSilentProbeInformationRoute`"（seed 2404，`:962`）——是同一路线的重复证据，不是原型独立可达；② 反制四档与黑箱开启后未复跑过可达性；③ 淡忘 0.005 定案（`dc6f9aa`，11-26）**晚于**那批可达性重调（`803998c`，11-25），定案之后没有重跑三原型长局账；资格门改读渗透成熟态（`3d49b2f`，11-15）之后的账同样没重新校过。
- **下一步从哪下手**：读 [17 §3.2.1 三原型可达性裁决](research/17-information-economy-design.md) 与 26 篇 §五（验收标准）；先跑一次"反制开＋淡忘 0.005"的三原型共证长局拿实测月，再判断是否要把难度从机制层补回来（原型旋钮只动初始资源/部门构成/资源曲线，禁新增随机源）。扩种子属于新增覆盖，按 [knowledge/06 §8](../knowledge/06-extending.md) 的最低验收补跑（含 `-race` 与 parity 同 seed diff），别用跳过门控的旧 fixture 代替。
- **相关文件**：`archetype_{bedrock,rift,famine}_test.go`、`info_endgame_test.go:250`、`trait_silent_probe_matrix_test.go:183`、[weighted_endings.go](../internal/service/weighted_endings.go)。
- **设计文档**：[17 §3.2.1／§8](research/17-information-economy-design.md)、[26 全篇](research/26-information-route-redesign.md)、[ADR-0011](../knowledge/adr/0011-opening-bias-needs-test-retuning.md)。

### G4 反制四档之后的摊子

- **卡在哪**：四档本身闭环了（触发→后果→测试账），留下四类尾巴。① **数值与断言强度**：`engine/countermeasures.go` 里 **10 处** `TODO(balance)`；25 号卷 [§13 第 458-495 行](research/25-v16-test-debt.md)有一张真实的首触发月表（T1-3 47/51、T3-2 48/55、T2-4 25/29/35、T3-1b 各路线 47~77），但那是**一次性人工读表**——测试里只有 rift 档是硬断言（`t.Fatalf`），bedrock 档只 `t.Logf`（[archetype_bedrock_test.go:1036-1037](../internal/service/archetype_bedrock_test.go)，`-1=全程未触发` 也算通过）。[20 §7.3](research/20-world-countermeasures-design.md) 四条验收里，"结算月漂移 ≤6 月"对无固定时钟宿主**按 §13 口径明确不做断言**（只记实测月），失败结局触发率没有账。注意 §13 已**裁决不调参**（bedrock 寂堡 T3-1b 早于 25 月属对玩家早期激进动作的合法响应，本批零数值改动）——这是关掉的决定，别当红账重开。② **呈现不对称**：`engine.AdvanceCountermeasures` 只发两种信号（`CounterSignalContact`／`CounterSignalGuarantee`，[countermeasures.go:39-40/98/105](../internal/engine/countermeasures.go)），[service/countermeasures.go:37-46](../internal/service/countermeasures.go) 也只给这两档配 `countermeasureStory` 文案（"夜班调动"／"中间人的措辞"，进 `game_service.go:2159-2162` 与 `world.go:84-87` 的故事流）——**T1-3 关系冷却与 T3-1b 身份灰置不产生任何日志或故事**，玩家只能从 `action_gates` 的 `disabled_reason` 和 LinesPanel 两行先兆文案（[LinesPanel.tsx:304-308](../frontend/src/components/LinesPanel.tsx)）反推。T3-2 的故事只说"你常找的那个人"，不点名部门；日志里点名（`T3-2 部门=%s`）。这大体符合 [ADR-0012](../knowledge/adr/0012-world-countermeasures-read-public-facts-only.md)（反制藏在日常里），但"冷却与灰置要不要给玩家一条可读的账"没有裁决记录。③ **死代码**：`engine.RelationCooling()` 零调用方——真实读路径是 ctx 指标 `relation_cooldown`（`engine/mechanics.go:679`）只在 [common_actions.js:159](../events/mechanics/common_actions.js) 被用，且带 `kind === "PLAYER"` 门。④ **测试性质**：`countermeasures_remaining_test.go` 九个测试（`TestLeakObservation*`／`TestT13*`／`TestT24*`／`TestT31b*`／`TestT32*`）全是**白盒定点单元账**——`setBelief(svc, mayor, "leak:Mayor_archive", 0.45)` 直设信念、直接调 `svc.runCountermeasureMonth(silo)`、断精确数值（冷却 12 月、关系 0.4000、监视 3 月）。它们证"算式对"，不证"真实路线上会走到那一步"；25 §13 那句"TestT13 以 B=0.45 直设期望触发"就是这个意思（[25 §13](research/25-v16-test-debt.md)）。
- **下一步从哪下手**：先做 ③（删死函数或接上）与 ①（把 bedrock 观测账升级成断言，与 rift 对齐），再谈 ② 要不要给反制做面板——做面板属呈现层新增，需先确认不违反"只暴露可证事实"。
- **相关文件**：`countermeasures.go`×2、`action_gates.json`（`identity_location_lock`/`identity_profession_lock` 门）、`silo1_reaction_chain_test.go`、`countermeasures_remaining_test.go`。
- **设计文档**：[20 §4/§7/§9](research/20-world-countermeasures-design.md)、[ADR-0012](../knowledge/adr/0012-world-countermeasures-read-public-facts-only.md)、[ADR-0014](../knowledge/adr/0014-countermeasures-cost-suspicion-org-only.md)。

### G5 黑箱／守夜／盲区三线的生产接入

- **卡在哪**：`bd5e9e8`／`46902c4`／`32c62a3`／`3678902` 之后，三线的引擎侧都在，但生产路径默认关（[game_service.go:1340-1343](../internal/service/game_service.go)），且**没有环境变量开关**——全仓非测试代码只读 `SILO40_LLM*`、`SILO40_DEBUG_HTTP_ADDR`、`SILO40_HEADLESS*`；玩家主动稽查动作与玩家主动经营动作未开放；界面零呈现。[22-00 §5.4](research/22-silo1-blackbox-learning/00-index.md) 的"玩家侧零接入"红线仍然成立。
- **下一步从哪下手**：这是一个**产品裁决**而不是代码任务——先答"这三线要不要进正式发布"。要进就按 [22-03 卷 探索与代价](research/22-silo1-blackbox-learning/03-exploration-and-cost.md) 的待做项排（主动稽查动作＋parent-only 扩展），并在建档流程加开关入口（前端 SetupPanel 或建档默认值）；不进就把三线的代码状态在 roadmap 里标成"实验轨、默认关"，别让下一个读文档的人以为在玩。
- **相关文件**：`silo1_stewardship.go`、`silo1_blackbox.go`、`blackbox_behavior.go`、`blindspot_cultivation.go`、`internal/api/debug_http.go`。
- **设计文档**：[22-silo1-stewardship-design.md §3/§8](research/22-silo1-stewardship-design.md)、[22-00 裁决 13](research/22-silo1-blackbox-learning/00-index.md)、[22-03 卷 探索与代价](research/22-silo1-blackbox-learning/03-exploration-and-cost.md)、[23-00 索引](research/23-it-blindspot-cultivation/00-index.md)、[ADR-0015](../knowledge/adr/0015-silo1-blackbox-learning.md)、[ADR-0016](../knowledge/adr/0016-it-blindspot-cultivation.md)。

### G6 parity 基线与结局权重的账都还没结

- **卡在哪**：回归基线 `references/parity-v8-three-silo.json` 生成于 **2026-11-16**（`b4e8fcf`），此后合入了反制四档、外溢、黑箱 W1/W2、盲区、管家层、中期事件共 20 多次合并——也就是说"基线绿"目前只是**没人去比对**，不是比过没变（无断言，见 G1）。结局侧权重常数集中在 [weighted_endings.go:50-106](../internal/service/weighted_endings.go) 的 `endingOutcomeWeights`，`:98` 明写 "all values below are placeholders for future measured tuning"、全档 **8 处** `TODO(balance)`（`:70/:76` 两处还标注了"同池仍输给《共证》则本线结构性不可赢"）；[12 篇 §7.2—§7.5](research/12-ending-system-design.md) 只定性说明四类主体各自贡献什么，全篇没有"验收"小节，所以数值账无处可查。`weighted_endings_test.go` 是白盒 fixture，不算可达性证据。
- **下一步从哪下手**：先重出基线再谈别的——按 [knowledge/08 §5](../knowledge/08-determinism-known-issues.md) 的重建口径（`SILO40_PARITY_DUMP` 用绝对路径、行为中性改动先 diff、有意改行为才重建受控基线，不保留两份都宣称有效的基准），用固定名覆盖并 `git add -f`，同步改 `references/known-issues.md` 的文件名＋SHA＋基准提交三处，然后才补 A1 的比对断言。权重分布验收另开一轨，别和基线混一个提交。
- **相关文件**：`references/parity-v8-three-silo.json`、`parity_harness_test.go`、`weighted_endings_test.go`、`ending_recap.go`。
- **设计文档**：[12 §7.2—§7.5](research/12-ending-system-design.md)（只有定性口径，无数值验收）、[knowledge/08 §5](../knowledge/08-determinism-known-issues.md)、[references/known-issues.md KI-3](../references/known-issues.md)。

### G7 外溢的两处承载缺口

- **卡在哪**：实体交接信道与逃出群体的"顺带携带"耦合未实现（再传递任务不随出发结算）；`Silo1State.Attention` 无法承载累积型暴露——它逐月被覆写（[world.go:431-433](../internal/service/world.go)：黑箱开则读黑箱后验，关则 `= silo.Rebellion`），本批已改由 1 号反谍轨道＋组织怀疑度承担。
- **下一步从哪下手**：读 [16 §6.5 分层与顺序](research/16-preparation-outcome-design.md)（Layer 3＝外溢模型主体：信道投递＋独立接收＋暴露结算）与 [KNOWN_GAPS §1.2](../KNOWN_GAPS.md)；实体携带若要落地，位置在出发结算（`escape_settlement.go`）而非投递侧。`Attention` 语义要么给它一个独立的累积字段（要升存档版本，与并行轨协调），要么在设计卷写死"不承载累积"，别留半个字段。
- **相关文件**：`spillover.go`、`escape_settlement.go`、`world.go`、`blackbox_channels.go`。
- **设计文档**：[16 §3.5 外溢三侧面／§6.4 结算步骤落点／§6.5 分层与顺序](research/16-preparation-outcome-design.md)、[ADR-0006 外溢是逃跑失败后的退路](../knowledge/adr/0006-spillover-as-fallback.md)。

### G8 存档链收尾（硬切断已裁决，欠的是死代码与防护）

- **卡在哪**：`CurrentSaveVersion = 17`（[models.go:86](../internal/model/models.go)），[save_upgrade.go](../internal/service/save_upgrade.go) 的升级链只到 v14→15，v15/v16 一律显式拒载。**这件事的裁决已经有了**——[ADR-0017](../knowledge/adr/0017-no-backward-compat-before-release.md) 与 [knowledge/07](../knowledge/07-save-compatibility.md) 开头都写明"正式上线前不承担向后兼容义务，硬切断不是义务的反面"，拒载提示也是中文可读的（[game_service.go:1018-1025](../internal/service/game_service.go)）。真正欠的只有两件：① v7–v14 那条逐级迁移链的链尾已被 v17 闸拒绝，knowledge/07 §2 自己写明"当前是死代码，可随时删除或简化"，但代码还留着且仍在测试里被逐级验证；② [knowledge/07 §3](../knowledge/07-save-compatibility.md) 要求"每步写自己的固定版本，不能直接跳到 CurrentSaveVersion 而绕过后续校验"，而下一次升版时很容易顺手顶——这条没有机器防护。
- **下一步从哪下手**：G8 排在最后、可与其他项并做。要么删掉 v7–v14 死链并同步改 knowledge/07 §2 与对应测试，要么留一句注释说明它只服务调试复现；另外给 `save_upgrade.go` 的目标常量加一条断言型测试（现有测试是否覆盖"越级顶替"要现场确认）。
- **相关文件**：`save_upgrade.go`、`models.go`、`game_service.go`、[knowledge/07](../knowledge/07-save-compatibility.md)。
- **设计文档**：[ADR-0017](../knowledge/adr/0017-no-backward-compat-before-release.md)、[knowledge/07 §2／§8](../knowledge/07-save-compatibility.md)。

### G9 时长窗口口径收尾（ADR 已落库，只剩分册叙述复核）

- **裁决状态**：**已定，不要重开**。[ADR-0022](../knowledge/adr/0022-no-duration-window-settle-on-terminal-event.md) 已于本轮落进 `knowledge/adr/` 并进 [README 索引](../knowledge/adr/README.md)——口径是"游戏不设时长窗口，终局事件发生即结算；96 月（Y8）不是标准窗口，也不以别的月数（含把'几十年'坐实成的总月数）顶替"。草案原取号 0018 与 main 已接受的 `0018-unified-actor` 冲突，已按 0022 顺延；落库前逐个对过草案引用的锚点，全部与现网代码一致（`silo1_destroyed_signal` = `timestampAtOrAfter(130, 1)`、N9 = `DueYear:130/DueMonth:1`、`pre_fall_choice` 代码 129/1 兜底 129/10、`charter_lock_day` 代码 127/1），草案里"测试循环上限是 96"那句已按现状改写为 `acceptanceMaxMonths = 1200`。机制侧**零改动**，本条不是代码任务。
- **还欠什么**：只剩分册叙述复核——`docs/` 下仍有 **16 份**分册以"96 个月窗口 / 标准窗口 / 窗口走完"作叙述前提（[06 卷 01](research/06-silo40-event-plan/01-time-window-and-game-calendar.md)、[18 号卷](research/18-time-permeation-design.md)、endings 的 [08](story/endings/08-cross-lines.md)/[09](story/endings/09-setting-self-check.md)/[10](story/endings/10-chain-foundation.md)/[11](story/endings/11-chain-common-trunk.md)/[14](story/endings/14-chain-time.md)/[22](story/endings/22-chain-cross-arbitration.md)/[25](story/endings/25-information-endgame.md)/[26](story/endings/26-rule-of-law-nodes.md)/[33](story/endings/33-time-nodes.md)/[35](story/endings/35-time-endgame.md)、good-endings 的 [00](story/good-endings/00-common.md)/[03](story/good-endings/03-time.md)，加 [silo40-endings.md](story/silo40-endings.md) 与 [silo40-good-endings.md](story/silo40-good-endings.md)、[34-time-event-spec.md:107](story/endings/34-time-event-spec.md)）；tag `archive/docs/duration-window-adr`（`7474279`，非 main 祖先）里有同一批的旧改写可作参考，但**落后 239 提交，只能逐卷重核，不可 cherry-pick**。
- **红线**：改的是**叙述口径**（把"窗口走完"写成"覆灭锚点到达"一类），**不得**因此改动固定时点仲裁、`acceptanceMaxMonths`、事件时间戳等任何实际数值与结算时序；也不得借本裁决移动锚点（锚点复核是 ADR-0022 里另立的待裁项）。
- **相关文件**：[knowledge/adr/](../knowledge/adr/)、[docs/story/endings/](story/endings/)、[docs/story/good-endings/](story/good-endings/)、[ending_acceptance_harness_test.go](../internal/service/ending_acceptance_harness_test.go)。
- **设计文档**：[ADR-0022](../knowledge/adr/0022-no-duration-window-settle-on-terminal-event.md)（裁决正文，已在 main）。

## 4. 未决裁决（照抄即可、不要重新讨论的部分）

1. **淡忘速率已定 0.005／月**。代码值在 [information.go:182](../internal/engine/information.go)（`ForgetRateMonthly: 0.005, // TODO(balance)`——**代码注释只有 `TODO(balance)`，依据不在代码里**），并由 [forgetting_economy_test.go:92](../internal/engine/forgetting_economy_test.go) 直接断言"配置值必须等于校准值 0.005"。真正依据两处：
   - **推导**：[17 §3 修复 A](research/17-information-economy-design.md)——0.005/月下一次充分吸收（≈0.6）约 60 月跌回分享地板 0.30；`INFORMATION` 门需 27 槽各连续 `PermeationMonths = 30` 月过地板，深填目标收敛为 `B₀ = 0.30 + 30r = 0.45`，维持需求为每事实每 30 月一次再流通，回到生涯 AP 预算内（初评曾取 0.01，回评后下调）。
   - **实测裁决**：[ADR-0021](../knowledge/adr/0021-forgetting-rate-adjudication.md)——两份 worktree 同指 main `c61fb25`、唯一差异就是那一行常量、固定种子跑五组验收：**0.005 → 47/47 全过；0.01 → 33/47**。0.01 的失败是信念经济熄火而非断言过严（共证部门成熟计数全停在 2 月够不到 `gate=3`，四条 playable 线落为 `TIME`；公议决定性场景不点火；人治线争仲裁从 `EXCLUSIONIST` 变 `AGENT_COMPROMISED`＝除名级）。裁决后重跑两份 dump 与基线 worktree 逐字节一致。
   - **改速率前必须重跑那张对照**：0.005 与深填锚、`PermeationMonths = 30`、`IndependenceRe = 0.5` 是同一组耦合参数，`TODO(balance)` 是有意保留、不是待补的疏忽。
2. **11 个 patch 不可用**。落选轨（`r = 0.01`）的产物**只有 patch 序列**，在**独立档案仓** `~/Silo40-Backup`（远端 `https://github.com/SamuelCheston/Silo40-backup.git`，main＝`d56b246`＝`origin/main`，工作区干净）：`local-archive/patches/adr-0021-forgetting-0.01-track/`（`0001`–`0011` ＋ 逐条对应源提交的 `README.md`）。**该仓没有任何 tag、也没有全源码快照**（`git tag -l` 为空；`09c5120` 已清掉项目文件只留敏感资料），别指望"从 tag 拣文件回滚"。序列基准提交是 `ffdecb7`（分叉点），落后现网 main 257 次提交；**11/11 对现网 main `git apply --check` 全部失败**——`0001` 撞已存在的 `internal/engine/forgetting_dispatch_test.go` 与 `ForgetRateMonthly` 上下文漂移，`0011` 依赖 `0005` 生成的 `knowledge/adr/0017-forgetting-live-on-real-path.md`（主仓实际文件名是本篇 `0021-forgetting-rate-adjudication.md`）。要复现对照只能以现网 main 为底逐条人工移植，每移植一条立即跑 ADR-0021 的五组验收，不复用该序列里的断言口径。
3. **档案指针在 [knowledge/adr/0021-forgetting-rate-adjudication.md](../knowledge/adr/0021-forgetting-rate-adjudication.md)**：裁决正文、base 提交、差分位置、重跑命令、patch 序列位置与失效原因、逐条拣选口径全在那一篇（另见档案仓内 `local-archive/patches/adr-0021-forgetting-0.01-track/README.md` 的逐条清单）。相关 ADR：[0009 情报会淡忘](../knowledge/adr/0009-intel-fading.md)、[0014 反制代价只按组织规模抬怀疑度](../knowledge/adr/0014-countermeasures-cost-suspicion-org-only.md)、[0020 上线前消耗品不承担即时重调义务](../knowledge/adr/0020-pre-release-consumables-no-retune-obligation.md)。
4. **新增待裁决（尚未定，不要替前一个人猜）**：① 黑箱／守夜／盲区三线是否进正式发布（G5）；② 反制要不要做独立面板（G4②）；③ 12 条中期事件的重复度是收紧冷却还是合并叙述（G2 跑完才有依据）。
5. **单局时长窗口：裁决已定且已入库，不要重开**。口径是"游戏不设时长窗口，终局事件发生即结算；96 月（Y8）不是标准窗口，也不得另发明总时长数字（含把'几十年'坐实成某个总月数）"。日历的**叙事尺度**确实是几十年（[ending_acceptance_harness_test.go:521-522](../internal/service/ending_acceptance_harness_test.go) 注释同口径），但"几十年"只是尺度描述、**不是一个窗口参数**，不得拿它当新的验收上限量月数。**承载它的 [ADR-0022](../knowledge/adr/0022-no-duration-window-settle-on-terminal-event.md) 已在 `knowledge/adr/` 并被 [README 索引](../knowledge/adr/README.md) 收录**（草案作出于 11-16、原取号 0018 与 `0018-unified-actor` 冲突，11-29 按 0022 顺延落库），别再去找 0019。代码侧早已按此落地并可核：`stewardshipTotalWindowMonths = 96` 常数**已删除**（全仓 grep 零命中），`acceptanceMaxMonths = 1200`（[ending_acceptance_harness_test.go:525](../internal/service/ending_acceptance_harness_test.go)）是纯防死循环护栏、注释已写明"不是游戏长度"。**唯一剩的是文档叙述复核**——16 份分册仍以"96 个月窗口/窗口走完"作前提，排期为 G9；那批旧改写停在 tag `archive/docs/duration-window-adr`（`7474279`，11-18，**非 main 祖先、落后 239 提交**），只可参考不可整批 cherry-pick。
6. **已经裁过、不要重开**：存档硬切断（[ADR-0017](../knowledge/adr/0017-no-backward-compat-before-release.md)）、《越岭》"逃出群体与原驻地后续关系"与"散逃者尾声"两项设计者裁决移除（[16 §3.2 裁决 3](research/16-preparation-outcome-design.md)）。

## 5. 恢复步骤

### 5.1 起前端

```bash
cd /home/lnb/Silo40
go version                    # go.mod 只有一行 `go 1.26.4`，没有 toolchain 行；本机 Go 低于它就先升工具链
go mod tidy && go build ./... # 自检
wails                         # 没装：go install github.com/wailsapp/wails/v2/cmd/wails@latest
npm --prefix frontend install # frontend/node_modules 未入库
wails dev                     # 热重载；`frontend:dev:serverUrl` 是 `auto`、vite.config.ts 未固定端口，实际地址以命令输出为准
wails build                   # 产物 build/bin/silo40（wails.json: outputfilename=silo40、build:tags=webkit2_41）
./start-playable.sh           # 或直接 ./build/bin/silo40
```

- `start-playable.sh` 只做三件事：挑二进制（`SILO40_BINARY` → `build/bin/silo40` → `./silo40`）、若同目录有 `events/` 则要求 `events/action_gates.json` 存在否则退出、`cd $SILO40_DATA_DIR`（默认 `.playable-data`）后 exec。它**强制 `SILO40_LLM_MODE=off`**、**默认把 debug 地址设成 `127.0.0.1:18092`**（可被环境变量覆盖）。它**不清端口、不加构建标签、不预置存档**。
- **debug HTTP 与 GUI 同进程、默认就开**：[app.go:143](../app.go) 无条件 `api.NewDebugHTTPServer(os.Getenv("SILO40_DEBUG_HTTP_ADDR"), a)`，未设地址时走 [debug_http.go:18](../internal/api/debug_http.go) 的 `defaultDebugHTTPAddr = "127.0.0.1:18080"`。**无认证、CORS 为 `*`，别绑公共地址**。完整路由表见 [knowledge/05 §4](../knowledge/05-build-run-debug.md)（`/debug/game/create|pass-time|action|state|ending|events|profession-actions`、`/debug/game/llm/*`、`/debug/agent/*`、`/debug/silo1/blackbox`）。
- **要开局就把黑箱打开**，只能走 `POST /debug/game/create` 带 `"silo1_black_box": true`——建档请求字段（`models.go:1635`，默认 false），**前端源码里 grep 不到这个字段**，GUI 做不到。守夜／盲区同理。这是 G5 的核心缺口。
- Linux 桌面若出现呈现卡顿／白屏，先看 [08-linux-frontend-rendering-perf.md §5](research/08-linux-frontend-rendering-perf.md)：那里明确标注**唯一未验证项**——需要作者在自己桌面上 A/B 确认，可试的变量是 `WEBKIT_DISABLE_DMABUF_RENDERER=1`，X11/XWayland 会话可试 `GDK_BACKEND=wayland`。**这份交班文档没有本机实测过的配方，别照抄任何"一定生效"的环境变量组合**。

### 5.2 跑一次完整对局

- **真前端手动玩**：`./start-playable.sh`，操作路径按 [PLAYTEST.md](../PLAYTEST.md) 的「启动与开局」一节。
- **无头跑通结局线（最快，推荐先用它确认环境是好的）**：

  ```bash
  go test ./internal/service -count=1 -timeout 20m -v \
    -run 'TestInformationEndingPlayableFromNewGame|TestRebellionLinePlayableFromNewGame'
  ```

  `TestRebellionLinePlayableFromNewGame` 在 `escape_chain_test.go:628`（**仓里没有 `TestEscapeEndingPlayableFromNewGame` 这个名字**）。日志会打结算月与结局类型，月数随种子变，别把某个固定月数当基准。
- **无头批量对局**：先起一个带 debug 的 GUI，再 `go run ./cmd/sim -addr http://127.0.0.1:18080 -games 20 -seed 7 -months 200 -profession IT`。cmd/sim 只有这五个 flag，**没有 `-seeds` 区间也没有 `-json` 落盘参数**，结果只打 stdout；`-seed S` 时逐局用 S+i。
- **操作员模式（外部 AI agent 玩）**：`go run ./cmd/agenthost -addr 127.0.0.1:18080 -db /tmp/silo40-agenthost.db`——**只有 `-addr` 与 `-db` 两个 flag**（没有 `-script`/`-seed`/`-months`）。开局与推进走 `POST /debug/agent/start`（字段 `seed/agent_name/profession/include_silo1/neighbor/timeout_ms`）→ 循环 `step`＋`choose` → `GET /debug/agent/export?format=jsonl`。详见 [knowledge/05 §6](../knowledge/05-build-run-debug.md)。
- `cmd/debug` 是个固定种子的一次性引擎转储（`CreateInitialSilo` 后打印派系列表），**不是可跑整局的 CLI**，别指望它。
- 三条原型（`bedrock`／`famine`／`rift`）从建档就分叉，开局差异见 [19 号卷](research/19-opening-variability-design.md)。
- **门控验收（默认全 SKIP，必须显式开闸）**：`SILO40_STEWARD_ACCEPTANCE=1 go test ./internal/service -count=1 -timeout 20m -run 'TestStewardshipAcceptanceA[2-9]' -v`。开闸后 A2 有两个测试、A8 现在是红的（见 G1）；A1 根本没有实现。

### 5.3 看验收 dump

四个 dump 环境变量各自对应一个**名字带 `Dump` 的测试**（不是 `...Acceptance`／`...Harness` 那种命名），路径**必须给绝对路径**（测试工作目录是 `internal/service`，不是仓库根），未设变量即 `t.Skip`：

| 环境变量 | 实际测试函数 | 位置 |
| --- | --- | --- |
| `SILO40_ENDING_ACCEPTANCE_DUMP` | `TestEndingAcceptanceDump` | `ending_acceptance_harness_test.go:859` |
| `SILO40_INFO_ECON_DUMP` | `TestInfoEconomyDump` | `info_economy_harness_test.go:303` |
| `SILO40_ESCAPE_ACCEPTANCE_DUMP` | `TestEscapeAcceptanceDump` | `escape_acceptance_harness_test.go:862` |
| `SILO40_PARITY_DUMP` | `TestParityHarnessDump` | `parity_harness_test.go:70`（**只导出、不与基线比对**） |

```bash
cd /home/lnb/Silo40 && mkdir -p /tmp/silo40-dump
SILO40_ENDING_ACCEPTANCE_DUMP=/tmp/silo40-dump/ending-acceptance.json \
SILO40_INFO_ECON_DUMP=/tmp/silo40-dump/info-econ.json \
SILO40_ESCAPE_ACCEPTANCE_DUMP=/tmp/silo40-dump/escape.json \
go test ./internal/service -count=1 -timeout 30m -v \
  -run 'TestEndingAcceptanceDump|TestInfoEconomyDump|TestEscapeAcceptanceDump' \
  > /tmp/silo40-dump/run.log 2>&1; echo "EXIT=$?"
```

传路径**只靠环境变量**，这些测试里没有 `-args` 自定义 flag。

- 结局 dump 是三条线（ruleoflaw／personalrule／contention，seed 2401）：触发器、结算月、排除集、最终权重、约章锁定月、W 谷底；`ruleoflaw` 那条带**显式断言**必须结算为 `RULE_OF_LAW`，缺环会直接变红而不是静默退回 `EXCLUSIONIST`。
- 信息经济 dump 看九部门信念之和与成熟计数（`B < QualRumor` 不累计成熟），口径见 [17 §8.2](research/17-information-economy-design.md)。
- 越岭 dump 是 2 条核心记录（escapefull／escapesparse，seed 2401）＋ 27 个种子的 full/sparse 成对扫掠，共 56 条。**没有"13 条 AC"也没有 `-args -e7` 这个开关**——旧文档若这么写，是错的。
- 读法见 [18 §2 与 §9 dump 字段表](research/18-time-permeation-design.md)、[16 §3.2／§3.5](research/16-preparation-outcome-design.md)、[22 §8](research/22-silo1-stewardship-design.md)。
- `[Countermeasure]` 前缀日志行是反制观测账（首触发月、`-1`＝全程未触发）。**注意 bedrock 档那份观测账只 `t.Logf` 不断言**（见 §6.2），别把它当绿灯。反制 25~85 月窗口、A8 的偏离份额都要在这里读数。

### 5.4 常见的包级超时坑

- `internal/service` 实测 **540.668s**（`go test ./... -timeout 40m` 汇总，engine 1.587s、api 0.286s、llm 0.415s 可忽略），`go test ./...` 默认 **10 分钟/包**——余量只剩一分钟，机器上有别的负载就会 `panic: test timed out` 把整包判红。跑全量**永远带 `-timeout 20m` 以上**。
- CI 裸 `go test ./...`（无 `-timeout`、无门控环境变量）本身就是隐患，顺手在 G1 里修。
- 全仓**零 `t.Parallel`、零 `testing.Short()`**，没法靠并行摊薄，也没法 `-short` 跳过长局。单跑请用 `-run` 收窄到函数名，别整包跑。
- 长循环常量记着，估时间用得上：`agent_game_test.go:142`（`maxMonths = 1500`）、`internal/engine/forgetting_economy_test.go:76`（240 月循环）、`two_silo_sim_test.go:69`（200 月）、`info_economy_harness_test.go:185`（120 月 × 三策略）。门控套件开闸实测：A2 两个测试 2.8s／3.4s、A3 2.6s、A4 3.4s、A5 0.9s、A6 0.4s、A7 2.8s、A8 1.8s、A9 2.1s，整组 20.3s——便宜，没有"因为慢所以不进 CI"的借口。
- 加 `-count=1`，否则缓存绿的会骗你。
- 管道别在 `go test ... | tail` 之后判断成败——退出码会被管道吞掉，本项目曾因此把"其实失败"的对照当成通过并误删 worktree。要么先落盘再看码，要么用 `set -o pipefail`。

## 6. 已知会骗人的地方

### 6.1 文档里的旧结论

| 位置 | 说了什么 | 实情 |
| --- | --- | --- |
| [roadmap.md](roadmap.md) 旧「开局可变性剩余」 | 「原型 × 结局线矩阵仍红（10 组），由 `retune/*` 两分支并行重调」 | 已清账（[25 §12](research/25-v16-test-debt.md)），`retune/*` 分支已删，末端只在 tag `archive/feat/ov-matrix-retune`（`5aae3d8`）。剩余真问题是 G3 |
| [roadmap.md](roadmap.md) 旧黑箱段 | 「门控验收 A2–A9 全绿」 | A8 红（G1，本轮开闸实测），A1 无实现 |
| [roadmap.md](roadmap.md) 旧反制段 | 四档提交写作 `d5108d5` | 真哈希 `d5108d7`（另注：本轮重写 roadmap 时把这些状态段一并收掉） |
| [roadmap.md](roadmap.md) 旧黑箱段 | 「运行时开关（默认关，仅 `SILO40_*` 环境变量显式打开）」 | 黑箱／守夜／盲区**没有环境变量入口**，只有建档请求字段 `silo1_black_box`，非测试代码里 `os.Getenv` 只覆盖 LLM／debug HTTP／headless |
| [KNOWN_GAPS.md](../KNOWN_GAPS.md) §1.2 | 「剩余反制档（T1-3／T2-4／T3-1b／T3-2）见 roadmap」 | 四档已于 11-18／11-25 全落 main；该文件整体停在 11-20，§1 的结局线盘点仍把外溢写成"未做"（投递侧已落 `e99865f`） |
| [20 §4.3.2 状态行](research/20-world-countermeasures-design.md) | 「本节待做（T3-1b／T2-2／T2-4 未落）」 | 三档均已落地（`d5108d7`、`spillover.go`、`top_stance.go`），只有 §9 的产品缺口条目仍成立 |
| [knowledge/08 §5](../knowledge/08-determinism-known-issues.md) | 基线 SHA 写作 `c63e0a57b9e3…` | 与实际文件不符（SHA 漂移，基线内容已变过）。现行 `references/parity-v8-three-silo.json` 实测 SHA256 为 `f23f3ab2014924…`，最后入库 `b4e8fcf`（11-16），与 [references/known-issues.md](../references/known-issues.md) KI-3 一致；基线本身已过期到 11-16（G6） |
| [docs/features.md](features.md) | 最后更新 11-16 | 不含 12 中期事件、反制四档后的门控与黑箱三线，读它当现状会漏一大截 |
| [README.md](../README.md) 配置表／[PLAYTEST.md](../PLAYTEST.md) | 只列 LLM 与渲染相关变量、九条已知限制 | 没有反制、黑箱、外溢的任何体验路径与开关说明 |
| [weighted_endings_test.go:25-28](../internal/service/weighted_endings_test.go) 注释 | 按 `0.30 + 30·0.01 = 0.60` 推导 `permeationSeedB = 0.8` | 用的是淡忘 **0.01** 的旧口径；ADR-0021 已裁 0.005（同窗口推算是 0.45）。数值留有余量所以不影响绿灯，但**别拿这句注释当 0.01 的依据** |
| 档案仓 `~/Silo40-Backup` | 容易被当成"有 0.01 全量快照可回滚" | 该仓只有敏感资料与 patch 存档，**零 tag、零全源码快照**；0.01 轨的全部痕迹就是那 11 个不可整打的 patch（见 §4 第 2 条） |
| 本仓 stash | — | **已清账（2026-11-29）**：4 条逐条打开判定后全部 `git stash drop`，完整导出（含 `git stash show -p` 不含的 untracked 部分）入备份仓 `local-archive/patches/stash-triage-2026-11-29/`（`e5f562e`），附逐条结论清单。判定依据：4 条对现网 main 正反向 `git apply --check` **都失败**（main 领先 239 提交），只能逐行核对，故一律先导出处置而非直丢。要点：① `stash@{0}` ≡ `stash@{1}`（内容逐字节相同，仅 stash 对象不同）——9 文件 73+/73− 的"96 个月→几十年"文档改写，main **未采纳**，是 G9 唯一可复用的线索；② `stash@{2}`（11-15 越界留痕）所记 `IsFinishing` 终局请求机制已随 `2fac67e` 删除、现网全仓零命中，`finish-window` 标记也已被后续提交清掉，只剩一份 `Status:[OPEN]` 调试笔记作入侵留档（原证据 `/tmp/ov-intrusion-2026-11-15.patch` 早已不存在，本导出是唯一留存）；③ `stash@{3}` 实质内容**已在 HEAD**（`weighted_endings.go:70/76/113` 的 TODO(balance) 注释与取值形态均可检出），余下只是 gofmt 对齐漂移——注意这是**全仓 42 文件**的既有状态、门禁里没有 gofmt 检查项，不是该 stash 独有的欠账。**不要再 pop，也不要整段 apply 那些 patch** |

### 6.2 弱断言（绿了不等于对）

- **A2–A9 在 CI 里全 SKIP**（不设 `SILO40_STEWARD_ACCEPTANCE`），A1 无实现，[parity_harness_test.go](../internal/service/parity_harness_test.go) 只 dump 不比对——"基线绿""验收全绿"这两句话目前没有机器证据。
- **bedrock 反制观测账只 `t.Logf`**（`-1` 也算通过），只有 rift 档是 `t.Fatal`（[archetype_rift_test.go:1053-1058](../internal/service/archetype_rift_test.go)）——反制触发分布看着有数，实际不可证伪。
- **扫种子"命中一个就够"**：[trait_silent_probe_matrix_test.go:148-153](../internal/service/trait_silent_probe_matrix_test.go) 在种子循环里首个满足窗口即 `return`（全窗口零命中才 `t.Fatal`），[negotiation_chain_test.go:341-348](../internal/service/negotiation_chain_test.go) 是 `seed 1..200 && foundSeed == 0` 命中即停。它排除"结构性不可能"，不代表"正常打法可达"。注意 `runPlayableArchetypeMatrix`（[archetype_opening_test.go:82-89](../internal/service/archetype_opening_test.go)）是三个原型子测试**各自必须通过**，不是这套命中即停逻辑，别混为一谈。
- **`weightedEndingFixture`（[weighted_endings_test.go:14-22](../internal/service/weighted_endings_test.go)）手搓 `model.Silo`／`Agent`，再由 `station.EscapedGroup = ...` 与直注 `prof.Beliefs`（`:107-121`）补上资格**——它证的是加权算式，不是真实路线可达。
- **荒年《共证》可达性逐字复刻无声探查矩阵路线**（[archetype_famine_test.go:533-537](../internal/service/archetype_famine_test.go)，seed 2404）——是重复证据，不是原型独立可达。
- **反制九测全白盒**：`setBelief(..., 0.45)` 直设＋直调 `runCountermeasureMonth`＋断精确数值（[countermeasures_remaining_test.go:242-262/454-470](../internal/service/countermeasures_remaining_test.go)），不证路线可达。见 G4 ④。
- **真空通过型 skip**：[agent_game_test.go:219/312/369](../internal/service/agent_game_test.go)（"no decision point"）、[gather_belief_test.go:91](../internal/engine/gather_belief_test.go)（"seed produced no failures"，注意在 `internal/engine` 不在 `service`）。
- **12 个中期事件零测试引用**（按 id grep 全仓无命中），G2。
- **[25 §12 与 20 §7.3 明写"记实测月、不做漂移断言"](research/25-v16-test-debt.md)** 的三条结算月对照——读日志时别把它当成断言。

### 6.3 只写不读／没有消费方的机制

- **`World.WorldPacing` 五速率**：初始化写、存档 round-trip、快照含它，但结算从不读（[knowledge/08 §6](../knowledge/08-determinism-known-issues.md)）——看着像"危机节奏可调"，实际是空字段。
- **`engine.RelationCooling()`**：零调用方（读路径是 `engine/mechanics.go:679` 的 `relation_cooldown` ctx 指标）；`ContactUnderWatch()` 有调用（[game_service.go:2737](../internal/service/game_service.go)），别搞混。
- **`Silo1State.Attention`**：读了（`escape_settlement.go:217`、`escape_outside.go:94/137`），但逐月被覆写（`world.go:431-433`），承载不了设计期望的累积暴露——G7。
- **约章条款级 `version`**：[models.go:172](../internal/model/models.go) `ProtocolClause.Version` 在 `engine`／`service` 非测试代码里零读取（只有文件级 `file.Version` 参与校验与聚合，[protocol.go:64/114-115](../internal/engine/protocol.go)）——[order.json](../events/protocol/order.json) 每条都写了 `version`，目前纯是数据，不参与判定。
- **`LoadProtocolFile` 不做未知键校验**：[protocol.go:54-60](../internal/engine/protocol.go) 用裸 `json.Unmarshal`，而 `action_gates.json`（[action_gates.go:91](../internal/service/action_gates.go)）、`relics.json`（[relic_catalog.go:148](../internal/service/relic_catalog.go)）、`fragments.json`（[fragment_library.go:91](../internal/service/fragment_library.go)）都调 `DisallowUnknownFields`。往约章文件里加错字段不会报错，会被静默丢弃。
- **黑箱／守夜／盲区三线整体**：代码合进了 main，但生产默认关、玩家侧零接入——在正常 GUI 对局里等于"只写不读"。G5。
