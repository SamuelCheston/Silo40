# Silo40 搁置收尾（2026-12-06）

> 生成时间：2026-12-06（Asia/Shanghai）。项目处于搁置状态，本文件为收尾记录。
> 上一份交接 [2026-12-02-handoff.md](./2026-12-02-handoff.md) 仍有效，但其中"本机主工作树 detached / 落后 55 提交 / 分支散乱"的现场描述已过时：主仓已归位 `main`，26 个 worktree 与 50 个本地分支已清理。
> 全量备份（含被清理前的所有 refs 与 stash）：`/home/lnb/Silo40/.git/backups/cleanup-20261206/`（all-refs.bundle 校验通过）。

## 1. 本轮合入 main 的内容（--no-ff / cherry-pick）

| 来源 | 内容 | 说明 |
| --- | --- | --- |
| `lane/L4-clock-anatomy` | 31 号卷 §13 时钟解剖实测；`clock_anatomy_test.go`（门控 `SILO40_CLOCK_ANATOMY=1`，默认不跑）；`anchor_removal_regression_test.go`（常驻回归锁，默认跑） | 锚点移除行为锁：无操作局推进 97 tick 不得出现日历覆灭/结算 |
| `lane/L5-balance-readout` | 12 号卷新增 §10.2.5「58 局 dump 只读汇总」 | 与 main 已有的 §10.2.4 L1 常驻读数分节共存，口径不同均保留 |
| `lane/L3-replace-shell` | 前端中文化补差、六块界面去留审计（30 号卷 05 分册）、12 月 smoke 截图 | 桌面 Wails 壳重打包仍是遗留 |
| `lane/L6-release-eng` 之 `e143311` | `test(save)`: 锁定 v7–v14 调试迁移链每步写固定版本 | 仅 cherry-pick 该常驻回归加固；其余发布工程打包文档随分支删除（搁置后发布准备无意义） |

## 2. 判定不合入并回退的内容（关键裁决）

- **`lane/L5-suspicion-rootcause`（怀疑税根因修复）— 曾合入后回退**。
  理由（实测证据）：合入后整仓 `verify-all` 的 `internal/service` 有 5 个常驻验收测试失败——
  `TestRiftRuleOfLawReachable` / `TestSkilledStrategyReachesFirstTierAndCovenant` / `TestRebellionLineCooperateStanceWitness` / `TestEscapePreparationGradientNotReversed` / `TestTerminationChannelCountermeasurePlayableFromNewGame`。
  行为归因成立：revert 该合并后 5 项全绿（55s 定向复跑）。修复改变了 IT 反查触发与怀疑累积节奏，同种子长局轨迹偏移，main 校准基线（`1aac499c…` / dd2adb0 读数）随之失效。
  且 SPEC 判据本就未成立（克制线《除名》36/58 ≥ 18/58）。按纪律"不放宽既有断言、动常数前停手"，修复保留在 `origin/lane/L5-suspicion-rootcause`（合并前 tip `11b41be` 与入库尝试均可从备份 bundle 恢复），重启时须连同重定标一起裁决。
- **`test/ending-reachability-census` — 曾合入后回退**。main 已含更新版本的普查测试（含 `actionForCard(svc,…)` 新签名），分支为旧版重复，合入即重复声明编译失败，无净新增。
- **`feat/suspicion-countermeasure` — 不合入、删除**。给玩家加反调查克制动作 + 改平衡常数，违反所有者明令（不得做玩家反制动作实现、动常数须先确认），且 12-02 交接记录该线判据未成立。
- **`feat/content-audit-ap-baseline` — 不合入、删除**。dev 开关延迟全部结局的审计脚手架，项目搁置后不再需要。
- **`feat/y130-legal-paths`、`lane/L6-release-eng`、`integration/l3l6`、`feat/l3-engine-readonly`、`lane/L3-table-shell`、`feat/interaction-paradigm-research`、`docs/*`、`feat/ending-census` 等 — 删除**。内容或已在 main（含补丁等价），或净新增仅剩发布打包准备文档（随搁置作废）；逐支经 `git cherry` / 三点 diff / 正反 diff 核实，全量 ref 在备份 bundle 内可恢复。

## 3. 搁置时仍未关闭的缺口（重启前置，照实登记）

1. **结局分布偏置**：`r045` 常规臂《除名》36/58、18/58 跑满 1200 月不结算（被动玩法缺乏终点），见 12 号卷 §10.2.5 与 12-02 交接 §3.1/§3.2。
2. **TIME《无人裁决》结构性不可达**：恢复条件已登记（31 号卷 §11.5），须真实新局非日历事实源，不得 fixture 冒充。
3. **L5 怀疑税与重定标绑定**：见上节裁决；重启须"修复 + 重定标基线 + 58 局复测"一体裁决，判据不过按 SPEC 停手。
4. **桌面 Wails 壳未按新前端重打包**；`frontend/dist` 未构建时 `go build ./...` 在 embed 处失败为既有基线状况。
5. **品牌 V22–V24（家族测试/商标检索/法务审批）PENDING**，需人工。

## 4. 门禁与现场

- 整仓验收唯一入口：`./scripts/verify-all.sh`（build → vet → `go test -p 1 -count=1 -timeout 30m`，内置 `GOGC=50 GOMEMLIMIT=4GiB`；跑前确认全机仅一路 `go test`）。**本轮收尾最终读数：ACCEPTANCE PASSED（build 5s / vet 2s / test 1228s，2026-12-06，`GOGC=50 GOMEMLIMIT=4GiB -p 1`）**。
- 前端门禁：`npm --prefix frontend run build`（本轮通过）；5 步自动验收 `test:acceptance` 需在浏览器/无头宿主环境重启。
- 本机保留区（勿删）：`/home/lnb/Silo40-Backup`（11-29 独立内容档案）、`/home/lnb/Silo40-data`（非 git 数据目录）、`.git/backups/cleanup-20261206/`。
