# 架构决策记录（ADR）

回答"为什么这么定"：每条裁决的背景、决策本身、被否掉的替代方案、代价。编号按裁决时间先后（0001 最早）；日期列为裁决落入文档或代码的落地日期，两者不一定同日。

## 与知识库的分工

- 知识库八份主题文档回答"**现在是什么样**"，不把旧设计稿或已作废基线写成现状。
- ADR 回答"**为什么这么定、当时否掉了什么、代价是什么**"。
- ADR 不重复机制说明；需要机制细节时引用对应主题文档或设计文档，自己只写决策与理由。
- 决策的现状描述以主题文档与代码为准；ADR 只保留决策过程，决策被取代时新记一条并把旧条标注"被取代"。

## 模板

新决策按 [TEMPLATE.md](TEMPLATE.md) 补录：一条决策一个文件，一眼读完，不抄设计细节。取代更早裁决时写清取代了什么。

## 索引

| 编号 | 标题 | 状态 | 日期 |
| --- | --- | --- | --- |
| [0001](0001-silo1-scripted-reaction.md) | Silo 1 反应暂作看情况触发的脚本 | 已接受 | 2026-11-14 |
| [0002](0002-public-content-copyright.md) | 公开内容只保留原书人物与情节（版权口径） | 已接受 | 2026-11-14 |
| [0003](0003-relic-catalog-external.md) | 遗物清单外置为数据文件 | 已接受 | 2026-11-15 |
| [0004](0004-witness-achievement-tree.md) | 国策树即成就系统（the Witness） | 已接受 | 2026-11-15 |
| [0005](0005-judicial-not-mayors.md) | 司法部不归市长 | 已接受 | 2026-11-14 |
| [0006](0006-spillover-as-fallback.md) | 外溢是逃跑失败后的退路 | 已接受 | 2026-11-15 |
| [0007](0007-weighted-random-stance.md) | 市长与 IT 的立场由带权重的随机决策产生 | 已接受 | 2026-11-15 |
| [0008](0008-escape-gate-to-outcome-layer.md) | 逃离的顶层一致门降为结果层 | 已接受 | 2026-11-15 |
| [0009](0009-intel-fading.md) | 情报会淡忘 | 已接受 | 2026-11-15 |
| [0010](0010-player-as-intervener.md) | 玩家是干涉者，不是指挥者 | 已接受 | 2026-11-15 |
| [0011](0011-opening-bias-needs-test-retuning.md) | 开局偏向必须与可玩路线测试重调同时落地 | 已接受（重调义务条款被 [0020](0020-pre-release-consumables-no-retune-obligation.md) 调整） | 2026-11-15 |
| [0012](0012-world-countermeasures-read-public-facts-only.md) | 世界的反制只读公开事实、只产成本、藏在日常小动作里 | 已接受 | 2026-11-15 |
| [0013](0013-negotiation-changes-blocking-not-victory.md) | 谈判/妥协只改变谁在阻碍谁，不产生胜利 | 已接受 | 2026-11-15 |
| [0014](0014-countermeasures-cost-suspicion-org-only.md) | 反制只抬成本与风险、不困死玩家；怀疑度只由组织行为驱动，不由囤积驱动 | 已接受 | 2026-11-15 |
| [0015](0015-silo1-blackbox-learning.md) | Silo 1 黑箱学习：风险度驱动隐藏量，1 号只凭信念摸索 | 已接受 | 2026-11-15 |
| [0016](0016-it-blindspot-cultivation.md) | 底下 IT 盲区经营：带权重随机决策、偏置注入既有观测管线、拆穿慢累积 | 已接受 | 2026-11-15 |
| [0017](0017-no-backward-compat-before-release.md) | 正式上线前不承担向后兼容义务（存档走硬切断） | 已接受 | 2026-11-15 |
| [0018](0018-unified-actor-player-as-representative.md) | 后端无玩家/NPC 之分：共用 Actor 接口，玩家即代表人物 | 已接受 | 2026-11-17 |
| [0019](0019-safeguard-from-accumulation-to-assignment.md) | safeguard 由后果累加改为 1 号指派基线（Go 累加点变观测输入，DEATH 硬线保留） | 已接受 | 2026-11-15 |
| [0020](0020-pre-release-consumables-no-retune-obligation.md) | 上线前种子调优等消耗品不承担即时重调义务（漂移落欠账，重调须所有者裁决） | 已接受 | 2026-11-19 |
| [0021](0021-forgetting-rate-adjudication.md) | 恒定淡忘速率定标 0.005/月（同种子双速率对照 47 项验收裁决，0.01 落选并清理对应分支与 worktree） | 已接受 | 2026-11-26 |
| [0022](0022-no-duration-window-settle-on-terminal-event.md) | 游戏不设时长窗口：终局事件发生即结算（96 月不是标准窗口，也不以别的月数顶替） | 已接受 | 2026-11-29 |
| [0023](0023-dev-stage-mechanics-must-not-block-content.md) | 开发阶段机制不得成为内容进度的阻碍（平衡门槛先放开，玩家 AP 拉到开发值） | 已接受 | 2026-12-01 |

## 维护约定

1. 一条裁决一个 ADR，原子提交；新裁决取代旧裁决时新记一条，旧条状态改"被取代"并链接新条，不改写旧条原文。
2. 裁决正文必须先落在设计文档或代码里，ADR 是补录索引，不做裁决的唯一载体。
3. 机制细节进对应主题文档，ADR 只引用不复制；发现 ADR 与现状冲突时以代码为准修正。
