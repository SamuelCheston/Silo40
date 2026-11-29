# Silo40 结局线：剧情台阶与事件链

> 日期：2026-11-14
> 性质：剧情与事件链设计，不包含代码、事件文件、配置或数值改动。
> 范围：玩家作为 Silo 40 外派特工进入的随机驻地（2–17 号）；Silo 18 正典人物、事件时序与独立结局不接入随机驻地收束。
> 本文件只作索引。各分册只讲一个主题，可独立阅读；交叉引用以相对链接为准。

## 裁决口径（本卷共同遵守）

1. **相对历**：开局为 Y0，不对齐原著绝对年份；2301→2345 只存在于前史。
2. **三个剧情锚点**：朱丽叶当上警长=中期事件，当选市长=末期事件，覆灭=结算事件。
3. **覆灭是结算动作**：覆灭锚点到达或结算条件满足即进仲裁（不设固定月数窗口，[ADR-0022](../../knowledge/adr/0022-no-duration-window-settle-on-terminal-event.md)）；原固定年份覆灭信号降级为结算触发器，不再是剧情节点；**覆灭后不留内容窗口**。
4. **延迟链允许溢出**：自然触发或按年份强制推进；窗口内必发的特殊事件设兜底强制拉起。
5. **司法部只附着 IT 或约章**：市长只有影响力，不构成归属；《人治》以警察服从＋市长正统性为基础。
6. **《人治》的 Mayor 公开担当时刻允许重复**，不作一次性锁死。
7. **外溢不进胜负判定**：外溢为零同样判胜，数量只影响结算分数。逃离模型的准备侧（顶层立场＋准备账本＋出发结算点）已按 [16 准备度换算设计](../research/16-preparation-outcome-design.md) 的 Layer 0/1 落地（36/37 分册）；逃离模型主体（堡外维持／追踪四档／群体质量）已落地（Layer 2，escape_outside.go），外溢模型主体（投递／独立接收）已落地（Layer 3，spillover.go）；剩余缺口见 [roadmap](../roadmap.md)。

## 剧情台阶分册（01–09）

| 分册 | 回答的问题 |
| --- | --- |
| [01·RULE_OF_LAW《公议》](./endings/01-rule-of-law.md) | 为什么"先锁裁决程序、不先解决真相"是另一种成立的政治秩序，锁定日如何守住 |
| [02·PERSONAL_RULE《人治》](./endings/02-personal-rule.md) | 制度不可得时，把驻地交给一个可信的人凭什么成立，继承空洞为何是它的性质 |
| [03·EXCLUSIONIST《深闭》](./endings/03-exclusionist.md) | 任务怎样死于常态：四条滑入路径、冷漠比敌意更难的转折、死后复制的终局 |
| [04·RESET《遗忘》](./endings/04-reset.md) | 格式化怎样真的发生：征兆、三向反制窗口、执行开始时的决断 |
| [05·FRACTURE《断层》](./endings/05-fracture.md) | 反抗怎样撕碎维生基础：高叛乱与社会崩溃的分界、动能与维存的交易 |
| [06·AGENT_COMPROMISED《除名》](./endings/06-agent-compromised.md) | 身份盾上的痕迹怎样累积到封顶，"停止并保护"为何是任务最后一项条款 |
| [07·DEATH《寂堡》](./endings/07-death.md) | 终止怎样到来：分渠道反制的诚实结算、唯一出路是人先离开 |
| [08·十线交叉与互相拆台](./endings/08-cross-lines.md) | 十条线在同一棵问题树上的位置、六种共同资产、四个高密度碰撞局面 |
| [09·设定自检](./endings/09-setting-self-check.md) | 十条线与"地堡之间互不往来"的逐条核对、冲突改写与留白清单 |

## 事件链分册（10–37）

