# 结局事件链 · 机制底座与表达约定

> [返回总索引](../silo40-endings.md) · [共同主干](./11-chain-common-trunk.md) · [十线仲裁](./22-chain-cross-arbitration.md)
> 性质：事件链设计，不包含代码、事件文件或数值改动。所有数值只作 sim 校准起点。

## 1. 本卷回答什么

十条结局线的剧情台阶（01–09 分册与好结局分册）回答"剧情上发生什么"；本卷回答"事件机制上如何发生"：每条线从开局到终局依次经过哪些节点、由什么触发、在哪里分岔、十条线在同一局里怎样互斥与交叉。

硬约束：**只使用项目现有的事件机制**。现有机制表达不了的地方，在 [§5 能力缺口清单](#5-能力缺口清单) 登记，不假设它能跑。

## 2. 可用的机制原语（现状事实）

| 原语 | 出处 | 事件链中的用途 |
| --- | --- | --- |
| 事件分组 `histories / special / crisis / rules` | [events/README.md](../../../events/README.md) | 里程碑、条件节点、升级后续、常驻规则 |
| `player_actions/` 文件驱动玩家动作 | 同上（管线与目录已落地，覆盖十线动作树） | 玩家决断时刻：接触卡、固定选择、步骤行动 |
| 触发器封闭集 | [作者手册 §3](../../research/07-content-authoring-guide/02-format-triggers-effects.md) | timestamp、silo 指标/资源/人口阈值、`silo1_destroyed` flag、`event_triggered`、`player_action_is`、部门恐慌/思潮广度计数、all/any、`script.canTrigger`；机制底座后 `ctx` 另暴露 `authority`（W/附着/约章）、`actor`（怀疑/威望/宣传）、`safeguard_risk` 与逃出群体状态 |
| 效果封闭集 | 作者手册 §4 | 持久杠杆：`rebellion` `history_burden` `panic_value`、资源、人口、碎片收发、楼层稳定度、`schedule_event`；flag 仅 `silo1_destroyed`；机制底座新增：`authority_evidence_delta / authority_public_fact / authority_pact_qualify`、`cohort_ideology_delta`、`safeguard_risk` 指标、`escape_group_depart/status`；内容事件另已有 `world_flag_set`（现可写 `network_jammed`） |
| 行动门控 `action_gates.json` | [mechanics-gating-endings.md](../../../references/mechanics-gating-endings.md) | 阶段（`arrival→first_signal→archive_awakened`，链条阶段已扩展至 `chain_living/chain_public_fact` 等）与行动解锁；条件节点支持 `event_completed` `stage_at_least` `metric` `relation`，另有 `not` 否定谓词与 `hide_when_unavailable`（已实现并在用） |
| 玩家行动完成键 `player_action:<id>` | 行动设计 15 §5.3 | 链条状态：选择、步骤、结果都以完成键记录，可被 `event_completed` 与 `event_triggered` 消费（已核实 `event_triggered` 按 `category:event_id` 匹配，`player_action` 类别归一化成立） |
| 脚本上下文 `ctx` | [content_events_script.go](../../../internal/engine/content_events_script.go) | `canTrigger/apply` 只读：silo 指标、资源、人口、部门恐慌与派生思潮、派系状态、事件状态 `states`、`world_flags`；机制底座后另含 `authority`、`actor`、`safeguard_risk`、逃出群体 |
| 结局判定 | `core_systems.js` victory_check + `weighted_endings.go` | 机制底座已实现：硬失败护栏（P0：寂堡→遗忘→断层→除名，先读逃出群体）＋六候选资格池（P1）＋四类主体加权（P2）＋同分顺序（P3）；权重为 TODO(balance) 占位 |

## 3. 链条状态的表达约定

内容事件**不能自建 flag**（flag 白名单只有 `silo1_destroyed`）。链条状态一律用以下三种既有载体表达：

1. **事件完成键**：某节点"已经发生"＝对应 `category:event_id` 在 `ContentEventState` 中 `Triggered`。分支选择用不同的玩家行动完成键区分（accept/decline/defer 各一键）。
2. **持久杠杆阈值**：叛乱、历史包袱、恐慌广度、资源、人口、碎片、楼层稳定度、合法性（市长个人正统性）。只有持久杠杆能承担"世界真的变了"；派生指标（凝聚力、部门紧张、部门思潮）每 tick 重设，不得作为链条状态。
3. **阶段与门控**：`arrival / first_signal / archive_awakened` 与 `UnlockedActions`。

**超时与守卫约定**（现状事实：`schedule_event` 到期**无条件派发**，延迟任务不可取消）：

- 守卫不放在触发条件里，放在事件内部：超时事件的 `script.apply` 读取 `ctx.states` 中的完成键，**已完成则返回空效果空转，未完成才结算后果**。
- 超时事件本身无论如何都会点火，因此**不得订阅超时事件作为"失败已发生"的条件**；要区分"超时失败"与"已完成"，读完成键，不读超时事件。
- 需要"失败事实键"时，由超时事件在守卫未通过时 `emit` 一个独立事实事件（如 `special:reset_completed`），订阅者只订阅该事实事件。

**时序纪律**（用户裁决口径；作者手册 §6 的旧窗口约束以此为准）：

- **相对历**：以开局为 Y0，不再对齐原著绝对年份；2301→2345 的四十余年只存在于前史，不在游戏中走过。相对年与现行代码时间戳的映射为 Y0=代码 Y122 … Y8=代码 Y130；代码迁移属实现事项，本轮不改代码。
- **收局时点**：Y0M1 开局，无干预默认局在覆灭结算后收局（约第 97 月）——这是内容触发落点而不是窗口长度——游戏不设时长窗口、以终止性事件收束、不设固定月数（[ADR-0022](../../../knowledge/adr/0022-no-duration-window-settle-on-terminal-event.md)），"几十年"只是叙事尺度、单局以 VictoryStatus 收尾。节奏以三个剧情锚点定：**朱丽叶当上警长是中期事件，当选市长是末期事件，覆灭是结算事件**（锚点取 18 号正典链进度；现行链上"当选市长"对应 N5=相对 Y3M1，"覆灭结算"对应 N9=相对 Y8M1，"警长上任"当前链上无独立节点，属实现缺口）。
- **覆灭是结算动作，不是有日期的世界事件**：覆灭事实成立或结算条件满足，即视为覆灭发生，直接进仲裁。**2026-12-02 起固定年份覆灭信号（`silo1_destroyed_signal`／N9）已整体移除**，不再有按日历制造覆灭并收局的触发器。**覆灭后不留内容窗口**：仲裁紧随结算，不安排覆灭之后的接管、余波等内容环节；一切需要在覆灭前完成的事，必须在结算前完成。
- **延迟链允许溢出**：不强制收进窗口内。事件链可以按自身情况自然触发，也可以按年份强制推进。**必须在窗口内发生的特殊事件设兜底**：到指定时间若还没被事件链唤起，就强制拉起（兜底节点仍须在结算前）。固定覆灭锚点移除后，全局没有唯一终局时钟；落到结算之后的延迟仍不具有结算意义。
- 密度预算不变：大事件 ≤1 个/月，循环事件合计 ≤ ~0.55 次/月；延迟档 2–3 月（短）/ 4–6 月（中）。

## 4. 与既有事件生态的衔接

事件链不重造已有节点，直接挂接：

| 既有节点 | 时点（相对历） | 被哪些线消费 |
| --- | --- | --- |
| `archive_truth_broadcast`（histories） | Y0M1 | 全线开局背景：历史包袱入局 |
| `neighbor_silo_silence` → `network_data_cache` | Y2M1 起 | 《无人裁决》衰亡前兆、《共证》受限信道材料 |
| `silo1_ultimatum` → `ultimatum_aftermath` | Y4M1 起 | 《寂堡》终止征兆、《无人裁决》压力、全线暴露风险 |
| `archive_purge_order` → `purge_backlash` | hb≥0.12 | 《遗忘》缓慢绞杀路径、《共证》宿主威胁 |
| `underground_coordination` | rebellion≥0.62 且 Y4+ | 《越岭》滚雪球、《断层》升级 |
| ~~`silo1_destroyed_signal`~~ | ~~Y8M1（覆灭锚点到达）~~ | **已移除**（2026-12-02）：不再置 flag、不再收局；TIME 仅剩本地 DEATH + peer-sync 的偶发路径 |

## 5. 能力缺口清单

机制底座（`dc6be5e`，save v9）已落地原 G1–G11 的机制部分：六候选 P0→P3 仲裁、覆灭前夕快照、逃出群体最小状态、内容→Authority/cohort/`safeguard_risk` 写入通路、跨堡出站信号日志、`network_jammed` 消费、`first_signal` 迁移。其后 R1/R2/G2'/G12 与十线节点群均已落地，下表按当前代码标注状态，未勾销的才是**仍然存在的缺口**：

| # | 缺口 | 性质 |
| --- | --- | --- |
| R1 | **逃离模型已实装（Layer 0–2）**：路线事实、分批撤离与堡外存续结算已落地；剩余缺口仅"实体交接 × 逃出群体"的顺带携带耦合 | 引擎对齐（残余） |
| R2 | **外溢投递已实装（Layer 3）**：三渠道投递、接收方独立核验与再复制、暴露与 T2-2 审计已合入；外溢仍不进胜负判定、只作评分项（仲裁按此实现） | 已落地 |
| G2' | 公开约章资格的**供给事件已编写**：法警证据外派（`bailiff_dispatch_evidence_a/b`）→调查/核验→`publish_evidence` 入公开证据登记并触发权威 W 冲击，引擎按 W/Q/独立事实数持续达标锁定；《公议》演出已验收 | 已落地 |
| G8 | 事实性尾声标签：主结局之外的尾声（约章已锁、原驻地毁灭、外溢评分等）无展示载体 | 展示层 |
| G12 | 【裁决对齐已实现】`PERSONAL_RULE` 资格改读现任具名 Mayor＋W≤30＋正统性≥0.35＋警察服从≥0.60 且 Regime≠IT（司法部只附着 IT 或约章），结语文案已同步 | 已落地 |
| G13 | 相对历呈现迁移：代码时间戳仍为 Y122/Y130，文档口径已改相对历（Y0/Y8）；呈现层迁移属实现事项 | 实现迁移 |
| — | 十条结局链的**内容事件节点群已全部落地**（含 Silo 1 反应链与反制绑定）；仲裁消费其完成键/事实键。权重系数全部为 TODO(balance) 占位。**2026-12-02 例外：Y130 锚点移除后，《无人裁决》TIME 不再有稳定新局来路**（资格语义保留，由 fixture 级测试覆盖） | 已落地（TIME 新局不可达） |

## 6. 命名与书写纪律

- 事件 `id` 用 snake_case 与文件名一致；新节点按线取前缀（`charter_*` `reset_*` `fracture_*` `termination_*` 等），不与既有 ID 重复。
- 代码注释用英文（仓库约定）；设计文档中的数值一律标注"sim 校准起点"，不作为平衡结论。
- 不新增专属反抗组织，不恢复 40 号指挥链；协作一律走既有部门、派系与联系人。
- 纯调度事件写 `canTrigger: () => false`；不为依赖测试订阅延迟队列派发的事件（作者手册 §12.5）。
