# 中期 12 事件 × 反制四档联跑观测账（G2）

> 定位：只读观测账，不修改机制、不修改数值、不动既有断言。
> 产物：`internal/service/midgame_event_ledger_test.go`（默认 skip，显式环境变量开启）。
> 口径：开局 Y122M1 = 第 1 月；中期窗口 25–85 月；同种子可重复。
> 2026-11-30 追加 §9：20 分册 §4.5 反制耦合第一批上线后的同种子复跑；§0–§8 保留为耦合前基线。

## 0. 一页结论

1. **一局平均能看到几个中期事件**：三条主线 10 局平均 **7.6 / 12**；把身份副线 2 局也算进来，12 局平均 **7.17 / 12**。分线看：信息线 7.0，约章线 9.0–10.0，叛乱线 5.0，身份副线 5.0。
2. **12 个事件的点火率并不均匀**：`first_receiver_verifies`、`judicial_crosscheck`、`line_routine_checksum`、`retelling_distortion`、`evidence_custody_delay` 在 12 局里全部点火；`archive_access_trail` 与 `info_fact_fading` 在 12 局里全灭；4 个约章事件只在约章线点火（线内 4/4），其余局不是“被反制压住”，而是没有走约章接触。
3. **反制四档没有形成对中期事件的压制闭环**：
   - **T1-3 关系冷却**在信息/约章/叛乱/身份四类局里都反复触发（约每 12 月一次），但 12 个事件的触发条件**没有任何一条读取建联关系值或建联次数**，它只影响建联增长，没有可观测的压制入口。
   - **T3-2 联系人监视**确实会把 IT/Judicial 的分享/建联封 3 个月；`info-pinned` 故意钉住 Judicial、被拒 3 次，仍然点满信息线 7 个事件，`judicial_crosscheck` 反而在 57/55 月点火，早于普通 info 2401 的 80 月。原因是它只封两个观察部门、只封 3 个月，而事件多读“曾经分享过”“每 3 月心跳”“公开发布/核验”，不读分享上限。
   - **T2-4 保障侵蚀**只在叛乱线触发（36/39 月），它结算的是筹备暴露与撤离保障，不经过分享/核验动作；**T3-1b 身份灰置**只在身份副线触发（地点灰置 9 月、职务灰置 13 月），只灰置地点/职务动作，也不碰分享/核验。两者与中期 12 事件没有共同动作面。
   - 真正抬高分享成本的是不在四档口径内的 **T2-3 交接收紧**（戒备≥0.50 时分享 3→6 AP）。本次 info/约章局里 6 AP 分享占大多数（如 info 2401：3×46 / 6×90），分享仍成功 54–63 次，事件照常点火。**“成本抬高”最多让分享变稀，没有让依赖分享的事件点不着。**
4. **真正点不着的两个事件是结构性缺口，不是反制压制**：
   - `archive_access_trail`：需要 `archive_review_opened` 后再等 4 月且怀疑度≥0.30。身份副线把 T3-1b 都跑出来了，怀疑度峰值仍只有 0.14（信息/约章局 0.08），0/12。
   - `info_fact_fading`：需要“成熟过、随后跌破 0.30”的部门信念。12 局里没有出现这种组合，0/12；常规月度流程没有把它自然制造出来。
5. **约章锁定不是本次的压制源**：12 局 W 全程在 70–98，`PactLocked` 全部 false，`!pact_locked` 类门槛没有咬到任何事件。

## 1. 跑法与可复现性

```bash
cd <worktree>
SILO40_MIDGAME_LEDGER=1 \
SILO40_MIDGAME_LEDGER_OUT=/tmp/midgame-ledger.md \
go test ./internal/service -run '^TestMidgameEventLedger$' -v -timeout 45m
```

- 本机实测：12 局 × 90 月，约 **134 秒**（不含编译）。
- 不设 `SILO40_MIDGAME_LEDGER=1` 时该测试直接 `t.Skip`，不影响常规 `go test` 门槛。
- 只读既有账本：`contentStates`、`silo.Countermeasure`、`PublicEvidence`、`VerifiedEvidence`、`Professions[].Beliefs`、`agent.ActionPoints/SuspicionLevel`；不写状态、不新增 RNG。
- 所有路线都按真实玩家动作响应 RESET 链（`progressResetCountermeasureForRoute`），避免在第 25 月被整体重置截断窗口。
- 两次同种子全量跑，事件/反制账本逐项一致；反制账本已按月/部门排序，报告可逐字节复现。

## 2. 策略与种子

| 策略 | 种子 | 说明 |
| --- | --- | --- |
| info | 2401、2402 | 信息线：分享/核验/发布，不接约章；分享时绕开被监视部门 |
| info-pinned | 2401、2402 | 信息线对照：始终钉住 Judicial，故意不绕开 T3-2，用来测真实拒绝 |
| pact-open | 2401、2402 | 约章线：接受接触、持续分享，只发布 1 条核心事实（保持未锁定） |
| pact-lock | 2401、2402 | 约章线：接受接触、持续分享，发布 2 条核心事实（尝试走到 Q/锁定路径） |
| rebellion | 2401、2402 | 叛乱线：演练/筹备/建 Mayor 关系，少量流通 |
| covert | 2401、2402 | 身份副线：只为给 T3-1b 一个真实触发源，不参与 12 事件入口判定 |

