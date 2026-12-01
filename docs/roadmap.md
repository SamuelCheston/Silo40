# Silo40 路线图（2026-12-02 重建）

> **核对基线**：`5adf3f1`（detached HEAD，2026-12-02 00:13）。
> **当前 `origin/main`**：`44d6502`（比核对基线只多品牌资产 `81cb1fd` / `44d6502`，不改机制）。
> **旧 roadmap 停在** `4e353c6`（2026-11-29），到核对基线已 **207 个提交**。本文件按代码与实跑重写，不照抄旧清单。
> **操作细则**（文件归属、worktree、验收分级、回报格式、自动派工）见 [spec/unattended-6lanes.md](spec/unattended-6lanes.md)。本文件只回答"还欠什么、判据是什么、归哪一路"。

## 0 一句话状态

机制与内容主链已在 main，真正的欠账是两类：

1. **证据债**：A1 parity 仍只 dump 不比对；CI 仍看不见 A2–A9 与确定性回归；结局权重/可达性分布没有常驻读数。G1、G6。
2. **产品债**：前端仍是"月份按钮 + 报表"，交互范式研究与可点原型已就绪但未接入。G5 + 新 L3。

内容侧只剩 2 个中期事件结构性点不着、三原型独立性不足（G2/G3），以及外溢实体携带缺口（G7）。
时间侧：**Y130 锚点已由所有者明确裁决必须移除**，L4 负责接线清点、移除 `timestampAtOrAfter(130,1)` 与 N9 `DueYear:130/DueMonth:1` 点火、并实测无操作局的收束方式；[31 号卷](research/31-day-granularity-and-natural-window.md) 的"不做全局日 tick"结论不变。移除后若出现永不结束，如实登记为已知风险，但仍保持移除。
平衡侧当前不是调参问题，而是结构 bug：怀疑度"永久税"（见 §3.5）。

## 1 G1–G8 逐条核对

