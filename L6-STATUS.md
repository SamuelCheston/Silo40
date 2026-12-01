# Lane L6 · 发布工程 · STATUS（接手补派 2026-12-02）

- 基线：origin/main=44d6502 · 分支：lane/L6-release-eng · worktree：/home/lnb/Silo40-worktrees/lane-l6
- 接手安全门：工作树干净；最近文件改动 2925s 前（>180s，原 L6 未醒，可接手）；available 7GiB（≥3GiB）。
- 本会话未跑 `./scripts/verify-all.sh` / `go test ./internal/service` / `go test ./...`（L4 正独占整仓，load≈12）。

## 已完成（本会话）

1. **重打 Linux amd64 包**（任务 A 核心缺口）：原 `/tmp/silo40-release-l6/silo40-linux-amd64.tar.gz`
   构建于 fbc15cb 之前，包内 README 缺「GTK3/WebKitGTK 4.1 依赖说明」、PLAYTEST 缺「发布前验证清单」。
   按 README 记录的配方从当前 worktree 重打；二进制与 events 未变（BuildID `b56c9341…` 与 build/bin/silo40
   同源；events 238 文件与源码 `diff -rq` 为空），仅同步最新文档。
   新 tar.gz sha256 = `748d3ee66f8f21396906d94b5bde5cb7fc5a45a81c439a89bd6b2474d92cb2af`。
2. **包体齐全性核对**：包含 `silo40` + `events/`(238) + `start-playable.sh` + `README.md` + `PLAYTEST.md`；
   README 含 GTK3/WebKitGTK 4.1 依赖说明；`start-playable.sh` `bash -n` 通过；`ldd` 解析
   `libgtk-3.so.0` / `libwebkit2gtk-4.1.so.0` 无缺失（印证依赖说明属实）；包内 `action_gates.json`
   含 `action_gather_info` / `arrival` / `first_signal`。
3. **上手路径包体级核对**（任务 B，用已有证据，未假装跑通）：`/tmp/silo40-inv` 为 idle 局——
   启动首启日志正常、debug 端口就绪（冷启动 682ms，见 /tmp/silo40-perf-l6.log）；开局 `create.json`
   显示 `available_actions` 仅 `action_gather_info`，印证 PLAYTEST「开局只出现 Gather Info」；
   `ticks.csv` 跑 97 个月结到结局，`data/silo40.db` 落库 1.2MB。
4. **文档防过期**（任务 C）：README 打包段补一行「文档改动后必须重打 tarball」提醒；
   `CurrentSaveVersion=17` 与代码（`internal/model/models.go:86`）及 README/PLAYTEST/KNOWN_GAPS 三处一致。

## 补派核对（只读 · 零计算，2026-12-02）

> 约束：L4 独占 `./scripts/verify-all.sh`、load≈12/12，本会话仅做只读核对 + 文档落盘，
> 未跑任何 go build / go test / wails build / npm / 58 sweep / 整仓验证；未改 `internal/` 代码。

核对命令与结论：
- `git status --porcelain`：动手前工作树干净，分支 `lane/L6-release-eng`。
- 读 `internal/model/models.go:86`：`const CurrentSaveVersion = 17`。
- 读 `internal/service/save_upgrade.go` + `app.go:65-128`：升级链为 legacy→v1→v2→v3→v4→v5 与
  v7→v8→…→v14→v15，止于 `UpgradeV14ToBlackBoxSave`（v14→v15），无 v15→v16 / v16→v17 步；
  v7–v14 链注释明确标注仅服务调试复现。
- 读 `internal/service/game_service.go:1199-1208`：v5 / v6 显式拒载，其余 `SaveVersion != 17`
  一律拒载 → v15 / v16 硬切断拒载成立。
- `test -e build/bin/silo40`：存在；`bash -n start-playable.sh`：语法通过（exit 0）。
- `ldd build/bin/silo40`：解析出 `libgtk-3.so.0`、`libwebkit2gtk-4.1.so.0`、
  `libjavascriptcoregtk-4.1.so.0`、`libsoup-3.0.so.0`，无 `not found`；与 README L48/L65/L80
  的 GTK3 + WebKitGTK 4.1 依赖说明一致。
- 文档引用核对：README / knowledge/07 提到的 `TestUpgradeStepsWriteFixedVersions` 真实存在
  于 `internal/service/save_upgrade_test.go:1187`，引用无误。