> 注：`pact-lock` 这组并没有真的锁定（W 未跌破 18，Q/证据门槛也未同时满足），所以它实际上退化成“发布 2 条事实的约章线”。这一点本身就是观测结果，不是脚本失败。

## 3. 逐局总览

| 策略 | 种子 | 观测月 | 结束 | 中期事件(去重) |
| --- | --- | --- | --- | --- |
| info | 2401 | 91 | 观测至 91 月 | 7/12 |
| info | 2402 | 91 | 观测至 91 月 | 7/12 |
| info-pinned | 2401 | 91 | 观测至 91 月 | 7/12 |
| info-pinned | 2402 | 91 | 观测至 91 月 | 7/12 |
| pact-open | 2401 | 91 | 观测至 91 月 | 9/12 |
| pact-open | 2402 | 91 | 观测至 91 月 | 9/12 |
| pact-lock | 2401 | 91 | 观测至 91 月 | 10/12 |
| pact-lock | 2402 | 91 | 观测至 91 月 | 10/12 |
| rebellion | 2401 | 91 | 观测至 91 月 | 5/12 |
| rebellion | 2402 | 91 | 观测至 91 月 | 5/12 |
| covert | 2401 | 91 | 观测至 91 月 | 5/12 |
| covert | 2402 | 91 | 观测至 91 月 | 5/12 |

平均：三条主线 10 局 **7.6**；含身份副线 12 局 **7.17**。

## 4. 逐事件点火率（25–85）

> “线内”分母：约章事件取 pact-open+pact-lock（4 局），共证取 info+pact（6 局），身份取 covert（2 局）。跨线对比局不计入线内率。
>
> 说明：`archive_access_trail` 在事件分册里属于共证 8 件之一，但它的入口前置在身份线（`identity_trace_accumulates` → `archive_review_opened`），所以本表把它单列为“身份入口”，线内分母取 covert 2 局；其余 7 件共证事件的分母仍是 6 局信息/约章局。

| 事件 | 线 | 点火（全部/线内） | 触发月（局：月） | 未点火局的首道/主要挡住条件 |
| --- | --- | --- | --- | --- |
| `archive_access_trail` | 身份 | 0/12（线内 0/2） | — | 只有身份副线拿到了 `archive_review_opened`；covert 两局均卡在“怀疑度全程未到 0.30”（峰值 0.14）。其余局连 `identity_trace_accumulates≥5` 都没有 |
| `clause_copies_circulate` | 约章 | 4/12（线内 4/4） | pact-open/2401:[37]；pact-open/2402:[37]；pact-lock/2401:[37]；pact-lock/2402:[37] | 非约章局 `charter_draft_step<3`（没有接受接触，起草心跳不启动） |
| `fact_cited_absent` | 共证 | 6/12（线内 6/8） | info/2401:[37]；info/2402:[37]；info-pinned/2401:[37]；info-pinned/2402:[37]；pact-lock/2401:[37]；pact-lock/2402:[37] | pact-open 只发布 1 条事实，`public_fact_cross_dept` 未点火；rebellion/covert 不发布 |
| `first_receiver_verifies` | 共证 | 12/12（线内 8/8） | 全部 12 局：[25] | — |
| `info_fact_fading` | 共证 | 0/12（线内 0/8） | — | 没有出现“matured 且 B 跌破 0.30”的部门信念；非发布局则连 `public_fact_cross_dept` 都没有 |
| `judicial_crosscheck` | 共证 | 12/12（线内 8/8） | info/2401:[80]；info/2402:[56]；info-pinned/2401:[57]；info-pinned/2402:[55]；pact-open/2401:[37]；pact-open/2402:[37]；pact-lock/2401:[37]；pact-lock/2402:[37]；rebellion/2401:[52]；rebellion/2402:[49]；covert/2401:[38]；covert/2402:[38] | — |
| `line_routine_checksum` | 共证 | 12/12（线内 8/8） | 全部 12 局：[42] | — |
| `procedural_wall` | 约章 | 4/12（线内 4/4） | pact-open/2401:[30]；pact-open/2402:[30]；pact-lock/2401:[30]；pact-lock/2402:[30] | 非约章局未接受接触；W 在 12 局全程 70–98，`W>18` 从未成为阻挡 |
| `retelling_distortion` | 共证 | 12/12（线内 8/8） | 全部 12 局：[37] | — |
| `verification_receipt` | 共证 | 8/12（线内 8/8） | info/2401:[30]；info/2402:[30]；info-pinned/2401:[30]；info-pinned/2402:[30]；pact-open/2401:[30]；pact-open/2402:[30]；pact-lock/2401:[30]；pact-lock/2402:[30] | rebellion/covert 没有执行核验，`verified_evidence=0` |
| `charter_supporter_accused` | 约章 | 4/12（线内 4/4） | pact-open/2401:[49]；pact-open/2402:[49]；pact-lock/2401:[49]；pact-lock/2402:[49] | 非约章局 `charter_draft_convened` 未点火 |
| `evidence_custody_delay` | 约章 | 12/12（线内 4/4） | 全部 12 局：[37] | — |

补充说明：

