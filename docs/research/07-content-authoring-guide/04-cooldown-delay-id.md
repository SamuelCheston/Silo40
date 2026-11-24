# Silo40 内容作者手册 · 冷却、延迟与事件 ID 解析

> 拆分自 [Silo40 内容作者手册](../07-content-authoring-guide.md)；目录、章节映射与出处见该索引。

## 6. 冷却与延迟

- `fire_mode: "REPEATABLE"` + `cooldown_months`：按游戏时间戳强制（30 天/月），冷却内条件
  满足也不触发。可从以下档位开始 sim 校准：小麻烦 cd 3–4、中等 cd 6、大灾 cd 9–12、
  唯一事件 `ONCE`。
- `schedule_event(event_id, N)`：N 个月后**无条件**派发目标事件（不检查其触发条件），
  走 `delayTasks` 队列。约束与语义：
  - `delay_months > 0`（校验强制；跨堡延迟用 `cross_signal`，它允许 0）；
  - **入队后不可取消**——服务层没有任何取消路径，排下去的事一定会发生。设计延迟链时
    把"中间状态被别的事件改变"当作正常输入，不要指望能撤回；
  - 仅限本堡（拒绝非 self scope）；同月到期任务按创建序号确定性排序；
  - 派发**不检查**目标事件触发条件，所以纯调度事件必须写
    `script.canTrigger: return false`（见 §3）防止被月度评估提前点燃。
  用于延迟代价链：`silo1_ultimatum → ultimatum_aftermath(+3 月)`、
  `materials_cannibalization → lower_deck_collapse(+4 月)`。
- `deadline_year`/`deadline_month`：到点强制拉起兜底（见 §2），与延迟队列互补——
  前者保证"至少发生一次"，后者保证"N 月后必然发生"。
- **时间窗约束**：默认收局 = Y122M1 开局 → Y130M1 `silo1_destroyed_signal` → TIME 结局，
  约第 97 个月。这是内容触发落点，不是游戏窗口长度（窗口以几十年为单位，单局以 VictoryStatus
  收尾，验收循环上限只作防死循环护栏）。所有事件与延迟落点必须在 Y130 前；延迟档用 2–3 月（短）/ 4–6 月（中），
  且发起时机不晚于 ~Y128。
- **第 N 次质变**：`script.apply` 读 `ctx.runtime.trigger_count`（本次触发后的累计次数，
  首次=1）分支，范例 `events/special/materials_cannibalization.js`（第 5 次起出事故）。
- 密度预算：大事件 ≤1 个/月（脚本里程碑间隔 ≥3 月）；新增循环事件合计 ≤ ~0.55 次/月。

## 7. 事件 ID 与 `schedule_event` 解析

- `schedule_event` 与状态查找按 `EventID` **首个匹配**解析（`findContentDefinition`）：
  ID 重复 = 静默影子覆盖。防呆闸会报重复（`TestContentGuardEveryEventLoadsValidAndTriggerable`）。
- 运行时事件名 = `category:event_id`（如 `crisis:purge_backlash`）；`script.apply` 的
  `emit` 与 `event_triggered` 匹配都用这个名字。
- `event_triggered` 订阅链：订阅源有两类——父事件总线名（`category:event_id`）与
  完成键命名空间（`completion:<key>`，如 `completion:player_action:action_share_info`，
  由 `player_action_complete` 效果发布）。任一发布 → 订阅者立即评估跟随触发（同 tick）。
- 带 `event_triggered` 的定义**不再被月度评估通道排除**（硬伤 #1/#2 修复）：即使同 tick
  唤醒失败，月度通道仍会补评估，纯事件链不会因单次错过而永久死锁。历史上"订阅延迟
  队列派发的事件 → 空指针崩溃"的路径已由 `51d312f` 防护并有回归锁（见 §12 坑 5），
  可以正常订阅。