漂移点：无。`README.md` / `PLAYTEST.md` / `KNOWN_GAPS.md` / `knowledge/07-save-compatibility.md`
四处对 `CurrentSaveVersion=17`、v7–v14 调试迁移链、v15/v16 拒载的声明均与代码一致，未做任何文档修改
（不为凑提交编造改动）。

## 未完成 / 待后续（诚实标注，未假装跑通）

- **首个动作实跑 + 中文回执 + 截图**：`/tmp/silo40-inv` 是 idle 局（只 tick 未执行玩家动作），缺这一项实证。
  需在**机器空闲**（L4 释放 verify-all、load 降下来）且有显示器会话时补跑：启动 → 执行 action_gather_info
  → 核对回执为中文 → 推进 1 月 → 截图。当前 load≈12、L4 独占整仓，按 §4.2 不启动 GUI 争用。
- **性能预算**：15 年一局 28.5s（load≈13 下测，超 20s 预算，需空闲机复测）；月 tick p95 182ms 达标；
  58 sweep、整仓 verify-all 本会话均未跑（L4 独占）。复跑命令见 /tmp/silo40-perf-l6.log。
- 已知偏差（归 L3 前端，不阻塞打包）：顶栏 `Year 122 Month 1`、部门名 `Mayor/IT/...`、`COMMONER CLASS`
  等仍有英文标签（PLAYTEST 已登记）。

## 下一步（给 coordinator）

L4 释放 verify-all 后，L6 在空闲机补做：①首个动作实跑 + 截图；②15 年一局空闲复测（目标 ≤20s）；
③58 局 sweep（≤15min）；④整仓 `verify-all`。四项到位后 L6 完成判据 1/3/4/5 才齐，再申请合并。

## 发布漂移补记（2026-12-02 05:22，Asia/Shanghai）

- 范围澄清：上次“无漂移”仅指**包内二进制 / README / PLAYTEST 与 L6 自身一致**，不是与 L3 产品壳一致。
- 只读核对 L3 `466e682`：其已接入议事桌三栏新壳及引擎只读投影；当前 L6/现有发布包缺少对应新前端与
  `GetAgendaView`、`GetPendingConsequences`、`GetPendingConsequencesFiltered`、`GetEventHistoryBefore`
  等只读绑定及服务端能力，不能仅靠同步文档作为新壳发布物。
- 包内 PLAYTEST 仍是旧 UI 口径，须在 L3+L6 整合树中随新壳更新；当前 L6 代码仍是旧壳，本次不提前修改
  README/PLAYTEST，避免文档与代码不一致。包内 `events/` 与 `start-playable.sh` 相对 L6、L3 均无漂移。
- `/tmp/silo40-perf-l6.log` 的既有构建、冷启动与 tick 数据属于旧二进制，不能作为 L3 新壳的验收证据。
- 后续顺序：先由协调方准备 **L3+L6 干净整合树**，再等待资源窗口重新构建 frontend/Wails、重打包并执行
  整仓与桌面包验收；完整只读核对见 `/tmp/silo40-l6-readonly-audit.md`。

## 补派只读复核（2026-12-02 05:43，Asia/Shanghai）

- 本次仅核对发布输入，未运行 Go 测试、`verify-all`、前端构建、E2E 或 Wails 构建；当前另有 L1 整仓验收与两路定向测试。
- L3 发布输入已由上次记录的 `466e682` 前进到 `71865d7`：新增 `dc16d33`（结局地平线置信度/越阈状态、事件真实游标翻页）与
  `71865d7`（`frontend/e2e/acceptance.mjs` 关键路径自动验收）。整合树必须包含这些提交，不能沿用旧基线重打包。
- L3 记录的自动验收已连续两次通过，覆盖开局、3 条指令、结束本月、已结算事件翻页与结局解释；这是浏览器/无头宿主证据，
  **不替代** L6 的桌面包启动、存档恢复、性能与整仓验收。
- `npm --prefix frontend run test:acceptance` 默认会执行 `go build`、启动宿主与 Chromium；当前资源窗口不补跑，待整仓锁释放且负载下降后，
  在 L3+L6 整合树上与桌面验收一起排队。现有 tarball 仍按上一节结论视为旧壳，未宣称已发布新壳。
