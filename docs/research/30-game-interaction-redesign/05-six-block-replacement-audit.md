# 五、3c 替换前端：现有六块界面逐块审计

> 日期：2026-12-02
> 基线：`origin/main` = `c3b92258ed9f1975f6478a7635cbdc663ed2e498`
> 分支：`lane/L3-replace-shell` · worktree：`/home/lnb/Silo40-worktrees/lane-l3c`
> 边界：只改 `frontend/**` 与本目录文档；未改 Go、未跑任何 Go 构建/测试、未改门槛或随机源。
> 上游：[01-current-state.md](./01-current-state.md) §3（六块实机观察）、
> [04-product-shell-decisions.md](./04-product-shell-decisions.md)（产品壳落地记录）。
> 本卷是追加审计，**不覆盖** 01–04 旧卷。

## 1. 六块的去留

01 号卷按实机界面把主界面拆成六块。下表逐块给出「保留 / 删除 / 替换」、理由与当前落点。

| # | 现有块（01 号卷） | 决定 | 理由 | 现在在哪 |
| --- | --- | --- | --- | --- |
| 1 | 顶栏：年/月、驻地、合法性、叛乱、人口、能源、材料、补给、AP、猜疑、威望、宣传 | **替换** | 十二个数字平铺没有主次，玩家不知道先看什么；英文/缩写混排 | 4 个核心读数（合法性、叛乱、补给、怀疑）+ 本月指令预算 + 年月/驻地/原型/种子；其余收进「态势」抽屉。见 `frontend/src/components/TopBar.tsx`、`frontend/src/game/derive.ts` `headMeters()` |
| 2 | 顶栏下一行「结论式反馈」（一条橙色长句） | **删除** | 反馈与点击位置脱节，滚动后看不见；无法回答「是哪条指令造成的」 | 删除整行。动作结果改为卡内就地回执（执行前 → 执行后差值 + 连锁反应），月结改为散会分组。见 `frontend/src/components/AgendaColumn.tsx` `ReceiptBlock`、`frontend/src/components/SettlementScreen.tsx` |
| 3 | 左栏上部「这一局在走什么」：阶段说明、三条判据、每条判据的「还差」 | **替换** | 像验收清单而不是局势；首屏被静态说明占据 | 首屏不再显示判据清单；主线、判据与信息链收进「态势」抽屉。见 `frontend/src/components/DetailSheet.tsx`「主线 / 信息链」 |
| 4 | 左栏中部「见证者树」：多分支、几十节点、大量「还差」 | **保留信息、替换呈现** | 信息本身是审计资产，但不可点、不能解释，且长期占据首屏 | 收进「态势」抽屉，只展示被事实点亮的节点，明确标注「点亮的是事实，不是按钮」。见 `frontend/src/components/DetailSheet.tsx`「见证者树」 |
| 5 | 左栏下部「地堡剖面」：精英/平民两级、九部门、人口 | **替换** | 静态剖面只是装饰，不能点、不能解释 | 改为九个可点的部门座位，显示状态、阶层、人口、戒备、恐慌、成熟/过线事实与玩家印记。见 `frontend/src/components/SeatColumn.tsx`、`frontend/src/game/derive.ts` `buildSeats()` |
| 6 | 右栏「特工行动台」：动作清单、目标、碎片、执行、推进 1 个月、保存 | **替换** | 只是动作清单，没有「本月只能做几件事」的取舍；反馈不在操作处 | 改为「本月议程（局势卡 + 每卡真实选项）+ 三枚指令预算 + 后果时间轴（待结算/最近发生/外部风声）+ 结束本月」。见 `frontend/src/components/AgendaColumn.tsx`、`frontend/src/components/TimelineColumn.tsx`、`frontend/src/App.tsx` |

补充：04 号卷把第 3、4 块合并为「左栏主线 / 见证者树」，另列「情报与故事记录」。按同一口径，
「情报与故事记录」的处理是 **保留信息、替换呈现**：散会页按来源分组，外部风声进时间轴，
完整记录进「态势」抽屉；不删除审计信息，也不把长句直接铺给玩家。