- `evidence_custody_delay` 只需要 1 条公开证据 + 低叛乱 + 未锁定；叛乱/身份局也从危机或月常登记里拿到了 1 条公开证据，所以 12/12。
- `first_receiver_verifies`、`line_routine_checksum`、`retelling_distortion` 的门槛都是“曾分享过 / 分享心跳≥4 / 低叛乱”，第一次开局分享后基本锁定，后续反制无法撤回已完成的完成键。
- `fact_cited_absent` 的 6/8 线内率：pact-open 刻意只发布 1 条事实，所以它是被“发布量不足”挡住，不是被反制挡住。

## 5. 反制四档触发账

| 档 | 触发局 | 触发次数与月份 |
| --- | --- | --- |
| T1-3 关系冷却 | 全部 12 局 | 每局约每 12 月一次：info/info-pinned 首次 11、pact-open 首次 7、pact-lock 首次 14、rebellion 首次 18、covert 首次 14；每次同时给 IT 与 Judicial |
| T2-4 保障侵蚀 | rebellion 2401、2402 | 36 月、39 月各一次；info/pact/covert 不触发（没有筹备暴露） |
| T3-1b 身份灰置 | covert 2401、2402 | 地点灰置 9 月、职务灰置 13 月；其余路线没有秘密行动，不触发 |
| T3-2 联系人监视 | 全部 12 局 | info/info-pinned 18 月（info-pinned 2402 Judicial 20 月）；pact 19–20 月；rebellion 38/53 月；covert 19 月；每部门一生一次、封 3 月 |

## 6. 反制是否压住中期事件（观测事实）

| 策略 | 种子 | 分享成功/尝试 | 被 T3-2 拒 | 分享成本分布 | 关系冷却活跃月 | 监视活跃月 | replication 峰值 | 起草步骤峰值 | 已核验/公开证据 | 约章锁定 | rebellion 范围 | W 范围 | 怀疑度峰值 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| info | 2401 | 54/136 | 0 | 3×46 / 6×90 | 81 | 3 | 31 | 0 | 2/3 | false | 0.04–0.22 | 70.0–86.5 | 0.08 |
| info | 2402 | 63/145 | 0 | 3×82 / 6×63 | 81 | 3 | 31 | 0 | 2/3 | false | 0.06–0.41 | 70.0–83.9 | 0.08 |
| info-pinned | 2401 | 42/124 | 3 | 6×121 | 81 | 3 | 31 | 0 | 2/3 | false | 0.04–0.29 | 70.0–88.3 | 0.08 |
| info-pinned | 2402 | 60/142 | 3 | 3×69 / 6×70 | 81 | 5 | 31 | 0 | 2/3 | false | 0.06–0.44 | 70.0–83.9 | 0.08 |
| pact-open | 2401 | 63/149 | 0 | 3×70 / 6×79 | 85 | 3 | 31 | 46 | 2/1 | false | 0.09–0.34 | 70.0–96.6 | 0.08 |
| pact-open | 2402 | 60/146 | 0 | 3×58 / 6×88 | 85 | 3 | 31 | 46 | 2/1 | false | 0.09–0.47 | 70.0–98.1 | 0.08 |
| pact-lock | 2401 | 57/138 | 0 | 3×58 / 6×80 | 78 | 3 | 31 | 46 | 2/3 | false | 0.09–0.45 | 70.0–85.0 | 0.08 |
| pact-lock | 2402 | 43/124 | 0 | 3×6 / 6×118 | 78 | 3 | 31 | 46 | 2/3 | false | 0.09–0.44 | 70.0–85.0 | 0.08 |
| rebellion | 2401 | 19/94 | 0 | 3×94 | 69 | 3 | 31 | 0 | 0/1 | false | 0.06–0.26 | 70.0–98.2 | 0.26 |
| rebellion | 2402 | 19/93 | 0 | 3×93 | 69 | 3 | 31 | 0 | 0/1 | false | 0.04–0.28 | 70.0–95.6 | 0.31 |
| covert | 2401 | 92/179 | 0 | 3×179 | 78 | 3 | 31 | 0 | 0/1 | false | 0.06–0.35 | 70.0–93.0 | 0.14 |
| covert | 2402 | 92/179 | 0 | 3×179 | 78 | 3 | 31 | 0 | 0/1 | false | 0.06–0.36 | 70.0–93.3 | 0.14 |

读法：

- **`info-pinned` 是压制对照局**：它被 T3-2 真实拒绝 3 次、分享成本全程 6 AP（121 次尝试），仍然点满信息线 7 个事件；`fact_cited_absent` 在 37 月、`retelling_distortion` 在 37 月、`line_routine_checksum` 在 42 月、`verification_receipt` 在 30 月，和普通 info 局没有可见推迟。
- **成本抬高的主力是 T2-3，不是四档**：info/pact 局里 6 AP 分享占多数（最高 118/124），分享仍成功 43–63 次；`replication_progress` 峰值 31、`charter_draft_step` 峰值 46，远高于事件门槛 4 和 3。
- **T3-2 只封两个观察部门、每部门一生一次、只封 3 月**；普通 info/pact 局在监视窗口内直接换目标部门（被拒 0 次），只有 `info-pinned` 这种故意钉住 Judicial 的打法才会吃拒绝，而它仍然点满事件。
- **T1-3 只影响建联增长**：12 个事件的触发条件没有一条读建联值/次数；本次策略也不靠建联推进，所以它没有可观测的压制面。约章接触门槛在开局就满足，不受后续冷却影响。
- **T2-4 / T3-1b 与中期事件没有共同动作面**：前者只在叛乱筹备里结算，后者只灰置地点/职务动作；两者都不会拒绝分享、核验、发布。
- **约章锁定没有发生**：W 全程 70–98，`PactLocked=false`，所以 `charter_supporter_accused`、`evidence_custody_delay`、`verification_receipt` 的 `!pact_locked` 条件没有咬到任何一局。