| 序 | 旧 roadmap 说法 | 当前事实（核对基线 `5adf3f1`） | 结论 | 泳道 |
| --- | --- | --- | --- | --- |
| G1 | A8 黑箱纪律验收红、A1 无实现、门控不进 CI | **A8 已 PASS**（`ce51a06` 于 2026-11-30 按 22-05 v2 重定判据；2026-12-02 开闸实跑 A2–A9 全绿，整组 77.95s，A8 28.13s）。但 `.github/workflows/go.yml` 仍只有 build/vet/test，**不设 `SILO40_STEWARD_ACCEPTANCE`**，CI 里 A2–A9 仍 SKIP；`parity_harness_test.go` 仍只在 `SILO40_PARITY_DUMP` 时导出，**A1 无比对断言** | **部分清账**：A8 清；CI 可见门禁 + A1 仍活 | L1 |
| G2 | 中期 12 事件全仓零测试引用 | 12 个 id 已被 `midgame_event_ledger_test.go` 与 `countermeasure_event_coupling_test.go` 引用；[27 号卷](research/27-midgame-event-observation.md) §0–§9 已落观测账。但 ledger 只输出报告、**不置断言**；`archive_access_trail` 与 `info_fact_fading` 在 12 局里 **0/12** 点火（结构缺口，非反制压制） | **观测清账**：断言化 + 2 个缺口仍活 | L2 |
| G3 | 三原型共证绿在脚本层 + 固定种子，机制层余量未证 | 荒年仍**逐字复刻** `runSilentProbeInformationRoute`（[archetype_famine_test.go:538](../internal/service/archetype_famine_test.go)）；反制四档开 + 淡忘 0.005 生效 + `gate=2`/`PermeationMonths=18` 之后，**未重跑三原型独立长局账** | 活 | L2 |
| G4 | 四档闭环，10 处 `TODO(balance)`、bedrock 只 Logf、T1-3/T3-1b 无故事 | 反制**后果**的玩家可见回应链已补：8 条第二批后续链 + 玩家可见动作 + 未回应代价（`331fc4c`/`6651be5`/`9d3bdc6`）。但 [countermeasures.go:36-46](../internal/service/countermeasures.go) 的直接故事分支仍只有 T3-2/T2-4，**T1-3/T3-1b 仍无直接故事**。仍欠：`engine.RelationCooling()` 零调用方；bedrock 反制首触发仍只 `t.Logf`（`-1=全程未触发` 也算过）；`countermeasures.go` 仍 **10 处** `TODO(balance)` | **部分清账**：直接故事/死代码/断言/数值读数仍活 | L1（死代码+断言）<br>L2（直接故事）<br>L5（数值读数） |
| G5 | 黑箱/守夜/盲区三线默认关、无环境变量、前端无入口 | 确认：开关只有建档请求字段 `Silo1BlackBoxEnabled`（[models.go:611](../internal/model/models.go)）；`frontend/src` 无 `silo1_black_box`；非测试 `os.Getenv` 只有 LLM/debug/headless/dev-defer。生产 GUI 仍无法开启三线 | 活 | L3（产品裁决 + 入口） |
| G6 | parity 基线停在 11-16、无比对；8 处 `TODO(balance)` | `references/parity-v8-three-silo.json` 实际 SHA-256 = `f23f3ab2014924…`，但 [knowledge/08 §5](../knowledge/08-determinism-known-issues.md) 仍写 `c63e0a57b9e3…`；`references/known-issues.md` 只在新 SHA 注释里出现；parity 仍只 dump；`weighted_endings.go` 现有 **11 处** `TODO(balance)` | 活 | L1（基线/断言）<br>L5（分布读数） |
| G7 | 投递侧已落，实体交接与逃出群体"顺带携带"缺 | `escape_settlement.go` 中无 `spillover`/实体携带实现；`Silo1State.Attention` 已裁为当月观测读数、不承载累积 | 活（只剩实体携带） | L2 |
| G8 | 硬切断已裁，欠死链清理 + 防越级 | `CurrentSaveVersion = 17`；升级链止于 v14→v15，v15/v16 显式拒载；[knowledge/07 §2](../knowledge/07-save-compatibility.md) 仍写"死代码可删"；无"每步写固定版本、不得直接顶 `CurrentSaveVersion`"的断言型测试 | 活 | L6 |
| G9 | 已清（2026-11-29） | 18 份分册已改"覆灭锚点到达"口径；`scripts/check_public_content.py --all` PASS | 清账 | — |

### 1.1 勘误：与旧 roadmap 不一致（六处主要）

