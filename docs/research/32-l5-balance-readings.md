# L5 平衡实测读数（怀疑税根因修复 + G4 反制 TODO(balance)）

> 日期：2026-12-02
> 性质：**只读测量记录，不包含任何代码/数值改动**；只为已标 `TODO(balance)` 的常量登记实测区间与复现命令。
> 范围：① 怀疑度「永久税」根因修复（提交 `9f6616b`）后克制线的怀疑度走势；② 20 分册第 5 批世界反制（G4）在默认线上的首触发月、窗口长度与 AP 摩擦。
> 关联：[20-world-countermeasures-design.md](./20-world-countermeasures-design.md)、[12-ending-system-design.md](./12-ending-system-design.md)、SPEC `docs/spec/unattended-6lanes.md` §L5。

## 0. 口径与红线遵守

- 所有读数来自 `GOGC=50 GOMEMLIMIT=4GiB`、`-p 1`、单包 `-run` 收窄的探针；**未跑** `verify-all.sh` / `go test ./...` / 不带 `-run` 的整包（L4 独占整仓 verify）。
- **未改任何平衡常数**：AP、W 门、渗透窗口、E 上限、追缉速率、怀疑阈值均未动。衰减机制的新常量（12/24/0.45）是结构修复引入的 sim 起点，仍标 `TODO(balance)`，本笔记只登记读数不调参。
- **未抬怀疑阈值、未加玩家「降低怀疑度」动作、未 t.Skip / 删断言 / 放宽断言**。
- **开发期 AP=10000**（[ADR-0023](../../knowledge/adr/0023-dev-stage-mechanics-must-not-block-content.md)）：AP 相关读数**不是平衡结论**，仅反映脚手架下的行为；真实 AP 经济落地后需重测。
- 同种子双跑逐字节一致：`SILO40_DETERMINISM=1 go test ./internal/service -run TestDeterminismNewMonthlyBranches -count=1` PASS（退出码 0，85.4s）。

---

## 1. 怀疑税根因修复 · 克制线读数

### 1.1 根因与修复（提交 `9f6616b`）

- 根因：首次分享后 `PublicEvidence` 永久保留 → `playerThreatVisible` 永真 → IT `counter_investigate_player` 无冷却每月固定 `+0.08`，怀疑度单向爬升到封顶 → 《除名》(AGENT_COMPROMISED)。
- 修复（结构，非调参）：引入「IT 注意力」——公开事实仍永久在案，但 IT 当前在意程度只由最近一次玩家公开活动决定；静默越久反调查边际收益越低（12 月满值 → 24 月线性衰减到 0.45 残余），再次公开活动刷新回满值；`counter_investigate_player` 改为 `+0.08 × 注意力系数`。
- 回归测试：`internal/engine/it_authority_attention_test.go`（各档因子、旧档兼容、活动刷新、环境证据不刷新、反调查收益随陈旧度衰减）。

### 1.2 克制线 9 种子实测（旧基 `d869b36`，已被 §1.2b 新基复测取代）

命令（探针 gated，不进默认回归）：

```
GOGC=50 GOMEMLIMIT=4GiB SILO40_SUSPICION_PROBE=1 \
  go test ./internal/service -run TestProbeRestrainedSeeds -count=1 -timeout 15m -v
# 退出码 0，222.7s
```

环境：`SILO40_ESCAPE_RESTRAINED=1 SILO40_ESCAPE_NO_INCITE=1`（克制线：仅首探 + 1 次 Mayor 分享 + 必要低阈值维生，不煽动、不反制分享、不堆砌高频动作）。种子：2403, 2405, 2413, 2415, 2417, 2419, 2421, 2429, 2430。

| seed | 结局 | 结算月 | 怀疑峰值 | 首跨 0.70 | 首跨 0.85 | 首跨 0.95 |
| --- | --- | --- | --- | --- | --- | --- |
| 2403 | AGENT_COMPROMISED | 88 | 1.008 | 52 | 70 | 82 |
| 2405 | EXCLUSIONIST | 97 | 0.926 | 72 | 91 | — |
| 2413 | EXCLUSIONIST | 96 | 0.949 | 65 | 83 | — |
| 2415 | EXCLUSIONIST | 97 | 0.950 | 62 | 80 | 93 |
| 2417 | AGENT_COMPROMISED | 88 | 1.030 | 46 | 69 | 81 |
| 2419 | EXCLUSIONIST | 97 | 0.949 | 65 | 83 | — |
| 2421 | EXCLUSIONIST | 96 | 0.875 | 73 | 92 | — |
| 2429 | EXCLUSIONIST | 96 | 0.981 | 61 | 79 | 91 |
| 2430 | EXCLUSIONIST | 96 | 0.935 | 70 | 88 | — |

