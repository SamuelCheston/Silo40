# Silo40 内容可达性审计（五组：`2fd8cae` → `babeabc` → `a5bdd2b` ×2 → `1f93e91` AP 放开）

> 审计对象：`/home/lnb/Silo40`。只记录“实测碰不到”的客观事实与成因，不含修改建议；未改动任何机制代码。
> 每组矩阵相同：5 个种子（2300–2304）× 7 条路线 × 2 个口径 = 70 局。
> **五组绑定与口径**：
> 1. 第一组 `2fd8cae`：96 月上限，修复后 click-all（同组取排序首项）
> 2. 第二组 `babeabc`：96 月上限，同上（含撤离链/信息桥/EXCLUSIONIST 三条修复）
> 3. 第三组 `a5bdd2b`：96 月上限，同组互斥轮换
> 4. 第四组 `a5bdd2b`：无时长窗口（跑到终局事件，安全护栏 1200 月），同组互斥轮换
> 5. 第五组 `1f93e91`（ADR-0023 玩家 AP 放开）：无时长窗口、跑到终局、同组互斥轮换；另附 96 月口径的动作卡与首 16 月对照（§26–28）
> 第一、二组数据原文保留；第三、四组见后半部分，附录 E/F 分别为两组全量事件表。

> 第五组（AP 放开）见文末 §21–28；前四组表保留作对照。

## 五组结论速览

| 指标 | 1组 2fd8cae 96月 | 2组 babeabc 96月 | 3组 a5bdd2b 96月 | 4组 a5bdd2b 终局 | 5组 1f93e91 AP放开终局 |
|---|---|---|---|---|---|
| 内容事件定义 | 212 | 213 | 213 | 213 | 213 |
| 双口径都触发 | 52 | 52 | 52 | 52 | 20 |
| 仅 normal 触发 | 57 | 60 | 93 | 93 | 34 |
| **双口径均未触发** | **103** | **101** | **68** | **68** | **127** |
| 结算结局 | FRACTURE 4 / 未结算 66 | FRACTURE 4 / 未结算 66 | FRACTURE 3 / 未结算 67 | EXCLUSIONIST 61 / FRACTURE 6 / TIME 3 | INFORMATION 25 / EXCLUSIONIST 37 / PERSONAL_RULE 3 / FRACTURE 5 |

**关键结论**
- 103（上界）→ 101（三修复）→ 68（同组轮换）→ 68（无窗口）→ 127（AP 放开后早结算截断）。
- 原 99 条“修完仍不可达”拆解：**32 条策略假阴性**（同组固定首项）、**0 条 96 月截断**、**67 条在轮换+终局后仍不可达**。
- 96 月上限没有藏住内容事件：第三、四组事件可达性只差 2 条 fracture 事件的 normal 局数各 +1；它藏住的是终局结算。
- Y130M1 的 `silo1_destroyed_signal` 是真正的终局时钟（第 97 月），第四组全部 70 局在第 97–98 月结算；主导结局为 EXCLUSIONIST《深闭》61 局。
- 第五组只放开玩家 AP：正常口径 35 局全部 13–16 月结算，**结局从 0 种结算变为 3 种**；96 月口径同 16 月地平线内动作卡可点→已点 79%→93%、内容事件 50→54。总触达下降是早结算截断，不是 AP 或内容退化（§26–28）。

---

# 第一轮：基线 `2fd8cae`（保留原文）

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

## 4. 只有 normal 口径触发（57 条）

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

---

# 第二轮：基线 `babeabc`（含三条修复）

> 第二轮绑定 `origin/main` **babeabc**（起跑时最新）。它已包含三条修复：撤离链 `2901848`、信息桥 `ec2b1be`、EXCLUSIONIST 权重 `f4f015e`；同一提交内还含堡外解体规模修复 `ba6ca50`。
> 矩阵与第一轮完全相同：5 个种子（2300–2304）× 7 条路线 × 2 个口径 = 70 局，单局上限 96 月。
> 第一轮（`2fd8cae`）数据原样保留在上文，本节只追加第二轮结果与两轮对照。

## 9. 第二轮总览与终局

| 指标 | 第一轮 `2fd8cae` | 第二轮 `babeabc` |
|---|---|---|
| 内容事件定义 | 212 | 213 |
| 双口径都触发 | 52 | 52 |
| 只有 normal 触发 | 57 | 60 |
| 只有 zero-input 触发 | 0 | 0 |
| **双口径均未触发** | **103** | **101** |
| 其中：被修复覆盖 | — | 4 |
| 其中：修完仍不可达（旧 never 仍 never） | — | 99 |
| 反向变化（旧可达 → 现 never） | — | 2 |

第二轮的“双口径均未触发”是 **101** 条，不是第一轮的 103。第一轮的 103 只能作为上界：其中 4 条已被覆盖，99 条仍碰不到，另有 2 条从可达转为不可达（含 1 条本轮新增定义）。

### 9.1 终局

| 结局 | 第一轮 zero | 第一轮 normal | 第二轮 zero | 第二轮 normal |
|---|---|---|---|---|
| INFORMATION《共证》 | 0 | 0 | 0 | 0 |
| REBELLION《越岭》 | 0 | 0 | 0 | 0 |
| RULE_OF_LAW《公议》 | 0 | 0 | 0 | 0 |
| TIME《无人裁决》 | 0 | 0 | 0 | 0 |
| PERSONAL_RULE《人治》 | 0 | 0 | 0 | 0 |
| EXCLUSIONIST《深闭》 | 0 | 0 | 0 | 0 |
| RESET《遗忘》 | 0 | 0 | 0 | 0 |
| FRACTURE《断层》 | 3 | 1 | 3 | 1 |
| DEATH《寂堡》 | 0 | 0 | 0 | 0 |
| AGENT_COMPROMISED《除名》 | 0 | 0 | 0 | 0 |
| （到 96 月上限未结算） | 32 | 34 | 32 | 34 |

第二轮结算出的终局与月份：zero [76, 91, 96]；normal [78]。其余 66 局到 96 月上限未结算。RESET 与 EXCLUSIONIST 在第二轮仍为 0。

## 10. 被三条修复覆盖（4 条）

这些条目在第一轮两种口径都为 0，第二轮 normal 口径开始触发。它们全部落在撤离主线（A 组），由撤离链修复 `2901848` 打开入口。

| 文件 | 内容 | 第一轮 | 第二轮 normal 局/次 | 首月 | 所在组 |
|---|---|---|---|---|---|
| `escape_prep_suit_repair.js` | 暗中修复防护服<br>`player_actions:escape_prep_suit_repair` | never | 35/876 | 25 | A |
| `route_survey_decline.js` | 拒绝：现在还不是时候<br>`player_actions:route_survey_decline` | never | 35/35 | 24 | A |
| `route_survey_offer.js` | 接触：机械侧的路线勘察<br>`player_actions:route_survey_offer` | never | 35/35 | 24 | A |
| `route_second_window.js` | 第二扇窗<br>`special:route_second_window` | never | 35/35 | 32 | A |

覆盖的具体环节：`ROUTE_SURVEY_OFFER` 的 unlock 从“只认 Mechanical”改为 “Mechanical / Mines / IT 任一 ≥0.20”，固定 IT 主角因此能拿到勘察入口；`ESCAPE_PREP_SUIT_REPAIR` 的 unlock 从“只认 Mechanical≥0.25”改为 “Mechanical / IT 任一 ≥0.25”。`ROUTE_SURVEY_DECLINE` 与 `ROUTE_SECOND_WINDOW` 是入口打开后的拒绝支与后续第二扇窗。

## 11. 修完仍不可达（99 条）

按与第一轮相同的 8 组归类。计数只统计“第一轮 never、第二轮仍 never”的条目，不含反向变化的 2 条。

| 组 | 第一轮 never | 修复覆盖 | 第二轮仍 never |
|---|---|---|---|
| A · 撤离主线（路线勘察 → 开窗 → 出发 → 先遣） | 30 | 4 | 26 |
| B · 约章分支（策略固定选“拒绝”，接受支从未走到） | 21 | 0 | 21 |
| C · 市长 / 继承 / 谈判 / 灾前处置（分叉未选或前置未成立） | 14 | 0 | 14 |
| D · 公共事实链路（发布门槛 0.90 未达） | 9 | 0 | 9 |
| E · 身份痕迹 / 档案复查余波 | 13 | 0 | 13 |
| F · 1 号反应链（整肃 / 终止 / 投送） | 13 | 0 | 13 |
| G · 重置完成键（失手事实门） | 1 | 0 | 1 |
| H · 其余（阈值未达 / 策略未选） | 2 | 0 | 2 |
| **合计** | **103** | **4** | **99** |

### 11.1 仍不可达条目清单（99 条）

按组列出“第一轮 never、第二轮仍 never”的全部条目。成因与第一轮第 3 节相同；被覆盖率最高的 A 组仍有 26 条卡在入口之后的接受支/部门关系上。

| 组 | 文件 | 内容 | 键 |
|---|---|---|---|
| A | `advance_party_report.js` | 先遣回报 | `crisis:advance_party_report` |
| A | `advance_party_dispatch.js` | 先遣出发 | `player_actions:advance_party_dispatch` |
| A | `escape_departure_launch.js` | 出发 | `player_actions:escape_departure_launch` |
| A | `escape_negotiation_guarantee.js` | 磋商：给出可信的保障 | `player_actions:escape_negotiation_guarantee` |
| A | `escape_plan_agricultural.js` | 预案对接：农业 | `player_actions:escape_plan_agricultural` |
| A | `escape_plan_mechanical.js` | 预案对接：机械 | `player_actions:escape_plan_mechanical` |
| A | `escape_plan_medical.js` | 预案对接：医疗 | `player_actions:escape_plan_medical` |
| A | `escape_plan_mines.js` | 预案对接：矿业 | `player_actions:escape_plan_mines` |
| A | `escape_plan_order.js` | 预案对接：秩序 | `player_actions:escape_plan_order` |
| A | `escape_plan_supply.js` | 预案对接：补给 | `player_actions:escape_plan_supply` |
| A | `escape_prep_care.js` | 照护准备 | `player_actions:escape_prep_care` |
| A | `escape_prep_production.js` | 生产起点 | `player_actions:escape_prep_production` |
| A | `escape_prep_transfer_materials.js` | 划拨：封存装备材料 | `player_actions:escape_prep_transfer_materials` |
| A | `escape_prep_transfer_supplies.js` | 划拨：封存便携补给 | `player_actions:escape_prep_transfer_supplies` |
| A | `escape_reception_stocking.js` | 接应点囤备 | `player_actions:escape_reception_stocking` |
| A | `escape_window_orderly.js` | 有序占用撤离通道 | `player_actions:escape_window_orderly` |
| A | `escape_window_riot.js` | 全面暴乱 | `player_actions:escape_window_riot` |
| A | `route_survey_accept.js` | 接受：开始勘察路线 | `player_actions:route_survey_accept` |
| A | `route_survey_defer.js` | 暂缓：先把别的事做完 | `player_actions:route_survey_defer` |
| A | `route_survey_reaccept.js` | 再接受：挑更险的时辰重新丈量 | `player_actions:route_survey_reaccept` |
| A | `escape_window_open.js` | 开窗 | `special:escape_window_open` |
| A | `escape_window_orderly_yield.js` | 轮班表的利息 | `special:escape_window_orderly_yield` |
| A | `escape_window_riot_bill.js` | 账单的第二期 | `special:escape_window_riot_bill` |
| A | `route_accept_cost_due.js` | 路线的账 | `special:route_accept_cost_due` |
| A | `route_confirmed.js` | 路线成形 | `special:route_confirmed` |
| A | `route_survey_step.js` | 勘察：丈量大山的心脏 | `special:route_survey_step` |
| B | `charter_contact_accept.js` | 接受：把断点交给程序 | `player_actions:charter_contact_accept` |
| B | `charter_contact_defer.js` | 暂缓：先不回应 | `player_actions:charter_contact_defer` |
| B | `charter_second_accept.js` | 再接受：把起草会重新点起来 | `player_actions:charter_second_accept` |
| B | `charter_second_decline.js` | 再拒绝：这一次把门带上 | `player_actions:charter_second_decline` |
| B | `accusation_stand_with_drafters.js` | 留在起草桌旁 | `player_actions:accusation_stand_with_drafters` |
| B | `wall_resubmit_with_note.js` | 附说明重递 | `player_actions:wall_resubmit_with_note` |
| B | `review_accept_extra_step.js` | 把复核手续走完 | `player_actions:review_accept_extra_step` |
| B | `charter_accept_momentum.js` | 起草会的账 | `special:charter_accept_momentum` |
| B | `charter_defer_knock.js` | 第二次敲门 | `special:charter_defer_knock` |
| B | `charter_draft_convened.js` | 起草会议召开 | `special:charter_draft_convened` |
| B | `charter_draft_step.js` | 起草步骤：供证不代笔 | `special:charter_draft_step` |
| B | `charter_lock_day.js` | 锁定日 | `special:charter_lock_day` |
| B | `charter_supporter_accused.js` | 指控支持者 | `special:charter_supporter_accused` |
| B | `charter_window_expiry.js` | 约章动能流失 | `crisis:charter_window_expiry` |
| B | `clause_copies_circulate.js` | 条款抄本 | `special:clause_copies_circulate` |
| B | `copies_stall_at_one_floor.js` | 抄本停在某一层 | `special:copies_stall_at_one_floor` |
| B | `procedural_wall.js` | 程序派的墙 | `special:procedural_wall` |
| B | `wall_gets_a_second_review.js` | 墙又退回一页 | `special:wall_gets_a_second_review` |
| B | `wall_locks_from_inside.js` | 门从里面闩死了 | `special:wall_locks_from_inside` |
| B | `accusation_reaches_the_table.js` | 收走的是草稿 | `special:accusation_reaches_the_table` |
| B | `accusation_widens.js` | 名单继续变长 | `special:accusation_widens` |
| C | `legitimacy_survey.js` | 接触：调查居民实际信任谁 | `player_actions:legitimacy_survey` |
| C | `mayor_ally_accept.js` | 接受：把他当部分盟友 | `player_actions:mayor_ally_accept` |
| C | `mayor_ally_bypass.js` | 绕过：他不知道真相，所以不可用 | `player_actions:mayor_ally_bypass` |
| C | `negotiation_offer_terms.js` | 谈判：把条款摆上桌面 | `player_actions:negotiation_offer_terms` |
| C | `negotiation_takeover.js` | 抉择：接管市长职位 | `player_actions:negotiation_takeover` |
| C | `pre_fall_loyalty_mobilization.js` | 以全面忠诚动员换取秩序 | `player_actions:pre_fall_loyalty_mobilization` |
| C | `pre_fall_open_inquiry.js` | 维持最低秩序，公开质询照常 | `player_actions:pre_fall_open_inquiry` |
| C | `succession_pure_rule.js` | 继承抉择：接受纯粹人治 | `player_actions:succession_pure_rule` |
| C | `succession_seed_procedure.js` | 继承抉择：埋程序种子 | `player_actions:succession_seed_procedure` |
| C | `mayor_ally_price.js` | 盟友的价码 | `special:mayor_ally_price` |
| C | `mayor_bypass_drift.js` | 无人承接的秩序 | `special:mayor_bypass_drift` |
| C | `mayor_crisis_stage.js` | 危机给了市长舞台 | `special:mayor_crisis_stage` |
| C | `mayor_public_stand.js` | 公开担当时刻 | `special:mayor_public_stand` |
| C | `police_obedience_shift.js` | 警察转向 | `special:police_obedience_shift` |
| D | `publish_evidence.js` | 公开发布证据 | `player_actions:publish_evidence` |
| D | `public_fact_cross_dept.js` | 公共事实跨部门 | `special:public_fact_cross_dept` |
| D | `fact_cited_absent.js` | 不在场的引用 | `special:fact_cited_absent` |
| D | `citation_goes_unattributed.js` | 引用没有出处 | `special:citation_goes_unattributed` |
| D | `citation_goes_unanswered.js` | 出处彻底烂掉 | `special:citation_goes_unanswered` |
| D | `citation_trace_source.js` | 翻到那一页 | `player_actions:citation_trace_source` |
| D | `info_vigil_eve.js` | 守夜 | `special:info_vigil_eve` |
| D | `verification_receipt.js` | 核验回执 | `special:verification_receipt` |
| D | `receipt_comes_unsigned.js` | 没有署名的回执 | `special:receipt_comes_unsigned` |
| E | `identity_trace_accumulates.js` | 身份痕迹累积 | `special:identity_trace_accumulates` |
| E | `archive_review_opened.js` | 档案复查开始 | `special:archive_review_opened` |
| E | `archive_access_trail.js` | 调阅留痕 | `special:archive_access_trail` |
| E | `desk_temporarily_handed_over.js` | 职务暂时交接 | `special:desk_temporarily_handed_over` |
| E | `home_checked_while_out.js` | 你不在的时候 | `special:home_checked_while_out` |
| E | `identity_query_local.js` | 本地执法复核来历 | `special:identity_query_local` |
| E | `review_lingers.js` | 多出来的一道手续 | `special:review_lingers` |
| E | `review_becomes_standard.js` | 多出来的手续成了常例 | `special:review_becomes_standard` |
| E | `agent_erasure_staged.js` | 抹除已在准备 | `special:agent_erasure_staged` |
| E | `checksum_goes_silent.js` | 例行校验没有来 | `special:checksum_goes_silent` |
| E | `checksum_silence_holds.js` | 沉默被当成正常 | `special:checksum_silence_holds` |
| E | `shift_ledger_discrepancy.js` | 班次账对不上 | `special:shift_ledger_discrepancy` |
| E | `checksum_reopen_line.js` | 重开例行校验 | `player_actions:checksum_reopen_line` |
| F | `silo1_ultimatum_cross.js` | 一号地堡通牒 | `special:silo1_ultimatum_cross` |
| F | `silo1_purge_omen.js` | 本地整肃征兆 | `special:silo1_purge_omen` |
| F | `silo1_purge_exposed.js` | 整肃图谋被揭穿 | `special:silo1_purge_exposed` |
| F | `silo1_purge_execution.js` | 本地整肃执行 | `crisis:silo1_purge_execution` |
| F | `silo1_purge_softened.js` | 被动过的名册 | `special:silo1_purge_softened` |
| F | `termination_channel_test.js` | 终止链路自检 | `special:termination_channel_test` |
| F | `termination_channel_disrupted.js` | 终止信道被干扰 | `special:termination_channel_disrupted` |
| F | `termination_release.js` | 终止投放生效 | `crisis:termination_release` |
| F | `strike_reconnaissance.js` | 外部投送侦察 | `special:strike_reconnaissance` |
| F | `bombing_terminal.js` | 远程投送打击 | `crisis:bombing_terminal` |
| F | `silo1_purge_countermeasure.js` | 复核夜的两页名册 | `player_actions:silo1_purge_countermeasure` |
| F | `purge_plot_leak.js` | 把清点的时间讲出去 | `player_actions:silo1_purge_plot_leak` |
| F | `termination_channel_jam.js` | 值夜里的一次检修 | `player_actions:termination_channel_jam` |
| G | `reset_completed.js` | 遗忘完成 | `special:reset_completed` |
| H | `last_interlock_warming.js` | 保障机制升温 | `special:last_interlock_warming` |
| H | `expose_execution_failure.js` | 公开执行失败 | `player_actions:expose_execution_failure` |

### 11.2 反向变化（2 条）

这些条目在第一轮可达，第二轮为 0。它们不是机制门控变化，而是同组互斥选择或本轮新增定义导致。

| 文件 | 内容 | 第一轮 | 第二轮 | 成因 |
|---|---|---|---|---|
| `escape_spillover_send_physical.js` | 投递：实体交接<br>`player_actions:escape_spillover_send_physical` | normal-only（34/155） | never | 与跨堡信号/IT 专线同组互斥；本轮 click-all 选了跨堡信号，实体交接可点但未被点击 |
| `route_survey_conduct.js` | 随行：把丈量走完<br>`player_actions:route_survey_conduct` | 新增定义 | never | 撤离链修复新增的零时长随行卡，依赖 `ROUTE_SURVEY_ACCEPT`；本策略固定选 DECLINE，accept 从未执行 |

## 12. 第二轮动作卡

内容定义里带 `player_action` 的卡共 **72** 张（第一轮 71 张，撤离链修复新增 `route_survey_conduct`）：实际下发过 **40** 张；从未下发 **32** 张；下发但从未可点 **1** 张；可点但未被点击 **11** 张。

### 12.1 从未下发的内容动作卡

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
| `route_survey_conduct.js` | `ROUTE_SURVEY_CONDUCT` | 随行：把丈量走完 | event_completed=player_actions:route_survey_accept | not(event_completed=special:route_survey_step) |
| `succession_pure_rule.js` | `SUCCESSION_PURE_RULE` | 继承抉择：接受纯粹人治 | event_completed=special:mayor_public_stand | not(event_completed=player_actions:succession_seed_procedure) |
| `succession_seed_procedure.js` | `SUCCESSION_SEED_PROCEDURE` | 继承抉择：埋程序种子 | event_completed=special:mayor_public_stand | not(event_completed=player_actions:succession_pure_rule) |
| `termination_channel_jam.js` | `TERMINATION_CHANNEL_JAM` | 值夜里的一次检修 | all(event_completed=special:termination_channel_test & any(relation=Mechanical;min=0.2 | relation=IT;min=0.2)) | - |
| `wall_resubmit_with_note.js` | `WALL_RESUBMIT_WITH_NOTE` | 附说明重递 | event_completed=special:wall_gets_a_second_review | - |

### 12.2 下发但从未可点

| 卡 | 来源 | 下发 | 可点 | gate 声明 | 未可点的具体环节 |
|---|---|---|---|---|---|
| `publish_evidence` | content | 6753 | 0 | 需要档案唤醒阶段 | 内容自身 canTrigger 要求 B≥0.90 且已核验；gate 的 unlock（archive_awakened）已满足，所以卡会下发，但可点条件始终不成立 |
| `SILO1_DECEIVE` | silo1 | 8858 | 0 | 需要宣传力度达到 1；身份已进入抹除准备期 | 可用条件要求 propaganda_level≥1；本次为 0 |
| `action_publicize_faction` | static | 44 | 0 | 需要政治威望达到 80 | 需派系领袖且 political_prestige≥80；本次无派系 |
| `STATION_DECEIVE` | station | 8858 | 0 | 需要宣传力度达到 1；身份已进入抹除准备期 | 可用条件要求 propaganda_level≥1；本次为 0 |
| `STATION_INFILTRATE` | station | 8858 | 0 | 需要 Mechanical 关系达到 0.20；身份已进入抹除准备期 | 可用条件要求 Mechanical≥0.20；本次未达到 |

### 12.3 可点但未被点击

