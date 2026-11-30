# 《越岭》事件链 · 字段级事件规格

> [返回总索引](../silo40-endings.md) · [节点设计](./36-rebellion-nodes.md) · [作者手册](../../research/07-content-authoring-guide.md) · [准备度换算设计](../../research/16-preparation-outcome-design.md)
> 性质：**实装规格**。沿用 [34《无人裁决》](./34-time-event-spec.md)／[31《人治》](./31-personal-rule-event-spec.md) 的格式与纪律：数值一律 `TODO(balance)`；依赖未落地机制的节点只留注释；功能位、无人名。

## 0. 通用约定

- **目录与命名**：里程碑与时刻节点入 `events/special/`，玩家动作入 `events/player_actions/`，纯调度与反制入 `events/crisis/`。文件名＝事件 `id`，snake_case，本线前缀 `escape_*`／`route_*`／`advance_party_*`／`departure_*`。
- **完成键**：事件节点为 `special:<id>` 或 `crisis:<id>`；玩家动作为 `player_actions:<事件 id>`。一个键只记事实。**两种形态并存且大小写敏感**（与 27 号卷同口径）：内容动作点火时既写内容事件键 `player_actions:<事件 id>`（小写事件 id），又写动作完成键 `player_action:<ACTION_ID>`（动作 id 原样，本线为大写）；类别段 `player_actions`／`player_action` 在 `eventTriggered` 匹配时归一，但事件 ID 段严格区分大小写，`monthsSinceEventGte` 更是裸拼 `category:event_id` 查表——只命中动作完成键形态。订阅时按所需形态择一（本线 W-2 拖延腿两种写法并存，各自已验证可命中）。
- **布线事实**（与 27/31/34 号相同）：完成键发总线事件；`event_triggered` 参与月度持续评估；**订阅既有职务动作的节点放 `special/`**（`route_survey_step` 订阅机械／矿业职务动作，不拦截宿主）。
- **本批新增的封闭集扩展**（16 §6.2，随本线落地）：
  - 效果 `top_stance_reeval`（flag=mayor|it|both）：带权随机重估立场，随机源走引擎单一 RNG 流（地堡种子）；
  - 效果 `top_stance_guarantee`（value=增量）：保障可信度，夹 [0,1]；
  - 效果 `preparation_delta`（metric=白名单字段）：账本写入，未知字段＝加载失败；`plan_role` 经 profession 携带功能位；`reception_stage` 经 flag 携带档位且只前进；
  - 效果 `preparation_transfer`（metric=Supplies|Materials，value=量）：划拨即扣减，余额不足＝运行期显式失败（不部分划拨）；
  - 效果 `spillover_channel_add`（flag=种类，count=目标堡，value=可靠度）：信道登记（建立侧）；
  - 效果 `escape_departure_settle`：出发结算点请求，服务层在全部效果施加后执行；
  - 触发器 `preparation_gte`（metric=账本字段，value=阈值）：供下游门控。
  - JS helper：`topStanceReeval/topStanceGuarantee/preparationDelta/preparationSetBool/preparationStage/preparationPlanRole/preparationTransfer/spilloverChannelAdd/preparationGte/escapeDepartureSettle`。
- **谈判层批新增的封闭集扩展**（21 设计卷，随谈判机制落地）：
  - 效果 `negotiation_open`：开信道请求，服务层在全部效果施加后执行（性情抽取＋叙事）；
  - 效果 `negotiation_round`（flag=probe|terms）：高强度回合请求，服务层执行（递条款先置叛乱方条款在桌）；
  - 效果 `negotiation_resolve`（flag=takeover|hands_off）：妥协后二选一请求，服务层执行；
  - JS helper：`negotiationOpen/negotiationRound/negotiationResolve`。
  - 门控指标：`negotiation_channel`／`negotiation_compromise`／`negotiation_takeover_decided`（0/1）。
