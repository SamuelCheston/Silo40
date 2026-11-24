# Silo40 内容作者手册 · 事件文件格式、触发器与效果封闭集

> 拆分自 [Silo40 内容作者手册](../07-content-authoring-guide.md)；目录、章节映射与出处见该索引。

## 2. 事件文件格式

- 每文件恰好一次 `defineEvent({...})`；JS 由 goja 解析，函数被剥离、只留结构化数据 +
  `script` hook 标记。
- 必填：`id`、`title`、（`trigger` 或 `script.canTrigger`）、（`effects` 或 `script.apply`）；
  `fire_mode` 缺省 `ONCE`。
- 可选 `deadline_year`/`deadline_month`：到点强制拉起兜底——到该日历时点仍未触发过
  的事件在月度评估里无条件点火一次（绕过 `trigger` 与 `canTrigger`）。只用于剧情上
  必须发生的窗口内事件，防止前置早于时点完成时被窗口超时先杀线。
- 校验在加载时执行；**反例**：`events/special/outside_signal.js` 初版无 trigger 无脚本 →
  挡住全部内容加载（`bd18be1` 修复）。
- 代码注释用英文（仓库约定）；`id` 用 snake_case 并与文件名一致。

## 3. 触发器封闭集

| 触发器 | JS helper | 备注 |
| --- | --- | --- |
| `timestamp_at_or_after` | `timestampAtOrAfter(year, month)` | 游戏历基准 Year 100，30 天/月 |
| `silo_metric_gte/lte` | `siloMetricGte/Lte(metric, value)` | 可读集 = §4 可写 9 键 + 只读派生量 `order_pressure`（0.6×叛乱 + 0.4×部门恐慌均值） |
| `silo_resource_gte/lte` | **无 helper**，写裸对象 | `{ type: "silo_resource_lte", metric: "Supplies", value: 3000 }` |
| `silo_population_gte/lte` | **无 helper**，写裸对象 | `{ type: "silo_population_lte", value: 6000 }` |
| `preparation_gte` | `preparationGte(field, value)` | 逃出筹备账本只读字段（含派生量 `plan_completeness`）；未知字段 = 加载失败 |
| `silo_flag_true/false` | `siloFlagTrue/False(flag)` | 堡 flag 只有 `silo1_destroyed`（§9） |
| `world_flag_true/false` | `worldFlagTrue/False(flag)` | 世界事实白名单：`silo1_destroyed`/`network_jammed`；未声明的 flag 加载失败 |
| `world_flag_not_set` | `worldFlagNotSet(flag)` | 守卫型条件：世界事实未成立即通过；无世界上下文（单堡）按"未设立"处理，不会永久封死分支 |
| `signal_received` | `signalReceived(eventId?)` | 本堡本月收到的跨堡信号；`event_id` 可选（限定具体信号） |
| `event_triggered` | `eventTriggered(category, event_id)` | 上游须已在本局触发；评估通道见下方说明 |
| `months_since_event_gte` | `monthsSinceEventGte(category, event_id, months)` | 相对时间门：距事件点亮至少 N 月（锚定事件而非绝对日历）；未点亮不成立 |
| `actor_metric_gte` | `actorMetricGte(metric, value)` | 操作者指标门，仅 `propaganda_level`/`suspicion_level`/`political_prestige`/`ambition`/`influence`（后两者为派生值，见 `19305d5`） |
| `player_action_is` | `playerActionIs(action)` | 仅 `player_actions/` |
| `profession_metric_gte_count` | `professionMetricGteCount(metric, value, count, profession?)` | 满足条件的部门数 ≥ count |
| `profession_ideology_gte_count` | `professionIdeologyGteCount(ideology, value, count, profession?)` | 读的是 cohort 派生值（§8） |
| `all` / `any` | `all(...)` / `any(...)` | 组合 |
| （脚本） | `script.canTrigger(ctx)` | ctx 只读，字段见下方清单 |

**`event_triggered` 的评估通道**：带它的定义**不再被月度通道排除**——完成键状态持久
存在，月度持续评估既让纯事件链在点火后仍能被补评估（一次性评估的死锁兜底），也让
`any()` 里的数值分支不再因同组含 `event_triggered` 而被整组丢弃；ONCE/冷却由状态守卫。
同时父事件点火与完成键发布（`completion:` 命名空间）仍会立即唤醒订阅者跟随触发（同 tick）。

**纯调度事件约定**：只经 `schedule_event` 唤起的事件，写
`script.canTrigger: function(ctx) { return false; }`——延迟队列派发不检查触发条件，
而月度评估因恒假不会提前点燃。反例：不加它则校验报 "missing trigger or script.canTrigger"。

