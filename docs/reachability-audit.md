# Silo40 内容可达性审计（2fd8cae）

> 审计对象：`/home/lnb/Silo40`，基线 `origin/main` **2fd8cae**。
> 本文只记录“实测碰不到”的客观事实与成因，不含修改建议；未改动任何机制代码。
> 审计期间 `origin/main` 连续前进：`f6d2c5c` 与 `1f7ea23` 上同一矩阵逐项结果一致；`10810f0` 把重置执行改为“失手事实门”；`2fd8cae` 修了普查 click-all 策略（TargetType 映射、Executed 检查、每卡每月一次）并把重置反制改为累计两次分享。本文数据全部来自 `2fd8cae`。

## 0. 审计口径

| 项 | 值 |
|---|---|
| 对局矩阵 | 5 个种子（2300–2304）× 7 条路线 × 2 个口径 = 70 局 |
| 路线 | compliant-0.30 / status-quo-0.60 / defiant-0.85 / natural / bedrock / rift / famine |
| 单局上限 | 96 个月（跨月动作跨出的月份也计入） |
| 主角 | 固定 IT；只有 `IT_COVER_UP`、`IT_SURVEILLANCE` 两个职务动作 |
| zero-input（零输入） | 完全不点动作卡，只按月推进 |
| normal（正常玩家） | 复用普查修复后的 click-all：每张卡每月只点一次，按 `clickCardPriority` 排序，点到 AP 用尽（含跨月动作），再推进一月 |
| 记录点 | 内容事件在任一堡触发即计“局”；玩家堡（Silo 1）单独记 player 次 |
| 动作卡口径 | `offered`=出现在下发列表；`enabled`=Enabled 且 Visibility=available；`clicked`=实际执行 |

要点：zero-input 35 局、normal 35 局。zero-input 的收束月份为 76–97 月；normal 为 90 月 1 局 / 97 月 34 局。两种口径的大多数局都停在 96 月上限仍未结算，因此“未触发”必须扣除“没有发生到那一天”的截断因素。

## 1. 终局结果

| 结局 | zero-input | normal |
|---|---|---|
| INFORMATION《共证》 | 0 | 0 |
| REBELLION《越岭》 | 0 | 0 |
| RULE_OF_LAW《公议》 | 0 | 0 |
| TIME《无人裁决》 | 0 | 0 |
| PERSONAL_RULE《人治》 | 0 | 0 |
| EXCLUSIONIST《深闭》 | 0 | 0 |
| RESET《遗忘》 | 0 | 0 |
| FRACTURE《断层》 | 3 | 1 |
| DEATH《寂堡》 | 0 | 0 |
| AGENT_COMPROMISED《除名》 | 0 | 0 |
| （到 96 月上限仍未结算） | 32 | 34 |

本次矩阵只结算出 FRACTURE 一种：zero-input 3 局（defiant 路线），normal 1 局（defiant seed 2303，第 90 月）；其余 66 局到 96 月上限仍未结算。RESET 在两种口径下都为 0（见根因 G）。

## 2. 内容事件总览

- 内容事件定义总数：**212**
- 两种口径都触发：**52**
- 只有 zero-input 触发：**0**
- 只有 normal 触发：**57**
- 两种口径都未触发：**103**

“只有 normal 触发”的 57 条不等于不可达：它们都在 zero-input 结束（97 月）之前就能触发，但依赖玩家动作卡，zero-input 不点卡因此为 0。

“两种口径都未触发”的 103 条按根因分成 8 组。分组只描述本次矩阵与本次策略下的成因，不代表换职业或更长窗口后仍不可达（见第 8 节）。

## 3. 两种口径均未触发（103 条）

### A · 撤离主线（路线勘察 → 开窗 → 出发 → 先遣）（30 条）


**为什么碰不到**：入口卡 `ROUTE_SURVEY_OFFER` 的 gate 要求 `stage≥first_signal`、`Mechanical 关系≥0.20`，且 `special:departure_willingness` 已点亮；本矩阵中 `departure_willingness` 每局都会点亮，但机械关系始终没有越线，这张卡**从未下发**。即使入口打开，`route_survey_step` 还要求 `MECHANICAL_OVERHAUL / MECHANICAL_PIPE_TAP / MINES_DEEP_EXCAVATION / MINES_TUNNEL_NETWORK` 之一，而主角固定 IT，只有 `IT_COVER_UP / IT_SURVEILLANCE`，该前置在 IT 口径下不存在。六张 `ESCAPE_*_PLAN` 与六张 `ESCAPE_*_PREP` 中，只有 `ESCAPE_PREP_SUIT_WAREHOUSE`（只要求 departure_willingness）能下发并执行；其余十一张各自要求对应部门关系 ≥0.25，本矩阵没有任何一张越线（连 Mayor 线的 `ESCAPE_PLAN_ORDER` 也未出现），所以撤离准备整段没有下发。`advance_party_dispatch` 与下游回报同理。


| 文件 | 内容（事件键） | zero 局/次 | normal 局/次 |
|---|---|---|---|
| `advance_party_report.js` | 先遣回报<br>`crisis:advance_party_report` | 0/0 | 0/0 |
| `advance_party_dispatch.js` | 先遣出发<br>`player_actions:advance_party_dispatch` | 0/0 | 0/0 |
| `escape_departure_launch.js` | 出发<br>`player_actions:escape_departure_launch` | 0/0 | 0/0 |
| `escape_negotiation_guarantee.js` | 磋商：给出可信的保障<br>`player_actions:escape_negotiation_guarantee` | 0/0 | 0/0 |
| `escape_plan_agricultural.js` | 预案对接：农业<br>`player_actions:escape_plan_agricultural` | 0/0 | 0/0 |
| `escape_plan_mechanical.js` | 预案对接：机械<br>`player_actions:escape_plan_mechanical` | 0/0 | 0/0 |
| `escape_plan_medical.js` | 预案对接：医疗<br>`player_actions:escape_plan_medical` | 0/0 | 0/0 |
| `escape_plan_mines.js` | 预案对接：矿业<br>`player_actions:escape_plan_mines` | 0/0 | 0/0 |
| `escape_plan_order.js` | 预案对接：秩序<br>`player_actions:escape_plan_order` | 0/0 | 0/0 |
| `escape_plan_supply.js` | 预案对接：补给<br>`player_actions:escape_plan_supply` | 0/0 | 0/0 |
| `escape_prep_care.js` | 照护准备<br>`player_actions:escape_prep_care` | 0/0 | 0/0 |
| `escape_prep_production.js` | 生产起点<br>`player_actions:escape_prep_production` | 0/0 | 0/0 |
| `escape_prep_suit_repair.js` | 暗中修复防护服<br>`player_actions:escape_prep_suit_repair` | 0/0 | 0/0 |
| `escape_prep_transfer_materials.js` | 划拨：封存装备材料<br>`player_actions:escape_prep_transfer_materials` | 0/0 | 0/0 |
| `escape_prep_transfer_supplies.js` | 划拨：封存便携补给<br>`player_actions:escape_prep_transfer_supplies` | 0/0 | 0/0 |
| `escape_reception_stocking.js` | 接应点囤备<br>`player_actions:escape_reception_stocking` | 0/0 | 0/0 |
| `escape_window_orderly.js` | 有序占用撤离通道<br>`player_actions:escape_window_orderly` | 0/0 | 0/0 |
| `escape_window_riot.js` | 全面暴乱<br>`player_actions:escape_window_riot` | 0/0 | 0/0 |
| `route_survey_offer.js` | 接触：机械侧的路线勘察<br>`player_actions:route_survey_offer` | 0/0 | 0/0 |
| `route_survey_accept.js` | 接受：开始勘察路线<br>`player_actions:route_survey_accept` | 0/0 | 0/0 |
| `route_survey_decline.js` | 拒绝：现在还不是时候<br>`player_actions:route_survey_decline` | 0/0 | 0/0 |
| `route_survey_defer.js` | 暂缓：先把别的事做完<br>`player_actions:route_survey_defer` | 0/0 | 0/0 |
| `route_survey_reaccept.js` | 再接受：挑更险的时辰重新丈量<br>`player_actions:route_survey_reaccept` | 0/0 | 0/0 |
| `escape_window_open.js` | 开窗<br>`special:escape_window_open` | 0/0 | 0/0 |
| `escape_window_orderly_yield.js` | 轮班表的利息<br>`special:escape_window_orderly_yield` | 0/0 | 0/0 |
| `escape_window_riot_bill.js` | 账单的第二期<br>`special:escape_window_riot_bill` | 0/0 | 0/0 |
| `route_accept_cost_due.js` | 路线的账<br>`special:route_accept_cost_due` | 0/0 | 0/0 |
| `route_confirmed.js` | 路线成形<br>`special:route_confirmed` | 0/0 | 0/0 |
| `route_second_window.js` | 第二扇窗<br>`special:route_second_window` | 0/0 | 0/0 |
| `route_survey_step.js` | 勘察：丈量大山的心脏<br>`special:route_survey_step` | 0/0 | 0/0 |

### B · 约章分支（策略固定选“拒绝”，接受支从未走到）（21 条）


**为什么碰不到**：`CHARTER_CONTACT_ACCEPT` 与 `CHARTER_CONTACT_DEFER` 都是可点的（各下发 35 次、可点 35 次），但本次 active 策略在同组里始终选了 `CHARTER_CONTACT_DECLINE`（拒绝支已触发并进入 `charter_decline_reroute`）。因此“接受 → 起草会 → 锁定日”整条线没有上游：`charter_draft_convened`、`charter_draft_step`、`charter_supporter_accused`、`charter_accept_momentum`、`charter_lock_day` 全为 0。`charter_defer_knock` 与 `charter_second_*` 依赖暂缓支，同样为 0。`charter_window_expiry` 是“约章窗口开着却没人推进”的超时支，窗口本身未打开。`clause_copies_circulate` / `copies_stall_at_one_floor` 另需 `charter_draft_step≥20` 且 `share_info≥40`；本次分享每局约 10 次，<40。`procedural_wall`、`wall_*`、`accusation_stand_with_drafters`、`review_accept_extra_step` 都是这条线的下游。


| 文件 | 内容（事件键） | zero 局/次 | normal 局/次 |
|---|---|---|---|
| `charter_contact_accept.js` | 接受：把断点交给程序<br>`player_actions:charter_contact_accept` | 0/0 | 0/0 |
| `charter_contact_defer.js` | 暂缓：先不回应<br>`player_actions:charter_contact_defer` | 0/0 | 0/0 |
| `charter_second_accept.js` | 再接受：把起草会重新点起来<br>`player_actions:charter_second_accept` | 0/0 | 0/0 |
| `charter_second_decline.js` | 再拒绝：这一次把门带上<br>`player_actions:charter_second_decline` | 0/0 | 0/0 |
| `accusation_stand_with_drafters.js` | 留在起草桌旁<br>`player_actions:accusation_stand_with_drafters` | 0/0 | 0/0 |
| `wall_resubmit_with_note.js` | 附说明重递<br>`player_actions:wall_resubmit_with_note` | 0/0 | 0/0 |
| `review_accept_extra_step.js` | 把复核手续走完<br>`player_actions:review_accept_extra_step` | 0/0 | 0/0 |
| `charter_accept_momentum.js` | 起草会的账<br>`special:charter_accept_momentum` | 0/0 | 0/0 |
| `charter_defer_knock.js` | 第二次敲门<br>`special:charter_defer_knock` | 0/0 | 0/0 |
| `charter_draft_convened.js` | 起草会议召开<br>`special:charter_draft_convened` | 0/0 | 0/0 |
| `charter_draft_step.js` | 起草步骤：供证不代笔<br>`special:charter_draft_step` | 0/0 | 0/0 |
| `charter_lock_day.js` | 锁定日<br>`special:charter_lock_day` | 0/0 | 0/0 |
| `charter_supporter_accused.js` | 指控支持者<br>`special:charter_supporter_accused` | 0/0 | 0/0 |
| `charter_window_expiry.js` | 约章动能流失<br>`crisis:charter_window_expiry` | 0/0 | 0/0 |
| `clause_copies_circulate.js` | 条款抄本<br>`special:clause_copies_circulate` | 0/0 | 0/0 |
| `copies_stall_at_one_floor.js` | 抄本停在某一层<br>`special:copies_stall_at_one_floor` | 0/0 | 0/0 |
| `procedural_wall.js` | 程序派的墙<br>`special:procedural_wall` | 0/0 | 0/0 |
| `wall_gets_a_second_review.js` | 墙又退回一页<br>`special:wall_gets_a_second_review` | 0/0 | 0/0 |
| `wall_locks_from_inside.js` | 门从里面闩死了<br>`special:wall_locks_from_inside` | 0/0 | 0/0 |
| `accusation_reaches_the_table.js` | 收走的是草稿<br>`special:accusation_reaches_the_table` | 0/0 | 0/0 |
| `accusation_widens.js` | 名单继续变长<br>`special:accusation_widens` | 0/0 | 0/0 |