| 卡 | 来源 | 下发 | 可点 | 点击 | 备注 |
|---|---|---|---|---|---|
| `CHARTER_CONTACT_ACCEPT` | content | 35 | 35 | 0 | 与 DECLINE 同组互斥，策略固定选 DECLINE |
| `CHARTER_CONTACT_DEFER` | content | 35 | 35 | 0 | 与 DECLINE 同组互斥，策略固定选 DECLINE |
| `ESCAPE_SPILLOVER_SEND_PHYSICAL` | content | 7909 | 4093 | 0 | 与跨堡信号/IT 专线同组互斥，本轮选了跨堡信号 |
| `NEGOTIATION_OFFER_TERMS` | content | 2836 | 1880 | 0 | 与 HANDS_OFF 同组互斥 |
| `NEGOTIATION_TAKEOVER` | content | 476 | 9 | 0 | 与 HANDS_OFF 同组互斥 |
| `PRE_FALL_LOYALTY_MOBILIZATION` | content | 34 | 34 | 0 | 与 TOTAL_RIOT 同组互斥 |
| `PRE_FALL_OPEN_INQUIRY` | content | 34 | 34 | 0 | 与 TOTAL_RIOT 同组互斥 |
| `ROUTE_SURVEY_ACCEPT` | content | 35 | 35 | 0 | 与 DECLINE 同组互斥，策略固定选 DECLINE（本轮新增：入口已下发，但接受支未被点击） |
| `ROUTE_SURVEY_DEFER` | content | 35 | 35 | 0 | 与 DECLINE 同组互斥，策略固定选 DECLINE |
| `ROUTE_SURVEY_REACCEPT` | content | 5905 | 3761 | 0 | route_second_window 已解锁，但同优先级下未被选中 |
| `expose_execution_failure` | content | 8753 | 70 | 0 | 独立卡，AP 预算内未被选中 |
| `IT_COVER_UP` | static | 8963 | 280 | 0 | 职务卡排在 active 优先级最后，AP 被更高优先级卡占满 |
| `IT_SURVEILLANCE` | static | 8963 | 315 | 0 | 职务卡排在 active 优先级最后，AP 被更高优先级卡占满 |
| `action_join_faction` | static | 1046 | 19 | 0 | 需 AP≥10 且无派系时可点，点到用尽时未选中 |
| `action_merge_faction` | static | 1046 | 11 | 0 | 需 AP≥15 且派系领袖，未选中 |

### 12.4 静态 / 职业 / 驻地 / 一号操作卡

| 卡 | 来源 | 类型 | 下发 | 可点 | 点击 | 结论 |
|---|---|---|---|---|---|---|
| `SILO1_DECEIVE` | silo1 | SILO1_OPERATION | 8858 | 0 | 0 | 从未可点 |
| `IT_COVER_UP` | static | PROFESSION_ACTION | 8963 | 280 | 0 | 可点但未被点击 |
| `IT_SURVEILLANCE` | static | PROFESSION_ACTION | 8963 | 315 | 0 | 可点但未被点击 |
| `action_build_connection` | static | BUILD_CONNECTION | 8963 | 2047 | 35 | 已执行 |
| `action_gather_info` | static | GATHER_INFO | 8998 | 5865 | 35 | 已执行 |
| `action_join_faction` | static | JOIN_FACTION | 1046 | 19 | 0 | 可点但未被点击 |
| `action_merge_faction` | static | MERGE_FACTION | 1046 | 11 | 0 | 可点但未被点击 |
| `action_publicize_faction` | static | PUBLICIZE_FACTION | 44 | 0 | 0 | 从未可点 |
| `action_share_info` | static | SHARE_INFO | 8963 | 4202 | 245 | 已执行 |
| `STATION_DECEIVE` | station | STATION_OPERATION | 8858 | 0 | 0 | 从未可点 |
| `STATION_INFILTRATE` | station | STATION_OPERATION | 8858 | 0 | 0 | 从未可点 |
| `STATION_INTEL` | station | STATION_OPERATION | 8963 | 354 | 35 | 已执行 |

### 12.5 从未下发的静态 / 操作卡

| 卡 | unlock 声明 | available 声明 | gate 说明 |
|---|---|---|---|
| `STATION_TRADE` | relation=Supply;min=0.2 | all(stage≥first_signal & metric=identity_erasure_stage;max=0) | 需要先建立驻地阶段进度；身份已进入抹除准备期 |
| `action_conduct_propaganda` | relation=Mayor;min=0.15 | stage≥first_signal | 需要先建立驻地阶段进度 |
| `action_found_faction` | - | all(metric=political_prestige;min=50 & metric=ideology_intensity;min=0.25) | 需要政治威望 ≥ 50 且意识形态强度 ≥ 0.25 |
| `action_incite_rebellion` | metric=political_prestige;min=60 | relation=Mayor;min=0.25 | 需要 Mayor 关系达到 0.25 |
| `action_silent_probe` | - | metric=identity_location_lock;max=0 | 需要特质：隐秘行事；例行核查期间不便前往 |

## 13. 两轮差异的机制解释

**撤离链（`2901848`）**：入口卡 `ROUTE_SURVEY_OFFER` 从“只认 Mechanical≥0.20”改为“Mechanical / Mines / IT 任一 ≥0.20”，第二轮 35 局全部下发、可点并点击（首月 24）。但 click-all 在同组互斥的 ACCEPT / DECLINE / DEFER 里固定选 `ROUTE_SURVEY_DECLINE`（35 局点击），`ROUTE_SURVEY_ACCEPT` 与 `ROUTE_SURVEY_DEFER` 各可点 35 次、点击 0。因此依赖 accept 的 `route_survey_conduct`、`ROUTE_SURVEY_STEP` 及勘察下游仍碰不到；`ROUTE_SECOND_WINDOW` 由拒绝支触发（32 月）。`ESCAPE_PREP_SUIT_REPAIR` 改为 “Mechanical / IT 任一 ≥0.25” 后开始下发并执行。

**信息桥（`ec2b1be`）**：该修复调整的是 INFORMATION 结局的结构门（每部门成熟事实 3→1、渗透窗 30→12），并不改变 `publish_evidence` 的卡面条件。第二轮 `publish_evidence` 仍是下发 6753 次、可点 0 次——内容自身 canTrigger 要求 B≥0.90 且已核验，本矩阵 B 停在 0.85–0.89。因此 D 组链路仍未打通。

**EXCLUSIONIST 权重（`f4f015e`）**：只影响结局加权池；第二轮没有任何一局结算为 EXCLUSIONIST，终局仍只有 FRACTURE 与未结算。

**反向变化**：`escape_spillover_send_physical` 与跨堡信号/IT 专线同组互斥，本轮策略选了跨堡信号（点击 81 次），实体交接可点 4093 次但未点击；`route_survey_conduct` 是撤离链修复新增的随行卡，依赖从未被点击的 accept。两者都是策略路径选择，不是机制门控退化。

## 附录 C：第二轮全部内容事件双口径触发表（213 条）

| 组 | 文件 | 内容 | zero 局/次 | normal 局/次 | 首月(normal) | 口径 |
|---|---|---|---|---|---|---|
| crisis | `advance_party_report.js` | 先遣回报<br>`crisis:advance_party_report` | 0/0 | 0/0 | 0 | 均未触发 |
| crisis | `bombing_terminal.js` | 远程投送打击<br>`crisis:bombing_terminal` | 0/0 | 0/0 | 0 | 均未触发 |
| crisis | `charter_window_expiry.js` | 约章动能流失<br>`crisis:charter_window_expiry` | 0/0 | 0/0 | 0 | 均未触发 |
| crisis | `silo1_purge_execution.js` | 本地整肃执行<br>`crisis:silo1_purge_execution` | 0/0 | 0/0 | 0 | 均未触发 |
| crisis | `termination_release.js` | 终止投放生效<br>`crisis:termination_release` | 0/0 | 0/0 | 0 | 均未触发 |
| crisis | `fracture_infrastructure.js` | 维生基础失守<br>`crisis:fracture_infrastructure` | 5/5 | 2/2 | 66 | 双口径 |
| crisis | `fracture_point_of_no_return.js` | 不可逆点<br>`crisis:fracture_point_of_no_return` | 5/5 | 2/2 | 72 | 双口径 |
| crisis | `cleaning_witness_unrest.js` | 目击者余波<br>`crisis:cleaning_witness_unrest` | 3/3 | 13/13 | 39 | 双口径 |
| crisis | `blackout_cascade.js` | 停电级联<br>`crisis:blackout_cascade` | 35/762 | 35/765 | 10 | 双口径 |
| crisis | `conscription_backlash.js` | 轮班怨气<br>`crisis:conscription_backlash` | 35/440 | 35/439 | 54 | 双口径 |
| crisis | `food_poisoning.js` | 群体性食物中毒<br>`crisis:food_poisoning` | 35/912 | 35/904 | 13 | 双口径 |
| crisis | `lower_deck_collapse.js` | 底层结构事故<br>`crisis:lower_deck_collapse` | 35/794 | 35/792 | 6 | 双口径 |
| crisis | `purge_backlash.js` | 清洗反弹<br>`crisis:purge_backlash` | 35/105 | 35/105 | 5 | 双口径 |
| crisis | `reset_execution.js` | 重置执行令<br>`crisis:reset_execution` | 35/105 | 35/105 | 25 | 双口径 |
| crisis | `reset_omen_requisition.js` | 异常请领<br>`crisis:reset_omen_requisition` | 35/105 | 35/105 | 16 | 双口径 |
| crisis | `strain_side_effects.js` | 变异株副作用<br>`crisis:strain_side_effects` | 35/105 | 35/105 | 24 | 双口径 |
| crisis | `water_leak.js` | 供水管线泄漏<br>`crisis:water_leak` | 35/1079 | 35/1081 | 2 | 双口径 |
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
| player_actions | `escape_prep_transfer_materials.js` | 划拨：封存装备材料<br>`player_actions:escape_prep_transfer_materials` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_prep_transfer_supplies.js` | 划拨：封存便携补给<br>`player_actions:escape_prep_transfer_supplies` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_reception_stocking.js` | 接应点囤备<br>`player_actions:escape_reception_stocking` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_spillover_send_physical.js` | 投递：实体交接<br>`player_actions:escape_spillover_send_physical` | 0/0 | 0/0 | 0 | 均未触发 |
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
| player_actions | `route_survey_conduct.js` | 随行：把丈量走完<br>`player_actions:route_survey_conduct` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `route_survey_defer.js` | 暂缓：先把别的事做完<br>`player_actions:route_survey_defer` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `route_survey_reaccept.js` | 再接受：挑更险的时辰重新丈量<br>`player_actions:route_survey_reaccept` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `silo1_purge_countermeasure.js` | 复核夜的两页名册<br>`player_actions:silo1_purge_countermeasure` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `purge_plot_leak.js` | 把清点的时间讲出去<br>`player_actions:silo1_purge_plot_leak` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `succession_pure_rule.js` | 继承抉择：接受纯粹人治<br>`player_actions:succession_pure_rule` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `succession_seed_procedure.js` | 继承抉择：埋程序种子<br>`player_actions:succession_seed_procedure` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `termination_channel_jam.js` | 值夜里的一次检修<br>`player_actions:termination_channel_jam` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `wall_resubmit_with_note.js` | 附说明重递<br>`player_actions:wall_resubmit_with_note` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_prep_suit_warehouse.js` | 防护服库开启<br>`player_actions:escape_prep_suit_warehouse` | 0/0 | 2/3 | 95 | 仅 normal |
| player_actions | `negotiation_hands_off.js` | 抉择：不接管，带组织离开<br>`player_actions:negotiation_hands_off` | 0/0 | 9/9 | 48 | 仅 normal |
| player_actions | `custody_request_receipt.js` | 索要转出回执<br>`player_actions:custody_request_receipt` | 0/0 | 32/32 | 40 | 仅 normal |
| player_actions | `crosscheck_request_copy.js` | 调阅副本<br>`player_actions:crosscheck_request_copy` | 0/0 | 34/34 | 40 | 仅 normal |
| player_actions | `pre_fall_total_riot.js` | 以立即全面暴乱证明开放<br>`player_actions:pre_fall_total_riot` | 0/0 | 34/34 | 85 | 仅 normal |
| player_actions | `charter_contact_decline.js` | 拒绝：材料另寻出路<br>`player_actions:charter_contact_decline` | 0/0 | 35/35 | 1 | 仅 normal |
| player_actions | `charter_contact_offer.js` | 接触：程序派联系人<br>`player_actions:charter_contact_offer` | 0/0 | 35/35 | 1 | 仅 normal |
| player_actions | `distortion_restore_original.js` | 重贴原件<br>`player_actions:distortion_restore_original` | 0/0 | 35/35 | 39 | 仅 normal |
| player_actions | `escape_drill.js` | 演练<br>`player_actions:escape_drill` | 0/0 | 35/326 | 27 | 仅 normal |
| player_actions | `escape_prep_suit_repair.js` | 暗中修复防护服<br>`player_actions:escape_prep_suit_repair` | 0/0 | 35/876 | 25 | 仅 normal |
| player_actions | `escape_spillover_cross_signal.js` | 信道：跨堡信号<br>`player_actions:escape_spillover_cross_signal` | 0/0 | 35/800 | 1 | 仅 normal |
| player_actions | `escape_spillover_it_line.js` | 信道：IT 专线夹带<br>`player_actions:escape_spillover_it_line` | 0/0 | 35/801 | 1 | 仅 normal |
| player_actions | `escape_spillover_package_conceal.js` | 封装：隐匿与交接<br>`player_actions:escape_spillover_package_conceal` | 0/0 | 35/35 | 16 | 仅 normal |
| player_actions | `escape_spillover_package_counter.js` | 封装：反制方法<br>`player_actions:escape_spillover_package_counter` | 0/0 | 35/35 | 15 | 仅 normal |
| player_actions | `escape_spillover_package_facts.js` | 封装：事实与来源<br>`player_actions:escape_spillover_package_facts` | 0/0 | 35/35 | 13 | 仅 normal |
| player_actions | `escape_spillover_package_relay.js` | 封装：再传递<br>`player_actions:escape_spillover_package_relay` | 0/0 | 35/35 | 14 | 仅 normal |
| player_actions | `escape_spillover_package_verify.js` | 封装：独立核验<br>`player_actions:escape_spillover_package_verify` | 0/0 | 35/35 | 15 | 仅 normal |
| player_actions | `escape_spillover_physical.js` | 信道：实体交接<br>`player_actions:escape_spillover_physical` | 0/0 | 35/608 | 24 | 仅 normal |
| player_actions | `escape_spillover_send_cross_signal.js` | 投递：定向波束<br>`player_actions:escape_spillover_send_cross_signal` | 0/0 | 35/81 | 20 | 仅 normal |
| player_actions | `escape_spillover_send_it_line.js` | 投递：专线夹带<br>`player_actions:escape_spillover_send_it_line` | 0/0 | 35/313 | 18 | 仅 normal |
| player_actions | `investigate_dispatch.js` | 定向调查：法警调度<br>`player_actions:investigate_dispatch` | 0/0 | 35/35 | 3 | 仅 normal |
| player_actions | `negotiation_open_channel.js` | 谈判：搭上市长办公室的秘密线路<br>`player_actions:negotiation_open_channel` | 0/0 | 35/35 | 35 | 仅 normal |
| player_actions | `negotiation_probe.js` | 谈判：再递一轮话<br>`player_actions:negotiation_probe` | 0/0 | 35/931 | 35 | 仅 normal |
| player_actions | `receiver_verify_accompany.js` | 陪同回查<br>`player_actions:receiver_verify_accompany` | 0/0 | 35/35 | 2 | 仅 normal |
| player_actions | `reset_countermeasure_offer.js` | 分发托管<br>`player_actions:reset_countermeasure_offer` | 0/0 | 35/35 | 16 | 仅 normal |
| player_actions | `route_survey_decline.js` | 拒绝：现在还不是时候<br>`player_actions:route_survey_decline` | 0/0 | 35/35 | 24 | 仅 normal |
| player_actions | `route_survey_offer.js` | 接触：机械侧的路线勘察<br>`player_actions:route_survey_offer` | 0/0 | 35/35 | 24 | 仅 normal |
| player_actions | `verify_evidence.js` | 核验档案<br>`player_actions:verify_evidence` | 0/0 | 35/35 | 4 | 仅 normal |
| rules | `rebellion_escalation.js` | 叛乱升级规则<br>`rules:rebellion_escalation_rule` | 5/77 | 6/50 | 56 | 双口径 |
| rules | `delayed_riot.js` | 暴乱爆发<br>`rules:delayed_riot` | 35/684 | 35/673 | 28 | 双口径 |
| rules | `panic_storm.js` | 恐慌风暴规则<br>`rules:panic_storm_delay_rule` | 35/706 | 35/691 | 25 | 双口径 |
| rules | `supplies_shortage.js` | 物资短缺规则<br>`rules:supplies_shortage_rule` | 35/1916 | 35/1926 | 14 | 双口径 |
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
| special | `fracture_confirmed.js` | 断层确认<br>`special:fracture_confirmed` | 5/5 | 2/2 | 72 | 双口径 |
| special | `underground_coordination.js` | 地下协调网络<br>`special:underground_coordination` | 5/14 | 4/9 | 60 | 双口径 |
| special | `negotiation_compromise_weight.js` | 妥协的分量<br>`special:negotiation_compromise_weight` | 0/0 | 5/5 | 51 | 仅 normal |
| special | `open_discourse_milestone.js` | 开放表达里程碑<br>`special:open_discourse_milestone` | 3/5 | 14/20 | 34 | 双口径 |
| special | `public_cleaning_sentence.js` | 公开清洁判决<br>`special:public_cleaning_sentence` | 3/3 | 14/15 | 34 | 双口径 |
| special | `pro_foreign_awakening.js` | 亲外思潮觉醒<br>`special:pro_foreign_awakening` | 8/8 | 15/16 | 30 | 双口径 |
| special | `negotiation_rupture_echo.js` | 断线的回声<br>`special:negotiation_rupture_echo` | 0/0 | 21/21 | 38 | 仅 normal |
| special | `info_fact_fading.js` | 淡忘预警<br>`special:info_fact_fading` | 0/0 | 33/33 | 95 | 仅 normal |
| special | `line_routine_checksum.js` | 例行校验<br>`special:line_routine_checksum` | 0/0 | 34/34 | 42 | 仅 normal |
| special | `pre_fall_choice.js` | 覆灭前夕：最后一次先听谁的<br>`special:pre_fall_choice` | 33/66 | 34/68 | 85 | 双口径 |
| special | `pre_fall_echo.js` | 那一夜的余波<br>`special:pre_fall_echo` | 0/0 | 34/34 | 88 | 仅 normal |
| special | `silo18_silence.js` | 邻堡静默<br>`special:silo18_silence` | 34/68 | 34/68 | 79 | 双口径 |
| special | `silo1_fallout.js` | 静默余波<br>`special:silo1_fallout` | 32/32 | 34/34 | 97 | 双口径 |
| special | `archive_purge_order.js` | 档案清洗令<br>`special:archive_purge_order` | 35/105 | 35/105 | 1 | 双口径 |
| special | `archive_salvage_operation.js` | 档案打捞<br>`special:archive_salvage_operation` | 35/694 | 35/698 | 18 | 双口径 |
| special | `bailiff_dispatch_evidence_a.js` | 法警调度记录：深夜调令<br>`special:bailiff_dispatch_evidence_a` | 0/0 | 35/35 | 11 | 仅 normal |
| special | `bailiff_dispatch_evidence_b.js` | 法警调度记录：越区执法<br>`special:bailiff_dispatch_evidence_b` | 0/0 | 35/35 | 2 | 仅 normal |
| special | `charter_decline_reroute.js` | 材料流向市长圈层<br>`special:charter_decline_reroute` | 0/0 | 35/35 | 5 | 仅 normal |
| special | `copies_distributed.js` | 副本离手<br>`special:copies_distributed` | 0/0 | 35/35 | 16 | 仅 normal |
| special | `crosscheck_goes_void.js` | 核对就此作废<br>`special:crosscheck_goes_void` | 0/0 | 35/35 | 43 | 仅 normal |
| special | `crosscheck_under_inquiry.js` | 只剩下一卷<br>`special:crosscheck_under_inquiry` | 0/0 | 35/35 | 40 | 仅 normal |
| special | `custody_trail_goes_cold.js` | 材料彻底失去下落<br>`special:custody_trail_goes_cold` | 0/0 | 35/35 | 43 | 仅 normal |
| special | `custody_window_closes.js` | 这条队不在了<br>`special:custody_window_closes` | 0/0 | 35/35 | 40 | 仅 normal |
| special | `departure_willingness.js` | 想走的人<br>`special:departure_willingness` | 35/105 | 35/105 | 24 | 双口径 |
| special | `distortion_goes_unchecked.js` | 没人再对原件<br>`special:distortion_goes_unchecked` | 0/0 | 35/35 | 39 | 仅 normal |
| special | `distortion_sets_in.js` | 走样的版本成了唯一版本<br>`special:distortion_sets_in` | 0/0 | 35/35 | 42 | 仅 normal |
| special | `energy_rolling_blackout.js` | 分区轮流停电<br>`special:energy_rolling_blackout` | 35/764 | 35/766 | 8 | 双口径 |
| special | `evidence_custody_delay.js` | 延迟执行<br>`special:evidence_custody_delay` | 0/0 | 35/35 | 37 | 仅 normal |
| special | `first_receiver_verifies.js` | 接收者核验<br>`special:first_receiver_verifies` | 0/0 | 35/35 | 52 | 仅 normal |
| special | `geothermal_surge.js` | 地热脉冲<br>`special:geothermal_surge` | 35/687 | 35/694 | 18 | 双口径 |
| special | `grief_release_ritual.js` | 灾后互助<br>`special:grief_release_ritual` | 35/2010 | 35/2041 | 2 | 双口径 |
| special | `history_burden_awakened.js` | 历史包袱觉醒<br>`special:history_burden_awakened` | 35/105 | 35/105 | 1 | 双口径 |
| special | `hydroponics_mutant_strain.js` | 变异株选育<br>`special:hydroponics_mutant_strain` | 35/105 | 35/105 | 18 | 双口径 |
| special | `independent_receivers_met.js` | 独立接收者达标<br>`special:independent_receivers_met` | 0/0 | 35/35 | 2 | 仅 normal |
| special | `intermediary_turns_away.js` | 中间人改口<br>`special:intermediary_turns_away` | 0/0 | 35/35 | 37 | 仅 normal |
| special | `judicial_crosscheck.js` | 案卷对上了<br>`special:judicial_crosscheck` | 0/0 | 35/35 | 37 | 仅 normal |
| special | `labor_conscription.js` | 强制轮班<br>`special:labor_conscription` | 35/457 | 35/459 | 51 | 双口径 |
| special | `living_chain_confirmed.js` | 活链确认<br>`special:living_chain_confirmed` | 0/0 | 35/35 | 13 | 仅 normal |
| special | `materials_cannibalization.js` | 底层设施拆解<br>`special:materials_cannibalization` | 35/803 | 35/803 | 2 | 双口径 |
| special | `mayor_evidence_step.js` | 喂证：责任链材料进 Mayor 圈层<br>`special:mayor_evidence_step` | 0/0 | 35/1148 | 1 | 仅 normal |
| special | `network_data_cache.js` | 邻堡数据缓存<br>`special:network_data_cache` | 35/35 | 35/35 | 25 | 双口径 |
| special | `normalcy_hardens.js` | 常态硬化<br>`special:normalcy_hardens` | 35/432 | 35/448 | 37 | 双口径 |
| special | `order_chain_breach.js` | 规则断点<br>`special:order_chain_breach` | 0/0 | 35/35 | 1 | 仅 normal |
| special | `outside_signal.js` | 接收到外部信号<br>`special:outside_signal` | 35/803 | 35/837 | 1 | 双口径 |
| special | `receiver_backs_off.js` | 把手缩了回去<br>`special:receiver_backs_off` | 0/0 | 35/35 | 31 | 仅 normal |
| special | `replication_progress.js` | 复制推进<br>`special:replication_progress` | 0/0 | 35/1113 | 1 | 仅 normal |
| special | `requisition_held_at_desk.js` | 领用单压在桌上<br>`special:requisition_held_at_desk` | 0/0 | 35/35 | 24 | 仅 normal |
| special | `reset_omen_census.js` | 异常普查<br>`special:reset_omen_census` | 35/105 | 35/105 | 13 | 双口径 |
| special | `retelling_distortion.js` | 走样的转述<br>`special:retelling_distortion` | 0/0 | 35/35 | 37 | 仅 normal |
| special | `roster_checked_again.js` | 名册又被核了一遍<br>`special:roster_checked_again` | 0/0 | 35/35 | 46 | 仅 normal |
| special | `route_second_window.js` | 第二扇窗<br>`special:route_second_window` | 0/0 | 35/35 | 32 | 仅 normal |
| special | `share_meets_closed_door.js` | 递不进去<br>`special:share_meets_closed_door` | 0/0 | 35/35 | 6 | 仅 normal |
| special | `silo18_digging_signal.js` | IT 信号：地层掘进震动<br>`special:silo18_digging_signal` | 35/70 | 35/70 | 50 | 双口径 |
| special | `silo18_green_reconnaissance.js` | 侦察数据外泄：毒区之外有绿色<br>`special:silo18_green_reconnaissance` | 35/70 | 35/70 | 65 | 双口径 |
| special | `silo18_refuser_crossed.js` | 强信号：拒洁者走出了视野<br>`special:silo18_refuser_crossed` | 35/70 | 35/70 | 16 | 双口径 |
| special | `silo18_rumor_it_takeover.js` | 谣言：邻堡市长暴毙，IT 接管<br>`special:silo18_rumor_it_takeover` | 35/70 | 35/70 | 7 | 双口径 |
| special | `silo18_rumor_regime.js` | 谣言：邻堡政权更迭<br>`special:silo18_rumor_regime` | 35/70 | 35/70 | 39 | 双口径 |
| special | `silo18_rumor_sheriff.js` | 谣言：邻堡治安官出堡清洁<br>`special:silo18_rumor_sheriff` | 35/70 | 35/70 | 4 | 双口径 |
| special | `silo18_rumor_uprising.js` | 谣言：邻堡起义被镇压<br>`special:silo18_rumor_uprising` | 35/70 | 35/70 | 29 | 双口径 |
| special | `stairwell_rumor_cascade.js` | 楼梯间流言网<br>`special:stairwell_rumor_cascade` | 35/102 | 35/102 | 25 | 双口径 |
| special | `structural_reinforcement.js` | 底层结构加固<br>`special:structural_reinforcement` | 35/158 | 35/166 | 25 | 双口径 |
| special | `terms_thin_out.js` | 条款少了几个名字<br>`special:terms_thin_out` | 0/0 | 35/35 | 36 | 仅 normal |
| special | `ultimatum_aftermath.js` | 通牒余波<br>`special:ultimatum_aftermath` | 35/35 | 35/35 | 52 | 双口径 |
| special | `volunteers_stop_asking.js` | 想走的人不再来问<br>`special:volunteers_stop_asking` | 0/0 | 35/35 | 45 | 仅 normal |

