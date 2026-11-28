# Silo40 内容作者手册 · 机制脚本变异封闭集

> 拆分自 [Silo40 内容作者手册](../07-content-authoring-guide.md)；目录、章节映射与出处见该索引。

## 5. 机制脚本（`events/mechanics/`）变异封闭集

`defineMechanics` 的 `apply` 返回 `{ mutations, emit, logs, action_result, stats, score }`；
变异由 `internal/engine/mechanics.go` 的 `applyMechanicMutations` 解释：

**Actor**：`actor_metric_delta|set`（字段：`action_points` `suspicion_level`
`political_prestige`（派生值）`ambition` `influence` `political_points`
`propaganda_level`）、`actor_connection_delta`、`actor_fragment_add`、
`actor_belief_observe`（`observation` 去重 ID；强度由 Go 侧按渠道可靠度统一计算）。

**部门与信念层**：`profession_metric_delta|set`（`panic_value` `productivity`
`action_points` `alertness`）、`profession_alertness_delta`、`profession_ideology_delta`、
`profession_fragment_add|remove`、`profession_belief_absorb`（`source` 标签供同源转述折减）。

**堡级**：`silo_metric_delta|set`（与内容事件 §4 同一组 9 键，含 `safeguard_risk`——
两侧口径已对齐，无多寡差异）、`resource_delta`、`resource_net_balance_set`、
`silo_flag_set`、`apply_population_deaths`（死亡按成因拆分入账，见 `e957a06`）、
`refresh_profession_population_from_cohorts`。

**思潮**：`cohort_ideology_delta(_all)`（可按 `class_type`/`profession` 过滤；内容事件侧
现也有 `cohort_ideology_delta`（§4），机制脚本不再是持久改思潮的唯一入口）、
`sync_profession_ideologies_from_cohorts`。

**派系（C8–C10）**：`faction_metric_delta_actor`（`prestige`/`influence`/`cohesion`）、
`faction_is_public_actor`、`faction_found_actor`、`faction_join_actor`、
`faction_merge_actor`、`faction_rumor_piggyback`。

**结算与元**：`victory_status_set`、`score_set`、`log`。

机制脚本里可用 `randomFloat()/randomInt()`（引擎单一随机源，种子可复现）。
核心系统事件：`AGENT_UPDATE` `RESOURCE_UPDATE` `IDEOLOGY_UPDATE` `METRICS_UPDATE`
`VICTORY_CHECK`（`events/mechanics/core_systems.js`）——改结算公式改这里，Go 侧有降级副本
（`victory_fallback_test.go` 锁定语义一致）。