### C · 市长 / 继承 / 谈判 / 灾前处置（分叉未选或前置未成立）（14 条）


**为什么碰不到**：这一组不是单一门槛，逐项状态见下表。`LEGITIMACY_SURVEY`、`MAYOR_ALLY_ACCEPT`、`SUCCESSION_PURE_RULE`、`SUCCESSION_SEED_PROCEDURE` 在本次矩阵中**从未下发**（各自依赖的市长线事实没有先成立）；`NEGOTIATION_OFFER_TERMS`（可点 2178 次）与 `NEGOTIATION_TAKEOVER`（可点 10 次）可点但未被选中，策略走了 `NEGOTIATION_HANDS_OFF`；`PRE_FALL_LOYALTY_MOBILIZATION`、`PRE_FALL_OPEN_INQUIRY` 可点 35 次但未被选中，策略走了 `PRE_FALL_TOTAL_RIOT`。市长危机/公开担当/警察转向/盟友价码/绕过漂移都是市长结盟支的下游，结盟未发生因此为 0。


| 文件 | 内容（事件键） | zero 局/次 | normal 局/次 |
|---|---|---|---|
| `legitimacy_survey.js` | 接触：调查居民实际信任谁<br>`player_actions:legitimacy_survey` | 0/0 | 0/0 |
| `mayor_ally_accept.js` | 接受：把他当部分盟友<br>`player_actions:mayor_ally_accept` | 0/0 | 0/0 |
| `mayor_ally_bypass.js` | 绕过：他不知道真相，所以不可用<br>`player_actions:mayor_ally_bypass` | 0/0 | 0/0 |
| `negotiation_offer_terms.js` | 谈判：把条款摆上桌面<br>`player_actions:negotiation_offer_terms` | 0/0 | 0/0 |
| `negotiation_takeover.js` | 抉择：接管市长职位<br>`player_actions:negotiation_takeover` | 0/0 | 0/0 |
| `pre_fall_loyalty_mobilization.js` | 以全面忠诚动员换取秩序<br>`player_actions:pre_fall_loyalty_mobilization` | 0/0 | 0/0 |
| `pre_fall_open_inquiry.js` | 维持最低秩序，公开质询照常<br>`player_actions:pre_fall_open_inquiry` | 0/0 | 0/0 |
| `succession_pure_rule.js` | 继承抉择：接受纯粹人治<br>`player_actions:succession_pure_rule` | 0/0 | 0/0 |
| `succession_seed_procedure.js` | 继承抉择：埋程序种子<br>`player_actions:succession_seed_procedure` | 0/0 | 0/0 |
| `mayor_ally_price.js` | 盟友的价码<br>`special:mayor_ally_price` | 0/0 | 0/0 |
| `mayor_bypass_drift.js` | 无人承接的秩序<br>`special:mayor_bypass_drift` | 0/0 | 0/0 |
| `mayor_crisis_stage.js` | 危机给了市长舞台<br>`special:mayor_crisis_stage` | 0/0 | 0/0 |
| `mayor_public_stand.js` | 公开担当时刻<br>`special:mayor_public_stand` | 0/0 | 0/0 |
| `police_obedience_shift.js` | 警察转向<br>`special:police_obedience_shift` | 0/0 | 0/0 |

### D · 公共事实链路（发布门槛 0.90 未达）（9 条）


**为什么碰不到**：修正策略后 `VERIFY_EVIDENCE`（门槛 B≥0.85）已可点并每局执行，但 `PUBLISH_EVIDENCE` 要求 **B≥0.90** 且已核验，35 局里主角对 `Judicial_1/2` 的信念停在 0.85–0.89 之间，因此该卡下发 6826 次、**可点 0 次**。发布没有发生，`public_evidence` 始终 <3，`public_fact_cross_dept` 的 canTrigger（`public_evidence≥3` 且 `Q>0`）一直不成立；引用、守夜、复核节点都是它的下游。`verification_receipt` 与 `receipt_comes_unsigned` 另有一条独立门槛：`action_share_info` 累计 ≥30 次；本次每局约 10 次，未达。


| 文件 | 内容（事件键） | zero 局/次 | normal 局/次 |
|---|---|---|---|
| `publish_evidence.js` | 公开发布证据<br>`player_actions:publish_evidence` | 0/0 | 0/0 |
| `public_fact_cross_dept.js` | 公共事实跨部门<br>`special:public_fact_cross_dept` | 0/0 | 0/0 |
| `fact_cited_absent.js` | 不在场的引用<br>`special:fact_cited_absent` | 0/0 | 0/0 |
| `citation_goes_unattributed.js` | 引用没有出处<br>`special:citation_goes_unattributed` | 0/0 | 0/0 |
| `citation_goes_unanswered.js` | 出处彻底烂掉<br>`special:citation_goes_unanswered` | 0/0 | 0/0 |
| `citation_trace_source.js` | 翻到那一页<br>`player_actions:citation_trace_source` | 0/0 | 0/0 |
| `info_vigil_eve.js` | 守夜<br>`special:info_vigil_eve` | 0/0 | 0/0 |
| `verification_receipt.js` | 核验回执<br>`special:verification_receipt` | 0/0 | 0/0 |
| `receipt_comes_unsigned.js` | 没有署名的回执<br>`special:receipt_comes_unsigned` | 0/0 | 0/0 |

### E · 身份痕迹 / 档案复查余波（13 条）


**为什么碰不到**：`identity_trace_accumulates` 的触发只认 `STATION_INFILTRATE / STATION_DECEIVE / SILO1_DECEIVE` 三个完成键。`STATION_INFILTRATE` 要求 Mechanical≥0.20，`STATION_DECEIVE / SILO1_DECEIVE` 要求 `propaganda_level≥1`；本矩阵三项都为 0，所以身份痕迹从未累积。`archive_review_opened`（需痕迹≥5）、`desk_temporarily_handed_over`（需痕迹≥6 且档案复查已绑定）、`home_checked_while_out`（需痕迹≥8 且身份复核已绑定）、`review_lingers` / `review_becomes_standard` 全在这条下游。`agent_erasure_staged` 另需 `actor.suspicion_level≥0.7`，本次未达到。`checksum_*` 需要 `countermeasure.contact_watch["IT"]`，本次 contact_watch 有其它部门项但没有 IT 项。


| 文件 | 内容（事件键） | zero 局/次 | normal 局/次 |
|---|---|---|---|
| `identity_trace_accumulates.js` | 身份痕迹累积<br>`special:identity_trace_accumulates` | 0/0 | 0/0 |
| `archive_review_opened.js` | 档案复查开始<br>`special:archive_review_opened` | 0/0 | 0/0 |
| `archive_access_trail.js` | 调阅留痕<br>`special:archive_access_trail` | 0/0 | 0/0 |
| `desk_temporarily_handed_over.js` | 职务暂时交接<br>`special:desk_temporarily_handed_over` | 0/0 | 0/0 |
| `home_checked_while_out.js` | 你不在的时候<br>`special:home_checked_while_out` | 0/0 | 0/0 |
| `identity_query_local.js` | 本地执法复核来历<br>`special:identity_query_local` | 0/0 | 0/0 |
| `review_lingers.js` | 多出来的一道手续<br>`special:review_lingers` | 0/0 | 0/0 |
| `review_becomes_standard.js` | 多出来的手续成了常例<br>`special:review_becomes_standard` | 0/0 | 0/0 |
| `agent_erasure_staged.js` | 抹除已在准备<br>`special:agent_erasure_staged` | 0/0 | 0/0 |
| `checksum_goes_silent.js` | 例行校验没有来<br>`special:checksum_goes_silent` | 0/0 | 0/0 |
| `checksum_silence_holds.js` | 沉默被当成正常<br>`special:checksum_silence_holds` | 0/0 | 0/0 |
| `shift_ledger_discrepancy.js` | 班次账对不上<br>`special:shift_ledger_discrepancy` | 0/0 | 0/0 |
| `checksum_reopen_line.js` | 重开例行校验<br>`player_actions:checksum_reopen_line` | 0/0 | 0/0 |

### F · 1 号反应链（整肃 / 终止 / 投送）（13 条）


**为什么碰不到**：根节点 `silo1_ultimatum_cross` 要求 `order_pressure≥0.45` 且 `propaganda_level≥2`。提升宣传的 `action_conduct_propaganda` 需要先满足 `Mayor 关系≥0.15`，本次该卡**从未下发**（见 6.5），`propaganda_level` 停在 0。根节点未签发，下游整肃征兆/执行/软化、终止自检/干扰/投放、投送侦察/打击全部为 0。


| 文件 | 内容（事件键） | zero 局/次 | normal 局/次 |
|---|---|---|---|
| `silo1_ultimatum_cross.js` | 一号地堡通牒<br>`special:silo1_ultimatum_cross` | 0/0 | 0/0 |
| `silo1_purge_omen.js` | 本地整肃征兆<br>`special:silo1_purge_omen` | 0/0 | 0/0 |
| `silo1_purge_exposed.js` | 整肃图谋被揭穿<br>`special:silo1_purge_exposed` | 0/0 | 0/0 |
| `silo1_purge_execution.js` | 本地整肃执行<br>`crisis:silo1_purge_execution` | 0/0 | 0/0 |
| `silo1_purge_softened.js` | 被动过的名册<br>`special:silo1_purge_softened` | 0/0 | 0/0 |
| `termination_channel_test.js` | 终止链路自检<br>`special:termination_channel_test` | 0/0 | 0/0 |
| `termination_channel_disrupted.js` | 终止信道被干扰<br>`special:termination_channel_disrupted` | 0/0 | 0/0 |
| `termination_release.js` | 终止投放生效<br>`crisis:termination_release` | 0/0 | 0/0 |
| `strike_reconnaissance.js` | 外部投送侦察<br>`special:strike_reconnaissance` | 0/0 | 0/0 |
| `bombing_terminal.js` | 远程投送打击<br>`crisis:bombing_terminal` | 0/0 | 0/0 |
| `silo1_purge_countermeasure.js` | 复核夜的两页名册<br>`player_actions:silo1_purge_countermeasure` | 0/0 | 0/0 |
| `purge_plot_leak.js` | 把清点的时间讲出去<br>`player_actions:silo1_purge_plot_leak` | 0/0 | 0/0 |
| `termination_channel_jam.js` | 值夜里的一次检修<br>`player_actions:termination_channel_jam` | 0/0 | 0/0 |

### G · 重置完成键（失手事实门）（1 条）