## 附录 D：第二轮内容动作卡逐张状态（72 张）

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
| `crosscheck_request_copy.js` | 调阅副本 | `CROSSCHECK_REQUEST_COPY` | 可点并已执行 | 270 | 194 | 34 |
| `custody_request_receipt.js` | 索要转出回执 | `CUSTODY_REQUEST_RECEIPT` | 可点并已执行 | 681 | 457 | 32 |
| `distortion_restore_original.js` | 重贴原件 | `DISTORTION_RESTORE_ORIGINAL` | 可点并已执行 | 38 | 38 | 35 |
| `escape_departure_launch.js` | 出发 | `ESCAPE_DEPARTURE_LAUNCH` | 从未下发 | 0 | 0 | 0 |
| `escape_drill.js` | 演练 | `ESCAPE_DRILL` | 可点并已执行 | 4644 | 3168 | 326 |
| `escape_negotiation_guarantee.js` | 磋商：给出可信的保障 | `ESCAPE_NEGOTIATION_GUARANTEE` | 从未下发 | 0 | 0 | 0 |
| `escape_plan_agricultural.js` | 预案对接：农业 | `ESCAPE_PLAN_AGRICULTURAL` | 从未下发 | 0 | 0 | 0 |
| `escape_plan_mechanical.js` | 预案对接：机械 | `ESCAPE_PLAN_MECHANICAL` | 从未下发 | 0 | 0 | 0 |
| `escape_plan_medical.js` | 预案对接：医疗 | `ESCAPE_PLAN_MEDICAL` | 从未下发 | 0 | 0 | 0 |
| `escape_plan_mines.js` | 预案对接：矿业 | `ESCAPE_PLAN_MINES` | 从未下发 | 0 | 0 | 0 |
| `escape_plan_order.js` | 预案对接：秩序 | `ESCAPE_PLAN_ORDER` | 从未下发 | 0 | 0 | 0 |
| `escape_plan_supply.js` | 预案对接：补给 | `ESCAPE_PLAN_SUPPLY` | 从未下发 | 0 | 0 | 0 |
| `escape_prep_care.js` | 照护准备 | `ESCAPE_PREP_CARE` | 从未下发 | 0 | 0 | 0 |
| `escape_prep_production.js` | 生产起点 | `ESCAPE_PREP_PRODUCTION` | 从未下发 | 0 | 0 | 0 |
| `escape_prep_suit_repair.js` | 暗中修复防护服 | `ESCAPE_PREP_SUIT_REPAIR` | 可点并已执行 | 3632 | 2919 | 876 |
| `escape_prep_suit_warehouse.js` | 防护服库开启 | `ESCAPE_PREP_SUIT_WAREHOUSE` | 可点并已执行 | 5 | 5 | 3 |
| `escape_prep_transfer_materials.js` | 划拨：封存装备材料 | `ESCAPE_PREP_TRANSFER_MATERIALS` | 从未下发 | 0 | 0 | 0 |
| `escape_prep_transfer_supplies.js` | 划拨：封存便携补给 | `ESCAPE_PREP_TRANSFER_SUPPLIES` | 从未下发 | 0 | 0 | 0 |
| `escape_reception_stocking.js` | 接应点囤备 | `ESCAPE_RECEPTION_STOCKING` | 从未下发 | 0 | 0 | 0 |
| `escape_spillover_cross_signal.js` | 信道：跨堡信号 | `ESCAPE_SPILLOVER_CROSS_SIGNAL` | 可点并已执行 | 1671 | 1488 | 800 |
| `escape_spillover_it_line.js` | 信道：IT 专线夹带 | `ESCAPE_SPILLOVER_IT_LINE` | 可点并已执行 | 1395 | 1290 | 801 |
| `escape_spillover_package_conceal.js` | 封装：隐匿与交接 | `ESCAPE_SPILLOVER_PACKAGE_CONCEAL` | 可点并已执行 | 315 | 210 | 35 |
| `escape_spillover_package_counter.js` | 封装：反制方法 | `ESCAPE_SPILLOVER_PACKAGE_COUNTER` | 可点并已执行 | 175 | 105 | 35 |
| `escape_spillover_package_facts.js` | 封装：事实与来源 | `ESCAPE_SPILLOVER_PACKAGE_FACTS` | 可点并已执行 | 35 | 35 | 35 |
| `escape_spillover_package_relay.js` | 封装：再传递 | `ESCAPE_SPILLOVER_PACKAGE_RELAY` | 可点并已执行 | 105 | 70 | 35 |
| `escape_spillover_package_verify.js` | 封装：独立核验 | `ESCAPE_SPILLOVER_PACKAGE_VERIFY` | 可点并已执行 | 210 | 140 | 35 |
| `escape_spillover_physical.js` | 信道：实体交接 | `ESCAPE_SPILLOVER_PHYSICAL` | 可点并已执行 | 995 | 932 | 608 |
| `escape_spillover_send_cross_signal.js` | 投递：定向波束 | `ESCAPE_SPILLOVER_SEND_CROSS_SIGNAL` | 可点并已执行 | 7909 | 4916 | 81 |
| `escape_spillover_send_it_line.js` | 投递：专线夹带 | `ESCAPE_SPILLOVER_SEND_IT_LINE` | 可点并已执行 | 7909 | 4916 | 313 |
| `escape_spillover_send_physical.js` | 投递：实体交接 | `ESCAPE_SPILLOVER_SEND_PHYSICAL` | 可点但未被点击 | 7909 | 4093 | 0 |
| `escape_window_orderly.js` | 有序占用撤离通道 | `ESCAPE_WINDOW_ORDERLY` | 从未下发 | 0 | 0 | 0 |
| `escape_window_riot.js` | 全面暴乱 | `ESCAPE_WINDOW_RIOT` | 从未下发 | 0 | 0 | 0 |
| `expose_execution_failure.js` | 公开执行失败 | `expose_execution_failure` | 可点但未被点击 | 8753 | 70 | 0 |
| `investigate_dispatch.js` | 定向调查：法警调度 | `investigate_dispatch` | 可点并已执行 | 8753 | 105 | 35 |
| `legitimacy_survey.js` | 接触：调查居民实际信任谁 | `LEGITIMACY_SURVEY` | 从未下发 | 0 | 0 | 0 |
| `mayor_ally_accept.js` | 接受：把他当部分盟友 | `MAYOR_ALLY_ACCEPT` | 从未下发 | 0 | 0 | 0 |
| `mayor_ally_bypass.js` | 绕过：他不知道真相，所以不可用 | `MAYOR_ALLY_BYPASS` | 从未下发 | 0 | 0 | 0 |
| `negotiation_hands_off.js` | 抉择：不接管，带组织离开 | `NEGOTIATION_HANDS_OFF` | 可点并已执行 | 9 | 9 | 9 |
| `negotiation_offer_terms.js` | 谈判：把条款摆上桌面 | `NEGOTIATION_OFFER_TERMS` | 可点但未被点击 | 2836 | 1880 | 0 |
| `negotiation_open_channel.js` | 谈判：搭上市长办公室的秘密线路 | `NEGOTIATION_OPEN_CHANNEL` | 可点并已执行 | 70 | 62 | 35 |
| `negotiation_probe.js` | 谈判：再递一轮话 | `NEGOTIATION_PROBE` | 可点并已执行 | 978 | 959 | 931 |
| `negotiation_takeover.js` | 抉择：接管市长职位 | `NEGOTIATION_TAKEOVER` | 可点但未被点击 | 476 | 9 | 0 |
| `pre_fall_loyalty_mobilization.js` | 以全面忠诚动员换取秩序 | `PRE_FALL_LOYALTY_MOBILIZATION` | 可点但未被点击 | 34 | 34 | 0 |
| `pre_fall_open_inquiry.js` | 维持最低秩序，公开质询照常 | `PRE_FALL_OPEN_INQUIRY` | 可点但未被点击 | 34 | 34 | 0 |
| `pre_fall_total_riot.js` | 以立即全面暴乱证明开放 | `PRE_FALL_TOTAL_RIOT` | 可点并已执行 | 34 | 34 | 34 |
| `publish_evidence.js` | 公开发布证据 | `publish_evidence` | 下发但从未可点 | 6753 | 0 | 0 |
| `purge_plot_leak.js` | 把清点的时间讲出去 | `PURGE_PLOT_LEAK` | 从未下发 | 0 | 0 | 0 |
| `receiver_verify_accompany.js` | 陪同回查 | `RECEIVER_VERIFY_ACCOMPANY` | 可点并已执行 | 105 | 105 | 35 |
| `reset_countermeasure_offer.js` | 分发托管 | `RESET_COUNTERMEASURE_OFFER` | 可点并已执行 | 35 | 35 | 35 |
| `review_accept_extra_step.js` | 把复核手续走完 | `REVIEW_ACCEPT_EXTRA_STEP` | 从未下发 | 0 | 0 | 0 |
| `route_survey_accept.js` | 接受：开始勘察路线 | `ROUTE_SURVEY_ACCEPT` | 可点但未被点击 | 35 | 35 | 0 |
| `route_survey_conduct.js` | 随行：把丈量走完 | `ROUTE_SURVEY_CONDUCT` | 从未下发 | 0 | 0 | 0 |
| `route_survey_decline.js` | 拒绝：现在还不是时候 | `ROUTE_SURVEY_DECLINE` | 可点并已执行 | 35 | 35 | 35 |
| `route_survey_defer.js` | 暂缓：先把别的事做完 | `ROUTE_SURVEY_DEFER` | 可点但未被点击 | 35 | 35 | 0 |
| `route_survey_offer.js` | 接触：机械侧的路线勘察 | `ROUTE_SURVEY_OFFER` | 可点并已执行 | 35 | 35 | 35 |
| `route_survey_reaccept.js` | 再接受：挑更险的时辰重新丈量 | `ROUTE_SURVEY_REACCEPT` | 可点但未被点击 | 5905 | 3761 | 0 |
| `silo1_purge_countermeasure.js` | 复核夜的两页名册 | `PURGE_ROSTER_TAMPER` | 从未下发 | 0 | 0 | 0 |
| `succession_pure_rule.js` | 继承抉择：接受纯粹人治 | `SUCCESSION_PURE_RULE` | 从未下发 | 0 | 0 | 0 |
| `succession_seed_procedure.js` | 继承抉择：埋程序种子 | `SUCCESSION_SEED_PROCEDURE` | 从未下发 | 0 | 0 | 0 |
| `termination_channel_jam.js` | 值夜里的一次检修 | `TERMINATION_CHANNEL_JAM` | 从未下发 | 0 | 0 | 0 |
| `verify_evidence.js` | 核验档案 | `verify_evidence` | 可点并已执行 | 35 | 35 | 35 |
| `wall_resubmit_with_note.js` | 附说明重递 | `WALL_RESUBMIT_WITH_NOTE` | 从未下发 | 0 | 0 | 0 |

---

# 第三组：基线 `a5bdd2b`（同组互斥轮换，96 月上限）

> 第三组绑定 `origin/main` **a5bdd2b**（第三轮起跑时最新）。矩阵不变：5 种子 × 7 路线 × 2 口径 = 70 局，单局上限仍为 96 月。
> 相对第二组只改审计策略：normal 口径在同组互斥卡之间按每局 variant 轮换分支，不再固定点排序第一张。
> 第一、二组数据原样保留在上文。

## 14. 策略改动：同组互斥轮换

旧策略 `playMonthLogged` 在可点卡里按 `clickCardPriority` 与 AP 成本排序后固定取第一张；同组互斥卡一旦点掉一张，其余立刻变为不可用，于是 `ROUTE_SURVEY_DECLINE` 被点 35 次、`ACCEPT`/`DEFER` 各可点 35 次却 0 次点击。第三组加入 `rotatePick`：对以下 8 组，按每局 variant 在组内可点成员中轮换，variant=该组 normal 第几局（0–34）。

```
route_survey: ACCEPT / DECLINE / DEFER
charter_contact: ACCEPT / DECLINE / DEFER
charter_second: ACCEPT / DECLINE
mayor_ally: ACCEPT / BYPASS
succession: PURE_RULE / SEED_PROCEDURE
pre_fall: LOYALTY / OPEN_INQUIRY / TOTAL_RIOT
escape_window: ORDERLY / RIOT
negotiation: TAKEOVER / HANDS_OFF
```

### 14.1 轮换是否生效（第三组动作卡）

| 卡 | 下发 | 可点 | 点击 |
|---|---|---|---|
| `ROUTE_SURVEY_ACCEPT` | 35 | 35 | 12 |
| `ROUTE_SURVEY_DECLINE` | 35 | 35 | 12 |
| `ROUTE_SURVEY_DEFER` | 35 | 35 | 11 |
| `CHARTER_CONTACT_ACCEPT` | 35 | 35 | 12 |
| `CHARTER_CONTACT_DECLINE` | 35 | 35 | 12 |
| `CHARTER_CONTACT_DEFER` | 35 | 35 | 11 |
| `CHARTER_SECOND_ACCEPT` | 11 | 11 | 6 |
| `CHARTER_SECOND_DECLINE` | 11 | 11 | 5 |
| `PRE_FALL_LOYALTY_MOBILIZATION` | 35 | 35 | 12 |
| `PRE_FALL_OPEN_INQUIRY` | 35 | 35 | 12 |
| `PRE_FALL_TOTAL_RIOT` | 35 | 35 | 11 |
| `NEGOTIATION_TAKEOVER` | 154 | 6 | 4 |
| `NEGOTIATION_HANDS_OFF` | 504 | 6 | 2 |

`ROUTE_SURVEY_ACCEPT/DECLINE/DEFER` 分别点击 12/12/11 次，说明三个分支都被实际走到；旧策略下 `ACCEPT`/`DEFER` 恒为 0。

## 15. 第三组：99 条的拆解

第二组判定“两种口径都未触发、且第一组也未触发”的 99 条，在第三组中的结果：

| 分类 | 条数 | 说明 |
|---|---|---|
| 被轮换判回可达 | **32** | 旧策略固定首项的假阴性；轮换后在 normal 口径触发 |
| 仍不可达 | **67** | 第三组两种口径仍为 0 |
| 合计 | 99 | |

### 15.1 被轮换判回可达的 32 条

| 文件 | 内容 | 第三组 normal 局/次 | 首月 |
|---|---|---|---|
| `advance_party_report.js` | 先遣回报<br>`crisis:advance_party_report` | 12/12 | 32 |
| `charter_window_expiry.js` | 约章动能流失<br>`crisis:charter_window_expiry` | 18/18 | 7 |
| `accusation_stand_with_drafters.js` | 留在起草桌旁<br>`player_actions:accusation_stand_with_drafters` | 18/18 | 50 |
| `advance_party_dispatch.js` | 先遣出发<br>`player_actions:advance_party_dispatch` | 12/12 | 28 |
| `charter_contact_accept.js` | 接受：把断点交给程序<br>`player_actions:charter_contact_accept` | 12/12 | 1 |
| `charter_contact_defer.js` | 暂缓：先不回应<br>`player_actions:charter_contact_defer` | 11/11 | 1 |
| `charter_second_accept.js` | 再接受：把起草会重新点起来<br>`player_actions:charter_second_accept` | 6/6 | 7 |
| `charter_second_decline.js` | 再拒绝：这一次把门带上<br>`player_actions:charter_second_decline` | 5/5 | 7 |
| `escape_negotiation_guarantee.js` | 磋商：给出可信的保障<br>`player_actions:escape_negotiation_guarantee` | 1/1 | 86 |
| `escape_reception_stocking.js` | 接应点囤备<br>`player_actions:escape_reception_stocking` | 9/9 | 40 |
| `escape_window_orderly.js` | 有序占用撤离通道<br>`player_actions:escape_window_orderly` | 1/1 | 84 |
| `negotiation_takeover.js` | 抉择：接管市长职位<br>`player_actions:negotiation_takeover` | 4/4 | 30 |
| `pre_fall_loyalty_mobilization.js` | 以全面忠诚动员换取秩序<br>`player_actions:pre_fall_loyalty_mobilization` | 12/12 | 85 |
| `pre_fall_open_inquiry.js` | 维持最低秩序，公开质询照常<br>`player_actions:pre_fall_open_inquiry` | 12/12 | 85 |
| `route_survey_accept.js` | 接受：开始勘察路线<br>`player_actions:route_survey_accept` | 12/12 | 24 |
| `route_survey_defer.js` | 暂缓：先把别的事做完<br>`player_actions:route_survey_defer` | 11/11 | 24 |
| `wall_resubmit_with_note.js` | 附说明重递<br>`player_actions:wall_resubmit_with_note` | 18/18 | 31 |
| `accusation_reaches_the_table.js` | 收走的是草稿<br>`special:accusation_reaches_the_table` | 18/18 | 50 |
| `accusation_widens.js` | 名单继续变长<br>`special:accusation_widens` | 18/18 | 53 |
| `charter_accept_momentum.js` | 起草会的账<br>`special:charter_accept_momentum` | 12/12 | 6 |
| `charter_defer_knock.js` | 第二次敲门<br>`special:charter_defer_knock` | 11/11 | 7 |
| `charter_draft_convened.js` | 起草会议召开<br>`special:charter_draft_convened` | 18/18 | 3 |
| `charter_draft_step.js` | 起草步骤：供证不代笔<br>`special:charter_draft_step` | 18/864 | 1 |
| `charter_supporter_accused.js` | 指控支持者<br>`special:charter_supporter_accused` | 18/18 | 49 |
| `escape_window_open.js` | 开窗<br>`special:escape_window_open` | 1/1 | 84 |
| `escape_window_orderly_yield.js` | 轮班表的利息<br>`special:escape_window_orderly_yield` | 1/1 | 87 |
| `procedural_wall.js` | 程序派的墙<br>`special:procedural_wall` | 18/18 | 30 |
| `route_accept_cost_due.js` | 路线的账<br>`special:route_accept_cost_due` | 12/12 | 29 |
| `route_confirmed.js` | 路线成形<br>`special:route_confirmed` | 12/12 | 24 |
| `route_survey_step.js` | 勘察：丈量大山的心脏<br>`special:route_survey_step` | 12/12 | 24 |
| `wall_gets_a_second_review.js` | 墙又退回一页<br>`special:wall_gets_a_second_review` | 18/18 | 31 |
| `wall_locks_from_inside.js` | 门从里面闩死了<br>`special:wall_locks_from_inside` | 18/18 | 34 |

这 32 条覆盖了约章接受支/暂缓支、约章起草与程序墙、撤离勘察接受支、先遣、撤离磋商、秩序派系动员、谈判接管等。它们此前被判不可达，根因是策略在同组里只走了拒绝/首项分支。

## 16. 第三组终局

| 结局 | zero-input | normal |
|---|---|---|
| INFORMATION《共证》 | 0 | 0 |
| REBELLION《越岭》 | 0 | 0 |
| RULE_OF_LAW《公议》 | 0 | 0 |
| TIME《无人裁决》 | 0 | 0 |
| PERSONAL_RULE《人治》 | 0 | 0 |
| EXCLUSIONIST《深闭》 | 0 | 0 |
| RESET《遗忘》 | 0 | 0 |
| FRACTURE《断层》 | 3 | 0 |
| DEATH《寂堡》 | 0 | 0 |
| AGENT_COMPROMISED《除名》 | 0 | 0 |
| （96 月上限未结算） | 32 | 35 |

第三组 normal 35 局全部停在 97 月未结算；这正说明 96 月上限是截断，而不是“没有后续”。第四组把它跑掉。

---

# 第四组：基线 `a5bdd2b`（无时长窗口，跑到终局）

> 第四组绑定同一 `origin/main` **a5bdd2b**，策略同第三组；口径改为 **不设时长窗口**：单局跑到终局事件结算为止，安全护栏 1200 月只防死循环（`SILO40_REACH_AUDIT_CAP=0`）。
> 依据 ADR-0022：不设固定月数窗口，终局事件即结算；“到 96 月上限仍未结算”不作为结论。

## 17. 第四组结果

| 指标 | 第一组 2fd8cae 96月 | 第二组 babeabc 96月 | 第三组 a5bdd2b 96月 | 第四组 a5bdd2b 终局 |
|---|---|---|---|---|
| 内容事件定义 | 212 | 213 | 213 | 213 |
| 双口径都触发 | 52 | 52 | 52 | 52 |
| 仅 normal 触发 | 57 | 60 | 93 | 93 |
| 双口径均未触发 | 103 | 101 | 68 | 68 |
| 结算结局 | FRACTURE 4 / 未结算 66 | FRACTURE 4 / 未结算 66 | FRACTURE 3 / 未结算 67 | EXCLUSIONIST 61 / FRACTURE 6 / TIME 3 |

