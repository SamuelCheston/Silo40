# Silo40 内容作者手册 · 思潮真源与内容事件拿不到的系统

> 拆分自 [Silo40 内容作者手册](../07-content-authoring-guide.md)；目录、章节映射与出处见该索引。

## 8. 思潮：cohort 是唯一真源

**结论**：`Profession.Ideologies` 是 cohort 的人口加权派生视图，每 tick 被
`sync_profession_ideologies_from_cohorts` 覆写（设计如此，`2255de4` 起）。内容事件的
`profession_ideology_delta_all` 活不过下一 tick。

- **反例**：`outside_signal` 的 `pro_foreign +0.05` 无持久机制作用，只有触发当月快照可见。
- **持久推动思潮的正确入口（G4 已补）**：`cohort_ideology_delta`
  （`cohortIdeologyDelta(ideology, v, profession?)`）直写 cohort 思潮、跨 tick 留存，
  profession 空 = 全部 cohort。间接杠杆仍是 `panic_value`（恐慌 >0 时驱动 cohort
  `pro_foreign` 漂移 `panic×0.10/年`，恐慌 >0.3 且凝聚力 <0.5 时附加漂移）——适合
  "氛围渐变"，定点推动用 `cohort_ideology_delta`。
- 读侧注意：`profession_ideology_gte_count` 触发器读的是派生值——它反映的是 cohort 现状，
  可放心用作条件。

## 9. 内容事件目前拿不到的系统

| 系统 | 现状 | 后果 |
| --- | --- | --- |
| ~~`safeguard_risk`~~ | **已可达（G6）**：`silo_metric_delta` 可写集含它，且无月度重算、持久 | 内容事件可升可降介入风险，注意别无意推过介入阈值 |
| ~~世界层 flag~~ | **已可达**：`world_flag_set` + `world_flag_true/false/not_set`，白名单 `silo1_destroyed`/`network_jammed`；未声明 flag 加载失败 | 跨堡事实链走世界 flag；白名单外新增仍是引擎改动 |
| 堡级新 flag | 读写仍只有 `silo1_destroyed` | 堡内自建状态链仍用 metric 阈值 + `event_triggered` 代替 |
| 楼层按 Function 过滤 | `floor_stability_delta` 只按 Zone 过滤 | 想只打"机械区"而非整个 Lower 需引擎扩展 |
| 碎片分发策略 | `profession_fragment_add` 只有"最缺部门 + 随机未知"一种策略 | 指定部门/指定碎片之外的策略需引擎扩展 |

（碎片与楼层本身已可达，思潮直写与 Safeguard 风险也已解锁，见 §4/§8。）

