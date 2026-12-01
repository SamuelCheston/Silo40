# Silo40 六路无人值守 SPEC

> 性质：给自动排程/后续执行者直接开工用的操作规格，不是计划书。
> 基线：`origin/main` = `44d6502`（2026-12-02）。核对用 detached HEAD = `5adf3f1`；两者差异只有品牌资产 `81cb1fd`/`44d6502`。
> 上游： [roadmap.md](../roadmap.md)、[HANDOVER.md](../HANDOVER.md)、[agents.md](../../agents.md)、[knowledge/README.md](../../knowledge/README.md)。
> 本 SPEC 里的"必须/不得"是硬约束。任何一条与旧文档冲突，以本 SPEC + 当前代码为准。

---

## 0 运行模型与硬规则

### 0.1 六路是工作包，不是六个并发进程

- 同一时刻**最多 2 路在跑**（历史约束：多任务并行最多 2 个）。
- 六路按依赖排队；一路结束立刻派下一路，**不允许全部空转**。
- 主工作树 `/home/lnb/Silo40` 可能被其他会话占用或处于 detached HEAD。**任何泳道都不得在主工作树里改代码**；只在各自 worktree 工作。

### 0.2 六条硬规则（违反即失败）

1. **不得为了变绿放宽断言、删测试、加 `t.Skip`、`continue-on-error` 或静默降级。** 测试确实过时，必须写"为什么过时 + 替代判据 + 谁裁决"，并保留失败可见。
2. **不得引入新随机源。** 所有同种子双跑必须逐字节一致（持久层 `created_at`/`updated_at` 除外）。
3. **不得改平衡常数**，除非有书面所有者裁决。开发期 AP=10000 是 [ADR-0023](../../knowledge/adr/0023-dev-stage-mechanics-must-not-block-content.md) 的脚手架，不是平衡值。
4. **不得给玩家添加"降低怀疑度"的动作。** 怀疑度是 IT 对玩家的单向风险；平衡形态是谨言慎行。
5. **Y130 锚点按所有者裁决移除，不得以"复核"保留。** 必须清点并移除 `timestampAtOrAfter(130,1)` 与 N9 `DueYear:130/DueMonth:1` 这类定时点火；移除后若出现永不结束，如实登记为已知风险，但**仍保持移除**。同时不得新增总时长窗口、不得把"几十年"坐实成月数。见 [ADR-0022](../../knowledge/adr/0022-no-duration-window-settle-on-terminal-event.md)、[29 号卷](../research/29-silo1-destruction-anchor-review.md)、[31 号卷](../research/31-day-granularity-and-natural-window.md)。
6. **不得在冲突时静默覆盖别人的文件。** 冲突按 §3 裁决；同一文件同时只有一名写者。

### 0.3 第一条动作（coordinator 开工前）

- `docs/research/31-day-granularity-and-natural-window.md` 当前是**未跟踪文件**。开工第一件事：由 L4 在自己 worktree 里纳入版本控制（`git add` 该文件并原子提交），不得丢失、不得覆盖。
- 记录基线：`git fetch origin && git rev-parse origin/main`，把 SHA 写进本次运行日志。所有 worktree 从该 SHA 建。

---

## 1 基线与 worktree 约定

### 1.1 命名

| 项 | 规则 | 示例 |
| --- | --- | --- |
| worktree 路径 | `/home/lnb/Silo40-worktrees/lane-lX` | `/home/lnb/Silo40-worktrees/lane-l3` |
| 分支 | `lane/LX-<短主题>` | `lane/L3-table-shell`、`lane/L1-parity-assert` |
| 基线 | 派工时 `origin/main` 的 SHA | `44d6502` |
| 提交粒度 | 一个提交只做一件事，消息用 `类型(范围): 中文摘要` | `test(parity): 基线比对失败时置红` |
| 合并 | `git merge --no-ff lane/LX-...` | 不使用 fast-forward/squash |

### 1.2 开工/收工命令

```bash
# 开工（coordinator 执行一次）
BASE=$(git -C /home/lnb/Silo40 rev-parse origin/main)
git -C /home/lnb/Silo40 worktree add -b lane/L3-table-shell \
  /home/lnb/Silo40-worktrees/lane-l3 "$BASE"

# 泳道内
cd /home/lnb/Silo40-worktrees/lane-l3
git fetch origin && git rebase origin/main   # 合并前必须 rebase 一次

# 收工（合并前）
git status --porcelain            # 只允许自己负责的文件
git add <自己负责的文件>           # 禁止 git add -A
git commit -m "test(parity): ..."

# 合并（coordinator 串行执行，一次只合一路）
cd /home/lnb/Silo40
git merge --no-ff lane/L3-table-shell
git push origin main
git worktree remove --force /home/lnb/Silo40-worktrees/lane-l3
git branch -d lane/L3-table-shell
```

### 1.3 合并顺序

串行队列，前一路合完并推送后才合下一路：