- **ctx 可读**：`top_stance`（mayor/it/guarantee，归一后）、`negotiation`（信道/回合/市长路径与倾向/桌上提案/妥协/二选一/崩塌，只读视图）、`escape_prep`（账本全字段只读视图）、`spillover_prep`（信道列表与包裹质量）、既有 `silo_metrics/authority/resources/states` 等。立场、谈判与账本只供内容塑形动作可得性与结算输入，**永不作交互选项、永不进仲裁**。
- **存档**：v9 → v10（`UpgradeV9ToPreparationSave`，备份＋单事务＋回读校验）；新字段零值即旧档语义（无准备、立场零值＝阻挠）。

## 1. 节点规格

### W-1 departure_willingness（意愿）

| 字段 | 规格 |
| --- | --- |
| 事件文件 | `events/special/departure_willingness.js` |
| 触发条件 | `all(timestampAtOrAfter(123,1), professionMetricGteCount("panic_value", 0.5, 3))`（相对 Y1 起；`TODO(balance)`）；`fire_mode: "ONCE"` |
| 效果 | `siloMetricDelta("rebellion", +0.03)`；`siloMetricDelta("history_burden", +0.02)`（`TODO(balance)`） |
| 完成键 | `special:departure_willingness` |
| DSL 能力 | 全部现有 |
| 依赖 | 无 |

### W-2 route_survey_offer / accept / decline / defer（路线接触）

| 字段 | 规格 |
| --- | --- |
| 事件文件 | `events/player_actions/route_survey_{offer,accept,decline,defer}.js` |
| 动作规格 | `ROUTE_SURVEY_{OFFER,ACCEPT,DECLINE,DEFER}`、`PLAYER_EVENT`、`target_type: "NONE"`、`unavailable_behavior: "hide"`；`ap_cost: 1/0/0/0`（`TODO(balance)`） |
| 触发条件 | 各自 `playerActionIs(...)`；`fire_mode: "ONCE"` |
| 效果 | accept：`rebellion +0.01`；decline：`prep_exposure +0.02`；defer：`prep_exposure +0.01`（拖延即时入账，喂出发追踪基数）；offer 纯接触（`apply` 返回空，`TODO(balance)`） |
| 完成键 | `player_actions:route_survey_*` |
| 门控 | offer：`all(stage first_signal, relation Mechanical 0.2, event_completed special:departure_willingness)`；三选择：`event_completed player_actions:route_survey_offer` |
| DSL 能力 | 全部现有 |
| 依赖 | 无（兄弟选择互斥隐藏已接线：`not` 谓词＋`hide_when_unavailable`） |

### W-2 route_second_window / route_survey_reaccept（拖延的第二扇窗）

| 字段 | 规格 |
| --- | --- |
| 事件文件 | `events/special/route_second_window.js`（回访里程碑）、`events/player_actions/route_survey_reaccept.js`（重开选择） |
| 回访触发 | `any(all(eventTriggered("player_action","ROUTE_SURVEY_DECLINE"), monthsSinceEventGte("player_action","ROUTE_SURVEY_DECLINE",8)), all(eventTriggered("player_action","ROUTE_SURVEY_DEFER"), monthsSinceEventGte("player_action","ROUTE_SURVEY_DEFER",4)))`；`fire_mode: "ONCE"`——订阅的是**动作完成键形态**（大写 `ACTION_ID`），因为 `monthsSinceEventGte` 只认该形态（见 §0） |
| 回访效果 | `preparationDelta("prep_exposure", 0.03)`（拖延的延迟腿第二笔，与拒绝 `+0.02`／暂缓 `+0.01` 的即时笔同源，喂出发追踪基数；`TODO(balance)`）；声明式 `effects` 数组，无 `script.apply` |
| 再接受动作 | `ROUTE_SURVEY_REACCEPT`、`PLAYER_EVENT`、`target_type: "NONE"`、`ap_cost: 2`（比首次 `ACCEPT` 的 1 贵——换条件再来一次的代价）、`duration_months: 0`、`unavailable_behavior: "hide"`；触发 `playerActionIs("ROUTE_SURVEY_REACCEPT")`；`fire_mode: "ONCE"`；效果 `siloMetricDelta("rebellion", 0.01)`（`TODO(balance)`） |
| 完成键 | `special:route_second_window`、`player_actions:route_survey_reaccept`（＋动作完成键 `player_action:ROUTE_SURVEY_REACCEPT`） |
| 门控 | `ROUTE_SURVEY_REACCEPT`：`unlock: event_completed "special:route_second_window"`；`available: not(event_completed "player_actions:route_survey_reaccept")`；`hide_when_unavailable: true`（理由"重新勘察已委托"） |
| 下游订阅 | `route_survey_step` 的 `any` 支同时订阅 `player_actions:route_survey_accept` 与 `player_actions:route_survey_reaccept`——重接受直接复用勘察步骤，不新建节点，勘察→确认→先遣链全程接回原线 |
| DSL 能力 | 全部现有（`eventTriggered`／`monthsSinceEventGte`／`preparation_delta`／`not` 谓词） |
| 依赖 | 无（拒绝／暂缓两条入口共用同一里程碑节点；先到者点火，`ONCE` 保证不重复记账） |