1. **A8 状态过期**。旧文："main 上唯一红的测试"。实情：2026-11-30 `ce51a06` 按 22-05 v2 重定判据后 A8 已过；2026-12-02 开闸复跑 A2–A9 全绿（整组 77.95s，A8 28.13s）。仍活的是 CI 不跑 A2–A9、A1 parity 无断言。
2. **"12 个中期事件零测试引用"过期**。实情：`midgame_event_ledger_test.go` 与 `countermeasure_event_coupling_test.go` 已引用，[27 号卷](research/27-midgame-event-observation.md) §0–§9 有观测账。真问题变成 ledger 不置断言，以及 `archive_access_trail`、`info_fact_fading` 在 12 局里 0/12 点火。
3. **"Y130 锚点移除"在核对时并未发生，但所有者现已裁决必须移除**。核对事实：分支 `feat/remove-y130-anchor` 指向已合并的 `5adf3f1`，代码仍是 `timestampAtOrAfter(130, 1)`（[silo1_destroyed_signal.js:7](../events/histories/silo1_destroyed_signal.js)）与 N9 `DueYear:130, DueMonth:1`（[silo18_chain.go:164](../internal/service/silo18_chain.go)），无操作局仍在第 97 月结算。**现行指令：移除上述点火，并按移除后的真实收束重测；不得以"复核/保持现状"保留它。**
4. **G4 呈现只清了一半，且 TODO 数量变了**。旧文说 T1-3/T3-1b 无故事、`countermeasures.go` 10 处 `TODO(balance)`、`weighted_endings.go` 8 处。实情：8 条反制后续链 + 玩家可见回应动作 + 未回应代价已落，反制**后果**可见；但 `runCountermeasureMonth` 的直接故事分支仍只有 T3-2/T2-4，T1-3/T3-1b 本身仍无直接故事。`countermeasures.go` 仍 10 处；`weighted_endings.go` 已是 11 处；全仓 `TODO(balance)` 共 356 处，不能再拿"10 处/8 处"当总量。
5. **G6 的 SHA 不一致是文档漂移，不是基线已重建**。文件实际 `f23f3ab2014924…`，[knowledge/08 §5](../knowledge/08-determinism-known-issues.md) 仍写 `c63e0a57b9e3…`；`known-issues.md` 只在新 SHA 注释里出现；parity 仍只 dump 不比对，"基线绿"仍无机器证据。
6. **耗时口径与近期工作都过期**。旧文写 `internal/service` 540.7s；近期实测 19–21 分钟与 1699s 两种读数，CI 已显式 `-count=1 -timeout 30m`。另外交互范式研究（`b33520a`）、能源回路（`b81d7d2`/`ec98eac`）、怀疑预警（`178af04`）、内容厚度（`05ca0e2`）、锚点 spike（`2615a4b`/`4506403`/`5dbf223`/`61496e5`）、ADR-0023（`6a515d8`/`9536968`）、品牌资产（`81cb1fd`/`44d6502`）都没进过旧 roadmap，本文件已按泳道归位。

补记（不属于"六处"，但同样要按现状读）：G7 只剩实体携带；G8 仍是 v17 + 死链 + 无防越级断言。

## 2 泳道与活项

六路职责与文件边界见 [spec/unattended-6lanes.md](spec/unattended-6lanes.md)。这里只列判据与依赖。

### L1 证据与门禁

| 活项 | 判据（可测量） | 依赖 |
| --- | --- | --- |
| A1 parity 比对 | 基线在记录提交上重建；`knowledge/08 §5`、`references/known-issues.md` KI-3、文件 SHA 三处一致；新增比对模式在 diff 时失败 | 无 |
| CI 可见验收 | `.github/workflows/go.yml` 新增 acceptance job，显式 `SILO40_STEWARD_ACCEPTANCE=1`、`SILO40_DETERMINISM=1`；A2–A9 在该 job 里不再 SKIP；失败必须红 | 无 |
| 结局分布读数 | 58 条 escape 记录 + 70 局审计矩阵输出 P10/P50/P90 与结局占比；写入 12 号卷 §10.2；不得只写"可达" | 58 sweep 口径（12 §10.2.1） |
| G4 死代码/断言 | `RelationCooling` 要么删除并同步 knowledge/08，要么接真实读路径；bedrock 首触发与 rift 同级（越窗即 `t.Fatalf`），`-1` 不再自动通过 | 无 |

**不做什么**：不改平衡常数、不加机制、不动前端、不改内容、不放宽/删除断言。

### L2 内容与中期事件

| 活项 | 判据（可测量） | 依赖 |
| --- | --- | --- |
| G2 断言化 | 12 个事件各有至少一次由真实玩家动作在 25–85 月点火的常驻断言；同月同类多堡重复为 0；`archive_access_trail`/`info_fact_fading` 要么点火，要么以明确 `TODO(content)` + 失败断言暴露，不得静默跳过 | L1 基线 |
| G3 三原型独立 | 荒年不再逐字复刻无声探查路线；三原型各 ≥2 种子独立达成《共证》；同种子双跑逐字节一致 | L1 基线 |
| G7 实体携带 | 出发结算把外溢包裹交给逃出群体；不升存档版本（零值安全）；同种子双跑逐字节一致 | 无 |
| G4 直接故事收尾 | T1-3/T3-1b 要么补可读故事分支，要么在 20 号卷写死"不给"并用断言锁住；不得继续无声 | L1 的 G4 断言 |
| 反制后续链 | 8 条后续链的可见/可执行/未回应代价继续全绿；不得因收紧内容而破坏 | — |