```
L1 证据与门禁
  → L4 时间与终局（锚点接线清点与移除 + 移除后收束实测 + Phase 0）
  → L2 内容与中期事件
  → L5 平衡与可玩性
  → L3 产品化重做（若与 L5 同期，L3 只动 frontend/）
  → L6 发布工程
```

例外：L3 的**原型阶段**（`docs/research/30-game-interaction-redesign/prototype/` 与新建 `frontend/` 页面）可以在 Wave 0 与 L1 并行，不占合并队列；进入"只读接入/替换前端"阶段后排到 L5 之后合并。

### 1.4 多会话纪律

- 主工作树有他人改动时，先 `git status`；**不得清理、不得 rebase 主工作树、不得 `git add -A`**。
- 发现自己的分支已被别的会话合入/删除：先查 `git log origin/main` 是否已含自己的提交，再决定是否重做；不要重复合并。
- 临时 worktree、dump、临时测试文件在任务结束必须删掉：`git worktree remove`、`rm -rf /tmp/silo40-*`。

---

## 2 六路定义

每路固定四段：**职责 / 入口判据 / 完成判据（可测量）/ 不做什么**。文件边界见 §3。

### L1 证据与门禁

**职责**

- 重建 parity 基线并加真正的比对断言（G6 + G1-A1）。
- 把 A2–A9 与确定性回归放进 CI 可见 job（G1）。
- 给结局/可达性分布建立常驻读数（G6）。
- 清理反制死代码、把 bedrock 反制观测账升级为断言（G4 ①③）。

**入口判据**

- `origin/main` 上 `./scripts/verify-all.sh` 全绿，或基线红项已被记录且不属于 L1。
- `references/parity-v8-three-silo.json` 存在；`knowledge/08 §5` 与 `references/known-issues.md` 可写。
- CI 文件无他人未合并改动（`git status` 只看到自己的文件）。

**完成判据**

1. **parity 基线**：在记录提交上重建 `references/parity-v8-three-silo.json`；文件 SHA-256、`knowledge/08 §5`、`references/known-issues.md` KI-3 三处一致。
2. **parity 断言**：`parity_harness_test.go` 新增比对模式（建议 `SILO40_PARITY_COMPARE=1`）；与基线不一致时 `t.Fatalf`，且失败信息给出 seed/字段/期望/实际。普通 CI 默认跑比对（或独立 job），不得只 dump。
3. **CI 验收**：`.github/workflows/go.yml` 新增 `acceptance` job，显式：
   - `SILO40_STEWARD_ACCEPTANCE=1` 跑 `TestStewardshipAcceptanceA[2-9]`；
   - `SILO40_DETERMINISM=1` 跑 `TestDeterminismNewMonthlyBranches`；
   - job 失败必须让 PR 红；A2–A9 不再 SKIP。
4. **结局分布**：用 58 条 escape 记录 + 70 局审计矩阵，输出每个结局的计数与结算月 P10/P50/P90；写进 `docs/research/12-ending-system-design.md` §10.2 附近，注明种子集、策略、提交、命令。
5. **G4 收尾**：`engine.RelationCooling()` 要么删除并同步 `knowledge/08`，要么接到真实读路径（`relation_cooldown` ctx 指标）；`archetype_bedrock_test.go` 的首触发月与 rift 同级断言，`-1=全程未触发` 必须红（或给出显式裁决的 `t.Skip` + 理由）。
6. **整仓绿灯**：`./scripts/verify-all.sh` PASS，日志落盘 `/tmp/silo40-verify-l1.log`。

**不做什么**

- 不改平衡常数、不加机制、不写内容、不动 `frontend/`。
- 不通过放宽阈值、删断言、`-short` 跳过长局来变绿。
- 不把"基线重建"和"权重调参"混进同一个提交。

### L2 内容与中期事件

**职责**

- 把 12 个中期事件从"观测账"升级为常驻断言（G2）。
- 修复 2 个结构上点不着的事件：`archive_access_trail`、`info_fact_fading`（G2）。
- 让三原型各自有独立《共证》路线，不再逐字复刻（G3）。
- 实现外溢实体交接/逃出群体顺带携带（G7）。

**入口判据**

- L1 的 parity 基线/CI job 已合入，或至少 `origin/main` 的 `internal/service` 全绿。
- `events/special/` 无他人未合并改动；`docs/research/27` 可写。
- 能跑 `SILO40_MIDGAME_LEDGER=1 go test ./internal/service -run TestMidgameEventLedger` 并得到 12 局报告。

**完成判据**

1. **12 事件断言**：新增默认跑的断言测试（建议 `TestMidgameEventCoverage`），对 12 个 id 各要求至少一次由真实玩家动作在 25–85 月点火；同月同类多堡重复计数为 0；若某 id 仍不可达，测试必须失败并打印 `blockers`，不得以 `t.Logf` 放过。
2. **两个缺口**：
   - `archive_access_trail`：要么在真实策略里点着（怀疑度≥0.30 或 T3-2 窗口），要么明确证明"当前身份动作不够把怀疑度抬到 0.30"并给出内容/结构修法（不得抬门槛迁就）。
   - `info_fact_fading`：要么让"成熟后跌破 0.30"在常规月度流程中自然出现，要么证明淡忘钩点不可达并修根因；不得把事件改成永远不触发。