**`script.canTrigger(ctx)` 的只读字段**：`year`/`month`/`total_population`、
`silo_metrics`（§4 全部 9 个可写键）、`silo_flags`、`world_flags`、`resources`、
`professions`（含 `beliefs` 信念层快照）、`factions`、`runtime`（triggered/trigger_count/
last_triggered_timestamp）、`states`、`authority`（W/司法部附着/约章资格/警察服从等）、
`escaped_group`、`top_stance`、`negotiation`、`escape_prep`、`spillover_prep`、
`action`（动作上下文）、`actor`（含 `beliefs`）、`public_evidence`、`verified_evidence`。

## 4. 内容事件效果封闭集

效果是 `effects`/`script.apply` 返回里真正会被执行的动作白名单（与 `validateEffect`
逐一对账）；未知 type = 加载失败。除注明外均可带多堡 `scope`（见本节末）。
`script.apply(ctx)` 返回 `{ mutations, emit, schedule }`，结构化效果与 helper 产物同流。

**堡内核心**

| 效果 | JS helper | 可用字段 / 约束 | 持久性 |
| --- | --- | --- | --- |
| `silo_metric_delta` | `siloMetricDelta(metric, v, scope?)` | 可写 9 键：`legitimacy` `cohesion` `rebellion` `dept_tension` `class_fragmentation` `history_burden` `event_trigger` `countdown` `safeguard_risk`（G6：内容可升可降介入风险） | 见持久表 |
| `silo_resource_delta` | `siloResourceDelta(res, v, scope?)` | `Energy` `Materials` `Supplies`（下限 0） | 持久 |
| `silo_population_delta` | `siloPopulationDelta(v, scope?)` | 总人口（下限 0） | 持久 |
| `profession_metric_delta_all` | `professionMetricDeltaAll(metric, v, scope?)` | `panic_value`（年衰减 10%）/ `productivity` | 持久 |
| `profession_metric_delta` | **无 helper**，写裸对象 `{ type, profession, metric, value }` | 单部门；metric 同上 | 持久 |
| `profession_ideology_delta_all` | `professionIdeologyDeltaAll(ideology, v, scope?)` | `pro_foreign` / `loyalty` | **短暂**（§8） |
| `cohort_ideology_delta` | `cohortIdeologyDelta(ideology, v, profession?, scope?)` | 持久 cohort 思潮直写（G4）；profession 空=全部 cohort | 持久（§8 的例外入口） |
| `silo_flag_set` | `siloFlagSet(flag, bool, scope?)` | 仅 `silo1_destroyed` | 持久 |
| `profession_fragment_add` | `professionFragmentAdd(profession?, fragment?, scope?)` | profession 空=补给碎片最少的部门；fragment 空=种子随机抽该部门未知碎片 | 持久 |
| `profession_fragment_remove` | `professionFragmentRemove(profession, fragment, scope?)` | 两字段必填；不存在则无操作 | 持久 |
| `floor_stability_delta` | `floorStabilityDelta(zone?, v, scope?)` | zone 空=全部楼层，否则 `Upper`/`Mid`/`Lower`；0–1 截断 | 持久 |

**调度与跨堡**

| 效果 | JS helper | 可用字段 / 约束 | 持久性 |
| --- | --- | --- | --- |
| `schedule_event` | `scheduleEvent(event_id, delay_months)` | `delay_months > 0`；**入队后不可取消**；拒绝非 self scope | 见 §6 |
| `cross_signal` | `crossSignal(scope, event_id, delay_months)` | scope 必填且非 self；`delay_months >= 0`（0=立即入跨堡队列） | 跨堡延迟投递 |
| `world_flag_set` | `worldFlagSet(flag, bool)` | 世界事实白名单 `silo1_destroyed`/`network_jammed` | 世界级持久 |

**权威与联盟（G2/§3.2）**

| 效果 | JS helper | 可用字段 / 约束 | 持久性 |
| --- | --- | --- | --- |
| `authority_evidence_delta` | `authorityEvidenceDelta(v, scope?)` | 公开证据供给 Q 累积（约章资格输入） | 持久 |
| `authority_public_fact` | `authorityPublicFact(key, scope?)` | flag=事实键（去重）；登记独立公开事实 | 持久 |
| `authority_pact_qualify` | `authorityPactQualify(bool, scope?)` | 约章资格开关 | 持久 |
| `authority_w_shock` | `authorityWShock(value)` | value ≠ 0；入 W 冲击队列，下次月度权威更新消费一次（单月合计有 cap） | 经队列转 W |
| `alliance_loyalty_delta` | `allianceLoyaltyDelta(observer, value)` | observer = `bailiff` / `it_internal` | 持久 |
| `decisive_shock` | `decisiveShock(source?, value)` | value ≤ 0（缺省用默认烈度）；flag=冲击源键（缺省由服务层用事件键） | 离散冲击 |