**不做什么**：不新增随机源、不改门槛、不做平衡、不动前端、不重写既有设定。

### L3 产品化重做

| 活项 | 判据（可测量） | 依赖 |
| --- | --- | --- |
| 3a 可点原型 | 浏览器内连续 12 个月可点通，无控制台错误；每个动作有"前/后"后果；无教程弹窗；1280×720 与 1920×1080 截图各一套 | 31 号卷 + 30 号卷 |
| 3b 只读接入 | 通过既有 Wails 绑定或新增只读 DTO 读真实局面；DTO 变更先登记契约库、升版本、跑 drift | 3a |
| 3c 替换前端 | 现有 6 块界面逐块给出"保留/删除/替换"理由；顶栏指标压到 4–6 个；全部中文；无死按钮；锁定态必须说明真实未满足条件 | 3b + L1 绿灯 |
| G5 三线入口 | 要么给出可玩入口与界面证据，要么在 roadmap/HANDOVER 明确"实验轨、默认关"；不得让玩家以为在玩 | 3c |

**不做什么**：不改引擎语义、不改平衡、不加教程/强制引导、不为了好看伪造数值。

### L4 时间与终局

| 活项 | 判据（可测量） | 依赖 |
| --- | --- | --- |
| Y130 锚点接线清点 | 列出所有 `timestampAtOrAfter(130,1)`、N9 `DueYear:130/DueMonth:1`、`Silo1Destroyed` 读写点；写进 29/31 号卷，作为移除清单 | 无 |
| Y130 锚点移除 | 删除上述定时点火；`silo1_destroyed_signal` 与 N9 不再在 130/1 自动置位；保留 `Silo1Destroyed` 作为其他事件可写的状态，不得留隐性 130/1 兜底 | 接线清点 |
| 移除后收束实测 | 无操作局 ≥5 种子跑到结算或 1200 月护栏；记录结算月/结局/是否永不结束；若永不结束，登记为已知风险，但**保持移除** | 锚点移除 |
| Phase 0 时钟解剖 | 只读 harness 输出结算月 P10/P50/P90、内容利用率、AP 闭合度、终局诱因占比；≥58 局矩阵；`censored` 如实计数 | L1 基线 |
| 自然窗口 | 不新增 `MaxMonths`；不把"几十年"坐实成数字；只把 31 号卷的验证顺序落成可复跑 harness | Phase 0 |
| 日窗口 | 31 号卷已裁决"不做全局日 tick"；只在 "开窗→发射→堡外最初 N 月" 做默认关闭的 `SILO40_DAY_WINDOW` spike；关闭时逐位等于现状 | Phase 0 |

**不做什么**：不做全局日 tick；不把资源/淡忘/渗透/NPC/权威窗口日化；不恢复 Y130 点火的任何隐性写法；不新增总时长窗口；不改平衡常数。

### L5 平衡与可玩性

| 活项 | 判据（可测量） | 依赖 |
| --- | --- | --- |
| 怀疑度永久税 | 用默认跑回归测试复现"首次分享后 `PublicEvidence` 粘性 → 每月 +0.08 反调查"；**结构性修根因**，不得给玩家加"降怀疑"动作，不得抬门槛迁就；克制线 58 局《除名》必须低于现状 18/58 | L1 + L2 |
| 能源回路复核 | 默认臂 58 局《断层》≤27（现状 11），非煽动+基础维生组《断层》=0，《越岭》≥15；记录在 12 §10.2.2 | L1 |
| 寿命/结算分布 | 5 职业 × 3 原型 × 2 策略矩阵，输出结算月分布与可达结局；写清"玩家实际能走多远" | L1 + L2 |
| G4 数值读数 | `countermeasures.go` 的 10 处 `TODO(balance)` 至少一批有实测区间支撑；不调参，只登记读数 | L1 |