3. **三原型独立**：`archetype_famine_test.go` 删除"逐字复刻 `runSilentProbeInformationRoute`"的注释与路线；三原型（bedrock/rift/famine）各用 ≥2 个种子走各自独立路线达成 INFORMATION；同种子双跑逐字节一致。
4. **G7 实体携带**：`escape_settlement.go` 在出发结算把外溢包裹交给逃出群体；字段零值安全、不升存档版本；记录触达/暴露；同种子双跑逐字节一致。
5. **G4 直接故事收尾**：T1-3/T3-1b 要么在 `runCountermeasureMonth` 补可读故事分支（与 T3-2/T2-4 同口径，只描述发生的事、不指认玩家），要么在 [20 号卷](../research/20-world-countermeasures-design.md) §5 写死"这两档不给故事"的理由，并加一条测试锁住该口径；不得继续既无故事也无裁决。
6. **回归**：`go test ./internal/service -run 'TestMidgameEvent|TestCountermeasureChain|TestInformation|TestArchetype' -count=1 -timeout 30m` 全绿；`./scripts/verify-all.sh` PASS。

**不做什么**

- 不新增机制、不新增随机源、不改门槛、不做平衡。
- 不重写既有设定/结局卷；不改 `docs/story/` 的机制数值。
- 不把 ledger 的 `t.Logf` 报告当断言。

### L3 产品化重做

**职责**

- 按市场产品标准重做交互：先把"可点的东西"做出来，再谈接入。
- 允许推翻现有前端；目标不是优化报表，而是把"月份按钮"变成"一回合 = 一个月"的议事桌。
- 处理 G5：黑箱/守夜/盲区三线要不要进正式发布；要进就给入口，不进就明确"实验轨、默认关"。

**入口判据**

- 已读 [30 号卷 00–03](../research/30-game-interaction-redesign/00-index.md) 与 `prototype/`。
- `frontend/` 无他人未合并改动；确认 `npm --prefix frontend install` 可跑。
- 不改 Go 语义；需要新数据时先列只读 DTO 清单。

**完成判据**

1. **3a 可点原型**：
   - 浏览器内连续 12 个月可点通，无控制台错误；
   - 每个动作显示"执行前状态 → 执行后后果"（至少一条可见因果）；
   - 月结有分组摘要（资源/部门/危机/故事），不是一坨长句；
   - 无教程弹窗、无强制引导；
   - 1280×720 与 1920×1080 截图各一套，落 `docs/research/30-game-interaction-redesign/`。
2. **3b 只读接入**：
   - 通过既有 Wails 绑定或新增只读 DTO 读真实局面；
   - DTO 变更先登记项目契约库、升版本、跑 drift（若契约库不在本仓，按既有外部流程记录版本号）；
   - 不改变任何动作语义/结算顺序。
3. **3c 替换前端**：
   - 现有 6 块界面逐块给出"保留/删除/替换"与理由；
   - 顶栏指标压到 4–6 个，其余收进入口；
   - 全部中文；锁定态只报真实未满足条件；无死按钮；
   - 行动回执与月度故事不中英混排。
4. **G5 裁决**：
   - 要进：SetupPanel 或建档默认值提供开关，界面可开；给玩家动作与界面证据。
   - 不进：在 `roadmap.md`/`HANDOVER` 明确"实验轨、默认关"，不得让玩家以为在玩。
5. **验收**：`npm --prefix frontend run build` 通过；浏览器 12 月 smoke 清单逐项打勾；若引入 Go 只读接口，`./scripts/verify-all.sh` PASS。

**不做什么**

- 不改引擎语义、不改平衡、不加教程/强制引导、不做"假数据当真实数值"的演示。
- 不在后端改动未稳定前抢 `internal/service` 文件；需要时只提交只读接口。
- 不为了视觉好看隐藏真实门槛或失败条件。

### L4 时间与终局

**职责**

- **执行所有者裁决：移除 Y130 锚点。** 不是复核、不是保留现状。先清点全部接线，再移除定时点火。
- 清点范围至少包括：
  - `events/histories/silo1_destroyed_signal.js` 的 `timestampAtOrAfter(130, 1)`；
  - `internal/service/silo18_chain.go` N9 `DueYear:130/DueMonth:1`；
  - 所有 `Silo1Destroyed` 的写入/读取点（结算、结局权重、逃出、内容事件、审计 harness）；
  - 任何以 130/1 为兜底的测试或生产逻辑。