### W-2 route_survey_step（勘察步骤）

| 字段 | 规格 |
| --- | --- |
| 事件文件 | `events/special/route_survey_step.js`（订阅职务动作 → special/） |
| 触发条件 | `all(any(eventTriggered("player_actions","route_survey_accept"), eventTriggered("player_actions","route_survey_reaccept")), any(playerActionIs(MECHANICAL_OVERHAUL/MECHANICAL_PIPE_TAP/MINES_DEEP_EXCAVATION/MINES_TUNNEL_NETWORK)))`；`fire_mode: "ONCE"` |
| 效果 | `preparationStage("surveyed")`；`rebellion +0.02`（`TODO(balance)`） |
| 完成键 | `special:route_survey_step` |
| DSL 能力 | 全部现有＋本批 `preparation_delta`（stage 分支） |
| 依赖 | 无 |

### W-2 route_confirmed / advance_party_dispatch / advance_party_report（先遣链）

| 字段 | 规格 |
| --- | --- |
| `route_confirmed` | `events/special/route_confirmed.js`；触发 `eventTriggered("special","route_survey_step")`；效果 `rebellion +0.04`（`TODO(balance)`）；ONCE |
| `advance_party_dispatch` | `events/player_actions/advance_party_dispatch.js`；`ADVANCE_PARTY_DISPATCH`、`ap_cost: 2`（`TODO(balance)`）；效果 `scheduleEvent("advance_party_report", 4)`；门控 `event_completed special:route_confirmed` |
| `advance_party_report` | `events/crisis/advance_party_report.js`；纯调度（`canTrigger: false`，由 dispatch 延迟点火）；`script.apply` 守卫读 `states["crisis:lower_deck_collapse"].triggered`：受损 → `panic_value +0.05`、`rebellion +0.01`（档位停 surveyed）；完好 → `preparationStage("confirmed")`、`rebellion +0.04`（`TODO(balance)`） |
| 完成键 | `special:route_confirmed`、`player_actions:advance_party_dispatch`、`crisis:advance_party_report` |
| DSL 能力 | 全部现有＋本批 `preparation_delta` |
| 依赖 | 无（延迟档允许溢出；先遣回报不是终局事实节点，无需覆灭兜底） |

### W-3 escape_window_open（开窗）

| 字段 | 规格 |
| --- | --- |
| 事件文件 | `events/special/escape_window_open.js` |
| 触发条件 | `all(siloMetricGte("rebellion", 0.72), eventTriggered("special","route_confirmed"), eventTriggered("special","underground_coordination"))`（`TODO(balance)`）；`fire_mode: "ONCE"` |
| 效果 | `topStanceReeval("both")`；`rebellion +0.05`；`professionMetricDeltaAll("panic_value", +0.03)`（`TODO(balance)`） |
| 完成键 | `special:escape_window_open` |
| DSL 能力 | 全部现有＋本批 `top_stance_reeval` |
| 依赖 | 无 |