**不做什么**：不改平衡常数（除非有裁决）；不加玩家反制怀疑的动作；不做赛季/Elo/匹配；不删内容换绿。

### L6 发布工程

| 活项 | 判据（可测量） | 依赖 |
| --- | --- | --- |
| 构建/安装 | 干净 checkout 下 `./scripts/verify-all.sh` 全绿；`wails build` 产出 `build/bin/silo40`；`start-playable.sh` 在空数据目录可开局；Linux amd64 包 + 依赖说明 | L1 + L3 |
| 存档收尾（G8） | v7–v14 死链删除并同步 knowledge/07 §2，或注释"仅调试复现"；新增"每步固定版本、不得直接顶 `CurrentSaveVersion`"断言测试 | 无 |
| 性能预算 | 15 年一局 ≤20s（现状 15.4s）；月 tick p95 ≤200ms（现状 p99 159ms）；58 sweep ≤15min（`GOGC=50 GOMEMLIMIT=4GiB -p 1`） | L1 + L5 |
| 上手路径 | 启动到第一次有意义的抉择 ≤3 分钟；无教程弹窗；脚本化 playtest 清单 + 截图 | L3 |

**不做什么**：不改玩法/平衡；不重做前端（消费 L3）；不主动扩 Windows/macOS。

## 3 已清账（带提交或证据）

| 项 | 证据 |
| --- | --- |
| G9 时长窗口分册叙述复核 | `cb3eebd`/`2ad1d0e`；18 份分册；`python3 scripts/check_public_content.py --all` PASS |
| G1-A8 黑箱纪律验收 | `ce51a06`（22-05 v2）；2026-12-02 开闸实跑 A2–A9 全绿 77.95s，A8 28.13s |
| G2 中期事件观测账 | `609c7e7`（ledger 首版）、`6651be5`（补未回应代价）；[27 号卷](research/27-midgame-event-observation.md) §0–§9 |
| G4 反制后果的玩家可见回应链（部分） | `331fc4c`（玩家可见回应动作）、`9d3bdc6`（第二批余波链）、`6651be5`（未回应代价）；`countermeasure_event_coupling_test.go` 全绿。**T1-3/T3-1b 直接故事分支仍未补** |
| 锚点复核 A/B/C/D | `2615a4b`（复核）、`4506403`（D spike harness）、`5dbf223`/`61496e5`（实测与复跑）；研究结论：A 为临时现状，B 拒绝，C 需完整重设计，D 当前收益 0。**该研究已被 2026-12-02 所有者裁决覆盖：锚点必须移除，见 L4** |
| 交互范式研究 | `b33520a`；[30 号卷](research/30-game-interaction-redesign/00-index.md) + 可点原型（假数据，未接前端） |
| 能源回路修复 | `b81d7d2`（通用基础维护）、`ec98eac`（合并）、`6e3b381`（58 局对照）；默认臂《断层》11/58，《越岭》21/58 |
| 怀疑度可见预警 | `178af04`；`TestSuspicionWarningAppearsInMonthlyStories` |
| 内容厚度补点 | `05ca0e2`（三条中期分歧链 + 回查到期） |
| 开发期 AP 放开 | `6a515d8`（ADR-0023）、`9536968`（AP 回收后的 23 月硬竞争记录） |
| 《越岭》开窗/发射分离 | `37b5d1e`、`2238e26`、`b3a4897`；58 条记录口径钉死在 12 §10.2.1 |
| 品牌资产 | `81cb1fd`、`44d6502`（只加 `brand/` 与构建脚本，不改机制） |

## 4 已裁决、不要重开