- 移除后实测无操作局（idle）如何收束：可能更晚、可能由其他硬事实收束、可能永不结束。如实记录。
- 建时钟解剖 harness：结算月分布、内容利用率、AP 闭合度、终局诱因占比。
- 落 31 号卷的日窗口结论：不做全局日 tick；只在出逃窗口做默认关闭 spike。
- D spike 降级为历史研究：锚点已移除，不再需要"D 是否保留锚点"的前置；D 的实测只作为"移除后各线如何收束"的参考。

**入口判据**

- L1 基线/CLI 绿灯；`docs/research/29`、`docs/research/31` 已纳入版本控制。
- 已用 `grep -rn "timestampAtOrAfter(130\|DueYear: *130\|130, 1" events internal` 得到完整接线清单；清单写进 29/31 号卷。
- 所有者裁决已明确（2026-12-02）：**移除**，不需要再等新裁决。
- 若移除会让某些测试失败：先判断是"测试在断言旧锚点"还是"真实机制依赖锚点"；前者改期望值，后者修根因，**不得放宽断言或保留隐性兜底**。

**完成判据**

1. **接线清单**：29/31 号卷新增一节，逐条列出锚点的写入/读取/兜底点、影响面、改法；不得漏掉 `Silo1Destroyed` 的读者。
2. **移除**：`silo1_destroyed_signal` 不再在 130/1 自动置位；N9 不再在 130/1 点火；生产代码与测试中不再有 130/1 的隐性兜底。`Silo1Destroyed` 仍可作为其他事件写入的状态保留。
3. **移除后收束实测**：≥5 个种子跑 idle 到结算或 `acceptanceMaxMonths=1200` 护栏；记录每个种子的结算月、结局、是否撞护栏。若撞护栏（永不结束），在 SPEC §10 / roadmap 已知风险里如实写，但**不回滚移除**。
4. **其他线回归**：用现有 58 局/70 局矩阵重跑，确认移除锚点没有把 TIME/深闭/断层等线打成不可达；若某线只在锚点存在时可达，必须记录"移除后该线不可达"并给出内容侧补法，不得恢复锚点。
5. **Phase 0 harness**：新增 `internal/service/clock_anatomy_test.go`（`SILO40_CLOCK_ANATOMY=1` 门控），输出结算月 P10/P50/P90、内容利用率、AP 闭合度、终局诱因占比；矩阵 ≥58 局；`censored` 如实计数（不再要求 0）。
6. **日窗口**：若 Phase 0 显示"开窗→发射→堡外最初 N 月"存在 ≥1 个玩家日级选择，做默认关闭的 `SILO40_DAY_WINDOW=1` spike；关闭时逐位等于现状；同种子双跑逐字节一致；不做资源/淡忘/渗透/NPC/权威日化。若无日级选择，写"砍掉 Phase 2"并给证据。
7. **验收**：`SILO40_DETERMINISM=1` PASS；同种子双跑一致；`./scripts/verify-all.sh` PASS；新增默认跑的锚点移除回归（idle 局不得再在第 97 月因 130/1 结算）。

**不做什么**

- 不恢复 `timestampAtOrAfter(130,1)`、N9 130/1 或任何隐性 130/1 兜底；不以"复核/保持现状/A 方案"为由保留锚点。
- 不做全局日 tick；不把月计数器改成日递增；不改 `PermeationMonths=18`、`GateFactCount=2`、淡忘 0.005。
- 不新增总时长窗口、不把"几十年"写成新的总月数。
- 不改 `acceptanceMaxMonths=1200` 的护栏性质；它仍只是防死循环，不是游戏长度。
- 不移除锚点后拿"永不结束"当理由回滚；只登记风险。

**已知风险（必须写进回报）**

- 移除后 idle 局可能永远不结算（撞 1200 月护栏）。这是允许的结果，但必须：
  - 在 SPEC §10 与 roadmap "已知风险"里写明；
  - 给出"玩家实际对局是否也会永不结束"的实测，不只测 idle；
  - 若真实对局也大面积永不结束，标记为内容/终局缺陷，交给 L2/L5 补内容或硬事实，不得恢复锚点。
- 移除会改变所有依赖 `Silo1Destroyed` 的结局/权重读数；旧 parity/分布基线作废，需由 L1 重建。

### L5 平衡与可玩性

**职责**

- 修怀疑度"永久税"结构 bug（不是调参）。
- 复核能源回路与 58 局结局分布。
- 量化"玩家实际能走多远"：职业 × 原型 × 策略矩阵的结算月与可达结局。
- 给 G4 的 10 处 `TODO(balance)` 登记实测读数（不调参）。

**入口判据**

- L1 的 58 sweep/分布读数可跑；L2 的内容覆盖断言已合入或至少不红。
- 能跑 `SILO40_ESCAPE_ACCEPTANCE_DUMP=<out> go test ./internal/service -run TestEscapeAcceptanceDump`。
- 确认当前 `SILO40_ESCAPE_UPKEEP=0`（纯压力臂）与 `SILO40_ESCAPE_NO_INCITE=1` 对照可复现。