汇总（9 种子小样本，非 58 局验收）：

- 《除名》(AGENT_COMPROMISED)：**2/9 = 22.2%**，结算月均 88。
- 怀疑峰值区间 **0.875 – 1.030**；9/9 跨 0.70，7/9 跨 0.85，4/9 跨 0.95。
- 衰减机制生效：首次分享后注意力在 12 月内维持满值，12–24 月衰减，24 月后残余 0.45；但**残余 0.45 仍让怀疑度在长局里爬到 ~0.95**——永久税被减弱但未消除。

### 1.2b 新基 58 局复测（`877db83`，重复反调查边际递减 K=50）

> §1.2 的 9 种子表是旧基 `d869b36` 读数。Y130 锚点移除后，克制局会跑到 88–845 月甚至 1200 月未结算，旧表不再适用。以下为 2026-12-02 新基复测。

- 口径：`SILO40_ESCAPE_RESTRAINED=1 SILO40_ESCAPE_NO_INCITE=1`，58 局（29 种子 × full/sparse；克制臂不读筹备等级，两档逐局相同）。
- 机制：注意力衰减 12/24/0.45 + 同一目标第 n 次反调查乘 `K/(K+n-1)`（K=50，`TODO(balance)`），n=1 仍为全额 0.08。
- 结局：**4/58 AGENT_COMPROMISED**（seed 2403、2417，196/268 月，峰值 1.001/1.006），4 局 FRACTURE，**50 局 1200 月仍未结算**。
- 峰值：中位 0.19，max 1.006；cross_70 n=18（中位 281.5 月）、cross_85 n=16（中位 204）、cross_95 n=10（中位 223.5）。
- 常数标定（同一 9 种子探针）：K=10 → 0/9 被收；K=40 → 0/3 抽样；K=70 → 9/9（136–295 月）；K=50 → 4/58。2403/2417 擦线，需裕度时优先评估「新证据重置重复计数」。
- 鲁莽线（`SILO40_ESCAPE_LOUD`）47/58 实测：44 AGENT_COMPROMISED、3 未结算（2401 full+sparse、2414 sparse 峰值 0.853/0.661）；0.45 构建时为 58/58，属新的待裁决缺口。
- 「1200 月未结算」是结构性无终点（维生维持能源、rebellion 归零，断层两分支都不成立；`victory_check` 其余终局都需主动行为），诊断与非日历终局建议见 worktree `L5-STATUS.md` §3。

### 1.3 遗留与下一步（不擅自改数值）

- 9 种子样本下克制线《除名》22.2%，名义低于 SPEC 记录的现状 18/58 = 31%，但**样本太小**，且缺乏同种子修复前基线对照（克制线测量臂是本次新增），不能据此宣告达标。
- 残余系数 0.45 是否需要下调、衰减窗口 12/24 是否需要拉长，属于**平衡常数裁决**，本路不动；需所有者书面裁决后再调，并以 58 局验收复测。
- 鲁莽线（`SILO40_ESCAPE_LOUD`）尚未跑数——需证明注意力衰减不会让「到处散播」免于被收（SPEC §L5 完成判据 1 的反向约束）。

---

## 2. G4 反制 TODO(balance) · 实测区间

> 任务原指 `internal/service/countermeasures.go`，但该文件是服务层月度回合壳（76 行，无 TODO）。G4 反制的 `TODO(balance)` 常量实际在 [internal/engine/countermeasures.go](../../internal/engine/countermeasures.go)（T1-3/T2-4/T3-1b/T3-2）与 [internal/service/game_service.go](../../internal/service/game_service.go) L2933–L3014（T1-2/T2-3 流通摩擦）。本节登记这一批的实测读数，**不改数值**。

### 2.1 方法

```
GOGC=50 GOMEMLIMIT=4GiB SILO40_SUSPICION_PROBE=1 \
  go test ./internal/service -run TestProbeCountermeasureReadings -count=1 -timeout 15m -v
# 退出码 0，73.7s
```

默认线（`upkeep=true`，反制激活；非克制、非鲁莽），种子：2403, 2405, 2413, 2415, 2417。逐月读 `silo.Countermeasure`，记录每档首次触发月与摩擦活跃月数。

### 2.2 逐档读数