第四组 70 局**全部结算**，最晚在第 98 月；没有“未结算”。按口径分：

| 结局 | zero-input | normal |
|---|---|---|
| EXCLUSIONIST | 30 | 31 |
| FRACTURE | 5 | 1 |
| TIME | 0 | 3 |

结案月份：EXCLUSIONIST 97月×31 / 98月×30；FRACTURE 76月×1 / 91月×1 / 96月×1 / 97月×1 / 98月×2；TIME 97月×3。

## 18. 99 条在无窗口口径下的再拆解

| 分类 | 条数 | 说明 |
|---|---|---|
| 策略假阴性（同组固定首项） | **32** | 第三组轮换后即触发 |
| 时长截断（只是没走到终局） | **0** | 第三组 96 月内 0，第四组跑到终局才触发 |
| 仍不可达 | **67** | 轮换 + 跑到终局后两种口径仍为 0 |
| 合计 | 99 | |

**结论：99 条里 32 条是策略假阴性，0 条是 96 月截断，67 条在轮换与终局口径下仍碰不到。** 96 月上限没有藏住内容事件——第三组与第四组的事件可达性几乎完全一致，只差 `fracture_confirmed` / `fracture_point_of_no_return` 两条的 normal 局数各 +1。它藏住的是**终局结算**：第三组 67 局“未结算”在第四组全部结算。

## 19. Y130M1 强制覆灭的角色

> 历史审计快照（Y130 锚点移除前）：本节仅保留旧版本对照数据，不描述当前机制；移除后的接线与实测见 [31 号卷](research/31-day-granularity-and-natural-window.md)。

`events/histories/silo1_destroyed_signal.js` 在 `timestampAtOrAfter(130, 1)`（相对 Y8M1，即第 97 月）点火，置 `silo1_destroyed`；同月 `special:silo1_fallout` 触发；随后 `victory_check` 读到 `silo1_destroyed` 并请求 TIME 仲裁。
第四组里 `silo1_destroyed_signal` 在 normal 35 局、zero-input 32 局触发，首月 97；`silo1_fallout` 同月触发。

- 它是**真正的终局时钟**，不是时长窗口：所有 70 局在第 97–98 月结算，96 月上限恰好切在它前一个 tick。
- 它把“未结算”变成可结算，但**没有**让任何内容事件从不可达变为可达（时长截断项 = 0）。
- 结算分布：EXCLUSIONIST《深闭》61 局、FRACTURE《断层》6 局、TIME《无人裁决》3 局。TIME 请求由覆灭触发，但权重/思潮让 EXCLUSIONIST 成为主导；TIME 只在 3 局（normal）胜出。
- 因此前两轮“66 局到 96 月未结算”的说法只描述截断，不描述结局；真实默认结局是 EXCLUSIONIST。

## 20. 仍不可达的 67 条：再分“真碰不到”与“策略还没点”

67 条按第四组动作卡状态再分：

| 状态 | 条数 |
|---|---|
| 卡可点但未被点击（仍是策略/AP 预算问题） | 5 |
| 卡下发但从未可点（内容条件未满足） | 1 |
| 卡从未下发（unlock 门槛未成立） | 21 |
| 无玩家卡（上游事实门槛未成立） | 40 |
| 合计 | 67 |

所以“真碰不到”（门槛或上游事实卡住）是 **62 条**；另有 **5 条**只是本策略的 AP 预算/优先级没点到。若把本轮之外新增的 1 条 `escape_spillover_send_physical`（可点 4519 次、点击 0）也算上，策略仍未点到的共 6 条。

### 20.1 可点但未被点击的策略项（99 内 5 条，另附组外 1 条）

| 文件 | 内容 | 卡 | 下发 | 可点 | 点击 |
|---|---|---|---|---|---|
| `escape_departure_launch.js` | 出发<br>`player_actions:escape_departure_launch` | `ESCAPE_DEPARTURE_LAUNCH` | 42 | 15 | 0 |
| `escape_window_riot.js` | 全面暴乱<br>`player_actions:escape_window_riot` | `ESCAPE_WINDOW_RIOT` | 1 | 1 | 0 |
| `expose_execution_failure.js` | 公开执行失败<br>`player_actions:expose_execution_failure` | `expose_execution_failure` | 9214 | 70 | 0 |
| `negotiation_offer_terms.js` | 谈判：把条款摆上桌面<br>`player_actions:negotiation_offer_terms` | `NEGOTIATION_OFFER_TERMS` | 5014 | 3348 | 0 |
| `route_survey_reaccept.js` | 再接受：挑更险的时辰重新丈量<br>`player_actions:route_survey_reaccept` | `ROUTE_SURVEY_REACCEPT` | 4202 | 2721 | 0 |
| `escape_spillover_send_physical.js` | 投递：实体交接<br>`player_actions:escape_spillover_send_physical` | `ESCAPE_SPILLOVER_SEND_PHYSICAL` | 8359 | 4519 | 0 |

### 20.2 仍不可达的 67 条逐条状态

| 文件 | 内容 | 键 | 状态 |
|---|---|---|---|
| `bombing_terminal.js` | 远程投送打击 | `crisis:bombing_terminal` | 无玩家卡（上游事实） |
| `silo1_purge_execution.js` | 本地整肃执行 | `crisis:silo1_purge_execution` | 无玩家卡（上游事实） |
| `termination_release.js` | 终止投放生效 | `crisis:termination_release` | 无玩家卡（上游事实） |
| `checksum_reopen_line.js` | 重开例行校验 | `player_actions:checksum_reopen_line` | 卡从未下发 |
| `citation_trace_source.js` | 翻到那一页 | `player_actions:citation_trace_source` | 卡从未下发 |
| `escape_departure_launch.js` | 出发 | `player_actions:escape_departure_launch` | 卡可点但未被点击 |
| `escape_plan_agricultural.js` | 预案对接：农业 | `player_actions:escape_plan_agricultural` | 卡从未下发 |
| `escape_plan_mechanical.js` | 预案对接：机械 | `player_actions:escape_plan_mechanical` | 卡从未下发 |
| `escape_plan_medical.js` | 预案对接：医疗 | `player_actions:escape_plan_medical` | 卡从未下发 |
| `escape_plan_mines.js` | 预案对接：矿业 | `player_actions:escape_plan_mines` | 卡从未下发 |
| `escape_plan_order.js` | 预案对接：秩序 | `player_actions:escape_plan_order` | 卡从未下发 |
| `escape_plan_supply.js` | 预案对接：补给 | `player_actions:escape_plan_supply` | 卡从未下发 |
| `escape_prep_care.js` | 照护准备 | `player_actions:escape_prep_care` | 卡从未下发 |
| `escape_prep_production.js` | 生产起点 | `player_actions:escape_prep_production` | 卡从未下发 |
| `escape_prep_transfer_materials.js` | 划拨：封存装备材料 | `player_actions:escape_prep_transfer_materials` | 卡从未下发 |
| `escape_prep_transfer_supplies.js` | 划拨：封存便携补给 | `player_actions:escape_prep_transfer_supplies` | 卡从未下发 |
| `escape_window_riot.js` | 全面暴乱 | `player_actions:escape_window_riot` | 卡可点但未被点击 |
| `expose_execution_failure.js` | 公开执行失败 | `player_actions:expose_execution_failure` | 卡可点但未被点击 |
| `legitimacy_survey.js` | 接触：调查居民实际信任谁 | `player_actions:legitimacy_survey` | 卡从未下发 |
| `mayor_ally_accept.js` | 接受：把他当部分盟友 | `player_actions:mayor_ally_accept` | 卡从未下发 |
| `mayor_ally_bypass.js` | 绕过：他不知道真相，所以不可用 | `player_actions:mayor_ally_bypass` | 卡从未下发 |
| `negotiation_offer_terms.js` | 谈判：把条款摆上桌面 | `player_actions:negotiation_offer_terms` | 卡可点但未被点击 |
| `publish_evidence.js` | 公开发布证据 | `player_actions:publish_evidence` | 卡下发但从未可点 |
| `review_accept_extra_step.js` | 把复核手续走完 | `player_actions:review_accept_extra_step` | 卡从未下发 |
| `route_survey_reaccept.js` | 再接受：挑更险的时辰重新丈量 | `player_actions:route_survey_reaccept` | 卡可点但未被点击 |
| `silo1_purge_countermeasure.js` | 复核夜的两页名册 | `player_actions:silo1_purge_countermeasure` | 卡从未下发 |
| `purge_plot_leak.js` | 把清点的时间讲出去 | `player_actions:silo1_purge_plot_leak` | 卡从未下发 |
| `succession_pure_rule.js` | 继承抉择：接受纯粹人治 | `player_actions:succession_pure_rule` | 卡从未下发 |
| `succession_seed_procedure.js` | 继承抉择：埋程序种子 | `player_actions:succession_seed_procedure` | 卡从未下发 |
| `termination_channel_jam.js` | 值夜里的一次检修 | `player_actions:termination_channel_jam` | 卡从未下发 |
| `agent_erasure_staged.js` | 抹除已在准备 | `special:agent_erasure_staged` | 无玩家卡（上游事实） |
| `archive_access_trail.js` | 调阅留痕 | `special:archive_access_trail` | 无玩家卡（上游事实） |
| `archive_review_opened.js` | 档案复查开始 | `special:archive_review_opened` | 无玩家卡（上游事实） |
| `charter_lock_day.js` | 锁定日 | `special:charter_lock_day` | 无玩家卡（上游事实） |
| `checksum_goes_silent.js` | 例行校验没有来 | `special:checksum_goes_silent` | 无玩家卡（上游事实） |
| `checksum_silence_holds.js` | 沉默被当成正常 | `special:checksum_silence_holds` | 无玩家卡（上游事实） |
| `citation_goes_unanswered.js` | 出处彻底烂掉 | `special:citation_goes_unanswered` | 无玩家卡（上游事实） |
| `citation_goes_unattributed.js` | 引用没有出处 | `special:citation_goes_unattributed` | 无玩家卡（上游事实） |
| `clause_copies_circulate.js` | 条款抄本 | `special:clause_copies_circulate` | 无玩家卡（上游事实） |
| `copies_stall_at_one_floor.js` | 抄本停在某一层 | `special:copies_stall_at_one_floor` | 无玩家卡（上游事实） |
| `desk_temporarily_handed_over.js` | 职务暂时交接 | `special:desk_temporarily_handed_over` | 无玩家卡（上游事实） |
| `escape_window_riot_bill.js` | 账单的第二期 | `special:escape_window_riot_bill` | 无玩家卡（上游事实） |
| `fact_cited_absent.js` | 不在场的引用 | `special:fact_cited_absent` | 无玩家卡（上游事实） |
| `home_checked_while_out.js` | 你不在的时候 | `special:home_checked_while_out` | 无玩家卡（上游事实） |
| `identity_query_local.js` | 本地执法复核来历 | `special:identity_query_local` | 无玩家卡（上游事实） |
| `identity_trace_accumulates.js` | 身份痕迹累积 | `special:identity_trace_accumulates` | 无玩家卡（上游事实） |
| `info_vigil_eve.js` | 守夜 | `special:info_vigil_eve` | 无玩家卡（上游事实） |
| `last_interlock_warming.js` | 保障机制升温 | `special:last_interlock_warming` | 无玩家卡（上游事实） |
| `mayor_ally_price.js` | 盟友的价码 | `special:mayor_ally_price` | 无玩家卡（上游事实） |
| `mayor_bypass_drift.js` | 无人承接的秩序 | `special:mayor_bypass_drift` | 无玩家卡（上游事实） |
| `mayor_crisis_stage.js` | 危机给了市长舞台 | `special:mayor_crisis_stage` | 无玩家卡（上游事实） |
| `mayor_public_stand.js` | 公开担当时刻 | `special:mayor_public_stand` | 无玩家卡（上游事实） |
| `police_obedience_shift.js` | 警察转向 | `special:police_obedience_shift` | 无玩家卡（上游事实） |
| `public_fact_cross_dept.js` | 公共事实跨部门 | `special:public_fact_cross_dept` | 无玩家卡（上游事实） |
| `receipt_comes_unsigned.js` | 没有署名的回执 | `special:receipt_comes_unsigned` | 无玩家卡（上游事实） |
| `reset_completed.js` | 遗忘完成 | `special:reset_completed` | 无玩家卡（上游事实） |
| `review_becomes_standard.js` | 多出来的手续成了常例 | `special:review_becomes_standard` | 无玩家卡（上游事实） |
| `review_lingers.js` | 多出来的一道手续 | `special:review_lingers` | 无玩家卡（上游事实） |
| `shift_ledger_discrepancy.js` | 班次账对不上 | `special:shift_ledger_discrepancy` | 无玩家卡（上游事实） |
| `silo1_purge_exposed.js` | 整肃图谋被揭穿 | `special:silo1_purge_exposed` | 无玩家卡（上游事实） |
| `silo1_purge_omen.js` | 本地整肃征兆 | `special:silo1_purge_omen` | 无玩家卡（上游事实） |
| `silo1_purge_softened.js` | 被动过的名册 | `special:silo1_purge_softened` | 无玩家卡（上游事实） |
| `silo1_ultimatum_cross.js` | 一号地堡通牒 | `special:silo1_ultimatum_cross` | 无玩家卡（上游事实） |
| `strike_reconnaissance.js` | 外部投送侦察 | `special:strike_reconnaissance` | 无玩家卡（上游事实） |
| `termination_channel_disrupted.js` | 终止信道被干扰 | `special:termination_channel_disrupted` | 无玩家卡（上游事实） |
| `termination_channel_test.js` | 终止链路自检 | `special:termination_channel_test` | 无玩家卡（上游事实） |
| `verification_receipt.js` | 核验回执 | `special:verification_receipt` | 无玩家卡（上游事实） |

## 附录 E：第三组（a5bdd2b，96 月，轮换）全部内容事件（213 条）