**完成判据**

1. **怀疑税根因**：新增默认跑回归测试复现：
   - 首次分享后 `PublicEvidence` 永久保留 → `playerThreatVisible` 粘性为真；
   - IT `counter_investigate_player` 无冷却每月 +0.08。
   修根因必须满足：
   - **不加玩家降怀疑动作**；
   - **不抬怀疑阈值迁就**；
   - 克制线（仅首探 + 1 次 Mayor 分享 + 必要基础维护）58 局《除名》低于现状 18/58；
   - 若必须动门槛才能平衡，**停手**，只提交数据与修法建议，不改实现。
2. **能源回路**：默认臂 58 局《断层》≤27（现状 11）；非煽动+基础维生组《断层》=0；《越岭》≥15/58；数据写进 12 §10.2.2。
3. **寿命/结算分布**：5 职业 × 3 原型 × 2 策略 ≥30 局，输出每个组合的 P10/P50/P90 与可达结局；写清"哪些线在真实新局里拿不到"。
4. **G4 读数**：`countermeasures.go` 的 `TODO(balance)` 至少一批有实测区间（首触发月、窗口长度、AP 摩擦）；只登记，不改数值。
5. **验收**：`SILO40_DETERMINISM=1 go test ./internal/service -run TestDeterminismNewMonthlyBranches -count=1` PASS；`./scripts/verify-all.sh` PASS。

**不做什么**

- 不改平衡常数（AP、W 门、渗透窗口、E 上限、追缉速率等）；不做赛季/Elo/匹配。
- 不删内容换绿；不放宽断言；不给玩家加"洗怀疑"手段。
- 不把开发期 AP=10000 当平衡结论。

### L6 发布工程

**职责**

- 构建/安装/启动/存档/性能预算/上手路径。
- G8：清理 v7–v14 死链（或留调试名分）+ 防越级顶版本断言。
- 把 L3 的产品壳打成可交付的 Linux amd64 包。

**入口判据**

- L1 整仓绿灯；L3 的 3c 前端壳可构建（或 L3 已交付可构建产物）。
- `wails build` 与 `start-playable.sh` 在本机可跑；`build/bin/silo40` 路径存在。
- `internal/service/save_upgrade.go`、`internal/model/models.go` 无他人未合并改动。

**完成判据**

1. **构建/安装**：干净 checkout 下 `./scripts/verify-all.sh` PASS；`wails build` 产出 `build/bin/silo40`；`start-playable.sh` 在空数据目录可开局；Linux amd64 `.tar.gz` 含二进制、`events/`、README；写明 GTK3/WebKitGTK 4.1 依赖。
2. **G8 存档**：
   - v7–v14 死链：删除并同步 `knowledge/07 §2` 与对应测试，或保留一句"仅服务调试复现"；
   - 新增断言测试：每一步写自己的固定版本，不得直接顶 `CurrentSaveVersion`；越级顶替必须红；
   - 月 100 存/读 round-trip 仍过（parity harness 已有）。
3. **性能预算**：15 年一局 ≤20s（现状 15.4s）；月 tick p95 ≤200ms（现状 p99 159ms）；58 sweep ≤15min（`GOGC=50 GOMEMLIMIT=4GiB -p 1`）；报告落 `/tmp/silo40-perf-l6.log`。
4. **上手路径**：启动到第一次有意义的抉择 ≤3 分钟；无教程弹窗；脚本化 playtest 清单（启动→开局→首月→首个动作→月结）逐项打勾 + 截图。
5. **验收**：`./scripts/verify-all.sh` PASS；`wails build` 成功；`start-playable.sh` 成功开局。

**不做什么**

- 不改玩法/平衡；不重做前端（消费 L3）；不主动扩 Windows/macOS。
- 不把"能 build"当"能玩"；不做无依赖说明的裸二进制。

---

## 3 文件与目录归属 / 冲突裁决

### 3.1 归属表

| 路径 | 唯一写者 | 其他路 |
| --- | --- | --- |
| `internal/engine/**` | L4（时序/终局）、L5（平衡读数/结构修复） | L1 只读；L2 不改引擎；L3 不碰 |
| `internal/service/**` | L1（测试/门禁）、L2（内容/逃出结算）、L4（终局/锚点移除）、L5（怀疑/平衡） | 按 §3.2 裁决；L3 只加只读接口 |
| `internal/model/**` | L4（时序字段）、L5（结构修复）、L6（版本断言） | L2 只加零值安全字段；L1 只读 |
| `internal/api/**` | L3（只读 DTO）、L1（debug 端点测试） | 其余只读 |
| `events/**` | L2 | 其余只读 |
| `frontend/**` | L3 | 其余只读 |
| `docs/research/27*`、`docs/research/29*`、`docs/research/31*` | L2/L4 各自 | 其余只读 |
| `docs/research/12*`、`docs/reachability-audit.md` | L5（追加，不覆盖旧组） | L1 可追加分布读数 |
| `docs/roadmap.md`、`docs/spec/**` | coordinator | 泳道只提交"回报块" |
| `knowledge/**` | L1（08）、L4（0622 相关）、L6（07） | 不新增 ADR，除所有者裁决 |
| `references/parity*`、`scripts/`、`.github/**` | L1 | 其余只读 |
| `build/`、`wails.json`、`start-playable.sh`、`README.md`、`PLAYTEST.md`、`KNOWN_GAPS.md` | L6 | 其余只读 |