| 反制 | TODO(balance) 常量（位置） | 首触发月（5 种子） | 窗口/持续 | 5 种子触发率 | 备注 |
| --- | --- | --- | --- | --- | --- |
| **T3-1b** 身份线灰置 | `counterIdentityLockMonths=1`（engine/countermeasures.go:27） | **第 13 月，5/5** | 每次 1 月；实测摩擦合计 4 月/局 | 5/5 | 由内容事件 `special:identity_query_local` / `archive_review_opened` 点火，时点固定（确定性）。地点/职务类动作各灰置 1 月，可恢复。 |
| **T2-4** 保障可信度侵蚀 | `counterGuaranteeThreshold=0.40`、`counterGuaranteeDelta=-0.15`（engine/countermeasures.go:23-24） | **第 27 月，1/5**（seed 2417，结算同月） | 一次性，不重复 | 1/5 | 仅 `prep_exposure ≥ 0.40` 的最长局触发；短局（26–30 月结算）未到门槛。 |
| **T1-3** 关系冷却 | `counterRelationThreshold=0.45`、`counterRelationMonths=12`（engine/countermeasures.go:19-20） | **未触发，0/5** | 12 月（常量，未观测到活跃） | 0/5 | 默认线部门泄漏信念 `B` 从未达到 0.45；该档在默认玩法下休眠。 |
| **T3-2** 联系人监视 | `counterContactThreshold=0.60`、`counterContactMonths=3`、`+0.03` 怀疑（engine/countermeasures.go:31-34） | **未触发，0/5** | 3 月（常量，未观测到活跃）；激活时 Share/Build 对该部门不可用 | 0/5 | 默认线部门泄漏信念从未达到 0.60；该档在默认玩法下休眠。 |
| **T1-2 / T2-3** 流通摩擦（AP） | `alertFrictionThreshold=0.30`、`alertLockdownThreshold=0.50`（game_service.go:2936-2941） | 未单独埋点 | 戒备月度冷却回落，自动解除 | — | 见 §2.3 AP 摩擦口径。 |

### 2.3 AP 摩擦口径（重要 caveat）

- 实测 `maxAP = 10000`（开发期脚手架，**非平衡值**），`finalAP ≈ 9977–10000`：默认整局仅消耗约 **20–23 AP**。
- 结论：在开发期 AP=10000 下，T1-2/T2-3 的 AP 上浮（Share 3→6、Build 4→5）以及 T3-2 的接触灰置**都不构成经济约束**——AP 远未耗尽。AP 摩擦的真实严重程度**无法在当前脚手架下测量**，必须等真实 AP 经济落地（ADR-0023 回收）后重测。
- 因此本批登记的「AP 摩擦」读数为：**当前不可测（开发期 AP 掩盖）**，而非数值区间。

### 2.4 读数指向的平衡问题（只登记，不改数值）

1. **T1-3 / T3-2 阈值可能偏高**：默认线 5/5 从未让部门泄漏信念到 0.45/0.60，两档反制形同虚设。要么默认线分享强度不足（内容/策略问题），要么阈值需下调——属平衡裁决，本路不动。
2. **T2-4 触发过晚**：仅在最长局末尾触发一次，对进程几乎无影响。
3. **T3-1b 是唯一稳定生效的反制**，且时点固定在第 13 月——它是当前 G4 批次里唯一对玩家有感知的摩擦来源。

---

## 3. 复现清单

| 目的 | 命令 | 退出码 | 耗时 |
| --- | --- | --- | --- |
| 怀疑/注意力核心回归（engine） | `GOGC=50 GOMEMLIMIT=4GiB go test ./internal/engine -run 'TestThreat\|TestCounterInvestigate\|TestMarkThreat\|TestRegisterPublic' -count=1 -v` | 0 | 0.02s |
| 委托窄测（service+engine） | `GOGC=50 GOMEMLIMIT=4GiB go test ./internal/engine ./internal/service -run 'TestSuspicion\|TestItAuthority\|TestAttention' -count=1 -p 1 -v` | 0 | 3.7s |
| 确定性 | `SILO40_DETERMINISM=1 GOGC=50 GOMEMLIMIT=4GiB go test ./internal/service -run TestDeterminismNewMonthlyBranches -count=1` | 0 | 85.4s |
| 克制线 9 种子 | `SILO40_SUSPICION_PROBE=1 ... -run TestProbeRestrainedSeeds` | 0 | 222.7s |
| 反制 5 种子 | `SILO40_SUSPICION_PROBE=1 ... -run TestProbeCountermeasureReadings` | 0 | 73.7s |

> 探针文件 `internal/service/suspicion_probe_test.go` 顶部标注「临时归因探针（不提交）」，全部 `t.Skip` 除非 `SILO40_SUSPICION_PROBE=1`，本路**未将其纳入提交**，保留为未跟踪调试工具。