| 组 | 文件 | 内容 | zero 局/次 | normal 局/次 | 首月(normal) | 口径 |
|---|---|---|---|---|---|---|
| crisis | `bombing_terminal.js` | 远程投送打击<br>`crisis:bombing_terminal` | 0/0 | 0/0 | 0 | 均未触发 |
| crisis | `silo1_purge_execution.js` | 本地整肃执行<br>`crisis:silo1_purge_execution` | 0/0 | 0/0 | 0 | 均未触发 |
| crisis | `termination_release.js` | 终止投放生效<br>`crisis:termination_release` | 0/0 | 0/0 | 0 | 均未触发 |
| crisis | `fracture_point_of_no_return.js` | 不可逆点<br>`crisis:fracture_point_of_no_return` | 5/5 | 1/1 | 95 | 双口径 |
| crisis | `fracture_infrastructure.js` | 维生基础失守<br>`crisis:fracture_infrastructure` | 5/5 | 3/3 | 84 | 双口径 |
| crisis | `advance_party_report.js` | 先遣回报<br>`crisis:advance_party_report` | 0/0 | 12/12 | 32 | 仅 normal |
| crisis | `charter_window_expiry.js` | 约章动能流失<br>`crisis:charter_window_expiry` | 0/0 | 18/18 | 7 | 仅 normal |
| crisis | `cleaning_witness_unrest.js` | 目击者余波<br>`crisis:cleaning_witness_unrest` | 3/3 | 20/21 | 38 | 双口径 |
| crisis | `blackout_cascade.js` | 停电级联<br>`crisis:blackout_cascade` | 35/762 | 35/769 | 10 | 双口径 |
| crisis | `conscription_backlash.js` | 轮班怨气<br>`crisis:conscription_backlash` | 35/440 | 35/446 | 53 | 双口径 |
| crisis | `food_poisoning.js` | 群体性食物中毒<br>`crisis:food_poisoning` | 35/912 | 35/913 | 13 | 双口径 |
| crisis | `lower_deck_collapse.js` | 底层结构事故<br>`crisis:lower_deck_collapse` | 35/794 | 35/793 | 6 | 双口径 |
| crisis | `purge_backlash.js` | 清洗反弹<br>`crisis:purge_backlash` | 35/105 | 35/105 | 5 | 双口径 |
| crisis | `reset_execution.js` | 重置执行令<br>`crisis:reset_execution` | 35/105 | 35/105 | 25 | 双口径 |
| crisis | `reset_omen_requisition.js` | 异常请领<br>`crisis:reset_omen_requisition` | 35/105 | 35/105 | 16 | 双口径 |
| crisis | `strain_side_effects.js` | 变异株副作用<br>`crisis:strain_side_effects` | 35/105 | 35/105 | 24 | 双口径 |
| crisis | `water_leak.js` | 供水管线泄漏<br>`crisis:water_leak` | 35/1079 | 35/1085 | 2 | 双口径 |
| histories | `archive_truth_broadcast.js` | 档案真相广播<br>`histories:archive_truth_broadcast` | 35/35 | 35/35 | 1 | 双口径 |
| histories | `neighbor_silo_silence.js` | 邻堡静默<br>`histories:neighbor_silo_silence` | 35/35 | 35/35 | 25 | 双口径 |
| histories | `silo1_destroyed_signal.js` | 一号地堡失去联系<br>`histories:silo1_destroyed_signal` | 32/32 | 35/35 | 97 | 双口径 |
| histories | `silo1_ultimatum.js` | 一号地堡最后通牒<br>`histories:silo1_ultimatum` | 35/35 | 35/35 | 49 | 双口径 |
| player_actions | `checksum_reopen_line.js` | 重开例行校验<br>`player_actions:checksum_reopen_line` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `citation_trace_source.js` | 翻到那一页<br>`player_actions:citation_trace_source` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_departure_launch.js` | 出发<br>`player_actions:escape_departure_launch` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_plan_agricultural.js` | 预案对接：农业<br>`player_actions:escape_plan_agricultural` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_plan_mechanical.js` | 预案对接：机械<br>`player_actions:escape_plan_mechanical` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_plan_medical.js` | 预案对接：医疗<br>`player_actions:escape_plan_medical` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_plan_mines.js` | 预案对接：矿业<br>`player_actions:escape_plan_mines` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_plan_order.js` | 预案对接：秩序<br>`player_actions:escape_plan_order` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_plan_supply.js` | 预案对接：补给<br>`player_actions:escape_plan_supply` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_prep_care.js` | 照护准备<br>`player_actions:escape_prep_care` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_prep_production.js` | 生产起点<br>`player_actions:escape_prep_production` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_prep_transfer_materials.js` | 划拨：封存装备材料<br>`player_actions:escape_prep_transfer_materials` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_prep_transfer_supplies.js` | 划拨：封存便携补给<br>`player_actions:escape_prep_transfer_supplies` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_spillover_send_physical.js` | 投递：实体交接<br>`player_actions:escape_spillover_send_physical` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_window_riot.js` | 全面暴乱<br>`player_actions:escape_window_riot` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `expose_execution_failure.js` | 公开执行失败<br>`player_actions:expose_execution_failure` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `legitimacy_survey.js` | 接触：调查居民实际信任谁<br>`player_actions:legitimacy_survey` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `mayor_ally_accept.js` | 接受：把他当部分盟友<br>`player_actions:mayor_ally_accept` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `mayor_ally_bypass.js` | 绕过：他不知道真相，所以不可用<br>`player_actions:mayor_ally_bypass` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `negotiation_offer_terms.js` | 谈判：把条款摆上桌面<br>`player_actions:negotiation_offer_terms` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `publish_evidence.js` | 公开发布证据<br>`player_actions:publish_evidence` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `review_accept_extra_step.js` | 把复核手续走完<br>`player_actions:review_accept_extra_step` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `route_survey_reaccept.js` | 再接受：挑更险的时辰重新丈量<br>`player_actions:route_survey_reaccept` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `silo1_purge_countermeasure.js` | 复核夜的两页名册<br>`player_actions:silo1_purge_countermeasure` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `purge_plot_leak.js` | 把清点的时间讲出去<br>`player_actions:silo1_purge_plot_leak` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `succession_pure_rule.js` | 继承抉择：接受纯粹人治<br>`player_actions:succession_pure_rule` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `succession_seed_procedure.js` | 继承抉择：埋程序种子<br>`player_actions:succession_seed_procedure` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `termination_channel_jam.js` | 值夜里的一次检修<br>`player_actions:termination_channel_jam` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_negotiation_guarantee.js` | 磋商：给出可信的保障<br>`player_actions:escape_negotiation_guarantee` | 0/0 | 1/1 | 86 | 仅 normal |
| player_actions | `escape_prep_suit_warehouse.js` | 防护服库开启<br>`player_actions:escape_prep_suit_warehouse` | 0/0 | 1/3 | 84 | 仅 normal |
| player_actions | `escape_window_orderly.js` | 有序占用撤离通道<br>`player_actions:escape_window_orderly` | 0/0 | 1/1 | 84 | 仅 normal |
| player_actions | `negotiation_hands_off.js` | 抉择：不接管，带组织离开<br>`player_actions:negotiation_hands_off` | 0/0 | 2/2 | 50 | 仅 normal |
| player_actions | `negotiation_takeover.js` | 抉择：接管市长职位<br>`player_actions:negotiation_takeover` | 0/0 | 4/4 | 30 | 仅 normal |
| player_actions | `charter_second_decline.js` | 再拒绝：这一次把门带上<br>`player_actions:charter_second_decline` | 0/0 | 5/5 | 7 | 仅 normal |
| player_actions | `charter_second_accept.js` | 再接受：把起草会重新点起来<br>`player_actions:charter_second_accept` | 0/0 | 6/6 | 7 | 仅 normal |
| player_actions | `escape_reception_stocking.js` | 接应点囤备<br>`player_actions:escape_reception_stocking` | 0/0 | 9/9 | 40 | 仅 normal |
| player_actions | `charter_contact_defer.js` | 暂缓：先不回应<br>`player_actions:charter_contact_defer` | 0/0 | 11/11 | 1 | 仅 normal |
| player_actions | `pre_fall_total_riot.js` | 以立即全面暴乱证明开放<br>`player_actions:pre_fall_total_riot` | 0/0 | 11/11 | 85 | 仅 normal |
| player_actions | `route_survey_defer.js` | 暂缓：先把别的事做完<br>`player_actions:route_survey_defer` | 0/0 | 11/11 | 24 | 仅 normal |
| player_actions | `advance_party_dispatch.js` | 先遣出发<br>`player_actions:advance_party_dispatch` | 0/0 | 12/12 | 28 | 仅 normal |
| player_actions | `charter_contact_accept.js` | 接受：把断点交给程序<br>`player_actions:charter_contact_accept` | 0/0 | 12/12 | 1 | 仅 normal |
| player_actions | `charter_contact_decline.js` | 拒绝：材料另寻出路<br>`player_actions:charter_contact_decline` | 0/0 | 12/12 | 1 | 仅 normal |
| player_actions | `pre_fall_loyalty_mobilization.js` | 以全面忠诚动员换取秩序<br>`player_actions:pre_fall_loyalty_mobilization` | 0/0 | 12/12 | 85 | 仅 normal |
| player_actions | `pre_fall_open_inquiry.js` | 维持最低秩序，公开质询照常<br>`player_actions:pre_fall_open_inquiry` | 0/0 | 12/12 | 85 | 仅 normal |
| player_actions | `route_survey_accept.js` | 接受：开始勘察路线<br>`player_actions:route_survey_accept` | 0/0 | 12/12 | 24 | 仅 normal |
| player_actions | `route_survey_conduct.js` | 随行：把丈量走完<br>`player_actions:route_survey_conduct` | 0/0 | 12/12 | 24 | 仅 normal |
| player_actions | `route_survey_decline.js` | 拒绝：现在还不是时候<br>`player_actions:route_survey_decline` | 0/0 | 12/12 | 24 | 仅 normal |
| player_actions | `accusation_stand_with_drafters.js` | 留在起草桌旁<br>`player_actions:accusation_stand_with_drafters` | 0/0 | 18/18 | 50 | 仅 normal |
| player_actions | `wall_resubmit_with_note.js` | 附说明重递<br>`player_actions:wall_resubmit_with_note` | 0/0 | 18/18 | 31 | 仅 normal |
| player_actions | `custody_request_receipt.js` | 索要转出回执<br>`player_actions:custody_request_receipt` | 0/0 | 20/20 | 40 | 仅 normal |
| player_actions | `escape_drill.js` | 演练<br>`player_actions:escape_drill` | 0/0 | 24/162 | 27 | 仅 normal |
| player_actions | `crosscheck_request_copy.js` | 调阅副本<br>`player_actions:crosscheck_request_copy` | 0/0 | 26/26 | 40 | 仅 normal |
| player_actions | `negotiation_open_channel.js` | 谈判：搭上市长办公室的秘密线路<br>`player_actions:negotiation_open_channel` | 0/0 | 34/34 | 26 | 仅 normal |
| player_actions | `negotiation_probe.js` | 谈判：再递一轮话<br>`player_actions:negotiation_probe` | 0/0 | 34/1641 | 27 | 仅 normal |
| player_actions | `charter_contact_offer.js` | 接触：程序派联系人<br>`player_actions:charter_contact_offer` | 0/0 | 35/35 | 1 | 仅 normal |
| player_actions | `distortion_restore_original.js` | 重贴原件<br>`player_actions:distortion_restore_original` | 0/0 | 35/35 | 39 | 仅 normal |
| player_actions | `escape_prep_suit_repair.js` | 暗中修复防护服<br>`player_actions:escape_prep_suit_repair` | 0/0 | 35/697 | 25 | 仅 normal |
| player_actions | `escape_spillover_cross_signal.js` | 信道：跨堡信号<br>`player_actions:escape_spillover_cross_signal` | 0/0 | 35/797 | 1 | 仅 normal |
| player_actions | `escape_spillover_it_line.js` | 信道：IT 专线夹带<br>`player_actions:escape_spillover_it_line` | 0/0 | 35/805 | 1 | 仅 normal |
| player_actions | `escape_spillover_package_conceal.js` | 封装：隐匿与交接<br>`player_actions:escape_spillover_package_conceal` | 0/0 | 35/35 | 16 | 仅 normal |
| player_actions | `escape_spillover_package_counter.js` | 封装：反制方法<br>`player_actions:escape_spillover_package_counter` | 0/0 | 35/35 | 15 | 仅 normal |
| player_actions | `escape_spillover_package_facts.js` | 封装：事实与来源<br>`player_actions:escape_spillover_package_facts` | 0/0 | 35/35 | 13 | 仅 normal |
| player_actions | `escape_spillover_package_relay.js` | 封装：再传递<br>`player_actions:escape_spillover_package_relay` | 0/0 | 35/35 | 14 | 仅 normal |
| player_actions | `escape_spillover_package_verify.js` | 封装：独立核验<br>`player_actions:escape_spillover_package_verify` | 0/0 | 35/35 | 15 | 仅 normal |
| player_actions | `escape_spillover_physical.js` | 信道：实体交接<br>`player_actions:escape_spillover_physical` | 0/0 | 35/617 | 24 | 仅 normal |
| player_actions | `escape_spillover_send_cross_signal.js` | 投递：定向波束<br>`player_actions:escape_spillover_send_cross_signal` | 0/0 | 35/72 | 20 | 仅 normal |
| player_actions | `escape_spillover_send_it_line.js` | 投递：专线夹带<br>`player_actions:escape_spillover_send_it_line` | 0/0 | 35/293 | 18 | 仅 normal |
| player_actions | `investigate_dispatch.js` | 定向调查：法警调度<br>`player_actions:investigate_dispatch` | 0/0 | 35/35 | 3 | 仅 normal |
| player_actions | `receiver_verify_accompany.js` | 陪同回查<br>`player_actions:receiver_verify_accompany` | 0/0 | 35/35 | 2 | 仅 normal |
| player_actions | `reset_countermeasure_offer.js` | 分发托管<br>`player_actions:reset_countermeasure_offer` | 0/0 | 35/35 | 16 | 仅 normal |
| player_actions | `route_survey_offer.js` | 接触：机械侧的路线勘察<br>`player_actions:route_survey_offer` | 0/0 | 35/35 | 24 | 仅 normal |
| player_actions | `verify_evidence.js` | 核验档案<br>`player_actions:verify_evidence` | 0/0 | 35/35 | 4 | 仅 normal |
| rules | `rebellion_escalation.js` | 叛乱升级规则<br>`rules:rebellion_escalation_rule` | 5/77 | 7/58 | 75 | 双口径 |
| rules | `delayed_riot.js` | 暴乱爆发<br>`rules:delayed_riot` | 35/684 | 35/686 | 28 | 双口径 |
| rules | `panic_storm.js` | 恐慌风暴规则<br>`rules:panic_storm_delay_rule` | 35/706 | 35/707 | 25 | 双口径 |
| rules | `supplies_shortage.js` | 物资短缺规则<br>`rules:supplies_shortage_rule` | 35/1916 | 35/1940 | 14 | 双口径 |
| special | `agent_erasure_staged.js` | 抹除已在准备<br>`special:agent_erasure_staged` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `archive_access_trail.js` | 调阅留痕<br>`special:archive_access_trail` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `archive_review_opened.js` | 档案复查开始<br>`special:archive_review_opened` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `charter_lock_day.js` | 锁定日<br>`special:charter_lock_day` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `checksum_goes_silent.js` | 例行校验没有来<br>`special:checksum_goes_silent` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `checksum_silence_holds.js` | 沉默被当成正常<br>`special:checksum_silence_holds` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `citation_goes_unanswered.js` | 出处彻底烂掉<br>`special:citation_goes_unanswered` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `citation_goes_unattributed.js` | 引用没有出处<br>`special:citation_goes_unattributed` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `clause_copies_circulate.js` | 条款抄本<br>`special:clause_copies_circulate` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `copies_stall_at_one_floor.js` | 抄本停在某一层<br>`special:copies_stall_at_one_floor` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `desk_temporarily_handed_over.js` | 职务暂时交接<br>`special:desk_temporarily_handed_over` | 0/0 | 0/0 | 0 | 均未触发 |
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
| special | `public_fact_cross_dept.js` | 公共事实跨部门<br>`special:public_fact_cross_dept` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `receipt_comes_unsigned.js` | 没有署名的回执<br>`special:receipt_comes_unsigned` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `reset_completed.js` | 遗忘完成<br>`special:reset_completed` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `review_becomes_standard.js` | 多出来的手续成了常例<br>`special:review_becomes_standard` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `review_lingers.js` | 多出来的一道手续<br>`special:review_lingers` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `shift_ledger_discrepancy.js` | 班次账对不上<br>`special:shift_ledger_discrepancy` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `silo1_purge_exposed.js` | 整肃图谋被揭穿<br>`special:silo1_purge_exposed` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `silo1_purge_omen.js` | 本地整肃征兆<br>`special:silo1_purge_omen` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `silo1_purge_softened.js` | 被动过的名册<br>`special:silo1_purge_softened` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `silo1_ultimatum_cross.js` | 一号地堡通牒<br>`special:silo1_ultimatum_cross` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `strike_reconnaissance.js` | 外部投送侦察<br>`special:strike_reconnaissance` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `termination_channel_disrupted.js` | 终止信道被干扰<br>`special:termination_channel_disrupted` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `termination_channel_test.js` | 终止链路自检<br>`special:termination_channel_test` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `verification_receipt.js` | 核验回执<br>`special:verification_receipt` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `escape_window_open.js` | 开窗<br>`special:escape_window_open` | 0/0 | 1/1 | 84 | 仅 normal |
| special | `escape_window_orderly_yield.js` | 轮班表的利息<br>`special:escape_window_orderly_yield` | 0/0 | 1/1 | 87 | 仅 normal |
| special | `fracture_confirmed.js` | 断层确认<br>`special:fracture_confirmed` | 5/5 | 1/1 | 95 | 双口径 |
| special | `underground_coordination.js` | 地下协调网络<br>`special:underground_coordination` | 5/14 | 5/10 | 83 | 双口径 |
| special | `negotiation_compromise_weight.js` | 妥协的分量<br>`special:negotiation_compromise_weight` | 0/0 | 6/6 | 33 | 仅 normal |
| special | `charter_defer_knock.js` | 第二次敲门<br>`special:charter_defer_knock` | 0/0 | 11/11 | 7 | 仅 normal |
| special | `charter_accept_momentum.js` | 起草会的账<br>`special:charter_accept_momentum` | 0/0 | 12/12 | 6 | 仅 normal |
| special | `route_accept_cost_due.js` | 路线的账<br>`special:route_accept_cost_due` | 0/0 | 12/12 | 29 | 仅 normal |
| special | `route_confirmed.js` | 路线成形<br>`special:route_confirmed` | 0/0 | 12/12 | 24 | 仅 normal |
| special | `route_survey_step.js` | 勘察：丈量大山的心脏<br>`special:route_survey_step` | 0/0 | 12/12 | 24 | 仅 normal |
| special | `charter_decline_reroute.js` | 材料流向市长圈层<br>`special:charter_decline_reroute` | 0/0 | 17/17 | 5 | 仅 normal |
| special | `info_fact_fading.js` | 淡忘预警<br>`special:info_fact_fading` | 0/0 | 17/17 | 95 | 仅 normal |
| special | `mayor_evidence_step.js` | 喂证：责任链材料进 Mayor 圈层<br>`special:mayor_evidence_step` | 0/0 | 17/551 | 1 | 仅 normal |
| special | `accusation_reaches_the_table.js` | 收走的是草稿<br>`special:accusation_reaches_the_table` | 0/0 | 18/18 | 50 | 仅 normal |
| special | `accusation_widens.js` | 名单继续变长<br>`special:accusation_widens` | 0/0 | 18/18 | 53 | 仅 normal |
| special | `charter_draft_convened.js` | 起草会议召开<br>`special:charter_draft_convened` | 0/0 | 18/18 | 3 | 仅 normal |
| special | `charter_draft_step.js` | 起草步骤：供证不代笔<br>`special:charter_draft_step` | 0/0 | 18/864 | 1 | 仅 normal |
| special | `charter_supporter_accused.js` | 指控支持者<br>`special:charter_supporter_accused` | 0/0 | 18/18 | 49 | 仅 normal |
| special | `procedural_wall.js` | 程序派的墙<br>`special:procedural_wall` | 0/0 | 18/18 | 30 | 仅 normal |
| special | `wall_gets_a_second_review.js` | 墙又退回一页<br>`special:wall_gets_a_second_review` | 0/0 | 18/18 | 31 | 仅 normal |
| special | `wall_locks_from_inside.js` | 门从里面闩死了<br>`special:wall_locks_from_inside` | 0/0 | 18/18 | 34 | 仅 normal |
| special | `pro_foreign_awakening.js` | 亲外思潮觉醒<br>`special:pro_foreign_awakening` | 8/8 | 20/22 | 32 | 双口径 |
| special | `open_discourse_milestone.js` | 开放表达里程碑<br>`special:open_discourse_milestone` | 3/5 | 21/29 | 33 | 双口径 |
| special | `public_cleaning_sentence.js` | 公开清洁判决<br>`special:public_cleaning_sentence` | 3/3 | 21/22 | 33 | 双口径 |
| special | `route_second_window.js` | 第二扇窗<br>`special:route_second_window` | 0/0 | 23/23 | 28 | 仅 normal |
| special | `negotiation_rupture_echo.js` | 断线的回声<br>`special:negotiation_rupture_echo` | 0/0 | 28/28 | 29 | 仅 normal |
| special | `volunteers_stop_asking.js` | 想走的人不再来问<br>`special:volunteers_stop_asking` | 0/0 | 31/31 | 45 | 仅 normal |
| special | `archive_purge_order.js` | 档案清洗令<br>`special:archive_purge_order` | 35/105 | 35/105 | 1 | 双口径 |
| special | `archive_salvage_operation.js` | 档案打捞<br>`special:archive_salvage_operation` | 35/694 | 35/700 | 18 | 双口径 |
| special | `bailiff_dispatch_evidence_a.js` | 法警调度记录：深夜调令<br>`special:bailiff_dispatch_evidence_a` | 0/0 | 35/35 | 7 | 仅 normal |
| special | `bailiff_dispatch_evidence_b.js` | 法警调度记录：越区执法<br>`special:bailiff_dispatch_evidence_b` | 0/0 | 35/35 | 2 | 仅 normal |
| special | `copies_distributed.js` | 副本离手<br>`special:copies_distributed` | 0/0 | 35/35 | 16 | 仅 normal |
| special | `crosscheck_goes_void.js` | 核对就此作废<br>`special:crosscheck_goes_void` | 0/0 | 35/35 | 43 | 仅 normal |
| special | `crosscheck_under_inquiry.js` | 只剩下一卷<br>`special:crosscheck_under_inquiry` | 0/0 | 35/35 | 40 | 仅 normal |
| special | `custody_trail_goes_cold.js` | 材料彻底失去下落<br>`special:custody_trail_goes_cold` | 0/0 | 35/35 | 43 | 仅 normal |
| special | `custody_window_closes.js` | 这条队不在了<br>`special:custody_window_closes` | 0/0 | 35/35 | 40 | 仅 normal |
| special | `departure_willingness.js` | 想走的人<br>`special:departure_willingness` | 35/105 | 35/105 | 24 | 双口径 |
| special | `distortion_goes_unchecked.js` | 没人再对原件<br>`special:distortion_goes_unchecked` | 0/0 | 35/35 | 39 | 仅 normal |
| special | `distortion_sets_in.js` | 走样的版本成了唯一版本<br>`special:distortion_sets_in` | 0/0 | 35/35 | 42 | 仅 normal |
| special | `energy_rolling_blackout.js` | 分区轮流停电<br>`special:energy_rolling_blackout` | 35/764 | 35/770 | 8 | 双口径 |
| special | `evidence_custody_delay.js` | 延迟执行<br>`special:evidence_custody_delay` | 0/0 | 35/35 | 37 | 仅 normal |
| special | `first_receiver_verifies.js` | 接收者核验<br>`special:first_receiver_verifies` | 0/0 | 35/35 | 52 | 仅 normal |
| special | `geothermal_surge.js` | 地热脉冲<br>`special:geothermal_surge` | 35/687 | 35/698 | 18 | 双口径 |
| special | `grief_release_ritual.js` | 灾后互助<br>`special:grief_release_ritual` | 35/2010 | 35/2057 | 2 | 双口径 |
| special | `history_burden_awakened.js` | 历史包袱觉醒<br>`special:history_burden_awakened` | 35/105 | 35/105 | 1 | 双口径 |
| special | `hydroponics_mutant_strain.js` | 变异株选育<br>`special:hydroponics_mutant_strain` | 35/105 | 35/105 | 18 | 双口径 |
| special | `independent_receivers_met.js` | 独立接收者达标<br>`special:independent_receivers_met` | 0/0 | 35/35 | 2 | 仅 normal |
| special | `intermediary_turns_away.js` | 中间人改口<br>`special:intermediary_turns_away` | 0/0 | 35/35 | 37 | 仅 normal |
| special | `judicial_crosscheck.js` | 案卷对上了<br>`special:judicial_crosscheck` | 0/0 | 35/36 | 37 | 仅 normal |
| special | `labor_conscription.js` | 强制轮班<br>`special:labor_conscription` | 35/457 | 35/468 | 50 | 双口径 |
| special | `line_routine_checksum.js` | 例行校验<br>`special:line_routine_checksum` | 0/0 | 35/35 | 42 | 仅 normal |
| special | `living_chain_confirmed.js` | 活链确认<br>`special:living_chain_confirmed` | 0/0 | 35/35 | 13 | 仅 normal |
| special | `materials_cannibalization.js` | 底层设施拆解<br>`special:materials_cannibalization` | 35/803 | 35/805 | 2 | 双口径 |
| special | `network_data_cache.js` | 邻堡数据缓存<br>`special:network_data_cache` | 35/35 | 35/35 | 25 | 双口径 |
| special | `normalcy_hardens.js` | 常态硬化<br>`special:normalcy_hardens` | 35/432 | 35/436 | 37 | 双口径 |
| special | `order_chain_breach.js` | 规则断点<br>`special:order_chain_breach` | 0/0 | 35/35 | 1 | 仅 normal |
| special | `outside_signal.js` | 接收到外部信号<br>`special:outside_signal` | 35/803 | 35/840 | 1 | 双口径 |
| special | `pre_fall_choice.js` | 覆灭前夕：最后一次先听谁的<br>`special:pre_fall_choice` | 33/66 | 35/70 | 85 | 双口径 |
| special | `pre_fall_echo.js` | 那一夜的余波<br>`special:pre_fall_echo` | 0/0 | 35/35 | 88 | 仅 normal |
| special | `receiver_backs_off.js` | 把手缩了回去<br>`special:receiver_backs_off` | 0/0 | 35/35 | 31 | 仅 normal |
| special | `replication_progress.js` | 复制推进<br>`special:replication_progress` | 0/0 | 35/1120 | 1 | 仅 normal |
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
| special | `silo1_fallout.js` | 静默余波<br>`special:silo1_fallout` | 32/32 | 35/35 | 97 | 双口径 |
| special | `stairwell_rumor_cascade.js` | 楼梯间流言网<br>`special:stairwell_rumor_cascade` | 35/102 | 35/103 | 25 | 双口径 |
| special | `structural_reinforcement.js` | 底层结构加固<br>`special:structural_reinforcement` | 35/158 | 35/171 | 25 | 双口径 |
| special | `terms_thin_out.js` | 条款少了几个名字<br>`special:terms_thin_out` | 0/0 | 35/35 | 36 | 仅 normal |
| special | `ultimatum_aftermath.js` | 通牒余波<br>`special:ultimatum_aftermath` | 35/35 | 35/35 | 52 | 双口径 |

## 附录 F：第四组（a5bdd2b，跑到终局，轮换）全部内容事件（213 条）