### 3.2 冲突裁决（谁让谁）

同一文件/同一常量被两路同时需要时，按**语义归属**裁决，不按泳道序号：

1. **终局/时序语义**归 L4：锚点、结算时点、终局仲裁、日窗口边界。L3/L5 让。
2. **内容点火/事件门控**归 L2：`events/**`、内容触发条件、事件文案。L5 让。
3. **平衡读数/结构修复**归 L5：怀疑税、能源、人口/寿命、非时序常数。L1/L6 让。
4. **测试/门禁**归 L1：测试文件、CI、parity、分布 harness。L1 只增不改语义；与实现冲突时让实现方。
5. **前端/交互**归 L3：`frontend/**` 独占；后端只读接口由对应实现路提供。
6. **打包/版本**归 L6：`build/`、`wails.json`、存档版本断言、发布文档。

数值口径冲突：

- 同一常数出现两种改法：先判定它是否时序（L4）→ 内容门控（L2）→ 平衡（L5）。仍冲突时**取改动更小的一版**，并在回报里写"另一版是什么、为什么没选"。
- 不得两边各自改一半；不得把冲突藏进"兼容分支"。

### 3.3 共享测试文件的写法

- `internal/service` 测试文件按**主题**归属，不按"谁先到"归属：
  - `parity_*`、`determinism_*`、`stewardship_acceptance_*` → L1
  - `midgame_*`、`archetype_*`、`information_*`、`countermeasure_event_coupling_*` → L2
  - `anchor_*`、`clock_anatomy_*`、`ending_acceptance_*`（只读部分）→ L4
  - `failure_endings_*`、`escape_acceptance_*`、`basic_energy_*` → L5
  - `save_upgrade_*`、`*_package_*` → L6
- 跨主题改动：在原文件加最小 case，不新开平行测试文件；新文件必须在本路回报里说明为什么不能复用。

---

## 4 验收分级

### 4.1 级别

| 级别 | 适用 | 命令 | 通过标准 |
| --- | --- | --- | --- |
| L0 文档 | 只改 `docs/` | `python3 scripts/check_public_content.py --all` + `git diff --check` | PASS |
| L1 单包 | 单包、无跨层语义 | `GOGC=50 GOMEMLIMIT=4GiB go test ./internal/engine -count=1 -timeout 10m -run '<Test>'` | 目标测试 PASS |
| L2 服务包 | 服务层行为 | `GOGC=50 GOMEMLIMIT=4GiB go test ./internal/service -count=1 -timeout 30m -run '<Test>'` | 目标测试 PASS |
| L3 整仓 | 跨层/机制/内容/前端接入 | `flock /tmp/silo40-verify.lock env GOGC=50 GOMEMLIMIT=4GiB ./scripts/verify-all.sh` | `ACCEPTANCE: PASSED` |
| D 确定性 | 任何引擎/服务状态改动 | `SILO40_DETERMINISM=1 GOGC=50 GOMEMLIMIT=4GiB go test ./internal/service -run TestDeterminismNewMonthlyBranches -count=1 -timeout 10m` | PASS + 同种子双跑一致 |

### 4.2 内存与并发约束

- 所有 Go 命令必须带 `GOGC=50 GOMEMLIMIT=4GiB`；整仓/多包必须 `-p 1`。
- **同一时刻只允许一路跑 L3 整仓**；用 `flock /tmp/silo40-verify.lock` 串行化。另一路此时只能跑 L0/L1/L2 或写代码。
- 禁止 `go test ./...` 不带 `-timeout`；禁止一次性全量并发跑 `internal/service`。
- 长测试用 `-run` 收窄；整包只在收工前跑一次。
- 管道不要吞退出码：先落盘再看码，或 `set -o pipefail`。

### 4.3 门控测试清单