**为什么碰不到**：`reset_execution` 在两种口径下都每月施加人口/恐慌/叛乱压力（35 局 × 3 堡全量触发），但只有“玩家接过 `RESET_COUNTERMEASURE_OFFER` 且未完成”才 emit `reset_completed`。zero-input 从不接这个 offer，`failed=false`；normal 策略接了并完成反制，apply 提前返回。两条路径都不写完成键，因此 `reset_completed` 在 70 局里始终为 0，RESET 结局没有入口。


| 文件 | 内容（事件键） | zero 局/次 | normal 局/次 |
|---|---|---|---|
| `reset_completed.js` | 遗忘完成<br>`special:reset_completed` | 0/0 | 0/0 |

### H · 其余（阈值未达 / 策略未选）（2 条）


**为什么碰不到**：
- `last_interlock_warming`：`safeguard_risk` 从未 ≥0.6。
- `expose_execution_failure`：可点 175 次、点击 0；策略在同月其它卡上把 AP 用完，未选中它（非机制门控）。
- 外溢投递的三条信道与封装卡在修复后的 click-all 策略下都已可达（见第 5 节）；它们不再属于本组。


| 文件 | 内容（事件键） | zero 局/次 | normal 局/次 |
|---|---|---|---|
| `last_interlock_warming.js` | 保障机制升温<br>`special:last_interlock_warming` | 0/0 | 0/0 |
| `expose_execution_failure.js` | 公开执行失败<br>`player_actions:expose_execution_failure` | 0/0 | 0/0 |

## 4. 只有 normal 口径触发（55 条）

下表用于和 zero-input 对照。`首月` 为 normal 口径的最早触发月。

| 文件 | 内容 | normal 局/次 | 首月 | zero 局 |
|---|---|---|---|---|
| `charter_contact_decline.js` | 拒绝：材料另寻出路<br>`player_actions:charter_contact_decline` | 35/35 | 1 | 0 |
| `charter_contact_offer.js` | 接触：程序派联系人<br>`player_actions:charter_contact_offer` | 35/35 | 1 | 0 |
| `escape_spillover_cross_signal.js` | 信道：跨堡信号<br>`player_actions:escape_spillover_cross_signal` | 35/776 | 1 | 0 |
| `escape_spillover_it_line.js` | 信道：IT 专线夹带<br>`player_actions:escape_spillover_it_line` | 35/804 | 1 | 0 |
| `mayor_evidence_step.js` | 喂证：责任链材料进 Mayor 圈层<br>`special:mayor_evidence_step` | 35/1152 | 1 | 0 |
| `order_chain_breach.js` | 规则断点<br>`special:order_chain_breach` | 35/35 | 1 | 0 |
| `replication_progress.js` | 复制推进<br>`special:replication_progress` | 35/1117 | 1 | 0 |
| `receiver_verify_accompany.js` | 陪同回查<br>`player_actions:receiver_verify_accompany` | 35/35 | 2 | 0 |
| `bailiff_dispatch_evidence_b.js` | 法警调度记录：越区执法<br>`special:bailiff_dispatch_evidence_b` | 35/35 | 2 | 0 |
| `independent_receivers_met.js` | 独立接收者达标<br>`special:independent_receivers_met` | 35/35 | 2 | 0 |
| `investigate_dispatch.js` | 定向调查：法警调度<br>`player_actions:investigate_dispatch` | 35/35 | 3 | 0 |
| `verify_evidence.js` | 核验档案<br>`player_actions:verify_evidence` | 35/35 | 4 | 0 |
| `charter_decline_reroute.js` | 材料流向市长圈层<br>`special:charter_decline_reroute` | 35/35 | 5 | 0 |
| `share_meets_closed_door.js` | 递不进去<br>`special:share_meets_closed_door` | 35/35 | 6 | 0 |
| `bailiff_dispatch_evidence_a.js` | 法警调度记录：深夜调令<br>`special:bailiff_dispatch_evidence_a` | 35/35 | 11 | 0 |
| `escape_spillover_package_facts.js` | 封装：事实与来源<br>`player_actions:escape_spillover_package_facts` | 35/35 | 13 | 0 |
| `living_chain_confirmed.js` | 活链确认<br>`special:living_chain_confirmed` | 35/35 | 13 | 0 |
| `escape_spillover_package_relay.js` | 封装：再传递<br>`player_actions:escape_spillover_package_relay` | 35/35 | 14 | 0 |
| `escape_spillover_package_counter.js` | 封装：反制方法<br>`player_actions:escape_spillover_package_counter` | 35/35 | 15 | 0 |
| `escape_spillover_package_verify.js` | 封装：独立核验<br>`player_actions:escape_spillover_package_verify` | 35/35 | 15 | 0 |
| `escape_spillover_package_conceal.js` | 封装：隐匿与交接<br>`player_actions:escape_spillover_package_conceal` | 35/35 | 16 | 0 |
| `reset_countermeasure_offer.js` | 分发托管<br>`player_actions:reset_countermeasure_offer` | 35/35 | 16 | 0 |
| `copies_distributed.js` | 副本离手<br>`special:copies_distributed` | 35/35 | 16 | 0 |
| `escape_spillover_send_it_line.js` | 投递：专线夹带<br>`player_actions:escape_spillover_send_it_line` | 35/721 | 18 | 0 |
| `escape_spillover_send_cross_signal.js` | 投递：定向波束<br>`player_actions:escape_spillover_send_cross_signal` | 35/81 | 20 | 0 |
| `escape_drill.js` | 演练<br>`player_actions:escape_drill` | 35/564 | 24 | 0 |
| `escape_spillover_physical.js` | 信道：实体交接<br>`player_actions:escape_spillover_physical` | 35/613 | 24 | 0 |
| `requisition_held_at_desk.js` | 领用单压在桌上<br>`special:requisition_held_at_desk` | 35/35 | 24 | 0 |
| `escape_spillover_send_physical.js` | 投递：实体交接<br>`player_actions:escape_spillover_send_physical` | 34/155 | 28 | 0 |
| `receiver_backs_off.js` | 把手缩了回去<br>`special:receiver_backs_off` | 35/35 | 31 | 0 |
| `negotiation_open_channel.js` | 谈判：搭上市长办公室的秘密线路<br>`player_actions:negotiation_open_channel` | 35/35 | 36 | 0 |
| `negotiation_probe.js` | 谈判：再递一轮话<br>`player_actions:negotiation_probe` | 35/1048 | 36 | 0 |
| `evidence_custody_delay.js` | 延迟执行<br>`special:evidence_custody_delay` | 35/35 | 37 | 0 |
| `intermediary_turns_away.js` | 中间人改口<br>`special:intermediary_turns_away` | 35/35 | 37 | 0 |
| `retelling_distortion.js` | 走样的转述<br>`special:retelling_distortion` | 35/35 | 37 | 0 |
| `distortion_restore_original.js` | 重贴原件<br>`player_actions:distortion_restore_original` | 35/35 | 39 | 0 |
| `distortion_goes_unchecked.js` | 没人再对原件<br>`special:distortion_goes_unchecked` | 35/35 | 39 | 0 |
| `negotiation_rupture_echo.js` | 断线的回声<br>`special:negotiation_rupture_echo` | 21/21 | 39 | 0 |
| `negotiation_hands_off.js` | 抉择：不接管，带组织离开<br>`player_actions:negotiation_hands_off` | 10/10 | 41 | 0 |
| `judicial_crosscheck.js` | 案卷对上了<br>`special:judicial_crosscheck` | 35/37 | 41 | 0 |
| `distortion_sets_in.js` | 走样的版本成了唯一版本<br>`special:distortion_sets_in` | 35/35 | 42 | 0 |
| `line_routine_checksum.js` | 例行校验<br>`special:line_routine_checksum` | 35/35 | 42 | 0 |
| `negotiation_compromise_weight.js` | 妥协的分量<br>`special:negotiation_compromise_weight` | 6/6 | 43 | 0 |
| `crosscheck_request_copy.js` | 调阅副本<br>`player_actions:crosscheck_request_copy` | 34/34 | 44 | 0 |
| `crosscheck_under_inquiry.js` | 只剩下一卷<br>`special:crosscheck_under_inquiry` | 35/35 | 44 | 0 |
| `custody_window_closes.js` | 这条队不在了<br>`special:custody_window_closes` | 35/35 | 45 | 0 |
| `terms_thin_out.js` | 条款少了几个名字<br>`special:terms_thin_out` | 35/35 | 45 | 0 |
| `custody_request_receipt.js` | 索要转出回执<br>`player_actions:custody_request_receipt` | 34/34 | 46 | 0 |
| `roster_checked_again.js` | 名册又被核了一遍<br>`special:roster_checked_again` | 35/35 | 46 | 0 |
| `crosscheck_goes_void.js` | 核对就此作废<br>`special:crosscheck_goes_void` | 35/35 | 47 | 0 |
| `custody_trail_goes_cold.js` | 材料彻底失去下落<br>`special:custody_trail_goes_cold` | 35/35 | 48 | 0 |
| `first_receiver_verifies.js` | 接收者核验<br>`special:first_receiver_verifies` | 35/35 | 52 | 0 |
| `escape_prep_suit_warehouse.js` | 防护服库开启<br>`player_actions:escape_prep_suit_warehouse` | 4/129 | 53 | 0 |
| `volunteers_stop_asking.js` | 想走的人不再来问<br>`special:volunteers_stop_asking` | 33/33 | 54 | 0 |
| `pre_fall_total_riot.js` | 以立即全面暴乱证明开放<br>`player_actions:pre_fall_total_riot` | 35/35 | 85 | 0 |
| `pre_fall_echo.js` | 那一夜的余波<br>`special:pre_fall_echo` | 35/35 | 88 | 0 |
| `info_fact_fading.js` | 淡忘预警<br>`special:info_fact_fading` | 33/33 | 95 | 0 |

## 5. 策略修正：旧普查策略 → 修复后的 click-all

旧普查 harness 的 active 策略会跳过 `DurationMonths>0` 的卡，并把同一张卡在同月反复点到 AP 用尽；`2fd8cae` 修成 click-all（每卡每月一次、按优先级排序、含跨月动作）。前者会把整段“接受约章 / 撤离准备 / 外溢投递 / 身份线”等跨月动作误判成不可达，使“写了却碰不到”的名单虚高。下面用 `10810f0` 的旧策略结果与 `2fd8cae` 的修复结果做 A/B；`2fd8cae` 同时含“重置反制改为累计两次分享”的阈值调整与 TargetType/Executed 修正。

**修正后重新判定为可达（14 条）**：这些条目在旧策略下两种口径都为 0，修复后的 click-all 下开始出现。

| 文件 | 内容 | 新 normal 局/次 | 首月 |
|---|---|---|---|
| `escape_prep_suit_warehouse.js` | 防护服库开启<br>`player_actions:escape_prep_suit_warehouse` | 4/129 | 53 |
| `escape_spillover_package_conceal.js` | 封装：隐匿与交接<br>`player_actions:escape_spillover_package_conceal` | 35/35 | 16 |
| `escape_spillover_package_counter.js` | 封装：反制方法<br>`player_actions:escape_spillover_package_counter` | 35/35 | 15 |
| `escape_spillover_package_facts.js` | 封装：事实与来源<br>`player_actions:escape_spillover_package_facts` | 35/35 | 13 |
| `escape_spillover_package_relay.js` | 封装：再传递<br>`player_actions:escape_spillover_package_relay` | 35/35 | 14 |
| `escape_spillover_package_verify.js` | 封装：独立核验<br>`player_actions:escape_spillover_package_verify` | 35/35 | 15 |
| `escape_spillover_send_cross_signal.js` | 投递：定向波束<br>`player_actions:escape_spillover_send_cross_signal` | 35/81 | 20 |
| `escape_spillover_send_it_line.js` | 投递：专线夹带<br>`player_actions:escape_spillover_send_it_line` | 35/721 | 18 |
| `escape_spillover_send_physical.js` | 投递：实体交接<br>`player_actions:escape_spillover_send_physical` | 34/155 | 28 |
| `investigate_dispatch.js` | 定向调查：法警调度<br>`player_actions:investigate_dispatch` | 35/35 | 3 |
| `receiver_verify_accompany.js` | 陪同回查<br>`player_actions:receiver_verify_accompany` | 35/35 | 2 |
| `verify_evidence.js` | 核验档案<br>`player_actions:verify_evidence` | 35/35 | 4 |
| `independent_receivers_met.js` | 独立接收者达标<br>`special:independent_receivers_met` | 35/35 | 2 |
| `living_chain_confirmed.js` | 活链确认<br>`special:living_chain_confirmed` | 35/35 | 13 |