### W-3 escape_window_orderly / escape_window_riot（R-D 抉择）

| 字段 | 规格 |
| --- | --- |
| 事件文件 | `events/player_actions/escape_window_{orderly,riot}.js` |
| 动作规格 | `ESCAPE_WINDOW_{ORDERLY,RIOT}`、`PLAYER_EVENT`、`ap_cost: 1`（`TODO(balance)`） |
| 效果 | orderly：`rebellion +0.02`、`history_burden +0.02`；riot：`rebellion +0.10`、`floorStabilityDelta("", -0.08)`（全部楼层）、`panic_value +0.06`（`TODO(balance)`） |
| 结算消费 | 出发结算读两键定秩序系数：orderly=1.0、riot=0.7、未选=0.85（`TODO(balance)`） |
| 完成键 | `player_actions:escape_window_{orderly,riot}` |
| 门控 | `event_completed special:escape_window_open` |
| 依赖 | 无（兄弟选择互斥隐藏已接线：`not` 谓词＋`hide_when_unavailable`） |

### W-4 escape_departure_launch（出发＝结算点）

| 字段 | 规格 |
| --- | --- |
| 事件文件 | `events/player_actions/escape_departure_launch.js` |
| 动作规格 | `ESCAPE_DEPARTURE_LAUNCH`、`PLAYER_EVENT`、`ap_cost: 3`（`TODO(balance)`） |
| 触发条件 | `playerActionIs("ESCAPE_DEPARTURE_LAUNCH")`；`fire_mode: "ONCE"` |
| 效果（按序） | `topStanceReeval("both")`（终局重估）→ `escapeDepartureSettle()`（服务层结算请求） |
| 结算实现 | `internal/service/escape_settlement.go`：D=min(路线,组织,防护服) → N → S（服×路×练×序）→ M（补给/照护/生产/组织）→ T（暴露折减）→ 写 `EscapedGroup`（Population/Departed/Surviving/Fragile）。全部阈值 `TODO(balance)`；追踪四档、堡外月度维持**已落地（Layer 2，`escape_outside.go`）**；M4 仍为出发时即时定性，延迟定性未实装（注释预留） |
| 完成键 | `player_actions:escape_departure_launch`（出发尝试事实） |
| 门控 | `all(event_completed special:escape_window_open, any(event_completed player_actions:escape_window_orderly, event_completed player_actions:escape_window_riot))` |
| 依赖 | 无（Layer 2 堡外维持／追踪四档／群体质量加权已落地，`escape_outside.go`） |

### 立场生产者 escape_negotiation_guarantee（保障磋商）

| 字段 | 规格 |
| --- | --- |
| 事件文件 | `events/player_actions/escape_negotiation_guarantee.js` |
| 动作规格 | `ESCAPE_NEGOTIATION_GUARANTEE`、`PLAYER_EVENT`、`ap_cost: 2`（`TODO(balance)`） |
| 效果 | `topStanceGuarantee(+0.3)`（`TODO(balance)`）→ `topStanceReeval("both")` |
| 完成键 | `player_actions:escape_negotiation_guarantee` |
| 门控 | `event_completed special:escape_window_open` |
| 依赖 | 无。完整谈判机制（市长三条路之"谈判"）已由谈判层落地（21 设计卷），本动作保留为最小保障动作，与谈判层并存 |

### 准备层动作（Layer 1 生产者）