| 议题 | 落点 |
| --- | --- |
| 时长窗口 | [ADR-0022](../knowledge/adr/0022-no-duration-window-settle-on-terminal-event.md)：不设窗口，终局事件发生即结算；96 月不是标准窗口；锚点已另行裁决为"移除"，不得用新窗口替它 |
| 开发期平衡 | [ADR-0023](../knowledge/adr/0023-dev-stage-mechanics-must-not-block-content.md)：内容做完前不做平衡；玩家 AP 开发值 10000；内容仍不可达按结构缺陷处理 |
| 淡忘速率 | [ADR-0021](../knowledge/adr/0021-forgetting-rate-adjudication.md)：0.005/月；改速率必须重跑 0.005↔0.01 对照 |
| 存档兼容 | [ADR-0017](../knowledge/adr/0017-no-backward-compat-before-release.md)：上线前硬切断不是义务；只剩 G8 两件收尾 |
| 反制只读公开事实 | [ADR-0012](../knowledge/adr/0012-world-countermeasures-read-public-facts-only.md)/[ADR-0014](../knowledge/adr/0014-countermeasures-cost-suspicion-org-only.md)：反制藏进日常，代价只抬组织怀疑 |
| 怀疑度方向 | 怀疑度是 IT 对玩家的单向风险；玩家不得有"降怀疑"动作；平衡形态是谨言慎行，不是洗掉怀疑 |
| 日 tick | [31 号卷](research/31-day-granularity-and-natural-window.md)：不做全局日 tick；只给出逃窗口做默认关闭 spike |
| Y130 锚点 | 所有者 2026-12-02 明确裁决：**必须移除**，不是"复核/保持现状"。不得恢复 `timestampAtOrAfter(130,1)` 或 N9 130/1 点火；移除后若永不结束，登记风险但不回滚。研究卷 [29](research/29-silo1-destruction-anchor-review.md) 的 A/B/C/D 只作历史依据 |
| 不做方向 | 赛季、Elo 结算参数、匹配核心语义、把设定里的小队规模/流散后代/内应规则写进机制 |

## 5 自动派工顺序

- **Wave 0（并行 2 路）**：L1 证据与门禁 + L3 产品化重做。L3 只动 `frontend/` 与原型，不和 L1 抢 Go 文件。
- **Wave 1**：L1 交基线后派 L2 内容与中期事件；同批派 L4 时间与终局（**第一件事是锚点接线清点与移除**，然后才做移除后收束实测与 Phase 0）。
- **Wave 2**：L2 交断言后派 L5 平衡与可玩性。
- **Wave 3**：L3 交产品壳 + L5 交性能读数后派 L6 发布工程。

硬规则：同一时刻最多 2 路；两路都不得同时跑整仓 `verify-all`；一路受阻（缺裁决/缺数据）必须立刻交"阻塞回报"并派下一路，不允许所有路空转。详见 [spec/unattended-6lanes.md](spec/unattended-6lanes.md) §8。

## 6 已知风险（必须随进度更新）

| 风险 | 现状 | 处置 |
| --- | --- | --- |
| 锚点移除后 idle 局永不结束 | 未实测 | L4 跑 ≥5 种子 idle 到结算/1200 护栏；撞护栏就写明"永不结束"，仍保持移除；真实对局也要抽测 |
| 移除锚点使旧 parity/58 局/70 局读数作废 | 全部依赖 `Silo1Destroyed` | L1 重建 parity；L4 重跑矩阵；旧读数标记作废，不得与旧结论直接对比 |
| TIME/《深闭》可能只在锚点存在时可达 | 29 号卷：到锚点 10 局里 9 局《深闭》、TIME 0 | L4 给出移除后可达性；不可达就登记并交 L2 补内容/硬事实，不得恢复锚点 |
| 中期 2 事件结构不可达 | `archive_access_trail`/`info_fact_fading` 0/12 | L2 修或明确登记，不得静默通过 |
| 怀疑度永久税 | 未修 | L5 修根因；不得抬门槛或给玩家"降怀疑"动作 |
| 开发期 AP=10000 | ADR-0023 脚手架 | 不是平衡结论；L5 读数必须标注"开发期 AP" |
| 31 号卷未跟踪 | 当前未入库 | 本次提交一并纳入 |