反向变化（旧策略可达、允许跨月后为 0）共 5 条：
- `checksum_reopen_line.js` — 重开例行校验（`player_actions:checksum_reopen_line`）
- `negotiation_offer_terms.js` — 谈判：把条款摆上桌面（`player_actions:negotiation_offer_terms`）
- `checksum_goes_silent.js` — 例行校验没有来（`special:checksum_goes_silent`）
- `checksum_silence_holds.js` — 沉默被当成正常（`special:checksum_silence_holds`）
- `shift_ledger_discrepancy.js` — 班次账对不上（`special:shift_ledger_discrepancy`）

反向变化的原因是策略在同月把 AP/时间投到了别的卡上，状态轨迹改变；它说明“可达性”对正常玩法的具体选择仍然敏感。

## 6. 动作卡

内容定义里带 `player_action` 的卡共 **71** 张：实际下发过 **34** 张；从未下发 **37** 张；下发但从未可点 **1** 张；可点但未被点击 **7** 张。6.2/6.3 的表同时列出静态/职业/驻地/一号操作卡；6.4/6.5 单列这些卡的全集与未下发项。

### 6.1 从未下发的内容动作卡

`unlock` 不成立时卡直接不下发；`available` 不成立且 `hide_when_unavailable` 为真时也不下发。表内是 gate 声明的条件；若条件已满足仍未下发，原因是内容自身 `canTrigger` 不成立（例如 `publish_evidence`）。

| 文件 | 卡（动作 ID） | 内容 | unlock 声明 | available 声明 |
|---|---|---|---|---|
| `accusation_stand_with_drafters.js` | `ACCUSATION_STAND_WITH_DRAFTERS` | 留在起草桌旁 | event_completed=special:accusation_reaches_the_table | - |
| `advance_party_dispatch.js` | `ADVANCE_PARTY_DISPATCH` | 先遣出发 | event_completed=special:route_confirmed | - |
| `charter_second_accept.js` | `CHARTER_SECOND_ACCEPT` | 再接受：把起草会重新点起来 | event_completed=special:charter_defer_knock | not(event_completed=player_actions:charter_second_decline) |
| `charter_second_decline.js` | `CHARTER_SECOND_DECLINE` | 再拒绝：这一次把门带上 | event_completed=special:charter_defer_knock | not(event_completed=player_actions:charter_second_accept) |
| `checksum_reopen_line.js` | `CHECKSUM_REOPEN_LINE` | 重开例行校验 | event_completed=special:checksum_goes_silent | - |
| `citation_trace_source.js` | `CITATION_TRACE_SOURCE` | 翻到那一页 | event_completed=special:citation_goes_unattributed | - |
| `escape_departure_launch.js` | `ESCAPE_DEPARTURE_LAUNCH` | 出发 | all(event_completed=special:escape_window_open & any(event_completed=player_actions:escape_window_orderly | event_completed=player_actions:escape_window_riot)) | - |
| `escape_negotiation_guarantee.js` | `ESCAPE_NEGOTIATION_GUARANTEE` | 磋商：给出可信的保障 | event_completed=special:escape_window_open | - |
| `escape_plan_agricultural.js` | `ESCAPE_PLAN_AGRICULTURAL` | 预案对接：农业 | all(event_completed=special:departure_willingness & relation=Agricultural;min=0.25) | - |
| `escape_plan_mechanical.js` | `ESCAPE_PLAN_MECHANICAL` | 预案对接：机械 | all(event_completed=special:departure_willingness & relation=Mechanical;min=0.25) | - |
| `escape_plan_medical.js` | `ESCAPE_PLAN_MEDICAL` | 预案对接：医疗 | all(event_completed=special:departure_willingness & relation=Medical;min=0.25) | - |
| `escape_plan_mines.js` | `ESCAPE_PLAN_MINES` | 预案对接：矿业 | all(event_completed=special:departure_willingness & relation=Mines;min=0.25) | - |
| `escape_plan_order.js` | `ESCAPE_PLAN_ORDER` | 预案对接：秩序 | all(event_completed=special:departure_willingness & relation=Mayor;min=0.25) | - |
| `escape_plan_supply.js` | `ESCAPE_PLAN_SUPPLY` | 预案对接：补给 | all(event_completed=special:departure_willingness & relation=Supply;min=0.25) | - |
| `escape_prep_care.js` | `ESCAPE_PREP_CARE` | 照护准备 | all(event_completed=special:departure_willingness & relation=Medical;min=0.25) | - |
| `escape_prep_production.js` | `ESCAPE_PREP_PRODUCTION` | 生产起点 | all(event_completed=special:departure_willingness & relation=Agricultural;min=0.25) | - |
| `escape_prep_suit_repair.js` | `ESCAPE_PREP_SUIT_REPAIR` | 暗中修复防护服 | all(event_completed=special:departure_willingness & relation=Mechanical;min=0.25) | - |
| `escape_prep_transfer_materials.js` | `ESCAPE_PREP_TRANSFER_MATERIALS` | 划拨：封存装备材料 | all(event_completed=special:departure_willingness & relation=Supply;min=0.25) | - |
| `escape_prep_transfer_supplies.js` | `ESCAPE_PREP_TRANSFER_SUPPLIES` | 划拨：封存便携补给 | all(event_completed=special:departure_willingness & relation=Supply;min=0.25) | - |
| `escape_reception_stocking.js` | `ESCAPE_RECEPTION_STOCKING` | 接应点囤备 | event_completed=player_actions:advance_party_dispatch | - |
| `escape_window_orderly.js` | `ESCAPE_WINDOW_ORDERLY` | 有序占用撤离通道 | event_completed=special:escape_window_open | not(event_completed=player_actions:escape_window_riot) |
| `escape_window_riot.js` | `ESCAPE_WINDOW_RIOT` | 全面暴乱 | event_completed=special:escape_window_open | not(event_completed=player_actions:escape_window_orderly) |
| `legitimacy_survey.js` | `LEGITIMACY_SURVEY` | 接触：调查居民实际信任谁 | all(stage≥first_signal & relation=Mayor;min=0.15) | - |
| `mayor_ally_accept.js` | `MAYOR_ALLY_ACCEPT` | 接受：把他当部分盟友 | event_completed=player_actions:legitimacy_survey | not(event_completed=player_actions:mayor_ally_bypass) |
| `mayor_ally_bypass.js` | `MAYOR_ALLY_BYPASS` | 绕过：他不知道真相，所以不可用 | event_completed=player_actions:legitimacy_survey | not(event_completed=player_actions:mayor_ally_accept) |
| `purge_plot_leak.js` | `PURGE_PLOT_LEAK` | 把清点的时间讲出去 | all(event_completed=special:silo1_purge_omen & any(relation=Judicial;min=0.2 | relation=Mayor;min=0.2)) | - |
| `silo1_purge_countermeasure.js` | `PURGE_ROSTER_TAMPER` | 复核夜的两页名册 | all(event_completed=special:silo1_purge_omen & any(relation=IT;min=0.2 | relation=Medical;min=0.2)) | - |
| `review_accept_extra_step.js` | `REVIEW_ACCEPT_EXTRA_STEP` | 把复核手续走完 | event_completed=special:review_lingers | - |
| `route_survey_accept.js` | `ROUTE_SURVEY_ACCEPT` | 接受：开始勘察路线 | event_completed=player_actions:route_survey_offer | not(any(event_completed=player_actions:route_survey_decline | event_completed=player_actions:route_survey_defer)) |
| `route_survey_decline.js` | `ROUTE_SURVEY_DECLINE` | 拒绝：现在还不是时候 | event_completed=player_actions:route_survey_offer | not(any(event_completed=player_actions:route_survey_accept | event_completed=player_actions:route_survey_defer)) |
| `route_survey_defer.js` | `ROUTE_SURVEY_DEFER` | 暂缓：先把别的事做完 | event_completed=player_actions:route_survey_offer | not(any(event_completed=player_actions:route_survey_accept | event_completed=player_actions:route_survey_decline)) |
| `route_survey_offer.js` | `ROUTE_SURVEY_OFFER` | 接触：机械侧的路线勘察 | all(stage≥first_signal & relation=Mechanical;min=0.2 & event_completed=special:departure_willingness) | - |
| `route_survey_reaccept.js` | `ROUTE_SURVEY_REACCEPT` | 再接受：挑更险的时辰重新丈量 | event_completed=special:route_second_window | not(event_completed=player_actions:route_survey_reaccept) |
| `succession_pure_rule.js` | `SUCCESSION_PURE_RULE` | 继承抉择：接受纯粹人治 | event_completed=special:mayor_public_stand | not(event_completed=player_actions:succession_seed_procedure) |
| `succession_seed_procedure.js` | `SUCCESSION_SEED_PROCEDURE` | 继承抉择：埋程序种子 | event_completed=special:mayor_public_stand | not(event_completed=player_actions:succession_pure_rule) |
| `termination_channel_jam.js` | `TERMINATION_CHANNEL_JAM` | 值夜里的一次检修 | all(event_completed=special:termination_channel_test & any(relation=Mechanical;min=0.2 | relation=IT;min=0.2)) | - |
| `wall_resubmit_with_note.js` | `WALL_RESUBMIT_WITH_NOTE` | 附说明重递 | event_completed=special:wall_gets_a_second_review | - |

### 6.2 下发但从未可点

| 卡 | 来源 | 下发 | 可点 | gate 声明 | 未可点的具体环节 |
|---|---|---|---|---|---|
| `publish_evidence` | content | 6826 | 0 | 需要档案唤醒阶段 | canTrigger 要求 B≥0.90 且已核验；本次 B 停在 0.85–0.89 |
| `SILO1_DECEIVE` | silo1 | 8956 | 0 | 需要宣传力度达到 1；身份已进入抹除准备期 | 可用条件要求 propaganda_level≥1；本次为 0 |
| `action_publicize_faction` | static | 201 | 0 | 需要政治威望达到 80 | 需派系领袖且 political_prestige≥80；本次均未达到 |
| `STATION_DECEIVE` | station | 8956 | 0 | 需要宣传力度达到 1；身份已进入抹除准备期 | 可用条件要求 propaganda_level≥1；本次为 0 |
| `STATION_INFILTRATE` | station | 8956 | 0 | 需要 Mechanical 关系达到 0.20；身份已进入抹除准备期 | 可用条件要求 Mechanical≥0.20；本次未达到 |

### 6.3 可点但未被点击

本表同时包含“同组互斥、策略只走一支”和“AP 被更高优先级卡占满”两类；未点击不等于机制不可达。