| 动作 | 事件文件 | 效果 | 门控 | 备注 |
| --- | --- | --- | --- | --- |
| `ESCAPE_PREP_SUIT_REPAIR` | `escape_prep_suit_repair.js` | `suits_functional +1`、`prep_exposure +0.08` | 意愿＋Mechanical 0.25 | REPEATABLE，冷却 2 月（`TODO(balance)`） |
| `ESCAPE_PREP_SUIT_WAREHOUSE` | `escape_prep_suit_warehouse.js` | `suits_functional +4`（无暴露） | 意愿；`canTrigger` 读 `top_stance.it === "cooperate"` | 立场塑形可得性的样板 |
| `ESCAPE_PREP_TRANSFER_SUPPLIES` | `escape_prep_transfer_supplies.js` | `preparationTransfer("Supplies", 200)`；市长非配合时 `prep_exposure +0.04` | 意愿＋Supply 0.25 | 划拨即扣减；余额不足显式失败 |
| `ESCAPE_PREP_TRANSFER_MATERIALS` | `escape_prep_transfer_materials.js` | `preparationTransfer("Materials", 100)`；暴露同上 | 意愿＋Supply 0.25 | 同上 |
| `ESCAPE_PLAN_{MECHANICAL,MINES,SUPPLY,MEDICAL,AGRICULTURAL,ORDER}` | `escape_plan_*.js` | `preparationPlanRole(<role>)`、`prep_exposure +0.02` | 意愿＋对应部门关系 0.25（order 挂 Mayor） | 完备度＝覆盖率，派生重算 |
| `ESCAPE_DRILL` | `escape_drill.js` | `drill_level +0.15`、`prep_exposure +0.06` | 意愿 | REPEATABLE，冷却 3 月 |
| `ESCAPE_PREP_CARE` | `escape_prep_care.js` | `care_ready +0.4`、`prep_exposure +0.03` | 意愿＋Medical 0.25 | ONCE |
| `ESCAPE_PREP_PRODUCTION` | `escape_prep_production.js` | `production_start = true`、`prep_exposure +0.03` | 意愿＋Agricultural 0.25；触发器含 `preparationGte("materials_packed", 50)` | 材料门槛读账本 |
| `ESCAPE_RECEPTION_STOCKING` | `escape_reception_stocking.js` | `preparationTransfer("Supplies", 150)`＋`preparationStage("stocked")` | 先遣派遣；`canTrigger` 读档位 confirmed/stocked | 已囤备不重复划拨 |
| `ESCAPE_SPILLOVER_{IT_LINE,CROSS_SIGNAL,PHYSICAL}` | `escape_spillover_*.js` | `spilloverChannelAdd(kind, 3, 0.75/0.55/0.35)` | IT 专线：首档＋IT 0.3；跨堡信号：首档；实体：意愿 | 目标堡 3＝18 号（三堡布局）；投递与独立接收已落地（`spillover.go`） |

### 反制层：审计没收已移除，改为组织怀疑度驱动的 IT 响应

原 `escape_prep_audit_seizure`（`prep_exposure ≥ 0.5` 且 IT 阻挠时没收已修服 −2）已整体移除：它造成反向梯度——准备越重、暴露越高、被没收越多，重准备反而更吃亏。替代口径（20 分册修订、ADR-0014）：

- 反制只抬成本与风险，不没收囤积、不困死玩家；
- 组织怀疑度只由组织行为（动员范围、通信频次与规模）驱动，囤积（修服/划拨/囤备）不抬高怀疑度；
- 怀疑度到门槛后 IT 做带权随机三选一：镇压／蒙住 1 号／不作为，权重可归因、决策日志留痕；
- 不镇压又蒙不住时 safeguard 风险上升，后果落在"日后更贵、更窄"，不是当场判负。

## 2. 清单1：可直接写的节点（本批已全部落地）

| 节点 | 文件 | 备注 |
| --- | --- | --- |
| W-1 意愿 | `events/special/departure_willingness.js` | 全部现有能力 |
| W-2 路线六节点 | `route_survey_{offer,accept,decline,defer}.js`、`route_survey_step.js`、`route_confirmed.js`、`advance_party_dispatch.js`、`advance_party_report.js` | 本批 `preparation_delta`（stage） |
| W-2 拖延腿两节点 | `route_second_window.js`、`route_survey_reaccept.js` | 全部现有能力；门控追加 `ROUTE_SURVEY_REACCEPT` 一条（解锁读 `special:route_second_window`） |
| W-3 开窗＋R-D | `escape_window_open.js`、`escape_window_{orderly,riot}.js` | 本批 `top_stance_reeval` |
| W-4 出发 | `escape_departure_launch.js` | 本批 `escape_departure_settle`（服务层结算） |
| 立场生产者 | `escape_negotiation_guarantee.js` | 最小保障动作 |
| 谈判层五动作 | `negotiation_open_channel.js`、`negotiation_probe.js`、`negotiation_offer_terms.js`、`negotiation_takeover.js`、`negotiation_hands_off.js` | 本批 `negotiation_*` 效果全家 |
| 准备层十五动作 | 见 §1 准备层表 | 本批 `preparation_*` 全家；审计没收已移除，反制改由组织怀疑度驱动的 IT 响应层承担（§1 反制层） |
| 门控条目 | `events/action_gates.json` 追加 26 条 | — |