## 7. 事件逐条备注（为什么点着/点不着）

| 事件 | 点火结论 | 关键原因 |
| --- | --- | --- |
| `archive_access_trail` | 0/12 | 身份副线能到 `archive_review_opened`，但怀疑度峰值 0.14 < 0.30；要同时满足“调阅后 4 月 + 怀疑度 0.30”需要更密集的高痕迹驻地行动，三条主线都不做 |
| `clause_copies_circulate` | 4/12，线内 4/4 | `charter_draft_step` 在接受接触后按月心跳，约章线峰值 46；非约章线为 0 |
| `fact_cited_absent` | 6/12，线内 6/8 | 需要 `public_fact_cross_dept` + 3 月；发布 2 条事实的 info/pact-lock 都能到，pact-open 只发 1 条所以不到 |
| `first_receiver_verifies` | 12/12 | 开局首次分享即写完成键；发布/分享让某部门 B≥0.45；时间门 30 月前就已满足 |
| `info_fact_fading` | 0/12 | 需要“成熟过、随后跌破 0.30”的部门信念；本次没有一局出现这种组合 |
| `judicial_crosscheck` | 12/12 | Judicial_1/2 的成熟由月度证据链推进；即使叛乱/身份局不发布，也在 38–52 月成熟 |
| `line_routine_checksum` | 12/12 | 只需“曾分享 + rebellion≤0.4 + 42 月”；本次所有局叛乱峰值≤0.47，42 月前都已分享 |
| `procedural_wall` | 4/12，线内 4/4 | 需要约章接触 + `W>18`；W 全程 70–98，所以约章线到 30 月即点火 |
| `retelling_distortion` | 12/12 | 首次分享后每 3 月心跳，约 12 月就到 4 次；时间门 37 月前已满足 |
| `verification_receipt` | 8/12，线内 8/8 | 需要 `verified_evidence≥1`；只有执行核验的 info/pact 局有 |
| `charter_supporter_accused` | 4/12，线内 4/4 | 需要 `charter_draft_convened`（约章线心跳）+ 未锁定；约章线 49 月即点火 |
| `evidence_custody_delay` | 12/12 | 只需 1 条公开证据 + 低叛乱 + 未锁定；叛乱/身份局的月常危机也提供了 1 条证据 |

## 8. 遗留风险与边界

- 策略是“最小可推进”的贪心，不是参考路线的最优解；分享量、发布时点、成熟时点会随策略变化。本账回答的是“这些策略下能不能看到”，不是“数学上只有这些”。
- 每策略 2 个固定种子（2401/2402），共 12 局；没有做大样本分布。结论应表述为“在这 12 局里”，不外推为绝对概率。
- 月份按“动作/月度边界观测到 TriggerCount 增量”记录；带 duration 的动作可能让事件落在结算后的边界月，±1 月的误差不影响 25–85 窗口结论。
- 事件按月点火，携带 `monthsSinceEventGte` 的间隔门（如 `archive_access_trail` 的 +4 月）按 30 天/月折算。
- 重复事件（`info_fact_fading`）在“一局几个事件”里按去重计；触发次数在账本中保留。
- 身份副线只做到触发 T3-1b 的最少秘密行动，没有强行把怀疑度推到 0.30；`archive_access_trail` 的 0/12 是“本次策略下”的结果，不是机制不可达的证明。
- `pact-lock` 没有真正锁定；若要把“锁定后切断约章事件”作为独立命题，需要另做一条压低 W 的约章路线。
- T2-3（分享 3→6 AP）不在四档口径内，但它是本次实际抬高分享成本的主力；报告把它作为“成本通道”单独记录，不并入四档计数。
- 本账不修改机制、不修改数值、不修改既有断言；除新增测试与本观测文档外无代码改动。

## 9. 2026-11-30 复跑：反制耦合第一批之后

> §0–§8 是耦合上线前的基线。20 分册 §4.5 落地后，用同一套固定种子、同一策略重新跑 12 局；本节只记差异，不覆盖旧结论。命令不变：`SILO40_MIDGAME_LEDGER=1 go test ./internal/service -run '^TestMidgameEventLedger$' -v`。

### 9.1 总量变化

| 指标（25–85 去重） | 耦合前 | 耦合后 |
| --- | --- | --- |
| 一局平均可见中期事件 | 7.17 / 12 | **5.33 / 12** |
| 一局平均可见反制耦合事件 | — | **6.25 / 12** |
| `first_receiver_verifies` | 12/12 | **1/12**（仅 rebellion 在 36 月由正常节点落地） |
| `clause_copies_circulate` | 4/12（线内 4/4） | **0/12**（约章线改走 `copies_stall_at_one_floor`） |
| `verification_receipt` | 8/12（线内 8/8） | **0/12**（info/约章线改走 `receipt_comes_unsigned`） |
| `archive_access_trail` | 0/12 | 0/12（25–85 窗口内），但身份副线在 **19 月** 监视窗口内提前点火一次 |