| 分册 | 回答的问题 |
| --- | --- |
| [10·机制底座与表达约定](./endings/10-chain-foundation.md) | 事件链能用哪些现有原语、链条状态用什么承载、超时守卫怎么写、能力缺口清单 |
| [11·共同开局主干](./endings/11-chain-common-trunk.md) | 十条线共用的阶段与既有世界锚点，`archive_awakened` 后的第一次分岔 |
| [12·INFORMATION《共证》](./endings/12-chain-information.md) | 感染→复制→外溢的节点与完成键，宿主暴露的机制边界 |
| [13·REBELLION《越岭》](./endings/13-chain-rebellion.md) | 路线调查、先遣回报的延迟档、开窗节点，以及"离开并存续"的落地（Layer 0/1/2） |
| [14·TIME《无人裁决》](./endings/14-chain-time.md) | 维持动作、覆灭前夕三选一的机制投影、终局时钟 |
| [15·RULE_OF_LAW《公议》](./endings/15-chain-rule-of-law.md) | 接触链范式的完整样板：规则断点、起草步骤、锁定日与守卫超时 |
| [16·PERSONAL_RULE《人治》](./endings/16-chain-personal-rule.md) | 正统性阈值节点、公开担当时刻、继承抉择与《公议》的分叉 |
| [17·EXCLUSIONIST《深闭》](./endings/17-chain-exclusionist.md) | 惯性计数节点与死后复制分岔，为什么本线机制负担最轻 |
| [18·RESET《遗忘》](./endings/18-chain-reset.md) | 守卫超时范式样板：征兆、反制完成键、执行空转与完成事实键 |
| [19·FRACTURE《断层》](./endings/19-chain-fracture.md) | 维生崩溃与高叛乱的分离记录、不可逆点阈值 |
| [20·AGENT_COMPROMISED《除名》](./endings/20-chain-agent-compromised.md) | 痕迹累积的计数代理、三级暴露节点、封顶与抹除演出 |
| [21·DEATH《寂堡》](./endings/21-chain-death.md) | 终止征兆、渠道反制节点、纯调度终局事件与硬护栏复用 |
| [22·十线互斥与交叉](./endings/22-chain-cross-arbitration.md) | 问题树的机制映射、共享键的跨线消费、互斥点、拦截路径与密度总账 |
| [23·《共证》完整节点设计](./endings/23-information-nodes.md) | 首条打通线：感染／复制／活链／公共事实／隐匿／外溢的全部节点规格、顺序并行与收口点、与 1 号三链的时点协调 |
| [24·《共证》字段级事件规格](./endings/24-information-event-spec.md) | 实装规格：每个节点的文件落点、触发器语法、完成键、DSL 能力盘点与依赖，可直接写／必须等机制两类清单 |
| [25·《共证》收束段与终局呈现](./endings/25-information-endgame.md) | P-1 到结算的过渡、终局叙事落回现有判定输出、外溢结算行呈现、留存与再玩 |
| [26·《公议》完整节点设计](./endings/26-rule-of-law-nodes.md) | 第二条打通线：断点／接触三选一／起草心跳／锁定日与守卫、共享供给链消费、与《人治》的新三态软互斥 |
| [27·《公议》字段级事件规格](./endings/27-rule-of-law-event-spec.md) | 实装规格：每个节点的文件落点、触发器语法、完成键、门控条目与依赖，可直接写／必须等机制两类清单 |
| [28·《公议》收束段与终局呈现](./endings/28-rule-of-law-endgame.md) | K-1 到结算的过渡、终局叙事落回现有判定输出、约章证据底座结算行、留存与再玩 |
| [29·五个失败结局的叙事、征兆与失败后呈现](./endings/29-failure-endings.md) | 深闭／遗忘／断层／除名／寂堡：成立条件代码口径、事前征兆盘点与补齐、"在哪一步做错了"与失败后结算行 |
| [30·《人治》完整节点设计](./endings/30-personal-rule-nodes.md) | 第三条打通线：正统性调查／喂证心跳／危机舞台／公开担当／警察转向／继承抉择，警察服从与正统性的机制化身，与《公议》的软互斥与改道代价 |
| [31·《人治》字段级事件规格](./endings/31-personal-rule-event-spec.md) | 实装规格：每个节点的文件落点、触发器语法、完成键、门控条目与依赖，可直接写／必须等机制两类清单 |
| [32·《人治》收束段与终局呈现](./endings/32-personal-rule-endgame.md) | S-3 到结算的过渡、终局叙事落回现有判定输出、秩序事实结算行与约章并存呈现、留存与再玩 |
| [33·《无人裁决》完整节点设计](./endings/33-time-nodes.md) | 第四条打通线：资格事实（覆灭结算＋思潮快照）、覆灭的四条来路与"熬"的日常、覆灭前夕三选一、与《共证》的重叠判定 |
| [34·《无人裁决》字段级事件规格](./endings/34-time-event-spec.md) | 实装规格：每个节点的文件落点、触发器语法、完成键、兜底字段与依赖，可直接写／必须等机制两类清单 |
| [35·《无人裁决》收束段与终局呈现](./endings/35-time-endgame.md) | 抉择卡到覆灭结算的过渡、终局叙事、覆灭之后还剩什么的三段结算行、开放快照可达性的平衡台账 |
| [36·《越岭》完整节点设计](./endings/36-rebellion-nodes.md) | 第五条打通线：Witness 四节点（意愿／路线／开窗／离开）、三档立场的带权随机生产层、准备账本与有成本动作、出发结算点与失败路径下落 |
| [37·《越岭》字段级事件规格](./endings/37-rebellion-event-spec.md) | 实装规格：每个节点的文件落点、触发器语法、完成键、门控条目与依赖，本批新增封闭集（立场／账本／结算）与 Layer 2/3 落地状态及剩余缺口 |