**逃出筹备与外溢（16 卷）**

| 效果 | JS helper | 可用字段 / 约束 | 持久性 |
| --- | --- | --- | --- |
| `top_stance_reeval` | `topStanceReeval(actor)` | flag = `mayor`/`it`/`both`；加权随机重评高层立场（内部状态，非玩家选项） | 内部状态 |
| `top_stance_guarantee` | `topStanceGuarantee(delta)` | 叛乱方担保可信度，施加时 0–1 截断 | 持久 |
| `preparation_delta` | `preparationDelta(field, v)` / `preparationSetBool(field, bool)` / `preparationStage(stage)` / `preparationPlanRole(role, v)` | 账本白名单字段：`suits_functional` `supplies_packed` `materials_packed` `drill_level` `care_ready` `prep_exposure` `package_quality` `production_start`；bool 字段走 `preparationSetBool`；`reception_stage` **只前进不回退**；未知字段 = 加载失败 | 持久 |
| `preparation_transfer` | `preparationTransfer(resource, amount)` | `Supplies`/`Materials`，amount > 0；扣减即时，余额不足在施加时**显式失败** | 持久 |
| `spillover_channel_add` | `spilloverChannelAdd(kind, targetSilo, reliability)` | kind = `it_line`/`cross_signal`/`physical_handoff`；count=目标堡 ID；value=可靠度 | 持久 |
| `spillover_send` | `spilloverSend(kind)` | kind 同上；投递结算（可靠度抽取、暴露记账、跨堡入队）由服务层在全部效果施加后执行 | 结算产出 |
| `escape_org_suspicion_delta` | `orgSuspicionDelta(value)` | value > 0，只增不减（衰减走月度）；囤积类动作永不声明 | 月度衰减 |
| `escape_departure_settle` | `escapeDepartureSettle()` | 无字段；服务层读立场+账本+路线事实结算逃生队 | 结算点 |
| `escape_group_depart` | `escapeGroupDepart(count, scope?)` | 人口出堡转入幸存逃生队 | 持久 |
| `escape_group_status` | `escapeGroupStatus(bool, scope?)` | 逃生队存续/覆灭标记 | 持久 |

**谈判（21 卷）**

| 效果 | JS helper | 可用字段 / 约束 | 持久性 |
| --- | --- | --- | --- |
| `negotiation_open` | `negotiationOpen()` | 无字段；开信道请求，服务层执行（性情抽取+叙事） | 状态机 |
| `negotiation_round` | `negotiationRound(kind)` | kind = `probe`（试探）/ `terms`（递条款） | 状态机 |
| `negotiation_resolve` | `negotiationResolve(kind)` | kind = `takeover`（接管）/ `hands_off`（不接管） | 终局裁决 |

**认知、证据与完成键**

| 效果 | JS helper | 可用字段 / 约束 | 持久性 |
| --- | --- | --- | --- |
| `belief_observe` | `beliefObserve(observer, fragment, reliability?)` | 向观察者层（玩家/部门/具名人物）注入一次事实观察；强度由渠道可靠度等在 Go 侧统一计算 | 信念层 |
| `public_evidence_register` | `publicEvidenceRegister(fragment, provenance, coverage)` | provenance/coverage 均 > 0；Q 与独立事实资格只读登记 | 持久 |
| `evidence_verify` | `evidenceVerify(fragment)` | 把事实提升为"已核验档案"级 provenance 的前置 | 持久 |
| `player_action_complete` | `completePlayerAction(action_id)` | 写 `player_action:<action>` 完成键；服务层落状态并发总线事件（§6） | 持久键 |

**scope 语义**（多堡研究）：效果级可选 `scope` = `self`（缺省）/ `world` /
`neighbors` / `silo:<ref>`（id / player / tag）/ `all`；未知 scope = 加载失败。
`schedule_event` 是本地调度语义，跨堡投递必须用 `cross_signal`。

指标持久性（`metrics_update`/`ideology_update` 每 tick 重设派生值，派生指标的内容 delta 活不过下一 tick）：

| 持久（内容事件的有效杠杆） | 派生/短暂（写了只有当次快照可见） |
| --- | --- |
| `rebellion`、`history_burden`、`countdown`、`safeguard_risk`（无月度重算）、资源、人口、部门 `panic_value`、`productivity`、部门碎片、楼层稳定度、`legitimacy`（市长个人正统性：离散写入累积＋月度叛乱侵蚀，不再是派生值） | `cohesion`、`dept_tension`（=1−关系均值）、`class_fragmentation`（=忠诚差）、部门 `Ideologies`（§8） |

**别碰 `event_trigger`**：空池虽已防护（`bd04aac`），正向 delta 仍无收益、只有风险。