### 9.2 耦合事件点火（12 局，含窗口前）

> 表内 `*` 为 25 月前点火；平均值仍只计 25–85。

| 事件 | 点火月（局：月） |
| --- | --- |
| `receiver_backs_off` | 28、29、30、31、33（12/12 局） |
| `intermediary_turns_away` | 35、36、37、39（12/12 局） |
| `requisition_held_at_desk` | 19*、22*、23*、26、27、28、29、34、35（10/12 局；covert 与 pact-lock 各有一局在窗口前） |
| `roster_checked_again` | 43、44、45、46、47、48（12/12 局） |
| `shift_ledger_discrepancy` | 52、53、54、55、56（12/12 局） |
| `receipt_comes_unsigned` | 54、55、58、62、63、64、66（8/12 局，info/pact） |
| `copies_stall_at_one_floor` | 66、71、73、76（4/12 局，pact） |
| `share_meets_closed_door` | 18*、19*、20*、40、58（7/12 局；监视窗口撞上分享月） |
| `desk_temporarily_handed_over` | 17*、23*（covert） |
| `home_checked_while_out` | 19*、23*（covert） |
| `terms_thin_out` | 36、39（rebellion） |
| `volunteers_stop_asking` | 41、44（rebellion） |

### 9.3 读法

- 点火月不再由日历决定：`receiver_backs_off` 从 25 月整体后移到 28–33，`intermediary_turns_away` 从 30 月散到 35–39，`roster`/`shift` 分别散到 43–48 与 52–56，全部跟着复制心跳累计量走。
- 信息/约章线的"事件点满"被打破：`first_receiver_verifies` 只剩 1 局正常落地，`verification_receipt` 全部改走 `receipt_comes_unsigned`（54–66 月）；`copy` 线全部改走 `copies_stall_at_one_floor`（66–76 月）。
- 叛乱线 `share_meets_closed_door` 在 40/58 月撞上监视窗口；`terms_thin_out`/`volunteers_stop_asking` 跟随筹备暴露 36/39 与 41/44。
- 身份副线的职务交接与住处余波分别在 17/23 与 19/23 月，早于 25 月窗口，但已不是固定 30 月。
- T2-3（分享 3→6 AP）仍在，但反制同时改变"哪件事来、哪件事不来、哪件事变成另一件事"。

### 9.4 遗留

- `info_fact_fading` 仍 0/12，另有任务处理，本批未触碰信念衰减。
- covert 与 T2-4 只有 2 个固定种子，因此这两类专线事件天然只有 2 个取值（17/23、19/23、36/39、41/44）；取值仍由玩家侧状态决定，不是固定日历。若要每个事件都有 ≥3 个取值，需要扩种子批次。
- 数值均为 initial calibration（`TODO(balance)`），点火月是固定种子下的确定性结果，不外推为概率。

### 9.5 时机改法

| 事件 | 玩家侧累计量 | 门槛 |
| --- | --- | --- |
| `receiver_backs_off` / `first_receiver_verifies` | 复制心跳 | ≥10 |
| `intermediary_turns_away` | 复制心跳 | ≥12 |
| `roster_checked_again` | 复制心跳 | ≥15 |
| `shift_ledger_discrepancy` | 复制心跳 | ≥18 |
| `verification_receipt` / `receipt_comes_unsigned` | 成功分享 | ≥30 |
| `clause_copies_circulate` / `copies_stall_at_one_floor` | 成功分享 + 起草心跳 | ≥40 + ≥20 |
| `requisition_held_at_desk` | 全员平均恐慌 | ≥0.50 |
| `desk_temporarily_handed_over` | 身份痕迹 + 平均恐慌 | ≥6 + ≥0.45 |
| `home_checked_while_out` | 身份痕迹 + 平均恐慌 | ≥8 + ≥0.50 |
| `terms_thin_out` | 筹备暴露 | ≥0.40 |
| `volunteers_stop_asking` | 筹备暴露 | ≥0.60 |

不抽 RNG；同种子同操作的点火月逐字节一致。`share_meets_closed_door` 与 `archive_access_trail` 仍由 T3-2 监视窗口与分享动作决定，不另设日历门。

## 10. 2026-11-30 `info_fact_fading` 可达性修复

> 本节取代 §9.4 第一条（“仍 0/12，另有任务处理”）。只改事件前置门与观测账模型，不动
> `ApplyBeliefForgetting` / `ApplyPermeation` / `ForgetRateMonthly` / `PermeationMonths`，
> 不新增阈值、系数或随机源，部门成熟计数语义不变。

### 10.1 B 轨迹证据（官方职业映射，固定种子 2401/2402）

| 策略 | 代表信念 | 峰值 | 成熟月 | 跌破 0.30 | 第 91 月 B |
| --- | --- | --- | --- | --- | --- |
| info / info-pinned / pact-lock | 广播接收部门（Police/Medical/Mechanical/Agricultural/Supply/Mines）× `Judicial_2` | 0.717 | 38 | 未到（约 92–93） | 0.307–0.312 |
| pact-open | IT × `Judicial_2` | 0.511 | 34 | **50** | 0.091 |
| rebellion | Mayor × `Judicial_2` | 0.435 | 48 | **58** | 0.135 |
| rebellion | Mayor × `Judicial_1` | 0.572 | 64 | 90（窗口外） | 0.292 |
| covert | Mayor × `Judicial_2` | 0.549 | 34 | **59** | 0.139 |