| 环境变量 | 测试 | 用途 |
| --- | --- | --- |
| `SILO40_STEWARD_ACCEPTANCE=1` | `TestStewardshipAcceptanceA[2-9]` | A2–A9 黑箱纪律 |
| `SILO40_DETERMINISM=1` | `TestDeterminismNewMonthlyBranches` | 全状态确定性 |
| `SILO40_PARITY_DUMP=<abs>` | `TestParityHarnessDump` | 导出 parity（只导出） |
| `SILO40_PARITY_COMPARE=1`（新增） | parity 比对 | 基线失败置红 |
| `SILO40_MIDGAME_LEDGER=1` | `TestMidgameEventLedger` | 12 事件观测账 |
| `SILO40_MIDGAME_LEDGER_OUT=<abs>` | 同上 | 账本落盘 |
| `SILO40_ANCHOR_SPIKE=1` | `TestAnchorGateSpike` | 锚点 D 只读 spike |
| `SILO40_CLOCK_ANATOMY=1`（新增） | `TestClockAnatomy` | 时钟解剖 |
| `SILO40_ESCAPE_ACCEPTANCE_DUMP=<abs>` | `TestEscapeAcceptanceDump` | 58 条记录 |
| `SILO40_ESCAPE_UPKEEP=0` | 同上 | 纯压力臂 |
| `SILO40_ESCAPE_NO_INCITE=1` | 同上 | 不煽动对照臂 |

---

## 5 回报格式（每路结束必须给全）

不许只报"完成"。固定五段 + 两个附加项：

```markdown
## Lane LX · <主题>
- 基线：<origin/main SHA> · 分支：lane/LX-... · worktree：<path>
- 改了什么：<文件清单；每个文件一句话>
- 证据：<命令 + 退出码 + 关键数字/日志路径/截图路径>
- 遗留：<没做完的项 + 原因 + 建议归属>
- 下一步：<按依赖应派的下一路 + 为什么>
- 合并请求：<目标分支；--no-ff；合并顺序位置>
- 风险/回滚：<最坏情况；如何 revert；是否影响存档/确定性>
```

附加要求：

- "证据"必须包含至少一条**可复跑命令**和**实际读数**，不能只写"测试通过"。
- 若某项未达标，必须写"未达标 + 阻塞点 + 需要谁/什么数据"，不能写成"基本完成"。
- 若改动了玩家可见行为，必须附"改前/改后"对照（截图或 dump 数字）。
- 若触碰存档/确定性，必须附双跑结果与排除字段说明。

---

## 6 自动续派规则

### 6.1 依赖图

```
L1 ──┬──> L2 ──> L5 ──┐
     ├──> L4           ├──> L6
     └──> L3(3b/3c) ───┘
L3(3a 原型) 可立即与 L1 并行
```

- L1 是所有测量类工作的基线；没有 L1 的 parity/分布读数，L3 可以只做原型，L4/L5 只能做只读/自建 harness。
- L2 完成后 L5 才有"内容已覆盖"的前提；L2 未完成时 L5 只做怀疑税/能源的独立回归，不碰内容门槛。
- L4 的锚点移除是所有者 2026-12-02 已下裁决的执行项，不依赖新裁决；内容地平线（把游戏延长到 10–15 年）仍依赖裁决，没有裁决时只做 Phase 0 与默认关闭 spike。
- L6 必须等 L3 可构建 + L5 性能读数。

### 6.2 派工算法

1. 维护一个就绪队列：`[L1, L3a]` → `[L2, L4]` → `[L5]` → `[L6]`。
2. 当前运行路数 <2 且有就绪路：按优先级 `L1 > L3 > L2 > L4 > L5 > L6` 派一路。
3. 一路结束：
   - 先把回报写进合并说明/会话；
   - 若其完成判据全过，标记 `DONE`，按 §1.3 顺序合并；
   - 立刻从就绪队列派下一路，**不得等待人工确认**。
4. 一路阻塞（缺裁决/缺数据/依赖未合）：
   - 提交"阻塞回报"（含阻塞点、已做的只读工作、需要的输入）；
   - 标记 `BLOCKED`，**立刻派下一路**；
   - 每完成一个可派节点重新评估一次阻塞项。
5. 若所有路都 `DONE/BLOCKED`：做"收尾巡检"——清理 worktree/分支/dump、跑一次整仓 `verify-all`、更新 roadmap 的已清账表，然后停止。**不得空转。**
6. 每路最多连续占用 1 个工作周期；超过就拆成子任务或交阻塞回报，不允许长期挂着。

### 6.3 冲突时的续派

- 两路抢同一文件：按 §3.2 让一方改，另一方立即转做不冲突的子项；不让两路同时等。
- 两路改同一数值：取改动更小的一版；另一版写进回报的"遗留/备选"。
- 发现别人分支已合入同一修复：先查 `origin/main` 是否已含；已含则丢弃自己的重复提交，继续下一项。

---

## 7 单路开工清单（凌晨照抄）

```bash
# 0) 记录基线
cd /home/lnb/Silo40
git fetch origin
BASE=$(git rev-parse origin/main)
echo "BASE=$BASE" | tee /tmp/silo40-lane-base.txt

# 1) 建 worktree（以 L1 为例）
git worktree add -b lane/L1-parity-assert /home/lnb/Silo40-worktrees/lane-l1 "$BASE"
cd /home/lnb/Silo40-worktrees/lane-l1

# 2) 先读
sed -n '1,200p' docs/roadmap.md
sed -n '1,200p' docs/HANDOVER.md
sed -n '1,200p' docs/spec/unattended-6lanes.md

# 3) 自检基线（L1 除外，L1 先记录红项）
GOGC=50 GOMEMLIMIT=4GiB go build ./...
GOGC=50 GOMEMLIMIT=4GiB go test ./internal/engine -count=1 -timeout 10m

# 4) 做本路最小可交付，先提交再扩展
# 5) 收工前
GOGC=50 GOMEMLIMIT=4GiB go test ./internal/service -count=1 -timeout 30m -run '<本路测试>'
flock /tmp/silo40-verify.lock env GOGC=50 GOMEMLIMIT=4GiB ./scripts/verify-all.sh
git status --porcelain   # 只允许自己的文件
```