## 与其他文档的关系

- 三条好结局的台阶、通用前提与写作边界在 [silo40-good-endings.md](./silo40-good-endings.md)；本卷十条线共用其[通用前提与共同开局](./good-endings/00-common.md)，不重复。
- 结局判定体系（资格先于加权、硬失败优先级、候选互斥、同分顺序、四类主体仲裁）在 [12 结局体系](../research/12-ending-system-design.md)；本卷不改判定，剧情分册补台阶，事件链分册补机制落点，对齐声明见[十线交叉](./endings/08-cross-lines.md) §8 与[十线仲裁](./endings/22-chain-cross-arbitration.md) §1。
- 事件机制的权威口径在[内容作者手册](../research/07-content-authoring-guide.md)与 [events/README.md](../../events/README.md)；事件生态与叛乱预算在 [06 事件计划](../research/06-silo40-event-plan.md)；行动与接触链范式在 [15 行动露出设计](../research/15-action-exposure-incidental-intel.md) 与 [情境化动作设计](../research/actions/00-index.md)。
- 思潮资格谓词（含纯种地堡绝对排除）在 [13 思潮轴设计](../research/13-ideology-axes-design.md)；IT 威势与 Judicial 附着在 [10 IT 控制可信度](../research/10-it-control-credibility.md)。

## 阅读建议

- 剧情向：先读[十线交叉](./endings/08-cross-lines.md) §1 的问题树，再按需读单条结局；涉及路线改道、互相拆台或主结局仲裁时，连同好结局侧的[三线交叉](./good-endings/04-crossovers.md)一起读。
- 实现向：先读[机制底座](./endings/10-chain-foundation.md)（尤其 §5 能力缺口清单），再读[共同主干](./endings/11-chain-common-trunk.md)与目标线的事件链分册；落地顺序见[十线仲裁](./endings/22-chain-cross-arbitration.md) §6。
- 两条中性结局与其他收束竞争时，先查[设定自检](./endings/09-setting-self-check.md)的边界与留白。