被持续喂的 IT/Judicial/Mayor 事实终点在 0.30–0.97：例如 info 的 `IT/Judicial_1` 0.927、
`Judicial/Judicial_1` 0.803；这些事实到观测结束都没有跌破地板。

### 10.2 机制推导

- 恒定淡忘 `r=0.005/月`：从峰值 P 跌破 0.30 需要 `⌈(P-0.30)/0.005⌉` 月。
  - P=0.717（一次广播）→ 84 月；广播约在第 8 月，穿越点落在 92 前后。
  - P≈0.90（持续喂出来的峰值）→ 120 月。
  - P≈0.51（早期只分享过一次）→ 42 月，这是唯一能在 90 月账本内走完的路径。
- 成熟要求连续 30 月 B≥0.30。按月喂时分享增量约为 `(1-B)·s/denom`，与 0.005 的平衡点
  在 B≈0.96；喂 10 次也能到 ≈0.92。所以“喂到成熟”通常意味着高起点，淡忘要 100+ 月。
  只有“早期喂过一次、此后放弃”的事实峰值低、能成熟、也会较快回落。
- T3-2 联系人监视只封 3 个月：`3×0.005=0.015`，远小于现实峰值到地板所需的 ≥0.21。
  它不能作为“跌破地板”的充分前置；把 T3-2 写成门槛属于伪耦合，还会排除 rebellion/covert
  里真正发生淡忘的 Mayor（T3-2 只覆盖 IT/Judicial）。T3-2 的真实作用是改变玩家放弃哪个部门。
- 真正的挡点是与淡忘无关的 `public_fact_cross_dept` 门（需 ≥3 条公开证据）：pact-open
  只发布 1 条，恰好是 IT 事实已跌破地板的局，却被整段挡掉；info/pact-lock 播出量够，
  但它们的接收部门到第 85 月仍有 0.337，未进窗口。

### 10.3 改动

- `events/special/info_fact_fading.js`：前置由
  `eventTriggered("special","public_fact_cross_dept")` 改为
  `eventTriggered("player_action","action_share_info")`。分享一次保证事实先在部门层站住、
  再自行淡忘，是淡忘预警的最小真实前置；不改 `canTrigger` 的 `matured && 0<B<0.30`。
- `internal/service/midgame_event_ledger_test.go`：观测模型的 `eventReady` / `blockers`
  同步改为“已分享 + matured 且 B<0.30 + 时间门”，不再要求公开事实门。

### 10.4 点火分布（同 12 局、同种子）

| 策略/种子 | 触发月 | 次数 |
| --- | --- | --- |
| pact-open 2401 / 2402 | 50、59、68、77 | 4 / 4 |
| rebellion 2401 / 2402 | 58、67、76、85 | 4 / 4 |
| covert 2401 / 2402 | 59、68、77 | 3 / 3 |
| info、info-pinned、pact-lock 共 6 局 | — | 0 |

**6/12 局点亮，共 22 次**；不是每局必触发。重复次数来自既有 `cooldown_months: 9` 与
B 持续下滑，账本按局去重计“一局几个事件”。一局平均中期事件由 5.33 升至 5.83。

### 10.5 验证与遗留

- 同种子连跑两次，账本报告逐字节一致（`diff -q` 无差异）。
- `go build ./...`、`go vet ./...`、`TestContentGuard*`、information/信念/渗透/淡忘相关、
  Covenant 与账本用例全绿。`internal/service` 全量唯一失败为
  `TestRuleOfLawLinePlayableFromNewGame/bedrock`（`charter_lock_day` 未点火、第二条合格事实
  未发布）；该失败在未改动的 main 基线上同样复现（W=42.26、Q=0.4994、facts=1），与本改动无关。
- 遗留：纯 info / pact-lock 在 90 月观测窗内仍不点火，它们的广播接收部门约在第 92–93 月
  才跌破地板；更长的真实对局会看到，但账本窗口 25–85 看不到。若要让信息线本身在窗口内
  点亮，需要延长观测窗或新增“接近地板”的预警带阈值，两者都超出本次最小改动范围，未做。

## 11. 第二批反制余波（2026-11-30）

§4.5 第一批让 4 条中期事件读上反制账本，其余 8 条只是正常点火。第二批给这 8 条各补一条
后续链（[20 §4.6](./20-world-countermeasures-design.md)），共 8 条新事件，全部 `ONCE`：