## 2. 顶栏指标：收敛到 4–6 个

- 顶栏当前固定显示 **4 个读数卡**（合法性、叛乱、补给、怀疑）+ **1 个本月指令预算**，
  合计 5 个指标块，落在 4–6 个的目标区间内。
- 能源、材料、人口、凝聚力、部门张力、历史包袱、威望、宣传、1 号曝光、驻地曝光、
  主线/信息链/见证者树/事件记录全部收进「态势」抽屉（`DetailSheet.tsx`）。
- 实现位置：`frontend/src/game/derive.ts` `headMeters()` 只返回四项；`TopBar.tsx` 渲染
  `meters` 与 `slotbar`。**本轮未新增/删除顶栏读数**，只核对并记录现状。

## 3. 中文化收口

### 3.1 已确认不存在的中英混排（历史偏差）

L6 的旧发布包曾登记「顶栏 `Year 122 Month 1`、部门名 `Mayor/IT/...`、`COMMONER CLASS`」。
在当前 `frontend/src` 中逐项核对：

- 年月：`yearLabel()` / `isoMonthLabel()` 输出 `122 年 1 月`（`frontend/src/game/derive.ts`）。
- 部门名：统一走 `professionLabel()`，`Mayor → 市长办公室`、`IT → IT 部` 等
  （`frontend/src/logic/labels.ts`）；座位、目标选择、散会、回执全部使用该映射。
- 阶层：`CLASS_LABELS` 把 `ELITE/COMMONER` 映射为 `精英层/平民层`（`derive.ts`）。
- `frontend/src` 中已无 `Year <数字>`、`COMMONER CLASS`、`ELITE CLASS`、`SOCIETY RANK`、
  `INTEL FRAGMENTS` 这类玩家可见英文（`DEPARTMENTS` 仅为开局页内部常量名，不渲染）。

### 3.2 本轮修掉的残留英文

1. **事件来源标签**（右栏「最近发生」每条的来源行）。
   旧实现只映射了部分 `source`，像 `OPERATION_REPORT:STATION`、`CROSS_EFFECT:SILO40`、
   `SHADOW:IMPRINT`、`SILO1_STEWARD:...` 会原样显示英文内部标识；未知来源也会回退成原始英文。
   现改为：已知前缀全部中文（你的分享/你的探查/你的行动/驻地行动回执/1 号行动回执/跨堡影响/
   影子行动/1 号管控/内容事件等），**未知来源统一回退「来源未记录」**，不再把内部键名给玩家。
   见 `frontend/src/components/TimelineColumn.tsx` `sourceLabel()`。

2. **引擎文案里的 `Silo N`**。
   1 号行动描述仍写「`Silo 1` 叛乱…」。展示层 `zhText()` 新增
   `Silo <数字> → <数字> 号地堡`，不改引擎文本；动作说明、待结算后果描述、事件记录描述、
   行动回执消息、月度故事正文都走同一转写。见 `frontend/src/game/derive.ts` `zhText()`。

3. **回执与月度故事同口径**。
   行动回执 `message`、连锁反应 `description`、月结故事 `description`、右栏事件/后果描述
   统一经过 `zhText()`，避免同一句话在回执里中文、在月结里英文。涉及
   `frontend/src/App.tsx`、`frontend/src/game/derive.ts` `groupStories()`、
   `frontend/src/components/TimelineColumn.tsx`、`frontend/src/components/DetailSheet.tsx`。

### 3.3 本轮增补：引擎文本兜底转写

3.2 处理的是「界面自己拼出来的英文」；本轮再把「引擎原文里夹带的英文」在展示层兜住，
避免同一句话在回执里中文、在故事/历史里英文。全部集中在 `frontend/src/game/derive.ts`：