---

## 8 红线清单（出现即停手并回报）

1. 为了让测试变绿而改断言、删测试、加 `t.Skip`、`continue-on-error`。
2. 引入新随机源，或同种子双跑不一致。
3. 恢复 `timestampAtOrAfter(130,1)` / N9 130/1 点火 / 以"复核"保留锚点 / 新增总时长窗口 / 把"几十年"写成月数。
4. 做全局日 tick，或把资源/淡忘/渗透/NPC/权威窗口日化。
5. 给玩家添加"降低怀疑度"的动作。
6. 在无书面裁决时改平衡常数（AP、W 门、渗透窗口、E 上限、追缉速率等）。
7. 同一时刻两路跑整仓 `verify-all`，或省略 `GOGC=50 GOMEMLIMIT=4GiB -p 1`。
8. `git add -A`、清理/改写别人的 worktree、覆盖他人未合并改动。
9. 把"能 build"当"能玩"、把"日志有数"当"断言通过"、把"t.Logf 不红"当"验收通过"。
10. 在回报里只写"完成"而不给命令、读数、遗留与下一步。

---

## 9 快速参考

- 整仓验收：`./scripts/verify-all.sh`（内部已设 `GOGC=50 GOMEMLIMIT=4GiB -p 1`，`-timeout 30m`）。
- 确定性：`SILO40_DETERMINISM=1 go test ./internal/service -run TestDeterminismNewMonthlyBranches -count=1`。
- A2–A9：`SILO40_STEWARD_ACCEPTANCE=1 go test ./internal/service -run 'TestStewardshipAcceptanceA[2-9]' -count=1`。
- 中期账：`SILO40_MIDGAME_LEDGER=1 go test ./internal/service -run TestMidgameEventLedger -count=1 -v`。
- 锚点 spike：`SILO40_ANCHOR_SPIKE=1 go test ./internal/service -run TestAnchorGateSpike -count=1 -v`。
- 58 局：`SILO40_ESCAPE_ACCEPTANCE_DUMP=/tmp/silo40-escape.json go test ./internal/service -run TestEscapeAcceptanceDump -count=1`。
- 纯压力臂：`SILO40_ESCAPE_UPKEEP=0 SILO40_ESCAPE_ACCEPTANCE_DUMP=/tmp/silo40-escape-pressure.json ...`。
- 前端：`npm --prefix frontend install && npm --prefix frontend run build`；原型：`python3 -m http.server -d docs/research/30-game-interaction-redesign/prototype 8000`。
- 构建：`wails build`（产物 `build/bin/silo40`）；启动：`./start-playable.sh`。

---

## 10 已知风险与登记（执行者必须在回报里逐条回答）

| 风险 | 现状 | 要求 |
| --- | --- | --- |
| 锚点移除后 idle 局永不结束 | 未实测，移除后才知 | L4 必须 ≥5 种子跑 idle 到结算或 1200 月护栏；撞护栏就如实写"永不结束"，**仍保持移除**；真实对局也要抽测，不能只测 idle |
| 移除锚点导致旧基线/分布全部作废 | parity、58 局、70 局都依赖 `Silo1Destroyed` | L1 重建 parity；L4 重跑矩阵；旧读数标记作废，不得与旧结论直接对比 |
| TIME/《深闭》只在锚点存在时可达 | 29 号卷 D spike：到锚点的 10 局里 9 局《深闭》、TIME 0 | L4 必须给出移除后各线可达性；不可达就登记并交 L2 补内容/硬事实，不得恢复锚点 |
| 移除后其他硬事实提前收束（如 FRACTURE） | Game B 实测 127–222 月 | L4 记录新 P50/P90；不得把新数字当"自然窗口"写死 |
| 31 号卷未跟踪 | `docs/research/31-day-granularity-and-natural-window.md` 当前未入库 | 本次提交一并纳入；后续修改走 L4 |
| 开发期 AP=10000 | ADR-0023 脚手架 | 不是平衡结论；L5 读"太容易/太难"时必须标注"开发期 AP" |
| 怀疑度永久税 | 未修 | L5 修根因；不得抬门槛或给玩家"降怀疑"动作掩盖 |
| 中期 2 事件结构性不可达 | `archive_access_trail`、`info_fact_fading` 0/12 | L2 修或明确登记；不得把"不可达"静默成通过 |