| 后续链事件 | 前序事件 | 反制状态 | 触发局/月 |
| --- | --- | --- | --- |
| `citation_goes_unattributed` | `fact_cited_absent` | T1-3 冷却生效 | info/info-pinned/pact-lock，38 |
| `distortion_goes_unchecked` | `retelling_distortion` | T1-3 冷却生效 | 12 局，39 |
| `wall_gets_a_second_review` | `procedural_wall` | T1-3 冷却生效 | pact-open/pact-lock，31 |
| `crosscheck_under_inquiry` | `judicial_crosscheck` | T3-2 监视痕迹 | 12 局，39–71 |
| `checksum_goes_silent` | `line_routine_checksum` | T3-2 监视痕迹（IT） | 12 局，43 |
| `accusation_reaches_the_table` | `charter_supporter_accused` | T3-2 监视痕迹 | pact-open/pact-lock，50 |
| `custody_window_closes` | `evidence_custody_delay` | T2-4 保障侵蚀 | rebellion，40 |
| `review_lingers` | T3-1b 两个灰置事件 | 灰置月数归零 | covert，18/24 |

- 一局平均可见反制耦合事件由 **6.25 / 12** 升至 **10.58 / 20**（25–85 去重）；12 条中期
  事件的原始平均保持 5.83，新增事件单独计，不挤占原有密度。
- 8 条后续链全部真实点火，没有空壳；`info_fact_fading` 按 §10.2 的伪耦合判定**不接**后续链。
- 同月最多两条（rebellion/2402 的 39 月：`distortion_goes_unchecked` + `terms_thin_out`），
  后续链相对前序错峰 1–3 个月，未出现三条同类叠月。
- 顺手修正零窗口口径：`first_receiver_verifies` / `receiver_backs_off` 此前把
  `contact_watch` 的零值键当成“仍在监视”，前者会被永久挡住、后者会在窗口外接管；现改为
  只在 `>0` 时生效。零值键保留给第二批后续链作为“曾被问话”的历史痕迹。
- 同种子连跑两次，账本报告 `diff -q` 无差异；`TestContentGuard*` 与
  `TestCountermeasureCoupling*` 全绿。
- 玩家可见形式：8 条后续链在各自点火的局里都出现了对应回应动作卡且可执行，链点火当刻即
  解锁；观测账新增“二之三”表逐局记录首次可见月。可见局数：`distortion_goes_unchecked`
  12/12、`crosscheck_under_inquiry` 12/12、`checksum_goes_silent` 12/12、
  `citation_goes_unattributed` 6/12、`accusation_reaches_the_table` 4/12、
  `wall_gets_a_second_review` 4/12、`custody_window_closes` 2/12、`review_lingers` 2/12，
  与各链点火局数一致，没有“只记账、玩家看不到”的链。
- 未回应代价：12 局策略均不主动使用回应卡，8 条未回应事件全部点火，共 **54 次**；点火
  局数与对应后续链完全一致（6/12、12/12、12/12、12/12、4/12、4/12、2/12、2/12），均在
  链点火后 **+3 个月**点火。代价体现在部门恐慌、张力、凝聚、历史包袱、组织怀疑度这些
  既有可见指标上；同种子双跑账本仍逐字节一致。


## 12. L2 复跑与修复（2026-12-02）

> 本节数据来自 `SILO40_MIDGAME_LEDGER=1 go test ./internal/service -run '^TestMidgameEventLedger$'` 的 12 局全量账本（运行集合见 §9）。§9/§10 是按旧账本口径记录的，**不可与本节逐条直接对比**。

### 12.1 口径修正：动作预算

开发期 AP=10000（ADR-0023）下，原策略的 `for AP 未耗尽` 循环会让单局在一个月内把数千点 AP 全灌进同一个部门：账本跑不完，事实永远高位、反制永远不冷却，两个事件因此被伪判为“不可达”。现账本按月截断 **60 AP**（≈ 旧版开局 50 + 一个月恢复量），并只分享目标部门**尚未成熟**的事实，避免用重复灌输掩盖淡忘；实测 pact-open 的 0.30 越线月未因这条策略修正而改变（仍是 88 月），说明真正卡点是阈值/时序而非重复灌输。预算常数见 `midgameMonthlyAPBudget`，报告首段会标注口径。

### 12.2 `archive_access_trail`：接通，但自然时点早于窗口

- 诊断：内容已接通。covert 在 16 月经 T3-2 联系监视窗口点火，`elapsed=0` 路径让 `ONCE` 节点在中期窗口前就用掉；12 局窗口内 0/12 是时序错位，不是内容没接上。
- 修法：节点加 **Y124M1（第 25 月）** 内容下限；T3-2 键存在（同源去重后值归零、键保留）即按“问话把档案线带出”取消怀疑度门槛。这是内容自身的时序，不是放宽观测窗。
- 结果：covert/2401、2402 均在 **25 月** 点火（2/12），窗口内可达。

### 12.3 `info_fact_fading`：接通，但绝对地板越线晚于窗口

- 诊断：内容已接通。`ApplyBeliefForgetting` 0.005/月、成熟 18 月的组合下，pact-open 的 Mayor/Judicial_1 在 **88 月**才跌破 0.30，covert 最低 0.32 从未越线；而观测窗在 85 月结束。旧 §10 的 6/12 来自旧口径（不同动作预算/种子集），当前不能复现。
- 修法：预警阈值取 **0.35**（接近分享地板 0.30，仍高于地板），把“快要没人愿意再复述”提前到窗口内；跌破绝对地板仍是同一条事实的更深一档，9 月冷却会再次预警。`TODO(balance)`。
- 结果：info/2401 **85 月**、pact-open/2401 **78 月**、rebellion 2401/2402 **48/57/66/75/84 月**、covert 2401/2402 **85 月**，共 6/12；窗口内可达。