| 卡 | 来源 | 可点 | 点击 | 备注 |
|---|---|---|---|---|
| `CHARTER_CONTACT_ACCEPT` | content | 35 | 0 | 与 DECLINE 同组互斥，策略固定选 DECLINE |
| `CHARTER_CONTACT_DEFER` | content | 35 | 0 | 与 DECLINE 同组互斥，策略固定选 DECLINE |
| `NEGOTIATION_OFFER_TERMS` | content | 2178 | 0 | 与 HANDS_OFF 同组互斥 |
| `NEGOTIATION_TAKEOVER` | content | 10 | 0 | 与 HANDS_OFF 同组互斥 |
| `PRE_FALL_LOYALTY_MOBILIZATION` | content | 35 | 0 | 与 TOTAL_RIOT 同组互斥 |
| `PRE_FALL_OPEN_INQUIRY` | content | 35 | 0 | 与 TOTAL_RIOT 同组互斥 |
| `expose_execution_failure` | content | 70 | 0 | 独立卡，AP 预算内未被选中 |
| `IT_COVER_UP` | static | 280 | 0 | 职务卡排在 active 优先级最后，AP 被更高优先级卡占满 |
| `IT_SURVEILLANCE` | static | 315 | 0 | 职务卡排在 active 优先级最后，AP 被更高优先级卡占满 |
| `action_join_faction` | static | 19 | 0 | 可点 28 次；需 AP≥10，点到用尽时未攒够 |
| `action_merge_faction` | static | 11 | 0 | 可点 28 次；需 AP≥15 且派系领袖，未选中 |

### 6.4 静态 / 职业 / 驻地 / 一号操作卡

| 卡 | 来源 | 类型 | 下发 | 可点 | 点击 | 结论 |
|---|---|---|---|---|---|---|
| `SILO1_DECEIVE` | silo1 | SILO1_OPERATION | 8956 | 0 | 0 | 从未可点 |
| `IT_COVER_UP` | static | PROFESSION_ACTION | 9061 | 280 | 0 | 可点但未被点击 |
| `IT_SURVEILLANCE` | static | PROFESSION_ACTION | 9061 | 315 | 0 | 可点但未被点击 |
| `action_build_connection` | static | BUILD_CONNECTION | 9061 | 2040 | 35 | 已执行 |
| `action_gather_info` | static | GATHER_INFO | 9096 | 5979 | 35 | 已执行 |
| `action_join_faction` | static | JOIN_FACTION | 1136 | 19 | 0 | 可点但未被点击 |
| `action_merge_faction` | static | MERGE_FACTION | 1136 | 11 | 0 | 可点但未被点击 |
| `action_publicize_faction` | static | PUBLICIZE_FACTION | 201 | 0 | 0 | 从未可点 |
| `action_share_info` | static | SHARE_INFO | 9061 | 4207 | 245 | 已执行 |
| `STATION_DECEIVE` | station | STATION_OPERATION | 8956 | 0 | 0 | 从未可点 |
| `STATION_INFILTRATE` | station | STATION_OPERATION | 8956 | 0 | 0 | 从未可点 |
| `STATION_INTEL` | station | STATION_OPERATION | 9061 | 354 | 35 | 已执行 |

主角固定 IT，`GetProfessionActionMeta(IT)` 只返回两张职务卡；其它职业的职务卡不在本矩阵内，不能据此判定其可达性。

### 6.5 从未下发的静态 / 操作卡

这些卡有 gate 声明，但在 35 局 normal 中一次都没有进入下发列表。

| 卡 | unlock 声明 | available 声明 | gate 说明 |
|---|---|---|---|
| `STATION_TRADE` | relation=Supply;min=0.2 | all(stage≥first_signal & metric=identity_erasure_stage;max=0) | 需要先建立驻地阶段进度；身份已进入抹除准备期 |
| `action_conduct_propaganda` | relation=Mayor;min=0.15 | stage≥first_signal | 需要先建立驻地阶段进度 |
| `action_found_faction` | - | all(metric=political_prestige;min=50 & metric=ideology_intensity;min=0.25) | 需要政治威望 ≥ 50 且意识形态强度 ≥ 0.25 |
| `action_incite_rebellion` | metric=political_prestige;min=60 | relation=Mayor;min=0.25 | 需要 Mayor 关系达到 0.25 |
| `action_silent_probe` | - | metric=identity_location_lock;max=0 | 需要特质：隐秘行事；例行核查期间不便前往 |

## 7. 叙事文本

- 两种口径均未触发的 103 条内容事件，其标题与描述文本在 70 局中都从未出现（逐条见第 3 节与附录 A）。
- 结局叙事：本次只呈现了 FRACTURE；其余 9 种结局的结局文本在两种口径下都未呈现（70 局中有 66 局到上限未结算）。
- 已触发且属于玩家堡的事件均在 `TickResult.Stories` 中出现；未发现“事件在玩家堡触发但文本没有下发”的条目。
- normal 口径呈现的故事 ID 中，除静态内容事件外还有运行时生成的动态 ID（如 `countermeasure:*`、`escape_response:*`）。

## 8. 口径限制

- **单点基线**：数据绑定 `2fd8cae`。`main` 在审计期间仍在前进；换提交后需重跑。
- **96 月上限**：两种口径大多数局停在 96 月仍未结算；很多“未触发”是因为内容时间点晚于窗口，而不是条件永远不成立。
- **职业固定 IT**：路线勘察步骤、部门准备卡依赖机械/矿业职务动作或特定部门关系；IT 口径下这些前置不存在。其它职业不能由本矩阵外推。
- **策略敏感性**：normal 用“每月点到 AP 用尽”，高 AP 卡（`PUBLISH_EVIDENCE` 20 AP、`VERIFY_EVIDENCE` 15 AP、`action_merge_faction` 15 AP）很难攒够；同组互斥选项每组只走一条。第 5 节显示，旧策略→修复后的 click-all 有 14 条从 never 变为可达、5 条反向变化。
- **多堡归属**：`触发局数` 统计任一堡；`player` 只统计玩家堡。由 `apply` 内 `emit` 派生的事件在部分局按模拟上下文归属，player 次数可能低估；不影响局数结论。
- **策略版本**：normal 口径绑定 `2fd8cae` 的修复版 click-all；若普查策略再改，本矩阵需要重跑。

## 附录 A：全部内容事件双口径触发表（212 条）

按组、normal 局数升序。