- **部门名**：`zhText()` 现在把 `Mayor / Judicial / IT / Police / Medical / Supply /
  Mechanical / Mines / Agricultural` 转成中文部门名；按长词优先且用词边界，
  不会误伤 `Mayor_1`、`Supply_2` 这类素材键；已有「IT 部」不会被二次替换成「IT 部 部」。
- **历法**：`Year 122 Month 1 → 122 年 1 月`，覆盖引擎内容/故事/回执里的英文年月写法。
- **阶层**：`COMMONER CLASS / ELITE CLASS / SOCIETY RANK: ELITE|COMMONER` 与裸
  `COMMONER/ELITE` 统一为「平民层/精英层/平民阶层/精英阶层」；`classLabel()` 同时
  兼容 `class_type` 字段直接下发 `COMMONER CLASS` 的情况。
- **驻地占位名**：`placeLabel()` 把建档占位 `ASSIGNED_STATION` 兜底为「驻地」，
  顶栏、保存回执、结局页不再裸露占位符。

应用边界：动作说明/预计效果/已知风险（`makeOption`、`buildAgendaFromView`）、
策展卡标题与正文、动作回执 `message` 与连锁反应、月度故事正文（`groupStories`）、
右栏待结算后果/最近发生、态势抽屉的事实/主线/见证者树/事件记录、结局页旁白与回放。
只改展示字符串，不改 action id、键名、结算与随机源。

## 4. 锁定态、死按钮与回执语言

- **锁定态只报真实未满足条件**：`AgendaColumn.tsx` `executeReason()` 只按真实状态返回原因：
  正在结算、本月已写入、指令用尽、引擎 `enabled=false` 的 `disabled_reason`、未选部门/资源/材料。
  没有「装饰性禁用」；引擎拒绝时回执标题为「引擎拒绝这条指令」，正文是引擎返回的中文原因。
- **无死按钮**：`frontend/src` 内所有 `<button>` 均有 `onClick` 或明确 `disabled` 条件；
  未发现空处理器。调试模式下「存档」按钮禁用是真实条件（引擎进程自动落盘），
  并带 `title` 说明；不是假按钮。
- **不加教程弹窗/强制引导**：开局页与议事桌均无 modal 教程；空状态、禁用原因由界面就地说明。

## 5. 验证

```bash
cd /home/lnb/Silo40-worktrees/lane-l3c
npm --prefix frontend run build
# exit=0；tsc 无错误；vite 产出 dist/index.html + assets（294.72 kB js / 25.13 kB css）
```

只读核对：

```bash
grep -rnE "Year [0-9]|COMMONER CLASS|ELITE CLASS|SOCIETY RANK|DEPARTMENTS|INTEL FRAGMENTS" frontend/src
# 仅命中 derive.ts 里解释转写的注释与 StartScreen.tsx 内部常量名 DEPARTMENTS，均不渲染为玩家文本
grep -n "return source ||" frontend/src/components/TimelineColumn.tsx
# 无命中：来源标签不再回退原始英文
```

未跑：任何 Go 构建/测试、`verify-all`、`wails build`（本路约束；且机器上 L2 全量
`go test ./...` 与 L5 两个 probe 正在运行）。浏览器 12 月 smoke 本轮未跑，
沿用 04 号卷已记录的验收结果与截图。

## 6. 遗留

1. 浏览器 12 月 smoke 与 1280×720 / 1920×1080 截图未在本轮重跑；代码改动集中在展示层转写，
   构建通过，但**未做视觉回归**。建议在资源窗口空闲时补跑
   `npm --prefix frontend run test:acceptance`（会 `go build` 宿主并发起 Chromium，需等 Go 负载释放）。
2. 「存档」在调试模式下禁用只靠 `title` 说明；若后续要求所有禁用态都可见解释，
   可把调试模式的按钮文案改为「自动存档」——本轮未改，避免超出 3c 范围。
3. 结局页历史引导等级仍显示引擎的 `A/B/C/D` 字母；这是等级记号，不是英文标签，本轮未改写为中文。