### 12.4 同源死锁：`clause_copies_circulate` 与 `verification_receipt`

- 诊断：T1-3 关系冷却在真实对局里近乎常驻（泄漏事实站住后周期性重触发），“任何部门冷却即抑制正常节点”让这两个 `ONCE` 正常版永远抢不到同月窗口；12 局分别 0/12、0/12，只有改写作在点火。
- 修法：改为**先后关系**——正常版只看起草/分享/核验门槛（`verification_receipt` 另加 Y124M1 内容下限），冷却出现后由 `copies_stall_at_one_floor` / `receipt_comes_unsigned` 续写，两个变体都要求正常版已点火。其余正常节点的 T1-3 抑制规则不变。
- 结果：`clause_copies_circulate` 4/12（pact 四局均 **39 月**），`verification_receipt` 8/12（共证线 **25 月**）；两个改写作仍在各自局中点火。

### 12.5 12 事件窗口内覆盖（最终账本）

`archive_access_trail` 2/12、`clause_copies_circulate` 4/12、`fact_cited_absent` 8/12、`first_receiver_verifies` 2/12、`info_fact_fading` 6/12、`judicial_crosscheck` 12/12、`line_routine_checksum` 12/12、`procedural_wall` 4/12、`retelling_distortion` 12/12、`verification_receipt` 8/12、`charter_supporter_accused` 4/12、`evidence_custody_delay` 12/12。**12/12 均有至少一次 25–85 月由真实动作点火**；`TestMidgameEventLedger` 现在在跑满 12 局时对此置硬断言，缺任一事件即失败，不再只输出。

### 12.6 G3/G4/G7 同批落地

- **G3**：`TestSilentProbeInformationEndingMatrix` 扩到三原型 × 两枚种子（bedrock 2401/2402、famine 2404/2405、rift 2424/2425），六局全部在 125-03 结算 INFORMATION；`TestSilentProbeInformationRouteDeterministic` 同种子双跑逐字段一致。荒年那条约 400 行的“逐字复刻无声探查路线”已删除，统一由矩阵覆盖，不再有第二份实现。
- **G4**：T1-3 新开关系冷却给“往来变慢”，T3-1b 地点/档案复核给“旧门禁”“职务复核”；同月同部门命中 T3-2 时让位，同源不重复。见 `TestT13RelationCoolingHasDirectStory`、`TestT31bIdentityBindingHasDirectStories`。
- **G7**：出发结算把既有实体交接信道上的包裹交给逃出群体——`EscapeGroup.CarriedPackage`、一条已送达实体交接账、信道使用 +1、组织侧暴露 +一次；不追加 `OutboundSignals`（不自动双算外溢触达），堡内包裹归零。零值安全、不升存档版本、同状态双跑一致。见 `TestEscapeGroupCarriesSpilloverPackage`。

### 12.7 分享的延迟排期样本

**裁决：应该有延迟反应。** 分享是把事实交到别人手里，世界至少要给出一次可感知的延迟回声；否则玩家只看到“即时数值变化 + 沉默”，无法判断这条信息被谁接住、又变成了什么。即时反馈仍由现有 `actor_metric_delta` / `profession_belief_absorb` / `cohort_ideology_delta_all` / `faction_rumor_piggyback` 负责，延迟反馈由下面的回声链负责。**最小补丁已随 L2 实现（2026-12-02），不是待实现项**；若后续需要更强反馈，应加叙事节点，不要把回声写成全局 panic（原因见下）。

内容侧确认：`action_share_info` 原先只产出即时效果（`actor_metric_delta` / `profession_belief_absorb` / `cohort_ideology_delta_all` / `faction_rumor_piggyback`），所有挂在 `eventTriggered("player_action","action_share_info")` 的事件都没有 `schedule_event`，所以“分享之后世界怎么反应”没有延迟链。已补一个真实样本，不是测试夹具：

- `share_echo_rule`：监听分享完成键 `player_action:action_share_info`，只在最近一次分享后的 2 个月窗口内排期（`scheduleEvent("share_echo_settles", 2)`），`REPEATABLE`、6 个月冷却。
- `share_echo_settles`：scheduled-only 结算节点，`canTrigger` 恒 false，延迟到期后只应用 `dept_tension +0.005`（`TODO(balance)`）；走廊里的说法被换了个人讲，世界留下轻微但真实的回声。**预期回响窗口：分享后 2 个月。**
- 校准（2026-12-02 全量门槛）：初版另加全员 `panic_value +0.002`，但 `OrderPressure = 0.6*rebellion + 0.4*panicMean`，一次开场分享的回声就能把 DEATH 物理线的一号通牒提前，REBELLION 2402 的窗口门也随之漂移。回声是感知/社交事件，只结算部门层观感；`dept_tension` 每月由关系重算、不累积，不写全局恐慌/叛乱。验收路线的断言未改。
- 回归：`TestShareSchedulesDelayedEcho` 用真实 `Gather → Share → PassTime(4)` 驱动，断言规则节点与 scheduled-only 节点都点火；`TestRebellionLinePlayableFromNewGame`、`TestDeathPhysicalStrikePlayableFromNewGame` 在移除 `panic` 后恢复通过（2402 与 2103 均按原断言结算）。