## 3. 清单2：依赖机制批次的节点（现状标注）

| 节点/能力 | 等的机制 | 未到位前的处理 |
| --- | --- | --- |
| ~~堡外月度维持检查~~ | **已落地（Layer 2）**：出发结算初始化 `OutsideState`，月度阶段 2c 结算补给/防护服/路线三侧面，覆没写明冻死/耗尽/被困 | — |
| ~~追踪四档~~ | **已落地（Layer 2）**：没人注意/已被察觉/咬住痕迹/正在追捕，热度＝出发定档基数＋safeguard 风险项＋1 号注意力现值−距离衰减；咬住起弃置补给，追捕封觅食并逐月损耗 | 反制入口由组织怀疑度驱动的 IT 响应层承担（§1 反制层） |
| ~~仲裁读群体质量~~ | **已落地（Layer 2）**：`PlayerEscapeGroupQuality` 玩家贡献项读组合事实（老人/伤者/工匠/领头人），只对合格候选计分；资格仍只读群体存续 | — |
| ~~信道投递与独立接收~~ | **已落地（Layer 3）**：三信道投递、接收方独立核验再复制、T2-2 信道审计降档/中断、`PlayerPerSpilloverSilo` 触达收紧（`spillover.go`） | 实体交接×逃出群体耦合未实装；暴露走组织怀疑度与 1 号 Exposure 反谍轨道，`Attention` 累积承载已裁决不做（只作当月观测读数） |
| 回退规则（窗口关闭 → 外溢） | "撤离窗口关闭"事实的生产 | 口径已登记（Witness 回退规则），事实生产属后话 |
| ~~完整谈判机制（市长三条路之"谈判"）~~ | **已落地（谈判层）**：21 设计卷＋ADR-0013；三方带权决策、月度通气、妥协后二选一 | — |
| ~~散逃者尾声（小规模强行出发）~~ | **裁决已定：不做**（16 §3.2 裁决 3） | 逃出发生时原堡已被摧毁，没赶上队伍的人必死，没有尾声可写；阻挠下强行出发自然结算为人数 0/极小，不构成逃出群体 |
| 立场的非叛乱生产路径 | 16 §3.2【待裁决】4 | 本批只按裁决基线由叛乱链供给立场事实 |
| ~~三选一／二选一兄弟选择隐藏~~ | **已实现**：`not` 谓词＋`hide_when_unavailable`（`action_gates.go`） | — |

## 4. 缺口汇总（给机制批次）

1. ~~**Layer 2 逃离模型主体**~~：**已落地**（`escape_outside.go`）——堡外月度维持、追踪四档、群体质量加权，资格接口不变。M4 仍为出发时即时定性，延迟定性未实装（注释预留）。
2. ~~**Layer 3 外溢模型主体**~~：**投递侧已落地**（`spillover.go`）——信道投递、独立接收；暴露走组织怀疑度与 1 号 Exposure 反谍轨道，不进 Attention。未实装：实体交接×逃出群体耦合；`Attention` 累积承载已裁决不做。
3. ~~**门控否定谓词**~~：**已实现**（`not` 谓词＋`hide_when_unavailable`，`action_gates.go`）——R-D 二选一与路线三选一的互斥呈现已接线。
4. **回退规则的窗口关闭事实**：逃跑条件未达成时进展改道外溢，需要"撤离窗口关闭"的可生产事实。