| 组 | 文件 | 内容 | zero 局/次 | normal 局/次 | 首月(normal) | 口径 |
|---|---|---|---|---|---|---|
| crisis | `bombing_terminal.js` | 远程投送打击<br>`crisis:bombing_terminal` | 0/0 | 0/0 | 0 | 均未触发 |
| crisis | `silo1_purge_execution.js` | 本地整肃执行<br>`crisis:silo1_purge_execution` | 0/0 | 0/0 | 0 | 均未触发 |
| crisis | `termination_release.js` | 终止投放生效<br>`crisis:termination_release` | 0/0 | 0/0 | 0 | 均未触发 |
| crisis | `fracture_point_of_no_return.js` | 不可逆点<br>`crisis:fracture_point_of_no_return` | 5/5 | 2/2 | 95 | 双口径 |
| crisis | `fracture_infrastructure.js` | 维生基础失守<br>`crisis:fracture_infrastructure` | 5/5 | 3/3 | 84 | 双口径 |
| crisis | `advance_party_report.js` | 先遣回报<br>`crisis:advance_party_report` | 0/0 | 12/12 | 32 | 仅 normal |
| crisis | `charter_window_expiry.js` | 约章动能流失<br>`crisis:charter_window_expiry` | 0/0 | 18/18 | 7 | 仅 normal |
| crisis | `cleaning_witness_unrest.js` | 目击者余波<br>`crisis:cleaning_witness_unrest` | 3/3 | 20/21 | 38 | 双口径 |
| crisis | `blackout_cascade.js` | 停电级联<br>`crisis:blackout_cascade` | 35/763 | 35/769 | 10 | 双口径 |
| crisis | `conscription_backlash.js` | 轮班怨气<br>`crisis:conscription_backlash` | 35/443 | 35/446 | 53 | 双口径 |
| crisis | `food_poisoning.js` | 群体性食物中毒<br>`crisis:food_poisoning` | 35/912 | 35/913 | 13 | 双口径 |
| crisis | `lower_deck_collapse.js` | 底层结构事故<br>`crisis:lower_deck_collapse` | 35/794 | 35/793 | 6 | 双口径 |
| crisis | `purge_backlash.js` | 清洗反弹<br>`crisis:purge_backlash` | 35/105 | 35/105 | 5 | 双口径 |
| crisis | `reset_execution.js` | 重置执行令<br>`crisis:reset_execution` | 35/105 | 35/105 | 25 | 双口径 |
| crisis | `reset_omen_requisition.js` | 异常请领<br>`crisis:reset_omen_requisition` | 35/105 | 35/105 | 16 | 双口径 |
| crisis | `strain_side_effects.js` | 变异株副作用<br>`crisis:strain_side_effects` | 35/105 | 35/105 | 24 | 双口径 |
| crisis | `water_leak.js` | 供水管线泄漏<br>`crisis:water_leak` | 35/1079 | 35/1085 | 2 | 双口径 |
| histories | `archive_truth_broadcast.js` | 档案真相广播<br>`histories:archive_truth_broadcast` | 35/35 | 35/35 | 1 | 双口径 |
| histories | `neighbor_silo_silence.js` | 邻堡静默<br>`histories:neighbor_silo_silence` | 35/35 | 35/35 | 25 | 双口径 |
| histories | `silo1_destroyed_signal.js` | 一号地堡失去联系<br>`histories:silo1_destroyed_signal` | 32/32 | 35/35 | 97 | 双口径 |
| histories | `silo1_ultimatum.js` | 一号地堡最后通牒<br>`histories:silo1_ultimatum` | 35/35 | 35/35 | 49 | 双口径 |
| player_actions | `checksum_reopen_line.js` | 重开例行校验<br>`player_actions:checksum_reopen_line` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `citation_trace_source.js` | 翻到那一页<br>`player_actions:citation_trace_source` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_departure_launch.js` | 出发<br>`player_actions:escape_departure_launch` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_plan_agricultural.js` | 预案对接：农业<br>`player_actions:escape_plan_agricultural` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_plan_mechanical.js` | 预案对接：机械<br>`player_actions:escape_plan_mechanical` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_plan_medical.js` | 预案对接：医疗<br>`player_actions:escape_plan_medical` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_plan_mines.js` | 预案对接：矿业<br>`player_actions:escape_plan_mines` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_plan_order.js` | 预案对接：秩序<br>`player_actions:escape_plan_order` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_plan_supply.js` | 预案对接：补给<br>`player_actions:escape_plan_supply` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_prep_care.js` | 照护准备<br>`player_actions:escape_prep_care` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_prep_production.js` | 生产起点<br>`player_actions:escape_prep_production` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_prep_transfer_materials.js` | 划拨：封存装备材料<br>`player_actions:escape_prep_transfer_materials` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_prep_transfer_supplies.js` | 划拨：封存便携补给<br>`player_actions:escape_prep_transfer_supplies` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_spillover_send_physical.js` | 投递：实体交接<br>`player_actions:escape_spillover_send_physical` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_window_riot.js` | 全面暴乱<br>`player_actions:escape_window_riot` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `expose_execution_failure.js` | 公开执行失败<br>`player_actions:expose_execution_failure` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `legitimacy_survey.js` | 接触：调查居民实际信任谁<br>`player_actions:legitimacy_survey` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `mayor_ally_accept.js` | 接受：把他当部分盟友<br>`player_actions:mayor_ally_accept` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `mayor_ally_bypass.js` | 绕过：他不知道真相，所以不可用<br>`player_actions:mayor_ally_bypass` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `negotiation_offer_terms.js` | 谈判：把条款摆上桌面<br>`player_actions:negotiation_offer_terms` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `publish_evidence.js` | 公开发布证据<br>`player_actions:publish_evidence` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `review_accept_extra_step.js` | 把复核手续走完<br>`player_actions:review_accept_extra_step` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `route_survey_reaccept.js` | 再接受：挑更险的时辰重新丈量<br>`player_actions:route_survey_reaccept` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `silo1_purge_countermeasure.js` | 复核夜的两页名册<br>`player_actions:silo1_purge_countermeasure` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `purge_plot_leak.js` | 把清点的时间讲出去<br>`player_actions:silo1_purge_plot_leak` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `succession_pure_rule.js` | 继承抉择：接受纯粹人治<br>`player_actions:succession_pure_rule` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `succession_seed_procedure.js` | 继承抉择：埋程序种子<br>`player_actions:succession_seed_procedure` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `termination_channel_jam.js` | 值夜里的一次检修<br>`player_actions:termination_channel_jam` | 0/0 | 0/0 | 0 | 均未触发 |
| player_actions | `escape_negotiation_guarantee.js` | 磋商：给出可信的保障<br>`player_actions:escape_negotiation_guarantee` | 0/0 | 1/1 | 86 | 仅 normal |
| player_actions | `escape_prep_suit_warehouse.js` | 防护服库开启<br>`player_actions:escape_prep_suit_warehouse` | 0/0 | 1/3 | 84 | 仅 normal |
| player_actions | `escape_window_orderly.js` | 有序占用撤离通道<br>`player_actions:escape_window_orderly` | 0/0 | 1/1 | 84 | 仅 normal |
| player_actions | `negotiation_hands_off.js` | 抉择：不接管，带组织离开<br>`player_actions:negotiation_hands_off` | 0/0 | 2/2 | 50 | 仅 normal |
| player_actions | `negotiation_takeover.js` | 抉择：接管市长职位<br>`player_actions:negotiation_takeover` | 0/0 | 4/4 | 30 | 仅 normal |
| player_actions | `charter_second_decline.js` | 再拒绝：这一次把门带上<br>`player_actions:charter_second_decline` | 0/0 | 5/5 | 7 | 仅 normal |
| player_actions | `charter_second_accept.js` | 再接受：把起草会重新点起来<br>`player_actions:charter_second_accept` | 0/0 | 6/6 | 7 | 仅 normal |
| player_actions | `escape_reception_stocking.js` | 接应点囤备<br>`player_actions:escape_reception_stocking` | 0/0 | 9/9 | 40 | 仅 normal |
| player_actions | `charter_contact_defer.js` | 暂缓：先不回应<br>`player_actions:charter_contact_defer` | 0/0 | 11/11 | 1 | 仅 normal |
| player_actions | `pre_fall_total_riot.js` | 以立即全面暴乱证明开放<br>`player_actions:pre_fall_total_riot` | 0/0 | 11/11 | 85 | 仅 normal |
| player_actions | `route_survey_defer.js` | 暂缓：先把别的事做完<br>`player_actions:route_survey_defer` | 0/0 | 11/11 | 24 | 仅 normal |
| player_actions | `advance_party_dispatch.js` | 先遣出发<br>`player_actions:advance_party_dispatch` | 0/0 | 12/12 | 28 | 仅 normal |
| player_actions | `charter_contact_accept.js` | 接受：把断点交给程序<br>`player_actions:charter_contact_accept` | 0/0 | 12/12 | 1 | 仅 normal |
| player_actions | `charter_contact_decline.js` | 拒绝：材料另寻出路<br>`player_actions:charter_contact_decline` | 0/0 | 12/12 | 1 | 仅 normal |
| player_actions | `pre_fall_loyalty_mobilization.js` | 以全面忠诚动员换取秩序<br>`player_actions:pre_fall_loyalty_mobilization` | 0/0 | 12/12 | 85 | 仅 normal |
| player_actions | `pre_fall_open_inquiry.js` | 维持最低秩序，公开质询照常<br>`player_actions:pre_fall_open_inquiry` | 0/0 | 12/12 | 85 | 仅 normal |
| player_actions | `route_survey_accept.js` | 接受：开始勘察路线<br>`player_actions:route_survey_accept` | 0/0 | 12/12 | 24 | 仅 normal |
| player_actions | `route_survey_conduct.js` | 随行：把丈量走完<br>`player_actions:route_survey_conduct` | 0/0 | 12/12 | 24 | 仅 normal |
| player_actions | `route_survey_decline.js` | 拒绝：现在还不是时候<br>`player_actions:route_survey_decline` | 0/0 | 12/12 | 24 | 仅 normal |
| player_actions | `accusation_stand_with_drafters.js` | 留在起草桌旁<br>`player_actions:accusation_stand_with_drafters` | 0/0 | 18/18 | 50 | 仅 normal |
| player_actions | `wall_resubmit_with_note.js` | 附说明重递<br>`player_actions:wall_resubmit_with_note` | 0/0 | 18/18 | 31 | 仅 normal |
| player_actions | `custody_request_receipt.js` | 索要转出回执<br>`player_actions:custody_request_receipt` | 0/0 | 20/20 | 40 | 仅 normal |
| player_actions | `escape_drill.js` | 演练<br>`player_actions:escape_drill` | 0/0 | 24/162 | 27 | 仅 normal |
| player_actions | `crosscheck_request_copy.js` | 调阅副本<br>`player_actions:crosscheck_request_copy` | 0/0 | 26/26 | 40 | 仅 normal |
| player_actions | `negotiation_open_channel.js` | 谈判：搭上市长办公室的秘密线路<br>`player_actions:negotiation_open_channel` | 0/0 | 34/34 | 26 | 仅 normal |
| player_actions | `negotiation_probe.js` | 谈判：再递一轮话<br>`player_actions:negotiation_probe` | 0/0 | 34/1675 | 27 | 仅 normal |
| player_actions | `charter_contact_offer.js` | 接触：程序派联系人<br>`player_actions:charter_contact_offer` | 0/0 | 35/35 | 1 | 仅 normal |
| player_actions | `distortion_restore_original.js` | 重贴原件<br>`player_actions:distortion_restore_original` | 0/0 | 35/35 | 39 | 仅 normal |
| player_actions | `escape_prep_suit_repair.js` | 暗中修复防护服<br>`player_actions:escape_prep_suit_repair` | 0/0 | 35/697 | 25 | 仅 normal |
| player_actions | `escape_spillover_cross_signal.js` | 信道：跨堡信号<br>`player_actions:escape_spillover_cross_signal` | 0/0 | 35/797 | 1 | 仅 normal |
| player_actions | `escape_spillover_it_line.js` | 信道：IT 专线夹带<br>`player_actions:escape_spillover_it_line` | 0/0 | 35/806 | 1 | 仅 normal |
| player_actions | `escape_spillover_package_conceal.js` | 封装：隐匿与交接<br>`player_actions:escape_spillover_package_conceal` | 0/0 | 35/35 | 16 | 仅 normal |
| player_actions | `escape_spillover_package_counter.js` | 封装：反制方法<br>`player_actions:escape_spillover_package_counter` | 0/0 | 35/35 | 15 | 仅 normal |
| player_actions | `escape_spillover_package_facts.js` | 封装：事实与来源<br>`player_actions:escape_spillover_package_facts` | 0/0 | 35/35 | 13 | 仅 normal |
| player_actions | `escape_spillover_package_relay.js` | 封装：再传递<br>`player_actions:escape_spillover_package_relay` | 0/0 | 35/35 | 14 | 仅 normal |
| player_actions | `escape_spillover_package_verify.js` | 封装：独立核验<br>`player_actions:escape_spillover_package_verify` | 0/0 | 35/35 | 15 | 仅 normal |
| player_actions | `escape_spillover_physical.js` | 信道：实体交接<br>`player_actions:escape_spillover_physical` | 0/0 | 35/617 | 24 | 仅 normal |
| player_actions | `escape_spillover_send_cross_signal.js` | 投递：定向波束<br>`player_actions:escape_spillover_send_cross_signal` | 0/0 | 35/72 | 20 | 仅 normal |
| player_actions | `escape_spillover_send_it_line.js` | 投递：专线夹带<br>`player_actions:escape_spillover_send_it_line` | 0/0 | 35/293 | 18 | 仅 normal |
| player_actions | `investigate_dispatch.js` | 定向调查：法警调度<br>`player_actions:investigate_dispatch` | 0/0 | 35/35 | 3 | 仅 normal |
| player_actions | `receiver_verify_accompany.js` | 陪同回查<br>`player_actions:receiver_verify_accompany` | 0/0 | 35/35 | 2 | 仅 normal |
| player_actions | `reset_countermeasure_offer.js` | 分发托管<br>`player_actions:reset_countermeasure_offer` | 0/0 | 35/35 | 16 | 仅 normal |
| player_actions | `route_survey_offer.js` | 接触：机械侧的路线勘察<br>`player_actions:route_survey_offer` | 0/0 | 35/35 | 24 | 仅 normal |
| player_actions | `verify_evidence.js` | 核验档案<br>`player_actions:verify_evidence` | 0/0 | 35/35 | 4 | 仅 normal |
| rules | `rebellion_escalation.js` | 叛乱升级规则<br>`rules:rebellion_escalation_rule` | 5/77 | 7/58 | 75 | 双口径 |
| rules | `delayed_riot.js` | 暴乱爆发<br>`rules:delayed_riot` | 35/687 | 35/686 | 28 | 双口径 |
| rules | `panic_storm.js` | 恐慌风暴规则<br>`rules:panic_storm_delay_rule` | 35/706 | 35/707 | 25 | 双口径 |
| rules | `supplies_shortage.js` | 物资短缺规则<br>`rules:supplies_shortage_rule` | 35/1916 | 35/1940 | 14 | 双口径 |
| special | `agent_erasure_staged.js` | 抹除已在准备<br>`special:agent_erasure_staged` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `archive_access_trail.js` | 调阅留痕<br>`special:archive_access_trail` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `archive_review_opened.js` | 档案复查开始<br>`special:archive_review_opened` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `charter_lock_day.js` | 锁定日<br>`special:charter_lock_day` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `checksum_goes_silent.js` | 例行校验没有来<br>`special:checksum_goes_silent` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `checksum_silence_holds.js` | 沉默被当成正常<br>`special:checksum_silence_holds` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `citation_goes_unanswered.js` | 出处彻底烂掉<br>`special:citation_goes_unanswered` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `citation_goes_unattributed.js` | 引用没有出处<br>`special:citation_goes_unattributed` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `clause_copies_circulate.js` | 条款抄本<br>`special:clause_copies_circulate` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `copies_stall_at_one_floor.js` | 抄本停在某一层<br>`special:copies_stall_at_one_floor` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `desk_temporarily_handed_over.js` | 职务暂时交接<br>`special:desk_temporarily_handed_over` | 0/0 | 0/0 | 0 | 均未触发 |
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
| special | `public_fact_cross_dept.js` | 公共事实跨部门<br>`special:public_fact_cross_dept` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `receipt_comes_unsigned.js` | 没有署名的回执<br>`special:receipt_comes_unsigned` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `reset_completed.js` | 遗忘完成<br>`special:reset_completed` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `review_becomes_standard.js` | 多出来的手续成了常例<br>`special:review_becomes_standard` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `review_lingers.js` | 多出来的一道手续<br>`special:review_lingers` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `shift_ledger_discrepancy.js` | 班次账对不上<br>`special:shift_ledger_discrepancy` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `silo1_purge_exposed.js` | 整肃图谋被揭穿<br>`special:silo1_purge_exposed` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `silo1_purge_omen.js` | 本地整肃征兆<br>`special:silo1_purge_omen` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `silo1_purge_softened.js` | 被动过的名册<br>`special:silo1_purge_softened` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `silo1_ultimatum_cross.js` | 一号地堡通牒<br>`special:silo1_ultimatum_cross` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `strike_reconnaissance.js` | 外部投送侦察<br>`special:strike_reconnaissance` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `termination_channel_disrupted.js` | 终止信道被干扰<br>`special:termination_channel_disrupted` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `termination_channel_test.js` | 终止链路自检<br>`special:termination_channel_test` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `verification_receipt.js` | 核验回执<br>`special:verification_receipt` | 0/0 | 0/0 | 0 | 均未触发 |
| special | `escape_window_open.js` | 开窗<br>`special:escape_window_open` | 0/0 | 1/1 | 84 | 仅 normal |
| special | `escape_window_orderly_yield.js` | 轮班表的利息<br>`special:escape_window_orderly_yield` | 0/0 | 1/1 | 87 | 仅 normal |
| special | `fracture_confirmed.js` | 断层确认<br>`special:fracture_confirmed` | 5/5 | 2/2 | 95 | 双口径 |
| special | `underground_coordination.js` | 地下协调网络<br>`special:underground_coordination` | 5/14 | 5/10 | 83 | 双口径 |
| special | `negotiation_compromise_weight.js` | 妥协的分量<br>`special:negotiation_compromise_weight` | 0/0 | 6/6 | 33 | 仅 normal |
| special | `charter_defer_knock.js` | 第二次敲门<br>`special:charter_defer_knock` | 0/0 | 11/11 | 7 | 仅 normal |
| special | `charter_accept_momentum.js` | 起草会的账<br>`special:charter_accept_momentum` | 0/0 | 12/12 | 6 | 仅 normal |
| special | `route_accept_cost_due.js` | 路线的账<br>`special:route_accept_cost_due` | 0/0 | 12/12 | 29 | 仅 normal |
| special | `route_confirmed.js` | 路线成形<br>`special:route_confirmed` | 0/0 | 12/12 | 24 | 仅 normal |
| special | `route_survey_step.js` | 勘察：丈量大山的心脏<br>`special:route_survey_step` | 0/0 | 12/12 | 24 | 仅 normal |
| special | `charter_decline_reroute.js` | 材料流向市长圈层<br>`special:charter_decline_reroute` | 0/0 | 17/17 | 5 | 仅 normal |
| special | `info_fact_fading.js` | 淡忘预警<br>`special:info_fact_fading` | 0/0 | 17/17 | 95 | 仅 normal |
| special | `mayor_evidence_step.js` | 喂证：责任链材料进 Mayor 圈层<br>`special:mayor_evidence_step` | 0/0 | 17/551 | 1 | 仅 normal |
| special | `accusation_reaches_the_table.js` | 收走的是草稿<br>`special:accusation_reaches_the_table` | 0/0 | 18/18 | 50 | 仅 normal |
| special | `accusation_widens.js` | 名单继续变长<br>`special:accusation_widens` | 0/0 | 18/18 | 53 | 仅 normal |
| special | `charter_draft_convened.js` | 起草会议召开<br>`special:charter_draft_convened` | 0/0 | 18/18 | 3 | 仅 normal |
| special | `charter_draft_step.js` | 起草步骤：供证不代笔<br>`special:charter_draft_step` | 0/0 | 18/864 | 1 | 仅 normal |
| special | `charter_supporter_accused.js` | 指控支持者<br>`special:charter_supporter_accused` | 0/0 | 18/18 | 49 | 仅 normal |
| special | `procedural_wall.js` | 程序派的墙<br>`special:procedural_wall` | 0/0 | 18/18 | 30 | 仅 normal |
| special | `wall_gets_a_second_review.js` | 墙又退回一页<br>`special:wall_gets_a_second_review` | 0/0 | 18/18 | 31 | 仅 normal |
| special | `wall_locks_from_inside.js` | 门从里面闩死了<br>`special:wall_locks_from_inside` | 0/0 | 18/18 | 34 | 仅 normal |
| special | `pro_foreign_awakening.js` | 亲外思潮觉醒<br>`special:pro_foreign_awakening` | 8/8 | 20/22 | 32 | 双口径 |
| special | `open_discourse_milestone.js` | 开放表达里程碑<br>`special:open_discourse_milestone` | 3/5 | 21/29 | 33 | 双口径 |
| special | `public_cleaning_sentence.js` | 公开清洁判决<br>`special:public_cleaning_sentence` | 3/3 | 21/22 | 33 | 双口径 |
| special | `route_second_window.js` | 第二扇窗<br>`special:route_second_window` | 0/0 | 23/23 | 28 | 仅 normal |
| special | `negotiation_rupture_echo.js` | 断线的回声<br>`special:negotiation_rupture_echo` | 0/0 | 28/28 | 29 | 仅 normal |
| special | `volunteers_stop_asking.js` | 想走的人不再来问<br>`special:volunteers_stop_asking` | 0/0 | 31/31 | 45 | 仅 normal |
| special | `archive_purge_order.js` | 档案清洗令<br>`special:archive_purge_order` | 35/105 | 35/105 | 1 | 双口径 |
| special | `archive_salvage_operation.js` | 档案打捞<br>`special:archive_salvage_operation` | 35/694 | 35/700 | 18 | 双口径 |
| special | `bailiff_dispatch_evidence_a.js` | 法警调度记录：深夜调令<br>`special:bailiff_dispatch_evidence_a` | 0/0 | 35/35 | 7 | 仅 normal |
| special | `bailiff_dispatch_evidence_b.js` | 法警调度记录：越区执法<br>`special:bailiff_dispatch_evidence_b` | 0/0 | 35/35 | 2 | 仅 normal |
| special | `copies_distributed.js` | 副本离手<br>`special:copies_distributed` | 0/0 | 35/35 | 16 | 仅 normal |
| special | `crosscheck_goes_void.js` | 核对就此作废<br>`special:crosscheck_goes_void` | 0/0 | 35/35 | 43 | 仅 normal |
| special | `crosscheck_under_inquiry.js` | 只剩下一卷<br>`special:crosscheck_under_inquiry` | 0/0 | 35/35 | 40 | 仅 normal |
| special | `custody_trail_goes_cold.js` | 材料彻底失去下落<br>`special:custody_trail_goes_cold` | 0/0 | 35/35 | 43 | 仅 normal |
| special | `custody_window_closes.js` | 这条队不在了<br>`special:custody_window_closes` | 0/0 | 35/35 | 40 | 仅 normal |
| special | `departure_willingness.js` | 想走的人<br>`special:departure_willingness` | 35/105 | 35/105 | 24 | 双口径 |
| special | `distortion_goes_unchecked.js` | 没人再对原件<br>`special:distortion_goes_unchecked` | 0/0 | 35/35 | 39 | 仅 normal |
| special | `distortion_sets_in.js` | 走样的版本成了唯一版本<br>`special:distortion_sets_in` | 0/0 | 35/35 | 42 | 仅 normal |
| special | `energy_rolling_blackout.js` | 分区轮流停电<br>`special:energy_rolling_blackout` | 35/764 | 35/770 | 8 | 双口径 |
| special | `evidence_custody_delay.js` | 延迟执行<br>`special:evidence_custody_delay` | 0/0 | 35/35 | 37 | 仅 normal |
| special | `first_receiver_verifies.js` | 接收者核验<br>`special:first_receiver_verifies` | 0/0 | 35/35 | 52 | 仅 normal |
| special | `geothermal_surge.js` | 地热脉冲<br>`special:geothermal_surge` | 35/687 | 35/698 | 18 | 双口径 |
| special | `grief_release_ritual.js` | 灾后互助<br>`special:grief_release_ritual` | 35/2010 | 35/2057 | 2 | 双口径 |
| special | `history_burden_awakened.js` | 历史包袱觉醒<br>`special:history_burden_awakened` | 35/105 | 35/105 | 1 | 双口径 |
| special | `hydroponics_mutant_strain.js` | 变异株选育<br>`special:hydroponics_mutant_strain` | 35/105 | 35/105 | 18 | 双口径 |
| special | `independent_receivers_met.js` | 独立接收者达标<br>`special:independent_receivers_met` | 0/0 | 35/35 | 2 | 仅 normal |
| special | `intermediary_turns_away.js` | 中间人改口<br>`special:intermediary_turns_away` | 0/0 | 35/35 | 37 | 仅 normal |
| special | `judicial_crosscheck.js` | 案卷对上了<br>`special:judicial_crosscheck` | 0/0 | 35/36 | 37 | 仅 normal |
| special | `labor_conscription.js` | 强制轮班<br>`special:labor_conscription` | 35/457 | 35/468 | 50 | 双口径 |
| special | `line_routine_checksum.js` | 例行校验<br>`special:line_routine_checksum` | 0/0 | 35/35 | 42 | 仅 normal |
| special | `living_chain_confirmed.js` | 活链确认<br>`special:living_chain_confirmed` | 0/0 | 35/35 | 13 | 仅 normal |
| special | `materials_cannibalization.js` | 底层设施拆解<br>`special:materials_cannibalization` | 35/803 | 35/805 | 2 | 双口径 |
| special | `network_data_cache.js` | 邻堡数据缓存<br>`special:network_data_cache` | 35/35 | 35/35 | 25 | 双口径 |
| special | `normalcy_hardens.js` | 常态硬化<br>`special:normalcy_hardens` | 35/432 | 35/436 | 37 | 双口径 |
| special | `order_chain_breach.js` | 规则断点<br>`special:order_chain_breach` | 0/0 | 35/35 | 1 | 仅 normal |
| special | `outside_signal.js` | 接收到外部信号<br>`special:outside_signal` | 35/803 | 35/840 | 1 | 双口径 |
| special | `pre_fall_choice.js` | 覆灭前夕：最后一次先听谁的<br>`special:pre_fall_choice` | 33/66 | 35/70 | 85 | 双口径 |
| special | `pre_fall_echo.js` | 那一夜的余波<br>`special:pre_fall_echo` | 0/0 | 35/35 | 88 | 仅 normal |
| special | `receiver_backs_off.js` | 把手缩了回去<br>`special:receiver_backs_off` | 0/0 | 35/35 | 31 | 仅 normal |
| special | `replication_progress.js` | 复制推进<br>`special:replication_progress` | 0/0 | 35/1120 | 1 | 仅 normal |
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
| special | `silo1_fallout.js` | 静默余波<br>`special:silo1_fallout` | 32/32 | 35/70 | 97 | 双口径 |
| special | `stairwell_rumor_cascade.js` | 楼梯间流言网<br>`special:stairwell_rumor_cascade` | 35/102 | 35/103 | 25 | 双口径 |
| special | `structural_reinforcement.js` | 底层结构加固<br>`special:structural_reinforcement` | 35/158 | 35/171 | 25 | 双口径 |
| special | `terms_thin_out.js` | 条款少了几个名字<br>`special:terms_thin_out` | 0/0 | 35/35 | 36 | 仅 normal |
| special | `ultimatum_aftermath.js` | 通牒余波<br>`special:ultimatum_aftermath` | 35/35 | 35/35 | 52 | 双口径 |

---

# 第五组：基线 `1f93e91`（玩家 AP 放开，无窗口，同组轮换）

> 第五组绑定 `origin/main` **1f93e91**（ADR-0023 玩家 AP 放开：初始/上限 10000、月恢复 10000，仅玩家堡）。
> 口径同第四组：不设时长窗口、跑到终局事件、同组互斥轮换。矩阵不变（5 种子 × 7 路线 × 2 口径 = 70 局）。
> **本节只记录 AP 放开后的原始基线，尚未叠加任何内容门槛放开**；门槛放开的取舍见 §25。

## 21. 第五组总览与终局

| 指标 | 第四组 `a5bdd2b` 终局 | 第五组 `1f93e91` AP 放开 |
|---|---|---|
| 双口径均未触发 | 68 | **127** |
| 仅 normal 触发 | 93 | 34 |
| 仅 zero-input 触发 | 0 | 32 |
| 双口径都触发 | 52 | 20 |
| 结算结局 | EXCLUSIONIST 61 / FRACTURE 6 / TIME 3 | INFORMATION 25 / EXCLUSIONIST 37 / PERSONAL_RULE 3 / FRACTURE 5 |

按口径分：

| 口径 | 结局与月份 |
|---|---|
| zero-input | EXCLUSIONIST 30 局（98–98 月）；FRACTURE 5 局（76–98 月） |
| normal | EXCLUSIONIST 7 局（13–14 月）；INFORMATION 25 局（16–16 月）；PERSONAL_RULE 3 局（13–13 月） |

normal 35 局全部在第 13–16 月结算，其中 25 局是 **INFORMATION《共证》**。zero-input 不受 AP 影响，仍是第 98 月 EXCLUSIONIST 30 / FRACTURE 5，与第四组一致。

## 22. 为什么 normal 会提前收束

AP 10000 后 click-all 每月能把所有卡点完，`publish_evidence` 第 7 月首次下发、被点 47 次，`verify_evidence` 被点 70 次。信息桥资格在第 16 月满足，`INFORMATION《共证》` 成为默认结局。于是：

- 第 16 月之后才有前置的内容（撤离意愿首月 24、身份/整肃/约章更晚）全部被结算截断；
- 21 张卡继续“从未下发”，40 条事件里只有 `public_fact_cross_dept` 因发布链打开而变为可达；
- “双口径均未触发”从 68 涨到 127，不是因为门槛更严，而是因为游戏更早结束。

## 23. 21 张从未下发卡：逐条根因与 AP 放开后的状态

| 卡 | 挂载的前置 | 根因类型 | 第五组状态 |
|---|---|---|---|
| `CHECKSUM_REOPEN_LINE` | special:checksum_goes_silent | 前置事实没人产生：checksum 需 contact_watch["IT"]，整局未建立 | 仍未下发 |
| `CITATION_TRACE_SOURCE` | special:citation_goes_unattributed | 早结算截断：publish 链已通，但第 16 月先《共证》 | 仍未下发 |
| `ESCAPE_PLAN_AGRICULTURAL` | departure_willingness + Agricultural≥0.25 | 早结算截断：离开意愿首月 24，晚于第 16 月 | 仍未下发 |
| `ESCAPE_PLAN_MECHANICAL` | departure_willingness + Mechanical≥0.25 | 早结算截断：同上 | 仍未下发 |
| `ESCAPE_PLAN_MEDICAL` | departure_willingness + Medical≥0.25 | 早结算截断：同上 | 仍未下发 |
| `ESCAPE_PLAN_MINES` | departure_willingness + Mines≥0.25 | 早结算截断：同上 | 仍未下发 |
| `ESCAPE_PLAN_ORDER` | departure_willingness + Mayor≥0.25 | 早结算截断：同上 | 仍未下发 |
| `ESCAPE_PLAN_SUPPLY` | departure_willingness + Supply≥0.25 | 早结算截断：同上 | 仍未下发 |
| `ESCAPE_PREP_CARE` | departure_willingness + Medical≥0.25 | 早结算截断：同上 | 仍未下发 |
| `ESCAPE_PREP_PRODUCTION` | departure_willingness + Agricultural≥0.25 | 早结算截断：同上 | 仍未下发 |
| `ESCAPE_PREP_TRANSFER_MATERIALS` | departure_willingness + Supply≥0.25 | 早结算截断：同上 | 仍未下发 |
| `ESCAPE_PREP_TRANSFER_SUPPLIES` | departure_willingness + Supply≥0.25 | 早结算截断：同上 | 仍未下发 |
| `LEGITIMACY_SURVEY` | stage first_signal + Mayor≥0.15 | 硬门槛：关系未达；但第 16 月前也未走到 | 仍未下发 |
| `MAYOR_ALLY_ACCEPT` | legitimacy_survey 完成 | 互斥/下游：依赖 legitimacy_survey | 仍未下发 |
| `MAYOR_ALLY_BYPASS` | legitimacy_survey 完成 | 互斥/下游：依赖 legitimacy_survey | 仍未下发 |
| `PURGE_PLOT_LEAK` | silo1_purge_omen + Judicial/Mayor≥0.2 | 下游：通牒链未签发 | 仍未下发 |
| `PURGE_ROSTER_TAMPER` | silo1_purge_omen + IT/Medical≥0.2 | 下游：通牒链未签发 | 仍未下发 |
| `REVIEW_ACCEPT_EXTRA_STEP` | special:review_lingers | 下游：身份复查链未走到 | 仍未下发 |
| `SUCCESSION_PURE_RULE` | special:mayor_public_stand | 下游：市长线未走到 | 仍未下发 |
| `SUCCESSION_SEED_PROCEDURE` | special:mayor_public_stand | 下游：市长线未走到 | 仍未下发 |
| `TERMINATION_CHANNEL_JAM` | termination_channel_test + Mechanical/IT≥0.2 | 下游：终止链未点亮 | 仍未下发 |

21 张卡都有 `action_gates.json` 条目，**没有发现卡表登记缺失**。阻塞分三类：关系/阶段硬门槛、上游事件未产生、以及第 16 月早结算截断。

## 24. 40 条无卡事件：逐条根因

| 事件 | 根因簇 | 根因类型 | 第五组 |
|---|---|---|---|
| `crisis:bombing_terminal` | 一号堡线 | 下游：通牒未签发 | 未触发 |
| `crisis:silo1_purge_execution` | 一号堡线 | 下游：通牒未签发 | 未触发 |
| `crisis:termination_release` | 一号堡线 | 下游：终止自检未触发 | 未触发 |
| `special:agent_erasure_staged` | 身份线 | 下游 | 未触发 |
| `special:archive_access_trail` | 身份线 | 下游：复查已开 | 未触发 |
| `special:archive_review_opened` | 身份线 | 下游：痕迹计数≥5 | 未触发 |
| `special:charter_lock_day` | 约章线 | 硬门槛：W≤18、Q≥0.85、独立事实≥2；且早结算 | 未触发 |
| `special:checksum_goes_silent` | 身份线 | 前置事实没人产生：contact_watch["IT"] 未建立 | 未触发 |
| `special:checksum_silence_holds` | 身份线 | 下游：checksum_goes_silent 未触发 | 未触发 |
| `special:citation_goes_unanswered` | 公共事实 | 早结算截断 | 未触发 |
| `special:citation_goes_unattributed` | 公共事实 | 早结算截断 | 未触发 |
| `special:clause_copies_circulate` | 约章线 | 下游：锁定日未触发 | 未触发 |
| `special:copies_stall_at_one_floor` | 约章线 | 下游：锁定日未触发 | 未触发 |
| `special:desk_temporarily_handed_over` | 身份线 | 结构：需 archive_review_bound（由反制链写入）+痕迹≥6 | 未触发 |
| `special:escape_window_riot_bill` | 撤离线 | 互斥/样本：仅 1 局开窗且轮换选了 ORDERLY | 未触发 |
| `special:fact_cited_absent` | 公共事实 | 早结算截断：上游 publish 已通，后续未到 | 未触发 |
| `special:home_checked_while_out` | 身份线 | 结构：需 identity_query_bound + 痕迹≥8 | 未触发 |
| `special:identity_query_local` | 身份线 | 下游：痕迹计数≥3 | 未触发 |
| `special:identity_trace_accumulates` | 身份线 | 硬门槛：STATION_INFILTRATE 需 Mechanical≥0.2；且早结算 | 未触发 |
| `special:info_vigil_eve` | 公共事实 | 早结算截断 | 未触发 |
| `special:last_interlock_warming` | 保障线 | 硬门槛：safeguard_risk≥0.6 | 未触发 |
| `special:mayor_ally_price` | 市长线 | 下游：mayor_ally_accept 未解锁 | 未触发 |
| `special:mayor_bypass_drift` | 市长线 | 下游：mayor_ally_bypass 未解锁 | 未触发 |
| `special:mayor_crisis_stage` | 市长线 | 下游：mayor_ally_accept 未解锁 | 未触发 |
| `special:mayor_public_stand` | 市长线 | 硬门槛：legitimacy≥0.5；且上游未到 | 未触发 |
| `special:police_obedience_shift` | 市长线 | 下游：公开担当未触发 | 未触发 |
| `special:public_fact_cross_dept` | 公共事实 | AP 已解决：publish/verify 可点后第 8 月触发 | normal 35 局（首月 8） |
| `special:receipt_comes_unsigned` | 公共事实 | 早结算截断 | 未触发 |
| `special:reset_completed` | 重置线 | 结构：canTrigger 恒 false，需引擎写入端 | 未触发 |
| `special:review_becomes_standard` | 身份线 | 下游：review_lingers 未触发 | 未触发 |
| `special:review_lingers` | 身份线 | 下游：desk/home 未触发 | 未触发 |
| `special:shift_ledger_discrepancy` | 身份线 | 下游 | 未触发 |
| `special:silo1_purge_exposed` | 一号堡线 | 下游：通牒未签发 | 未触发 |
| `special:silo1_purge_omen` | 一号堡线 | 下游：通牒未签发 | 未触发 |
| `special:silo1_purge_softened` | 一号堡线 | 下游：通牒未签发 | 未触发 |
| `special:silo1_ultimatum_cross` | 一号堡线 | 硬门槛：引擎 OrderPressure≥0.45 且 Propaganda≥2 | 未触发 |
| `special:strike_reconnaissance` | 一号堡线 | 下游：通牒未签发 | 未触发 |
| `special:termination_channel_disrupted` | 一号堡线 | 下游：终止自检未触发 | 未触发 |
| `special:termination_channel_test` | 一号堡线 | 下游：整肃前兆未触发 | 未触发 |
| `special:verification_receipt` | 公共事实 | 早结算截断 | 未触发 |

## 25. 按 ADR-0023 的放开取舍（待裁决，尚未执行）

第五组证明：AP 放开后，21+40 的主要阻塞已从“各自的门槛”变成“第 16 月《共证》早结算”。此时直接放开关系/确信/正当性门槛会被早结算完全掩盖，违反 ADR-0023“不得继续放宽门槛来掩盖”。因此先给取舍，不先改内容：

| 方案 | 做法 | 代价 |
|---|---|---|
| A（推荐） | 审计专用“延迟结局”：终局仲裁在到达第 24–36 月前不结算 INFORMATION（或后移《共证》资格窗口），只用于观察内容，不动正式玩法 | 需改审计 harness 或加开发期开关；正式玩法不变 |
| B | 接受《共证》为 AP 放开后的正常结局，只审计第 1–16 月可见内容，晚段内容单列“与早胜利互斥” | 不碰机制，但晚段内容继续看不到 |
| C | 调整 normal 策略：不自动点 `publish/verify/share`，模拟不抢结局的玩家 | 改变“点满 AP”的既有口径，需重跑并重述四组可比性 |

若选 A，放开清单（按 ADR-0023，均标 `TODO(balance)`）建议为：

| 位置 | 现状 | 建议放开 | 依据 |
|---|---|---|---|
| `action_gates.json` ESCAPE_PLAN_*/ESCAPE_PREP_* | 部门关系 ≥0.25 | 去掉关系门，保留 `departure_willingness` | 平衡门槛挡住 12 张内容卡 |
| `action_gates.json` LEGITIMACY_SURVEY | Mayor ≥0.15 | 去掉关系门，保留 `first_signal` | 市长线入口被关系门卡死 |
| `action_gates.json` STATION_INFILTRATE | Mechanical ≥0.20 | 去掉关系门 | 身份线唯一入口 |
| `publish_evidence.js` | B ≥0.90 | 降到 0.85（与 verify 同档） | 成熟/确信窗口 |
| `charter_lock_day.js` | W≤18、Q≥0.85、事实≥2 | W≤100、Q≥0.5、事实≥1 | ADR-0023 明列 W 门 |
| `mayor_public_stand.js` | legitimacy ≥0.5 | 降到 0.2 | 长期积累阈值 |
| `last_interlock_warming.js` | safeguard_risk ≥0.6 | 降到 0.3 | 长期积累阈值 |
| 身份计数（archive_review 5 / desk 6 / home 8） | 高积累 | 降到 3 / 4 / 5 | 长期积累阈值 |

结构性缺口（不属于“放开门槛”，需单独修内容/引擎）：

- `checksum_goes_silent`：`contact_watch["IT"]` 整局没有生产者；应补 IT 观察入口或改用已有事实。
- `desk_temporarily_handed_over` / `home_checked_while_out`：依赖 `archive_review_bound` / `identity_query_bound`，两者由引擎反制链写入，需确认是否可达。
- `reset_completed`：`canTrigger` 恒 false，需确认引擎写入端是否还存在。
- `silo1_ultimatum_cross`：引擎按 `OrderPressure≥0.45` 且 `Propaganda≥2` 签发；AP 放开后宣传可达，但本组仍在第 16 月前结束。归入 A 方案后复测。

## 26. 动作卡前后对照（96 月口径，对照组第三组）

> 第五组正式口径是无窗口（§21–25）。本节用 96 月上限的第三组作同 horizon 对照，回答“AP 放开后玩家一个月内能否点完所有想点的卡”。同一 harness、同 96 月、同组互斥轮换，只改玩家 AP。

### 26.1 同一 16 月地平线

| 指标 | 第三组（前 16 月） | 第五组 AP 放开（前 16 月） |
|---|---|---|
| 出现过的卡 | 33 | 32 |
| 至少可点一次的卡 | 29 | 28 |
| 至少点击一次的卡 | 23（79.3%） | 26（92.9%） |
| 可点但从未点击 | 6 | 2 |

第三组前 16 月可点未点：`action_join_faction`、`action_merge_faction`、`expose_execution_failure`、`IT_COVER_UP`、`IT_SURVEILLANCE`、`ESCAPE_SPILLOVER_SEND_PHYSICAL`。第五组只剩 `action_join_faction` / `action_merge_faction`，二者是目标解析失败（各 fail 16），不是 AP 不足。

### 26.2 AP 瓶颈的直接证据

| 卡 | 第三组（可点 / 点击） | 第五组（可点 / 点击） |
|---|---|---|
| `IT_COVER_UP` | 280 / 0 | 1161 / 60 |
| `IT_SURVEILLANCE` | 315 / 0 | 1161 / 64 |
| `expose_execution_failure` | 70 / 0 | 489 / 70 |
| `publish_evidence` | 0 / 0（下发 7932 次全不可点） | 55 / 47 |

单卡最高 30 AP；即便全部 72 张卡各点一次，总成本上界 2160 AP，仍远低于 10000 上限。实际 35 局里没有一张卡因 AP 不足被排除——放开后剩余的“未点击”只剩目标解析失败。

### 26.3 点击总量

| 指标 | 第三组 | 第五组 |
|---|---|---|
| 点击总量 | 6130 | 1104 |
| 每局每月点击 | 1.82 | 2.07 |
| 失败 | 74 | 32 |

第五组总量低是局短（13–16 月 vs 97 月）造成的；按每局每月看，点击密度 +13.3%。

## 27. 内容事件触达（96 月口径）

### 27.1 同一 horizon 的首触月

| 首月 | 第三组 normal | 第五组 normal |
|---|---|---|
| ≤1 | 14 | 14 |
| ≤6 | 29 | 29 |
| ≤12 | 37 | 41 |
| ≤16 | 50 | 54 |

首月与半年内完全一致：早期事件由阶段/剧情门槛控制，AP 不是限制。到 12 月 +4 条、16 月 +4 条（约 +8%~+11%），增量集中在中段高 AP 成本卡。

### 27.2 zero-input 对照（96 月口径）

| 指标 | 第三组 zero | 第五组 zero（96 月） |
|---|---|---|
| 触发事件 | 52 | 52 |
| 首月分布 | 完全一致 | 完全一致 |
| 结局 | FRACTURE 3 / 未结算 32 | FRACTURE 3 / 未结算 32 |

zero 口径不点卡，AP 放开对它必须无影响；96 月口径下逐项一致，说明改动没有引入随机源或模拟漂移。第五组正式口径（无窗口）的 zero 分支因跑到第 98 月而结算为 EXCLUSIONIST 30 / FRACTURE 5，见 §21，两组差异仅来自窗口长度。

## 28. 作废 / 需重跑清单（96 月口径）

- 第三组 68 条“仍不可达”：只对“AP 受限 + 同组轮换 + 96 月”成立；AP 放开后 normal 会在 13–16 月提前终局，需按“首 N 月地平线”或“不触发终局的探查口径”重跑，不能直接当作内容缺陷。
- 第一/二组的触达率与动作卡“可点但未点”清单：受旧 AP 经济与旧策略双重影响。
- 以 AP 经济标定的设计账：[17 信息经济设计](research/17-information-economy-design.md) §3 的 `36/年`、[18 时间渗透设计](research/18-time-permeation-design.md) §5 的生涯 AP `380–410` 与补流通核算、[20 世界反制设计](research/20-world-countermeasures-design.md) §7 的富余 AP、[机制对照现状](research/mechanics-comparison/01-current-baseline.md) 的“AP 上限 100”。
- 依赖 AP 稀缺的观测分布：反制窗口点击率、分享频率、事件触发密度。
- 复现：基线第三组 `a5bdd2b` 96 月；改动 ADR-0023 玩家 AP 放开（仅玩家堡），无新增 RNG；同种子双跑 `TestLongHorizonServiceDoubleRunAndEnding`（seed 2309、240 月）逐字节一致通过。

---

# 第五组·口径 A：延迟全部结局（绑定 `9360e5d`）

> 绑定 `9360e5d`（基于 `origin/main` `4099b11`）。**信息桥常数保持仓库当前值 1 事实 / 12 月，本轮未修改**（该两常数已由另一路持有）。
> 口径：AP 10000、无时长窗口跑到终局、同组轮换，另加审计专用开发开关 `SILO40_DEV_DEFER_ENDING_UNTIL_YEAR=130`（窗口内不结算任何结局；默认关，正式玩法不变）。
> 目的：把早结算从“测量”里拿掉，观察晚段内容；同时保留 §21–25 的“早胜利基线”作 B 清单来源。

## 26. 口径 A 的结果

| 指标 | 5a 早胜利基线（1/12，无延迟） | 5d 口径 A（1/12 + 延迟全部结局） |
|---|---|---|
| 双口径均未触发 | 127 | **65** |
| 仅 normal 触发 | 34 | 96 |
| 双口径都触发 | 20 | 52 |
| 结算结局 | INFORMATION 25 / EXCLUSIONIST 37 / PERSONAL_RULE 3 / FRACTURE 5 | RULE_OF_LAW 28 / EXCLUSIONIST 30 / FRACTURE 8 / INFORMATION 4 |

normal 35 局全部在第 97–98 月结算：RULE_OF_LAW《公议》28、INFORMATION《共证》4、FRACTURE《断层》3。zero-input 不变（EXCLUSIONIST 30 / FRACTURE 5）。

**127 条 never → 65 条：62 条恢复、0 条反向。** 这 62 条就是“与早胜利互斥、把早结算延迟后可见”的内容，逐条见 §28。

## 27. 21 张未下发卡：口径 A 下只有 1 张打开

仅 `CITATION_TRACE_SOURCE` 变为下发（35/35，点击 35）；其余 20 张仍从未下发。说明它们不是 AP 问题，而是各自的门槛/上游事实：撤离预案仍卡关系≥0.25 与离开意愿；市长线仍卡 `legitimacy_survey`；身份线仍卡 `STATION_INFILTRATE` 与痕迹计数；整肃/终止线仍卡 Ultimatum 引擎门；约章支线仍卡 W/Q/事实数。

| 已打开 | 下发/可点/点击 |
|---|---|
| `CITATION_TRACE_SOURCE` | 35/35/35 |

仍未下发的 20 张：`CHECKSUM_REOPEN_LINE`、`ESCAPE_PLAN_AGRICULTURAL`、`ESCAPE_PLAN_MECHANICAL`、`ESCAPE_PLAN_MEDICAL`、`ESCAPE_PLAN_MINES`、`ESCAPE_PLAN_ORDER`、`ESCAPE_PLAN_SUPPLY`、`ESCAPE_PREP_CARE`、`ESCAPE_PREP_PRODUCTION`、`ESCAPE_PREP_TRANSFER_MATERIALS`、`ESCAPE_PREP_TRANSFER_SUPPLIES`、`LEGITIMACY_SURVEY`、`MAYOR_ALLY_ACCEPT`、`MAYOR_ALLY_BYPASS`、`PURGE_PLOT_LEAK`、`PURGE_ROSTER_TAMPER`、`REVIEW_ACCEPT_EXTRA_STEP`、`SUCCESSION_PURE_RULE`、`SUCCESSION_SEED_PROCEDURE`、`TERMINATION_CHANNEL_JAM`。

## 28. 与早胜利互斥的清单（5a never → 5d normal 可达）

这些内容在 AP 放开后的正常玩法（不延迟结局）里看不到，因为游戏在第 13–16 月就以《共证》或《深闭》收束；延迟结局后可见。

| 事件 | 文件 | 内容 | 5d normal 局/次 | 首月 |
|---|---|---|---|---|
| `crisis:advance_party_report` | `advance_party_report.js` | 先遣回报 | 12/12 | 17 |
| `player_actions:advance_party_dispatch` | `advance_party_dispatch.js` | 先遣出发 | 12/12 | 13 |
| `player_actions:citation_trace_source` | `citation_trace_source.js` | 翻到那一页 | 35/35 | 38 |
| `player_actions:crosscheck_request_copy` | `crosscheck_request_copy.js` | 调阅副本 | 35/35 | 40 |
| `player_actions:distortion_restore_original` | `distortion_restore_original.js` | 重贴原件 | 34/34 | 39 |
| `player_actions:escape_departure_launch` | `escape_departure_launch.js` | 出发 | 2/2 | 49 |
| `player_actions:escape_drill` | `escape_drill.js` | 演练 | 35/445 | 13 |
| `player_actions:escape_negotiation_guarantee` | `escape_negotiation_guarantee.js` | 磋商：给出可信的保障 | 2/2 | 49 |
| `player_actions:escape_prep_suit_repair` | `escape_prep_suit_repair.js` | 暗中修复防护服 | 35/445 | 13 |
| `player_actions:escape_prep_suit_warehouse` | `escape_prep_suit_warehouse.js` | 防护服库开启 | 5/45 | 24 |
| `player_actions:escape_reception_stocking` | `escape_reception_stocking.js` | 接应点囤备 | 8/8 | 17 |
| `player_actions:escape_spillover_physical` | `escape_spillover_physical.js` | 信道：实体交接 | 35/445 | 13 |
| `player_actions:escape_spillover_send_physical` | `escape_spillover_send_physical.js` | 投递：实体交接 | 35/445 | 13 |
| `player_actions:escape_window_orderly` | `escape_window_orderly.js` | 有序占用撤离通道 | 1/1 | 49 |
| `player_actions:escape_window_riot` | `escape_window_riot.js` | 全面暴乱 | 1/1 | 66 |
| `player_actions:negotiation_hands_off` | `negotiation_hands_off.js` | 抉择：不接管，带组织离开 | 7/7 | 16 |
| `player_actions:negotiation_offer_terms` | `negotiation_offer_terms.js` | 谈判：把条款摆上桌面 | 35/35 | 13 |
| `player_actions:negotiation_open_channel` | `negotiation_open_channel.js` | 谈判：搭上市长办公室的秘密线路 | 35/35 | 13 |
| `player_actions:negotiation_probe` | `negotiation_probe.js` | 谈判：再递一轮话 | 35/398 | 13 |
| `player_actions:negotiation_takeover` | `negotiation_takeover.js` | 抉择：接管市长职位 | 11/11 | 22 |
| `player_actions:pre_fall_loyalty_mobilization` | `pre_fall_loyalty_mobilization.js` | 以全面忠诚动员换取秩序 | 12/12 | 85 |
| `player_actions:pre_fall_open_inquiry` | `pre_fall_open_inquiry.js` | 维持最低秩序，公开质询照常 | 12/12 | 85 |
| `player_actions:pre_fall_total_riot` | `pre_fall_total_riot.js` | 以立即全面暴乱证明开放 | 11/11 | 85 |
| `player_actions:reset_countermeasure_offer` | `reset_countermeasure_offer.js` | 分发托管 | 35/35 | 16 |
| `player_actions:route_survey_accept` | `route_survey_accept.js` | 接受：开始勘察路线 | 12/12 | 13 |
| `player_actions:route_survey_conduct` | `route_survey_conduct.js` | 随行：把丈量走完 | 12/12 | 13 |
| `player_actions:route_survey_decline` | `route_survey_decline.js` | 拒绝：现在还不是时候 | 12/12 | 19 |
| `player_actions:route_survey_defer` | `route_survey_defer.js` | 暂缓：先把别的事做完 | 11/11 | 18 |
| `player_actions:route_survey_offer` | `route_survey_offer.js` | 接触：机械侧的路线勘察 | 35/35 | 13 |
| `player_actions:route_survey_reaccept` | `route_survey_reaccept.js` | 再接受：挑更险的时辰重新丈量 | 23/23 | 22 |
| `special:charter_lock_day` | `charter_lock_day.js` | 锁定日 | 18/18 | 61 |
| `special:citation_goes_unanswered` | `citation_goes_unanswered.js` | 出处彻底烂掉 | 35/35 | 41 |
| `special:citation_goes_unattributed` | `citation_goes_unattributed.js` | 引用没有出处 | 35/35 | 38 |
| `special:copies_distributed` | `copies_distributed.js` | 副本离手 | 35/35 | 16 |
| `special:crosscheck_goes_void` | `crosscheck_goes_void.js` | 核对就此作废 | 35/35 | 43 |
| `special:crosscheck_under_inquiry` | `crosscheck_under_inquiry.js` | 只剩下一卷 | 35/35 | 40 |
| `special:distortion_goes_unchecked` | `distortion_goes_unchecked.js` | 没人再对原件 | 34/34 | 39 |
| `special:distortion_sets_in` | `distortion_sets_in.js` | 走样的版本成了唯一版本 | 34/34 | 42 |
| `special:escape_window_open` | `escape_window_open.js` | 开窗 | 2/2 | 49 |
| `special:escape_window_orderly_yield` | `escape_window_orderly_yield.js` | 轮班表的利息 | 1/1 | 52 |
| `special:escape_window_riot_bill` | `escape_window_riot_bill.js` | 账单的第二期 | 1/1 | 69 |
| `special:fact_cited_absent` | `fact_cited_absent.js` | 不在场的引用 | 35/35 | 37 |
| `special:first_receiver_verifies` | `first_receiver_verifies.js` | 接收者核验 | 35/35 | 76 |
| `special:info_fact_fading` | `info_fact_fading.js` | 淡忘预警 | 35/35 | 89 |
| `special:info_vigil_eve` | `info_vigil_eve.js` | 守夜 | 33/33 | 85 |
| `special:intermediary_turns_away` | `intermediary_turns_away.js` | 中间人改口 | 35/35 | 37 |
| `special:judicial_crosscheck` | `judicial_crosscheck.js` | 案卷对上了 | 35/36 | 37 |
| `special:line_routine_checksum` | `line_routine_checksum.js` | 例行校验 | 32/32 | 42 |
| `special:negotiation_compromise_weight` | `negotiation_compromise_weight.js` | 妥协的分量 | 18/18 | 18 |
| `special:negotiation_rupture_echo` | `negotiation_rupture_echo.js` | 断线的回声 | 17/17 | 27 |
| `special:pre_fall_echo` | `pre_fall_echo.js` | 那一夜的余波 | 35/35 | 88 |
| `special:receiver_backs_off` | `receiver_backs_off.js` | 把手缩了回去 | 35/35 | 31 |
| `special:requisition_held_at_desk` | `requisition_held_at_desk.js` | 领用单压在桌上 | 35/35 | 11 |
| `special:retelling_distortion` | `retelling_distortion.js` | 走样的转述 | 34/34 | 37 |
| `special:roster_checked_again` | `roster_checked_again.js` | 名册又被核了一遍 | 35/35 | 46 |
| `special:route_accept_cost_due` | `route_accept_cost_due.js` | 路线的账 | 12/12 | 18 |
| `special:route_confirmed` | `route_confirmed.js` | 路线成形 | 12/12 | 13 |
| `special:route_second_window` | `route_second_window.js` | 第二扇窗 | 23/23 | 22 |
| `special:route_survey_step` | `route_survey_step.js` | 勘察：丈量大山的心脏 | 12/12 | 13 |
| `special:shift_ledger_discrepancy` | `shift_ledger_discrepancy.js` | 班次账对不上 | 35/35 | 55 |
| `special:terms_thin_out` | `terms_thin_out.js` | 条款少了几个名字 | 35/35 | 29 |
| `special:volunteers_stop_asking` | `volunteers_stop_asking.js` | 想走的人不再来问 | 35/35 | 40 |

## 29. 口径 A 下仍未可达的 65 条

其中 20 张是上节“仍未下发”的卡；其余按 §24 的根因簇分布：一号堡整肃/终止链（通牒引擎门）、身份线（`contact_watch["IT"]` 与反查标志）、约章支线（W/Q/事实数）、重置（`reset_completed` canTrigger 恒 false）。

## 30. AP 敏感项（5d）

| 卡 | 5a | 5d |
|---|---|---|
| `ROUTE_SURVEY_REACCEPT` | 未下发 | 62/62/23 |
| `NEGOTIATION_OFFER_TERMS` | 未下发 | 157/157/35 |
| `ESCAPE_DEPARTURE_LAUNCH` | 未下发 | 5/5/2 |
| `ESCAPE_WINDOW_RIOT` | 未下发 | 2/2/1 |
| `publish_evidence` | 55/55/47 | 70/70/70 |
| `EXPOSE_EXECUTION_FAILURE` | 未下发 | 未下发 |

`publish_evidence` 在口径 A 下 70/70/70 全部点击；《共证》仍只在 4 局（第 97 月）成立，说明 1/12 的窗口能成立但已接近边界。

## 31. 20 张从未下发卡：5d 口径逐张归因（不依赖两个常数）

> **时点标记：本节是 `b3a4897` 时点（旧 main）的读数，保留作对照；`37b5d1e` 的重跑见 §32。**
> 绑定 5d 口径 A 基线（`9360e5d` 的延迟结局开关；仓库当时仍为 1/12；日志 `/tmp/reach_final13.log`；35 个 normal 局全部在 97–98 月结算）。
> 本节不消费 `informationGateFactCount` / `PermeationMonths`；2/18 落地后只需复核同一张表是否仍成立。
> 分类：**A** = harness 策略没有做触发它的前置动作（写明要哪个动作、在哪一步）；**B** = 内容或前置条件断了，任何玩法都碰不到。

### 31.1 三条已固定的事实

1. **撤离线的“离开意愿”已成立。** `special:departure_willingness` normal 35/35，首月 13。10 张撤离卡的这一半条件不是阻塞。
2. **部门关系只在 IT / Judicial 上成立。** 初始连接：Judicial 1.0、IT 0.4，其余 7 个部门为 0（`initializer.go` 254–256）。`ESCAPE_PREP_SUIT_REPAIR`（Mechanical/IT≥0.25，35/35）与 `ROUTE_SURVEY_OFFER`（Mechanical/Mines/IT≥0.2，35/35）都能被初始 IT 满足，**不能**反证其他部门。
3. **建联目标从未离开 Judicial / IT。** `actionForCard` 取 `state.Silo.Professions[deptIdx%9]`（`long_horizon_test.go` 1251–1254）；`deptIdx` 每月开始归零（`reachability_audit_test.go` 423），只在 DEPT 类动作后 +1（481–485）。ShareInfo（priority 1，TargetType DEPT）在同一月的候选排序里先于 BuildConnection（priority 2）执行并 +1，所以建联的 `deptIdx` 至少为 1。5d 共点建联 560 次（16/局），但 `LEGITIMACY_SURVEY`（Mayor≥0.15）从未下发 ⇒ 有效落在 Mayor 的点击不足 3 次；10 张撤离卡也全部未下发 ⇒ 对应部门全部 <0.25。结论：建联点击落在 Judicial（已 1.0，增量被夹到 0）或 IT（0.4，已够用）上，六个真正缺关系的部门没有被点到。

### 31.2 逐卡结论

| 卡 | 5d 的首个未满足条件 | 需要的前置动作与步骤 | 类 |
|---|---|---|---|
| `CHECKSUM_REOPEN_LINE` | `special:checksum_goes_silent` 0；`line_routine_checksum` 已 32/32（首月 42），但 `share_meets_closed_door` 0/0 说明 `contact_watch` 从未有活跃值，`contact_watch["IT"]` 没写入 | 连续每月把**同一件**高 B 事实做 `SHARE_INFO`（目标可任选；每笔分享都会把 `leak:<fact>` 同时写进 IT 与 Judicial），让单条 leak 确信推到 ≥0.60，触发 T3-2 写入 `contact_watch["IT"]`；之后 1 个月内 `checksum_goes_silent` 成立。5d 共 560 次分享（16/局）且目标/事实轮换，单条 leak 没到 0.60 | A |
| `ESCAPE_PLAN_AGRICULTURAL` | `departure_willingness` 已成立；Agricultural <0.25 | `BUILD_CONNECTION` 指定 Agricultural，点 3–5 次到 0.25（每次 +0.05 起） | A |
| `ESCAPE_PLAN_MECHANICAL` | 同上；Mechanical <0.25 | `BUILD_CONNECTION` 指定 Mechanical 到 0.25 | A |
| `ESCAPE_PLAN_MEDICAL` | 同上；Medical <0.25 | `BUILD_CONNECTION` 指定 Medical 到 0.25 | A |
| `ESCAPE_PLAN_MINES` | 同上；Mines <0.25 | `BUILD_CONNECTION` 指定 Mines 到 0.25 | A |
| `ESCAPE_PLAN_ORDER` | 同上；Mayor <0.25（且 <0.15，见 `LEGITIMACY_SURVEY`） | `BUILD_CONNECTION` 指定 Mayor 到 0.25 | A |
| `ESCAPE_PLAN_SUPPLY` | 同上；Supply <0.25 | `BUILD_CONNECTION` 指定 Supply 到 0.25 | A |
| `ESCAPE_PREP_CARE` | 同上；Medical <0.25 | `BUILD_CONNECTION` 指定 Medical 到 0.25 | A |
| `ESCAPE_PREP_PRODUCTION` | 同上；Agricultural <0.25；另有 `preparation_gte("materials_packed",50)` | 先做一次 `ESCAPE_PREP_TRANSFER_MATERIALS`（需 Supply≥0.25，划拨 100 材料即 ≥50），再 `BUILD_CONNECTION` 指定 Agricultural 到 0.25 | A |
| `ESCAPE_PREP_TRANSFER_MATERIALS` | 同上；Supply <0.25 | `BUILD_CONNECTION` 指定 Supply 到 0.25（触发器另要 `Materials≥100`，撤离意愿首月时库存足够） | A |
| `ESCAPE_PREP_TRANSFER_SUPPLIES` | 同上；Supply <0.25 | `BUILD_CONNECTION` 指定 Supply 到 0.25（触发器另要 `Supplies≥200`） | A |
| `LEGITIMACY_SURVEY` | `first_signal` 已到；Mayor <0.15 | `BUILD_CONNECTION` 指定 Mayor 2–3 次到 0.15；当前建联目标从 index 1 起，永远不指向 Mayor(0) | A |
| `MAYOR_ALLY_ACCEPT` | `player_actions:legitimacy_survey` 未完成 | 先做 `LEGITIMACY_SURVEY`；卡片出现后在同组里选 ACCEPT | A |
| `MAYOR_ALLY_BYPASS` | 同上 | 先做 `LEGITIMACY_SURVEY`；卡片出现后选 BYPASS | A |
| `PURGE_PLOT_LEAK` | `special:silo1_purge_omen` 0；上游 `silo1_ultimatum_cross` 0。引擎门 = 玩家堡 `OrderPressure≥0.45`（0.6·rebellion+0.4·平均恐慌）且 `agent.PropagandaLevel≥2`；`CONDUCT_PROPAGANDA` 从未下发（需 Mayor≥0.15），宣传停在 0 | 先把 Mayor 推到 0.15 → 点 `CONDUCT_PROPAGANDA` 两次到宣传 2；同一月让 OrderPressure 过 0.45（危机已 35/35 抬高恐慌，必要时配合煽动）；通牒后 4 个月出 omen。Judicial≥0.2 初始即满足（1.0） | A |
| `PURGE_ROSTER_TAMPER` | 同上 omen 0；IT≥0.2 初始即满足（0.4） | 同 `PURGE_PLOT_LEAK` 的通牒/omen 链；不需要再补关系 | A |
| `REVIEW_ACCEPT_EXTRA_STEP` | `special:review_lingers` 0；`identity_trace_accumulates` 0。两个入口都断在 A：`STATION_INFILTRATE`（Mechanical≥0.2，offered 10119 / enabled 0）、`STATION_DECEIVE` 与 `SILO1_DECEIVE`（propaganda≥1，enabled 0）。`STATION_INTEL` 已点 551 次，说明驻地行动本身可执行，只是不产痕迹 | 先 `BUILD_CONNECTION` 指定 Mechanical 到 0.2，或先走 Mayor→宣传≥1；再重复点 `STATION_INFILTRATE`（或 `STATION_DECEIVE`）把痕迹推到 5→6（`archive_review_opened`→`desk_temporarily_handed_over`）或 8（`home_checked_while_out`） | A |
| `SUCCESSION_PURE_RULE` | `special:mayor_public_stand` 0 ← `mayor_crisis_stage` ← `mayor_ally_accept` 未解锁 | 先做 Mayor→`LEGITIMACY_SURVEY`→`MAYOR_ALLY_ACCEPT`；危机事件已 35/35（food_poisoning / water_leak / energy_rolling_blackout），legitimacy 初始 1.0≥0.5，之后选 PURE_RULE | A |
| `SUCCESSION_SEED_PROCEDURE` | 同上 | 同上市长链；之后选 SEED_PROCEDURE | A |
| `TERMINATION_CHANNEL_JAM` | `special:termination_channel_test` 0 ← `silo1_purge_omen` 0；Mechanical/IT≥0.2 已满足（IT 初始 0.4） | 同 `PURGE_PLOT_LEAK` 的通牒/omen 链；omen 后 6 个月出 `termination_channel_test` | A |

### 31.3 分类汇总

| 类 | 数量 | 卡 |
|---|---|---|
| A（harness 没做前置动作） | **20** | 上表全部 20 张 |
| B（内容/前置断裂，任何玩法都碰不到） | **0** | — |

B 类为零的依据：每张卡的首个未满足条件都有可执行的生产者——关系门对应 `BUILD_CONNECTION`，宣传门对应 `CONDUCT_PROPAGANDA`，通牒对应 `world.go` 的 OrderPressure/Propaganda 双门，身份痕迹对应 `STATION_INFILTRATE`/`STATION_DECEIVE`，`contact_watch["IT"]` 对应分享→`AbsorbLeakObservation`→T3-2。5d 的问题是这些动作没有被 harness 以足够的“目标/次数/同一事实”执行，而不是链断。

两处次级门在 5d **无法判定**，因为首个门没做：`REVIEW_ACCEPT_EXTRA_STEP` 的 `desk/home` 还要求平均恐慌 ≥0.45/0.50；`PURGE_*`/`TERMINATION_CHANNEL_JAM` 还要求同月 `OrderPressure≥0.45`。在 harness 补上 A 类动作后若仍为 0，再对这两处定 A/B。

### 31.4 订正（覆盖 §23 / §25 的两处旧判断）

- §23 把 10 张撤离卡与 `LEGITIMACY_SURVEY` 记为“早结算截断”不成立：5d 已把 normal 跑到 97–98 月，它们仍不下发；真实原因是 §31.1 第 3 条的建联目标选择。
- §23/§25 的“`contact_watch["IT"]` 整局没有生产者”需要订正：生产者存在——玩家分享会对 IT/Judicial 写 `leak:` 观察（`common_actions.js` 100–116），月度 `AdvanceCountermeasures` 在 `departmentLeakBelief≥0.60` 时写 T3-2（`countermeasures.go` 82–99）。5d 的失败是量不足：`share_meets_closed_door` 0/0（从未有活跃 watch），但 `receiver_backs_off` 35/35（T1-3 的 0.45 已越过）——同一指标从 0.45 到 0.60 的缺口是“同一条泄漏事实没有被反复分享”，不是断链。
- `reset_completed`（`canTrigger` 恒 false）与 `charter_lock_day`（W/Q/事实数）不在这 20 张卡里，§25 的结构性缺口判断不变。

## 32. `37b5d1e` 重跑：20 张卡的新读数

> 读数：`37b5d1e`（新 epoch，未复用旧日志；日志 `/tmp/reach_37b5d1e_epoch.log`；`-timeout 45m`；5 seeds × 7 routes；`SILO40_REACH_AUDIT_CAP=0`；`SILO40_DEV_DEFER_ENDING_UNTIL_YEAR=130`；AP 10000）。
> harness 为 §31 修复版：建联按“Mayor→Medical→Supply→Mechanical→Mines→Agricultural”找第一个未过 0.25 的部门、每个 run 轮换起点；分享固定最高 B 事实、选最高人脉目标；分享/建联按月交替先手。
> normal 35 局结局：`AGENT_COMPROMISED 1 / DEATH 12 / FRACTURE 6 / PERSONAL_RULE 9 / REBELLION 1 / RULE_OF_LAW 4 / TIME 2`。关系峰值：Agricultural 0.394 / Mayor 0.443 / Mechanical 0.387 / Medical 0.477 / Mines 0.3375 / Supply 0.3375；`contact_watch["IT"]` 首月 39。

### 32.1 逐卡读数

| 卡 | `b3a4897` 首月 | `37b5d1e` 首月 | `37b5d1e` offered / clicked | 层级 |
|---|---:|---:|---:|---|
| `CHECKSUM_REOPEN_LINE` | 43 | 43 | 30 / 24 | 已下发 |
| `ESCAPE_PLAN_AGRICULTURAL` | 89 | 89 | 30 / 29 | 已下发（末段） |
| `ESCAPE_PLAN_MECHANICAL` | 65 | 65 | 18 / 18 | 已下发 |
| `ESCAPE_PLAN_MEDICAL` | 53 | **37** | 24 / 23 | 已下发（提前） |
| `ESCAPE_PLAN_MINES` | 77 | 77 | 26 / 24 | 已下发 |
| `ESCAPE_PLAN_ORDER` | 25 | 25 | 28 / 28 | 已下发 |
| `ESCAPE_PLAN_SUPPLY` | 47 | 47 | 12 / 12 | 已下发 |
| `ESCAPE_PREP_CARE` | 53 | **37** | 120 / 23 | 已下发（提前） |
| `ESCAPE_PREP_PRODUCTION` | 89 | 89 | 37 / 12 | 已下发（末段） |
| `ESCAPE_PREP_TRANSFER_MATERIALS` | 51 | 51 | 129 / 71 | 已下发 |
| `ESCAPE_PREP_TRANSFER_SUPPLIES` | 54 | 53 | 216 / 66 | 已下发 |
| `LEGITIMACY_SURVEY` | 10 | 10 | 59 / 32 | 已下发 |
| `MAYOR_ALLY_ACCEPT` | 10 | 10 | 32 / 18 | 已下发 |
| `MAYOR_ALLY_BYPASS` | 10 | 10 | 32 / 14 | 已下发 |
| `PURGE_PLOT_LEAK` | 27 | 26 | 59 / 23 | 已下发 |
| `PURGE_ROSTER_TAMPER` | 27 | 26 | 36 / 23 | 已下发 |
| `REVIEW_ACCEPT_EXTRA_STEP` | 26 | 26 | 33 / 33 | 已下发 |
| `SUCCESSION_PURE_RULE` | 10 | 10 | 17 / 17 | 已下发 |
| `SUCCESSION_SEED_PROCEDURE` | 10 | 10 | 17 / **0** | 下发但未点击（同组先手） |
| `TERMINATION_CHANNEL_JAM` | 40 | **32** | 27 / 17 | 已下发（提前） |

### 32.2 三项回答

1. **下发数量**：20/20 都在 normal 局进入过 `AvailableActions`，首月见上表。若把“真的下发”严格定义为“实际点击执行”，则是 19/20；唯一未执行的是 `SUCCESSION_SEED_PROCEDURE`。
2. **仍然不下的**：0 张。`SUCCESSION_SEED_PROCEDURE` 不是卡在某层前置——两张继承卡同在首月 10 下发（各 offered 17），但同组里 `SUCCESSION_PURE_RULE` 每次先被点到（17/17），SEED 为 0。层级是“同组互斥的点击顺序”，属 harness 选择缺口，不是事件/关系/新时序门。
3. **建联目标不累计**：修复后的 harness 下根因消失；六部门峰值 0.3375–0.477，均已过 0.25。旧读数的 560 次空转是 harness 策略问题，不是机制问题，机制行为见 §32.3。

### 32.3 机制对“建联目标”的行为

- `BUILD_CONNECTION` 的 `target_type` 是 `DEPT`，目标由玩家选；引擎对所选部门执行 `actor_connection_delta`：`+0.05 + 0.005×prestige`，夹到 1.0。
- 没有“每月归零”、没有自然衰减；唯一折减是 T1-3：该部门 `departmentLeakBelief ≥ 0.45` 时，当月增量减半（`common_actions.js` 建联段）。
- 因此同一个部门跨月点击会持续累积，5–6 次即可从 0 过 0.25，并保持。旧 harness 的 `deptIdx` 每月归零 + ShareInfo 先手，把建联固定导向 index 1/2（Judicial 1.0 / IT 0.4），才出现“560 次不累计”。这是 harness 策略，不是机制上限。

### 32.4 新时序的影响

- 20 张卡的 `action_gates` 条件在 `37b5d1e` 未改；改的是 escape 链：`ESCAPE_NEGOTIATION_GUARANTEE` 改挂 `route_confirmed`，`ESCAPE_DEPARTURE_LAUNCH` 新增 `escape_survivable_capacity ≥ 5`，两者都不在这 20 张里。
- 新的 `underground_coordination` 早赛跑（`route_confirmed` + rebellion 0.62）与窗口期能量保底改变了结局分布和月份：`ESCAPE_PLAN_MEDICAL`/`ESCAPE_PREP_CARE` 从 53 提前到 37，`TERMINATION_CHANNEL_JAM` 从 40 提前到 32，`PURGE_*` 从 27 提前到 26；Agricultural / Production 仍在 89 的末段，因为它们是单局建联顺序的最后一位，只有跑到 89–98 月的局才覆盖。
- 没有出现“新时序引入的新前置”把 20 张卡重新锁死；`escape_survivable_capacity` 只挡发射动作，不挡这 20 张。