| 组 | 文件 | 内容 | zero 局/次 | normal 局/次 | 首月(normal) | 口径 |
|---|---|---|---|---|---|---|
| crisis | `advance_party_report.js` | 先遣回报<br>`crisis:advance_party_report` | 0/0 | 0/0 | 0 | 均未触发 |
| crisis | `bombing_terminal.js` | 远程投送打击<br>`crisis:bombing_terminal` | 0/0 | 0/0 | 0 | 均未触发 |
| crisis | `charter_window_expiry.js` | 约章动能流失<br>`crisis:charter_window_expiry` | 0/0 | 0/0 | 0 | 均未触发 |
| crisis | `silo1_purge_execution.js` | 本地整肃执行<br>`crisis:silo1_purge_execution` | 0/0 | 0/0 | 0 | 均未触发 |
| crisis | `termination_release.js` | 终止投放生效<br>`crisis:termination_release` | 0/0 | 0/0 | 0 | 均未触发 |
| crisis | `fracture_point_of_no_return.js` | 不可逆点<br>`crisis:fracture_point_of_no_return` | 5/5 | 1/1 | 88 | 双口径 |
| crisis | `fracture_infrastructure.js` | 维生基础失守<br>`crisis:fracture_infrastructure` | 5/5 | 2/2 | 85 | 双口径 |
| crisis | `cleaning_witness_unrest.js` | 目击者余波<br>`crisis:cleaning_witness_unrest` | 3/3 | 11/11 | 38 | 双口径 |
| crisis | `blackout_cascade.js` | 停电级联<br>`crisis:blackout_cascade` | 35/762 | 35/766 | 10 | 双口径 |
| crisis | `conscription_backlash.js` | 轮班怨气<br>`crisis:conscription_backlash` | 35/440 | 35/447 | 53 | 双口径 |
| crisis | `food_poisoning.js` | 群体性食物中毒<br>`crisis:food_poisoning` | 35/912 | 35/906 | 13 | 双口径 |
| crisis | `lower_deck_collapse.js` | 底层结构事故<br>`crisis:lower_deck_collapse` | 35/794 | 35/802 | 6 | 双口径 |
| crisis | `purge_backlash.js` | 清洗反弹<br>`crisis:purge_backlash` | 35/105 | 35/105 | 5 | 双口径 |
| crisis | `reset_execution.js` | 重置执行令<br>`crisis:reset_execution` | 35/105 | 35/105 | 25 | 双口径 |
| crisis | `reset_omen_requisition.js` | 异常请领<br>`crisis:reset_omen_requisition` | 35/105 | 35/105 | 16 | 双口径 |
| crisis | `strain_side_effects.js` | 变异株副作用<br>`crisis:strain_side_effects` | 35/105 | 35/105 | 24 | 双口径 |
| crisis | `water_leak.js` | 供水管线泄漏<br>`crisis:water_leak` | 35/1079 | 35/1083 | 2 | 双口径 |
| histories | `silo1_destroyed_signal.js` | 一号地堡失去联系<br>`histories:silo1_destroyed_signal` | 32/32 | 34/34 | 97 | 双口径 |
| histories | `archive_truth_broadcast.js` | 档案真相广播<br>`histories:archive_truth_broadcast` | 35/35 | 35/35 | 1 | 双口径 |
| histories | `neighbor_silo_silence.js` | 邻堡静默<br>`histories:neighbor_silo_silence` | 35/35 | 35/35 | 25 | 双口径 |
| histories | `silo1_ultimatum.js` | 一号地堡最后通牒<br>`histories:silo1_ultimatum` | 35/35 | 35/35 | 49 | 双口径 |
| player_actions | `accusation_stand_with_drafters.js` | 留在起草桌旁<br>`player_actions:accusation_stand_with_drafters` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `advance_party_dispatch.js` | 先遣出发<br>`player_actions:advance_party_dispatch` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `charter_contact_accept.js` | 接受：把断点交给程序<br>`player_actions:charter_contact_accept` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `charter_contact_defer.js` | 暂缓：先不回应<br>`player_actions:charter_contact_defer` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `charter_second_accept.js` | 再接受：把起草会重新点起来<br>`player_actions:charter_second_accept` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `charter_second_decline.js` | 再拒绝：这一次把门带上<br>`player_actions:charter_second_decline` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `checksum_reopen_line.js` | 重开例行校验<br>`player_actions:checksum_reopen_line` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `citation_trace_source.js` | 翻到那一页<br>`player_actions:citation_trace_source` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_departure_launch.js` | 出发<br>`player_actions:escape_departure_launch` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_negotiation_guarantee.js` | 磋商：给出可信的保障<br>`player_actions:escape_negotiation_guarantee` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_plan_agricultural.js` | 预案对接：农业<br>`player_actions:escape_plan_agricultural` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_plan_mechanical.js` | 预案对接：机械<br>`player_actions:escape_plan_mechanical` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_plan_medical.js` | 预案对接：医疗<br>`player_actions:escape_plan_medical` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_plan_mines.js` | 预案对接：矿业<br>`player_actions:escape_plan_mines` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_plan_order.js` | 预案对接：秩序<br>`player_actions:escape_plan_order` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_plan_supply.js` | 预案对接：补给<br>`player_actions:escape_plan_supply` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_prep_care.js` | 照护准备<br>`player_actions:escape_prep_care` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_prep_production.js` | 生产起点<br>`player_actions:escape_prep_production` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_prep_suit_repair.js` | 暗中修复防护服<br>`player_actions:escape_prep_suit_repair` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_prep_transfer_materials.js` | 划拨：封存装备材料<br>`player_actions:escape_prep_transfer_materials` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_prep_transfer_supplies.js` | 划拨：封存便携补给<br>`player_actions:escape_prep_transfer_supplies` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_reception_stocking.js` | 接应点囤备<br>`player_actions:escape_reception_stocking` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_window_orderly.js` | 有序占用撤离通道<br>`player_actions:escape_window_orderly` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_window_riot.js` | 全面暴乱<br>`player_actions:escape_window_riot` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `expose_execution_failure.js` | 公开执行失败<br>`player_actions:expose_execution_failure` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `legitimacy_survey.js` | 接触：调查居民实际信任谁<br>`player_actions:legitimacy_survey` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `mayor_ally_accept.js` | 接受：把他当部分盟友<br>`player_actions:mayor_ally_accept` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `mayor_ally_bypass.js` | 绕过：他不知道真相，所以不可用<br>`player_actions:mayor_ally_bypass` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `negotiation_offer_terms.js` | 谈判：把条款摆上桌面<br>`player_actions:negotiation_offer_terms` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `negotiation_takeover.js` | 抉择：接管市长职位<br>`player_actions:negotiation_takeover` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `pre_fall_loyalty_mobilization.js` | 以全面忠诚动员换取秩序<br>`player_actions:pre_fall_loyalty_mobilization` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `pre_fall_open_inquiry.js` | 维持最低秩序，公开质询照常<br>`player_actions:pre_fall_open_inquiry` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `publish_evidence.js` | 公开发布证据<br>`player_actions:publish_evidence` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `review_accept_extra_step.js` | 把复核手续走完<br>`player_actions:review_accept_extra_step` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `route_survey_accept.js` | 接受：开始勘察路线<br>`player_actions:route_survey_accept` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `route_survey_decline.js` | 拒绝：现在还不是时候<br>`player_actions:route_survey_decline` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `route_survey_defer.js` | 暂缓：先把别的事做完<br>`player_actions:route_survey_defer` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `route_survey_offer.js` | 接触：机械侧的路线勘察<br>`player_actions:route_survey_offer` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `route_survey_reaccept.js` | 再接受：挑更险的时辰重新丈量<br>`player_actions:route_survey_reaccept` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `silo1_purge_countermeasure.js` | 复核夜的两页名册<br>`player_actions:silo1_purge_countermeasure` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `purge_plot_leak.js` | 把清点的时间讲出去<br>`player_actions:silo1_purge_plot_leak` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `succession_pure_rule.js` | 继承抉择：接受纯粹人治<br>`player_actions:succession_pure_rule` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `succession_seed_procedure.js` | 继承抉择：埋程序种子<br>`player_actions:succession_seed_procedure` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `termination_channel_jam.js` | 值夜里的一次检修<br>`player_actions:termination_channel_jam` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `wall_resubmit_with_note.js` | 附说明重递<br>`player_actions:wall_resubmit_with_note` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_prep_suit_warehouse.js` | 防护服库开启<br>`player_actions:escape_prep_suit_warehouse` | 0/0 | 4/129 | 53 | 仅 normal |
| player_actions | `negotiation_hands_off.js` | 抉择：不接管，带组织离开<br>`player_actions:negotiation_hands_off` | 0/0 | 10/10 | 41 | 仅 normal |
| player_actions | `crosscheck_request_copy.js` | 调阅副本<br>`player_actions:crosscheck_request_copy` | 0/0 | 34/34 | 44 | 仅 normal |
| player_actions | `custody_request_receipt.js` | 索要转出回执<br>`player_actions:custody_request_receipt` | 0/0 | 34/34 | 46 | 仅 normal |
| player_actions | `escape_spillover_send_physical.js` | 投递：实体交接<br>`player_actions:escape_spillover_send_physical` | 0/0 | 34/155 | 28 | 仅 normal |
| player_actions | `charter_contact_decline.js` | 拒绝：材料另寻出路<br>`player_actions:charter_contact_decline` | 0/0 | 35/35 | 1 | 仅 normal |
| player_actions | `charter_contact_offer.js` | 接触：程序派联系人<br>`player_actions:charter_contact_offer` | 0/0 | 35/35 | 1 | 仅 normal |
| player_actions | `distortion_restore_original.js` | 重贴原件<br>`player_actions:distortion_restore_original` | 0/0 | 35/35 | 39 | 仅 normal |
| player_actions | `escape_drill.js` | 演练<br>`player_actions:escape_drill` | 0/0 | 35/564 | 24 | 仅 normal |
| player_actions | `escape_spillover_cross_signal.js` | 信道：跨堡信号<br>`player_actions:escape_spillover_cross_signal` | 0/0 | 35/776 | 1 | 仅 normal |
| player_actions | `escape_spillover_it_line.js` | 信道：IT 专线夹带<br>`player_actions:escape_spillover_it_line` | 0/0 | 35/804 | 1 | 仅 normal |
| player_actions | `escape_spillover_package_conceal.js` | 封装：隐匿与交接<br>`player_actions:escape_spillover_package_conceal` | 0/0 | 35/35 | 16 | 仅 normal |
| player_actions | `escape_spillover_package_counter.js` | 封装：反制方法<br>`player_actions:escape_spillover_package_counter` | 0/0 | 35/35 | 15 | 仅 normal |
| player_actions | `escape_spillover_package_facts.js` | 封装：事实与来源<br>`player_actions:escape_spillover_package_facts` | 0/0 | 35/35 | 13 | 仅 normal |
| player_actions | `escape_spillover_package_relay.js` | 封装：再传递<br>`player_actions:escape_spillover_package_relay` | 0/0 | 35/35 | 14 | 仅 normal |
| player_actions | `escape_spillover_package_verify.js` | 封装：独立核验<br>`player_actions:escape_spillover_package_verify` | 0/0 | 35/35 | 15 | 仅 normal |
| player_actions | `escape_spillover_physical.js` | 信道：实体交接<br>`player_actions:escape_spillover_physical` | 0/0 | 35/613 | 24 | 仅 normal |
| player_actions | `escape_spillover_send_cross_signal.js` | 投递：定向波束<br>`player_actions:escape_spillover_send_cross_signal` | 0/0 | 35/81 | 20 | 仅 normal |
| player_actions | `escape_spillover_send_it_line.js` | 投递：专线夹带<br>`player_actions:escape_spillover_send_it_line` | 0/0 | 35/721 | 18 | 仅 normal |
| player_actions | `investigate_dispatch.js` | 定向调查：法警调度<br>`player_actions:investigate_dispatch` | 0/0 | 35/35 | 3 | 仅 normal |
| player_actions | `negotiation_open_channel.js` | 谈判：搭上市长办公室的秘密线路<br>`player_actions:negotiation_open_channel` | 0/0 | 35/35 | 36 | 仅 normal |
| player_actions | `negotiation_probe.js` | 谈判：再递一轮话<br>`player_actions:negotiation_probe` | 0/0 | 35/1048 | 36 | 仅 normal |
| player_actions | `pre_fall_total_riot.js` | 以立即全面暴乱证明开放<br>`player_actions:pre_fall_total_riot` | 0/0 | 35/35 | 85 | 仅 normal |
| player_actions | `receiver_verify_accompany.js` | 陪同回查<br>`player_actions:receiver_verify_accompany` | 0/0 | 35/35 | 2 | 仅 normal |
| player_actions | `reset_countermeasure_offer.js` | 分发托管<br>`player_actions:reset_countermeasure_offer` | 0/0 | 35/35 | 16 | 仅 normal |
| player_actions | `verify_evidence.js` | 核验档案<br>`player_actions:verify_evidence` | 0/0 | 35/35 | 4 | 仅 normal |
| rules | `rebellion_escalation.js` | 叛乱升级规则<br>`rules:rebellion_escalation_rule` | 5/77 | 7/31 | 72 | 双口径 |
| rules | `delayed_riot.js` | 暴乱爆发<br>`rules:delayed_riot` | 35/684 | 35/673 | 28 | 双口径 |
| rules | `panic_storm.js` | 恐慌风暴规则<br>`rules:panic_storm_delay_rule` | 35/706 | 35/699 | 25 | 双口径 |
| rules | `supplies_shortage.js` | 物资短缺规则<br>`rules:supplies_shortage_rule` | 35/1916 | 35/1932 | 14 | 双口径 |
| special | `accusation_reaches_the_table.js` | 收走的是草稿<br>`special:accusation_reaches_the_table` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `accusation_widens.js` | 名单继续变长<br>`special:accusation_widens` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `agent_erasure_staged.js` | 抹除已在准备<br>`special:agent_erasure_staged` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `archive_access_trail.js` | 调阅留痕<br>`special:archive_access_trail` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `archive_review_opened.js` | 档案复查开始<br>`special:archive_review_opened` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `charter_accept_momentum.js` | 起草会的账<br>`special:charter_accept_momentum` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `charter_defer_knock.js` | 第二次敲门<br>`special:charter_defer_knock` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `charter_draft_convened.js` | 起草会议召开<br>`special:charter_draft_convened` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `charter_draft_step.js` | 起草步骤：供证不代笔<br>`special:charter_draft_step` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `charter_lock_day.js` | 锁定日<br>`special:charter_lock_day` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `charter_supporter_accused.js` | 指控支持者<br>`special:charter_supporter_accused` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `checksum_goes_silent.js` | 例行校验没有来<br>`special:checksum_goes_silent` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `checksum_silence_holds.js` | 沉默被当成正常<br>`special:checksum_silence_holds` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `citation_goes_unanswered.js` | 出处彻底烂掉<br>`special:citation_goes_unanswered` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `citation_goes_unattributed.js` | 引用没有出处<br>`special:citation_goes_unattributed` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `clause_copies_circulate.js` | 条款抄本<br>`special:clause_copies_circulate` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `copies_stall_at_one_floor.js` | 抄本停在某一层<br>`special:copies_stall_at_one_floor` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `desk_temporarily_handed_over.js` | 职务暂时交接<br>`special:desk_temporarily_handed_over` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `escape_window_open.js` | 开窗<br>`special:escape_window_open` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `escape_window_orderly_yield.js` | 轮班表的利息<br>`special:escape_window_orderly_yield` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `escape_window_riot_bill.js` | 账单的第二期<br>`special:escape_window_riot_bill` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `fact_cited_absent.js` | 不在场的引用<br>`special:fact_cited_absent` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `home_checked_while_out.js` | 你不在的时候<br>`special:home_checked_while_out` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `identity_query_local.js` | 本地执法复核来历<br>`special:identity_query_local` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `identity_trace_accumulates.js` | 身份痕迹累积<br>`special:identity_trace_accumulates` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `info_vigil_eve.js` | 守夜<br>`special:info_vigil_eve` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `last_interlock_warming.js` | 保障机制升温<br>`special:last_interlock_warming` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `mayor_ally_price.js` | 盟友的价码<br>`special:mayor_ally_price` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `mayor_bypass_drift.js` | 无人承接的秩序<br>`special:mayor_bypass_drift` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `mayor_crisis_stage.js` | 危机给了市长舞台<br>`special:mayor_crisis_stage` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `mayor_public_stand.js` | 公开担当时刻<br>`special:mayor_public_stand` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `police_obedience_shift.js` | 警察转向<br>`special:police_obedience_shift` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `procedural_wall.js` | 程序派的墙<br>`special:procedural_wall` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `public_fact_cross_dept.js` | 公共事实跨部门<br>`special:public_fact_cross_dept` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `receipt_comes_unsigned.js` | 没有署名的回执<br>`special:receipt_comes_unsigned` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `reset_completed.js` | 遗忘完成<br>`special:reset_completed` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `review_becomes_standard.js` | 多出来的手续成了常例<br>`special:review_becomes_standard` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `review_lingers.js` | 多出来的一道手续<br>`special:review_lingers` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `route_accept_cost_due.js` | 路线的账<br>`special:route_accept_cost_due` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `route_confirmed.js` | 路线成形<br>`special:route_confirmed` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `route_second_window.js` | 第二扇窗<br>`special:route_second_window` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `route_survey_step.js` | 勘察：丈量大山的心脏<br>`special:route_survey_step` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `shift_ledger_discrepancy.js` | 班次账对不上<br>`special:shift_ledger_discrepancy` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `silo1_purge_exposed.js` | 整肃图谋被揭穿<br>`special:silo1_purge_exposed` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `silo1_purge_omen.js` | 本地整肃征兆<br>`special:silo1_purge_omen` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `silo1_purge_softened.js` | 被动过的名册<br>`special:silo1_purge_softened` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `silo1_ultimatum_cross.js` | 一号地堡通牒<br>`special:silo1_ultimatum_cross` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `strike_reconnaissance.js` | 外部投送侦察<br>`special:strike_reconnaissance` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `termination_channel_disrupted.js` | 终止信道被干扰<br>`special:termination_channel_disrupted` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `termination_channel_test.js` | 终止链路自检<br>`special:termination_channel_test` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `verification_receipt.js` | 核验回执<br>`special:verification_receipt` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `wall_gets_a_second_review.js` | 墙又退回一页<br>`special:wall_gets_a_second_review` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `wall_locks_from_inside.js` | 门从里面闩死了<br>`special:wall_locks_from_inside` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `fracture_confirmed.js` | 断层确认<br>`special:fracture_confirmed` | 5/5 | 1/1 | 88 | 双口径 |
| special | `underground_coordination.js` | 地下协调网络<br>`special:underground_coordination` | 5/14 | 5/6 | 81 | 双口径 |
| special | `negotiation_compromise_weight.js` | 妥协的分量<br>`special:negotiation_compromise_weight` | 0/0 | 6/6 | 43 | 仅 normal |
| special | `open_discourse_milestone.js` | 开放表达里程碑<br>`special:open_discourse_milestone` | 3/5 | 11/11 | 33 | 双口径 |
| special | `public_cleaning_sentence.js` | 公开清洁判决<br>`special:public_cleaning_sentence` | 3/3 | 11/11 | 33 | 双口径 |
| special | `pro_foreign_awakening.js` | 亲外思潮觉醒<br>`special:pro_foreign_awakening` | 8/8 | 14/16 | 28 | 双口径 |
| special | `negotiation_rupture_echo.js` | 断线的回声<br>`special:negotiation_rupture_echo` | 0/0 | 21/21 | 39 | 仅 normal |
| special | `info_fact_fading.js` | 淡忘预警<br>`special:info_fact_fading` | 0/0 | 33/33 | 95 | 仅 normal |
| special | `volunteers_stop_asking.js` | 想走的人不再来问<br>`special:volunteers_stop_asking` | 0/0 | 33/33 | 54 | 仅 normal |
| special | `silo1_fallout.js` | 静默余波<br>`special:silo1_fallout` | 32/32 | 34/34 | 97 | 双口径 |
| special | `archive_purge_order.js` | 档案清洗令<br>`special:archive_purge_order` | 35/105 | 35/105 | 1 | 双口径 |
| special | `archive_salvage_operation.js` | 档案打捞<br>`special:archive_salvage_operation` | 35/694 | 35/699 | 18 | 双口径 |
| special | `bailiff_dispatch_evidence_a.js` | 法警调度记录：深夜调令<br>`special:bailiff_dispatch_evidence_a` | 0/0 | 35/35 | 11 | 仅 normal |
| special | `bailiff_dispatch_evidence_b.js` | 法警调度记录：越区执法<br>`special:bailiff_dispatch_evidence_b` | 0/0 | 35/35 | 2 | 仅 normal |
| special | `charter_decline_reroute.js` | 材料流向市长圈层<br>`special:charter_decline_reroute` | 0/0 | 35/35 | 5 | 仅 normal |
| special | `copies_distributed.js` | 副本离手<br>`special:copies_distributed` | 0/0 | 35/35 | 16 | 仅 normal |
| special | `crosscheck_goes_void.js` | 核对就此作废<br>`special:crosscheck_goes_void` | 0/0 | 35/35 | 47 | 仅 normal |
| special | `crosscheck_under_inquiry.js` | 只剩下一卷<br>`special:crosscheck_under_inquiry` | 0/0 | 35/35 | 44 | 仅 normal |
| special | `custody_trail_goes_cold.js` | 材料彻底失去下落<br>`special:custody_trail_goes_cold` | 0/0 | 35/35 | 48 | 仅 normal |
| special | `custody_window_closes.js` | 这条队不在了<br>`special:custody_window_closes` | 0/0 | 35/35 | 45 | 仅 normal |
| special | `departure_willingness.js` | 想走的人<br>`special:departure_willingness` | 35/105 | 35/105 | 24 | 双口径 |
| special | `distortion_goes_unchecked.js` | 没人再对原件<br>`special:distortion_goes_unchecked` | 0/0 | 35/35 | 39 | 仅 normal |
| special | `distortion_sets_in.js` | 走样的版本成了唯一版本<br>`special:distortion_sets_in` | 0/0 | 35/35 | 42 | 仅 normal |
| special | `energy_rolling_blackout.js` | 分区轮流停电<br>`special:energy_rolling_blackout` | 35/764 | 35/768 | 8 | 双口径 |
| special | `evidence_custody_delay.js` | 延迟执行<br>`special:evidence_custody_delay` | 0/0 | 35/35 | 37 | 仅 normal |
| special | `first_receiver_verifies.js` | 接收者核验<br>`special:first_receiver_verifies` | 0/0 | 35/35 | 52 | 仅 normal |
| special | `geothermal_surge.js` | 地热脉冲<br>`special:geothermal_surge` | 35/687 | 35/698 | 18 | 双口径 |
| special | `grief_release_ritual.js` | 灾后互助<br>`special:grief_release_ritual` | 35/2010 | 35/2058 | 2 | 双口径 |
| special | `history_burden_awakened.js` | 历史包袱觉醒<br>`special:history_burden_awakened` | 35/105 | 35/105 | 1 | 双口径 |
| special | `hydroponics_mutant_strain.js` | 变异株选育<br>`special:hydroponics_mutant_strain` | 35/105 | 35/105 | 18 | 双口径 |
| special | `independent_receivers_met.js` | 独立接收者达标<br>`special:independent_receivers_met` | 0/0 | 35/35 | 2 | 仅 normal |
| special | `intermediary_turns_away.js` | 中间人改口<br>`special:intermediary_turns_away` | 0/0 | 35/35 | 37 | 仅 normal |
| special | `judicial_crosscheck.js` | 案卷对上了<br>`special:judicial_crosscheck` | 0/0 | 35/37 | 41 | 仅 normal |
| special | `labor_conscription.js` | 强制轮班<br>`special:labor_conscription` | 35/457 | 35/470 | 50 | 双口径 |
| special | `line_routine_checksum.js` | 例行校验<br>`special:line_routine_checksum` | 0/0 | 35/35 | 42 | 仅 normal |
| special | `living_chain_confirmed.js` | 活链确认<br>`special:living_chain_confirmed` | 0/0 | 35/35 | 13 | 仅 normal |
| special | `materials_cannibalization.js` | 底层设施拆解<br>`special:materials_cannibalization` | 35/803 | 35/805 | 2 | 双口径 |
| special | `mayor_evidence_step.js` | 喂证：责任链材料进 Mayor 圈层<br>`special:mayor_evidence_step` | 0/0 | 35/1152 | 1 | 仅 normal |
| special | `network_data_cache.js` | 邻堡数据缓存<br>`special:network_data_cache` | 35/35 | 35/35 | 25 | 双口径 |
| special | `normalcy_hardens.js` | 常态硬化<br>`special:normalcy_hardens` | 35/432 | 35/444 | 37 | 双口径 |
| special | `order_chain_breach.js` | 规则断点<br>`special:order_chain_breach` | 0/0 | 35/35 | 1 | 仅 normal |
| special | `outside_signal.js` | 接收到外部信号<br>`special:outside_signal` | 35/803 | 35/839 | 1 | 双口径 |
| special | `pre_fall_choice.js` | 覆灭前夕：最后一次先听谁的<br>`special:pre_fall_choice` | 33/66 | 35/69 | 85 | 双口径 |
| special | `pre_fall_echo.js` | 那一夜的余波<br>`special:pre_fall_echo` | 0/0 | 35/35 | 88 | 仅 normal |
| special | `receiver_backs_off.js` | 把手缩了回去<br>`special:receiver_backs_off` | 0/0 | 35/35 | 31 | 仅 normal |
| special | `replication_progress.js` | 复制推进<br>`special:replication_progress` | 0/0 | 35/1117 | 1 | 仅 normal |
| special | `requisition_held_at_desk.js` | 领用单压在桌上<br>`special:requisition_held_at_desk` | 0/0 | 35/35 | 24 | 仅 normal |
| special | `reset_omen_census.js` | 异常普查<br>`special:reset_omen_census` | 35/105 | 35/105 | 13 | 双口径 |
| special | `retelling_distortion.js` | 走样的转述<br>`special:retelling_distortion` | 0/0 | 35/35 | 37 | 仅 normal |
| special | `roster_checked_again.js` | 名册又被核了一遍<br>`special:roster_checked_again` | 0/0 | 35/35 | 46 | 仅 normal |
| special | `share_meets_closed_door.js` | 递不进去<br>`special:share_meets_closed_door` | 0/0 | 35/35 | 6 | 仅 normal |
| special | `silo18_digging_signal.js` | IT 信号：地层掘进震动<br>`special:silo18_digging_signal` | 35/70 | 35/70 | 50 | 双口径 |
| special | `silo18_green_reconnaissance.js` | 侦察数据外泄：毒区之外有绿色<br>`special:silo18_green_reconnaissance` | 35/70 | 35/70 | 65 | 双口径 |
| special | `silo18_refuser_crossed.js` | 强信号：拒洁者走出了视野<br>`special:silo18_refuser_crossed` | 35/70 | 35/70 | 16 | 双口径 |
| special | `silo18_rumor_it_takeover.js` | 谣言：邻堡市长暴毙，IT 接管<br>`special:silo18_rumor_it_takeover` | 35/70 | 35/70 | 7 | 双口径 |
| special | `silo18_rumor_regime.js` | 谣言：邻堡政权更迭<br>`special:silo18_rumor_regime` | 35/70 | 35/70 | 39 | 双口径 |
| special | `silo18_rumor_sheriff.js` | 谣言：邻堡治安官出堡清洁<br>`special:silo18_rumor_sheriff` | 35/70 | 35/70 | 4 | 双口径 |
| special | `silo18_rumor_uprising.js` | 谣言：邻堡起义被镇压<br>`special:silo18_rumor_uprising` | 35/70 | 35/70 | 29 | 双口径 |
| special | `silo18_silence.js` | 邻堡静默<br>`special:silo18_silence` | 34/68 | 35/70 | 79 | 双口径 |
| special | `stairwell_rumor_cascade.js` | 楼梯间流言网<br>`special:stairwell_rumor_cascade` | 35/102 | 35/105 | 25 | 双口径 |
| special | `structural_reinforcement.js` | 底层结构加固<br>`special:structural_reinforcement` | 35/158 | 35/166 | 25 | 双口径 |
| special | `terms_thin_out.js` | 条款少了几个名字<br>`special:terms_thin_out` | 0/0 | 35/35 | 45 | 仅 normal |
| special | `ultimatum_aftermath.js` | 通牒余波<br>`special:ultimatum_aftermath` | 35/35 | 35/35 | 52 | 双口径 |

## 附录 B：内容动作卡逐张状态（71 张）

| 文件 | 内容 | 动作 ID | 状态 | 下发 | 可点 | 点击 |
|---|---|---|---|---|---|---|
| `accusation_stand_with_drafters.js` | 留在起草桌旁 | `ACCUSATION_STAND_WITH_DRAFTERS` | 从未下发 | 0 | 0 | 0 |
| `advance_party_dispatch.js` | 先遣出发 | `ADVANCE_PARTY_DISPATCH` | 从未下发 | 0 | 0 | 0 |
| `charter_contact_accept.js` | 接受：把断点交给程序 | `CHARTER_CONTACT_ACCEPT` | 可点但未被点击 | 35 | 35 | 0 |
| `charter_contact_decline.js` | 拒绝：材料另寻出路 | `CHARTER_CONTACT_DECLINE` | 可点并已执行 | 35 | 35 | 35 |
| `charter_contact_defer.js` | 暂缓：先不回应 | `CHARTER_CONTACT_DEFER` | 可点但未被点击 | 35 | 35 | 0 |
| `charter_contact_offer.js` | 接触：程序派联系人 | `CHARTER_CONTACT_OFFER` | 可点并已执行 | 35 | 35 | 35 |
| `charter_second_accept.js` | 再接受：把起草会重新点起来 | `CHARTER_SECOND_ACCEPT` | 从未下发 | 0 | 0 | 0 |
| `charter_second_decline.js` | 再拒绝：这一次把门带上 | `CHARTER_SECOND_DECLINE` | 从未下发 | 0 | 0 | 0 |
| `checksum_reopen_line.js` | 重开例行校验 | `CHECKSUM_REOPEN_LINE` | 从未下发 | 0 | 0 | 0 |
| `citation_trace_source.js` | 翻到那一页 | `CITATION_TRACE_SOURCE` | 从未下发 | 0 | 0 | 0 |
| `crosscheck_request_copy.js` | 调阅副本 | `CROSSCHECK_REQUEST_COPY` | 可点并已执行 | 265 | 199 | 34 |
| `custody_request_receipt.js` | 索要转出回执 | `CUSTODY_REQUEST_RECEIPT` | 可点并已执行 | 312 | 228 | 34 |
| `distortion_restore_original.js` | 重贴原件 | `DISTORTION_RESTORE_ORIGINAL` | 可点并已执行 | 38 | 38 | 35 |
| `escape_departure_launch.js` | 出发 | `ESCAPE_DEPARTURE_LAUNCH` | 从未下发 | 0 | 0 | 0 |
| `escape_drill.js` | 演练 | `ESCAPE_DRILL` | 可点并已执行 | 3201 | 2430 | 564 |
| `escape_negotiation_guarantee.js` | 磋商：给出可信的保障 | `ESCAPE_NEGOTIATION_GUARANTEE` | 从未下发 | 0 | 0 | 0 |
| `escape_plan_agricultural.js` | 预案对接：农业 | `ESCAPE_PLAN_AGRICULTURAL` | 从未下发 | 0 | 0 | 0 |
| `escape_plan_mechanical.js` | 预案对接：机械 | `ESCAPE_PLAN_MECHANICAL` | 从未下发 | 0 | 0 | 0 |
| `escape_plan_medical.js` | 预案对接：医疗 | `ESCAPE_PLAN_MEDICAL` | 从未下发 | 0 | 0 | 0 |
| `escape_plan_mines.js` | 预案对接：矿业 | `ESCAPE_PLAN_MINES` | 从未下发 | 0 | 0 | 0 |
| `escape_plan_order.js` | 预案对接：秩序 | `ESCAPE_PLAN_ORDER` | 从未下发 | 0 | 0 | 0 |
| `escape_plan_supply.js` | 预案对接：补给 | `ESCAPE_PLAN_SUPPLY` | 从未下发 | 0 | 0 | 0 |
| `escape_prep_care.js` | 照护准备 | `ESCAPE_PREP_CARE` | 从未下发 | 0 | 0 | 0 |
| `escape_prep_production.js` | 生产起点 | `ESCAPE_PREP_PRODUCTION` | 从未下发 | 0 | 0 | 0 |
| `escape_prep_suit_repair.js` | 暗中修复防护服 | `ESCAPE_PREP_SUIT_REPAIR` | 从未下发 | 0 | 0 | 0 |
| `escape_prep_suit_warehouse.js` | 防护服库开启 | `ESCAPE_PREP_SUIT_WAREHOUSE` | 可点并已执行 | 137 | 137 | 129 |
| `escape_prep_transfer_materials.js` | 划拨：封存装备材料 | `ESCAPE_PREP_TRANSFER_MATERIALS` | 从未下发 | 0 | 0 | 0 |
| `escape_prep_transfer_supplies.js` | 划拨：封存便携补给 | `ESCAPE_PREP_TRANSFER_SUPPLIES` | 从未下发 | 0 | 0 | 0 |
| `escape_reception_stocking.js` | 接应点囤备 | `ESCAPE_RECEPTION_STOCKING` | 从未下发 | 0 | 0 | 0 |
| `escape_spillover_cross_signal.js` | 信道：跨堡信号 | `ESCAPE_SPILLOVER_CROSS_SIGNAL` | 可点并已执行 | 2055 | 1769 | 776 |
| `escape_spillover_it_line.js` | 信道：IT 专线夹带 | `ESCAPE_SPILLOVER_IT_LINE` | 可点并已执行 | 1468 | 1356 | 804 |
| `escape_spillover_package_conceal.js` | 封装：隐匿与交接 | `ESCAPE_SPILLOVER_PACKAGE_CONCEAL` | 可点并已执行 | 315 | 210 | 35 |
| `escape_spillover_package_counter.js` | 封装：反制方法 | `ESCAPE_SPILLOVER_PACKAGE_COUNTER` | 可点并已执行 | 175 | 105 | 35 |
| `escape_spillover_package_facts.js` | 封装：事实与来源 | `ESCAPE_SPILLOVER_PACKAGE_FACTS` | 可点并已执行 | 35 | 35 | 35 |
| `escape_spillover_package_relay.js` | 封装：再传递 | `ESCAPE_SPILLOVER_PACKAGE_RELAY` | 可点并已执行 | 105 | 70 | 35 |
| `escape_spillover_package_verify.js` | 封装：独立核验 | `ESCAPE_SPILLOVER_PACKAGE_VERIFY` | 可点并已执行 | 210 | 140 | 35 |
| `escape_spillover_physical.js` | 信道：实体交接 | `ESCAPE_SPILLOVER_PHYSICAL` | 可点并已执行 | 973 | 943 | 613 |
| `escape_spillover_send_cross_signal.js` | 投递：定向波束 | `ESCAPE_SPILLOVER_SEND_CROSS_SIGNAL` | 可点并已执行 | 8007 | 5030 | 81 |
| `escape_spillover_send_it_line.js` | 投递：专线夹带 | `ESCAPE_SPILLOVER_SEND_IT_LINE` | 可点并已执行 | 8007 | 5030 | 721 |
| `escape_spillover_send_physical.js` | 投递：实体交接 | `ESCAPE_SPILLOVER_SEND_PHYSICAL` | 可点并已执行 | 8007 | 4253 | 155 |
| `escape_window_orderly.js` | 有序占用撤离通道 | `ESCAPE_WINDOW_ORDERLY` | 从未下发 | 0 | 0 | 0 |
| `escape_window_riot.js` | 全面暴乱 | `ESCAPE_WINDOW_RIOT` | 从未下发 | 0 | 0 | 0 |
| `expose_execution_failure.js` | 公开执行失败 | `expose_execution_failure` | 可点但未被点击 | 8851 | 70 | 0 |
| `investigate_dispatch.js` | 定向调查：法警调度 | `investigate_dispatch` | 可点并已执行 | 8851 | 105 | 35 |
| `legitimacy_survey.js` | 接触：调查居民实际信任谁 | `LEGITIMACY_SURVEY` | 从未下发 | 0 | 0 | 0 |
| `mayor_ally_accept.js` | 接受：把他当部分盟友 | `MAYOR_ALLY_ACCEPT` | 从未下发 | 0 | 0 | 0 |
| `mayor_ally_bypass.js` | 绕过：他不知道真相，所以不可用 | `MAYOR_ALLY_BYPASS` | 从未下发 | 0 | 0 | 0 |
| `negotiation_hands_off.js` | 抉择：不接管，带组织离开 | `NEGOTIATION_HANDS_OFF` | 可点并已执行 | 10 | 10 | 10 |
| `negotiation_offer_terms.js` | 谈判：把条款摆上桌面 | `NEGOTIATION_OFFER_TERMS` | 可点但未被点击 | 3248 | 2178 | 0 |
| `negotiation_open_channel.js` | 谈判：搭上市长办公室的秘密线路 | `NEGOTIATION_OPEN_CHANNEL` | 可点并已执行 | 69 | 58 | 35 |
| `negotiation_probe.js` | 谈判：再递一轮话 | `NEGOTIATION_PROBE` | 可点并已执行 | 1220 | 1207 | 1048 |
| `negotiation_takeover.js` | 抉择：接管市长职位 | `NEGOTIATION_TAKEOVER` | 可点但未被点击 | 774 | 10 | 0 |
| `pre_fall_loyalty_mobilization.js` | 以全面忠诚动员换取秩序 | `PRE_FALL_LOYALTY_MOBILIZATION` | 可点但未被点击 | 35 | 35 | 0 |
| `pre_fall_open_inquiry.js` | 维持最低秩序，公开质询照常 | `PRE_FALL_OPEN_INQUIRY` | 可点但未被点击 | 35 | 35 | 0 |
| `pre_fall_total_riot.js` | 以立即全面暴乱证明开放 | `PRE_FALL_TOTAL_RIOT` | 可点并已执行 | 35 | 35 | 35 |
| `publish_evidence.js` | 公开发布证据 | `publish_evidence` | 下发但从未可点 | 6826 | 0 | 0 |
| `purge_plot_leak.js` | 把清点的时间讲出去 | `PURGE_PLOT_LEAK` | 从未下发 | 0 | 0 | 0 |
| `receiver_verify_accompany.js` | 陪同回查 | `RECEIVER_VERIFY_ACCOMPANY` | 可点并已执行 | 105 | 105 | 35 |
| `reset_countermeasure_offer.js` | 分发托管 | `RESET_COUNTERMEASURE_OFFER` | 可点并已执行 | 35 | 35 | 35 |
| `review_accept_extra_step.js` | 把复核手续走完 | `REVIEW_ACCEPT_EXTRA_STEP` | 从未下发 | 0 | 0 | 0 |
| `route_survey_accept.js` | 接受：开始勘察路线 | `ROUTE_SURVEY_ACCEPT` | 从未下发 | 0 | 0 | 0 |
| `route_survey_decline.js` | 拒绝：现在还不是时候 | `ROUTE_SURVEY_DECLINE` | 从未下发 | 0 | 0 | 0 |
| `route_survey_defer.js` | 暂缓：先把别的事做完 | `ROUTE_SURVEY_DEFER` | 从未下发 | 0 | 0 | 0 |
| `route_survey_offer.js` | 接触：机械侧的路线勘察 | `ROUTE_SURVEY_OFFER` | 从未下发 | 0 | 0 | 0 |
| `route_survey_reaccept.js` | 再接受：挑更险的时辰重新丈量 | `ROUTE_SURVEY_REACCEPT` | 从未下发 | 0 | 0 | 0 |
| `silo1_purge_countermeasure.js` | 复核夜的两页名册 | `PURGE_ROSTER_TAMPER` | 从未下发 | 0 | 0 | 0 |
| `succession_pure_rule.js` | 继承抉择：接受纯粹人治 | `SUCCESSION_PURE_RULE` | 从未下发 | 0 | 0 | 0 |
| `succession_seed_procedure.js` | 继承抉择：埋程序种子 | `SUCCESSION_SEED_PROCEDURE` | 从未下发 | 0 | 0 | 0 |
| `termination_channel_jam.js` | 值夜里的一次检修 | `TERMINATION_CHANNEL_JAM` | 从未下发 | 0 | 0 | 0 |
| `verify_evidence.js` | 核验档案 | `verify_evidence` | 可点并已执行 | 35 | 35 | 35 |
| `wall_resubmit_with_note.js` | 附说明重递 | `WALL_RESUBMIT_WITH_NOTE` | 从未下发 | 0 | 0 | 0 |
