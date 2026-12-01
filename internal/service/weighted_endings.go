package service

import (
	"fmt"
	"sort"
	"strings"

	"silo40/internal/engine"
	"silo40/internal/model"
)

// Ending candidates and arbitration follow docs/research/12-ending-system-design.md:
// qualification precedes weighting, hard failures precede history, and ties
// resolve in a fixed deterministic order.

const (
	endingInformation  = "INFORMATION"
	endingRebellion    = "REBELLION"
	endingRuleOfLaw    = "RULE_OF_LAW"
	endingTime         = "TIME"
	endingPersonalRule = "PERSONAL_RULE"
	endingExclusionist = "EXCLUSIONIST"
	endingReset        = "RESET"
	endingFracture     = "FRACTURE"
	endingDeath        = "DEATH"
	endingCompromised  = "AGENT_COMPROMISED"

	// Fact keys produced by content chains; arbitration only reads them.
	resetFactKey    = "special:reset_completed"
	fractureFactKey = "special:fracture_confirmed"
	normalcyFactKey = "special:normalcy_hardens"

	// Silo 1 reaction-chain settlement hooks (《寂堡》链 21). The remote-termination
	// and remote-physical-strike settlements carry no numerical effect of their
	// own; firing one records its completion key, which arbitration reads as a
	// DEATH fact. The local-purge settlement is deliberately NOT a DEATH fact —
	// it has no modeled consequence this round (see its TODO).
	terminationFactKey = "crisis:termination_release"
	strikeFactKey      = "crisis:bombing_terminal"
)

// endingOutcomeOrder is the P3 tie-break order (结局体系 12 §6.2 P3). It exists
// purely for determinism; it deliberately changes the old skeleton behaviour
// where TIME outranked REBELLION on ties.
var endingOutcomeOrder = []string{
	endingInformation, endingRebellion, endingRuleOfLaw,
	endingTime, endingPersonalRule, endingExclusionist,
}

// endingOutcomeWeights keeps every tunable outcome coefficient in one config.
type endingOutcomeWeights struct {
	Information  float64
	Time         float64
	Rebellion    float64
	RuleOfLaw    float64
	PersonalRule float64
	Exclusionist float64
}

type endingWeightConfig struct {
	Version       int
	MinimumScore  float64
	PrestigeScale float64
	// PactLockedBonus 约章锁定后给 RULE_OF_LAW 的结构性加分。约章是单向制度
	// 事实 ("它的价值恰在于不能被单方收回")，其资格已包含《共证》的证据底座
	// (Q 与独立公开事实正是约章门)：锁定成立时制度成就应压过一般认知成就，
	// 否则《公议》在与《共证》同池时结构性不可赢 (声望项 0.2 vs 0.5、底分
	// 1 vs 3，而声望在开局后几乎不再增长)。取 5：覆盖对 INFORMATION 的底分差
	// 2 + 终局碎片/外溢项的现实上限 (~0.05×40 碎片 + 0.5×2 堡 ≈ 3) 并留余量；
	// 若同池仍输给《共证》，整条约章线将结构性不可赢。TODO(balance): sim 复测。
	PactLockedBonus float64
	// PersonalRuleSuccessionBonus 《人治》继承抉择 (SUCCESSION_PURE_RULE) 成立后
	// 给 PERSONAL_RULE 的结构性加分。继承抉择是本线的收束事实 (30-nodes §4：
	// "本线收束"，单向承诺)，与约章锁定之于《公议》对称：没有它，占位权重
	// (底分 1 + 声望 0.3) 永远输给《共证》(底分 3 + 0.5 + 碎片/外溢) 与《深闭》
	// (silo1 存续 +2)，本线结构性不可赢。TODO(balance): sim 复测。
	PersonalRuleSuccessionBonus float64
	PlayerBase                  endingOutcomeWeights
	PlayerPerPrestige           endingOutcomeWeights
	PlayerPerFragment           endingOutcomeWeights
	// DepartmentPerPropaganda：宣传贡献改由平民部门承载。玩家动作只把
	// PropagandaLevel/恐慌/印记写进部门，分数按部门逐条计，不再读玩家自身
	// 的 PropagandaLevel (28-player-as-shadow P2 修正)。
	DepartmentPerPropaganda endingOutcomeWeights
	PlayerPerSpilloverSilo  endingOutcomeWeights
	// PlayerEscapeGroupQuality (16 Layer 2)：逃出群体质量作为玩家贡献项。
	// 只对合格候选计分 (pool 过滤)——资格仍只读群体存续，质量不是第二道资格门。
	PlayerEscapeGroupQuality endingOutcomeWeights
	FactionPerInfluence      endingOutcomeWeights
	FactionPerOpenInfluence  endingOutcomeWeights
	FactionPerLowCohesion    endingOutcomeWeights
	ResidentPerInfluence     endingOutcomeWeights
	ResidentPerOpenIdeology  endingOutcomeWeights
	ResidentPerAmbition      endingOutcomeWeights
	Silo1AliveBase           endingOutcomeWeights
	Silo1DestroyedBase       endingOutcomeWeights
	Silo1PerRebellion        endingOutcomeWeights
	Silo1PerCohesion         endingOutcomeWeights
}

// TODO(balance): all values below are placeholders for future measured tuning
// (结局体系 12 §9 leaves weights to sim). This round proves the qualification
// and arbitration structure, not the ending distribution.
var defaultEndingWeightConfig = endingWeightConfig{
	Version:                     2,
	MinimumScore:                1,
	PrestigeScale:               100,
	PactLockedBonus:             5, // TODO(balance): 见 endingWeightConfig.PactLockedBonus 注释。
	PersonalRuleSuccessionBonus: 5, // TODO(balance): 见 endingWeightConfig.PersonalRuleSuccessionBonus 注释。
	PlayerBase: endingOutcomeWeights{
		Information: 3, Time: 2, Rebellion: 3, RuleOfLaw: 1, PersonalRule: 1, Exclusionist: 1,
	},
	PlayerPerPrestige: endingOutcomeWeights{
		// RuleOfLaw 与 Information 同斜率 (0.5)：声望是《公议》锁定日的核心
		// 资源 ("你用剩余的关系与威望为签署程序争取那一段时间")，而声望在开局
		// 后几乎不再增长——0.2 的占位斜率使《公议》在同池时结构性不可赢。
		// TODO(balance): 以 sim 复测为准。
		Information: 0.5, Time: 0.2, Rebellion: 0.8, RuleOfLaw: 0.5, PersonalRule: 0.3, Exclusionist: 0.1,
	},
	// TODO(balance): 《深闭》的玩家贡献项 (12 §9 待 sim 校准)。此前四项对
	// Exclusionist 全为 0，玩家无论做什么，该候选的玩家分恒为 1 + 0.008 威望。
	// 临时值：碎片 0.02、宣传 0.30、外溢 0.50、逃出群体质量 1.50。碎片取小
	// 值，是因为 beliefCoverageFactCount 是期末快照 (零输入的初始信念往往
	// 仍在板上)，不能当成累计努力；宣传/外溢/群体质量是累计或事件事实。
	PlayerPerFragment:        endingOutcomeWeights{Information: 0.05, Exclusionist: 0.02},
	DepartmentPerPropaganda:  endingOutcomeWeights{Rebellion: 0.4, Exclusionist: 0.3},   // 与旧玩家项同斜率，但按部门 PropagandaLevel 计。
	PlayerPerSpilloverSilo:   endingOutcomeWeights{Information: 0.5, Exclusionist: 0.5}, // G7: each distinct silo reached by station-originated signals.
	PlayerEscapeGroupQuality: endingOutcomeWeights{Rebellion: 2.0, Exclusionist: 1.5},   // TODO(balance): 群体质量 (组合事实 0-1) 的 REBELLION 加权。
	FactionPerInfluence: endingOutcomeWeights{
		Information: 0.2, Time: 0.1, Rebellion: 0.2, RuleOfLaw: 0.15, PersonalRule: 0.15, Exclusionist: 0.2,
	},
	FactionPerOpenInfluence: endingOutcomeWeights{
		Information: 0.8, Rebellion: 0.2, RuleOfLaw: 0.3, Exclusionist: -0.4,
	},
	FactionPerLowCohesion: endingOutcomeWeights{Rebellion: 1.2, Exclusionist: -0.2},
	ResidentPerInfluence: endingOutcomeWeights{
		Information: 0.2, Time: 0.1, Rebellion: 0.2, RuleOfLaw: 0.15, PersonalRule: 0.2, Exclusionist: 0.2,
	},
	ResidentPerOpenIdeology: endingOutcomeWeights{Information: 0.6, RuleOfLaw: 0.3, Exclusionist: -0.4},
	ResidentPerAmbition:     endingOutcomeWeights{Rebellion: 0.8, PersonalRule: 0.4},
	Silo1AliveBase:          endingOutcomeWeights{Exclusionist: 2},
	Silo1DestroyedBase:      endingOutcomeWeights{Time: 4},
	Silo1PerRebellion:       endingOutcomeWeights{Time: 2},
	Silo1PerCohesion:        endingOutcomeWeights{Exclusionist: 1},
}

func outcomeWeight(weights endingOutcomeWeights, outcome string) float64 {
	switch outcome {
	case endingInformation:
		return weights.Information
	case endingTime:
		return weights.Time
	case endingRebellion:
		return weights.Rebellion
	case endingRuleOfLaw:
		return weights.RuleOfLaw
	case endingPersonalRule:
		return weights.PersonalRule
	case endingExclusionist:
		return weights.Exclusionist
	default:
		return 0
	}
}

// endingDescriptions are the settlement narratives per main ending. Factual
// epilogues (charter locked, station destroyed, escape group surviving) are
// appended by the arbitrator, not encoded as separate endings (结局体系 12 §6.1).
var endingDescriptions = map[string]string{
	endingInformation:  "核心真相已经成为跨部门、可独立复核的公共事实：它有了自己的来源说明、自己的核验路径、自己的保管人。你的沉默、离开或失忆，都不再能把它收回——链不再需要你，这正是任务要的结果。驻地之外是否有人接过这份事实，只写进结算，不改变这个结局。《共证》成立。",
	endingRebellion:    "有组织的不满转化为了实际离开：一个成规模的群体沿着被证明过的路走了出去，在堡外继续存续。终局不是闸门打开的那一刻，而是抵达后的第二次公开清点——有人核对下一班物资，有人照顾伤者，有人开始安排第二天的维护与生产。新社会的轮班表由他们自己改写，表上没有你的名字。人真的走出去了，也真的开始过自己必须负责的生活——《越岭》成立。",
	endingRuleOfLaw:    "裁决依据从隐蔽命令与个人正统性转向了可公开复核的规则。第一次按约章裁决的案件里，裁决者引用约章与公开证据，而不是等待上级指示；隐蔽调度不再能进入执行——法警第一次问'依据哪一条'。约章有本地主人，以不可被单方收回的程序锁定；你坐在旁听席，不在裁决席。约章法庭迟早会遇到一个它回答不了的问题——'这条命令到底从哪里来'——答案通向专线与控制网的另一端，但本结局停在这个问题被第一次提出之前。《公议》成立。",
	endingTime:         "按 Protocol 应当到来的复核没有到来，控制通道不再给出下一项处置。桌上的旧命令第一次没有后续签批，谁也不能再用下一道外部指令推迟选择。在覆灭之前就已存在的公开质询场所里，有人把那份旧命令放到桌上，问它今天是否仍然适用；没有人能从命令的来处得到答案。争论没有立即停止，外面也没有因此变得安全——但讨论继续下去，不需要谁替全堡批准。你坐在其中，不是新裁决者。《无人裁决》成立：不是世界终于给出正确答案，而是唯一垄断裁决权的来源消失时，这里已经具备不被另一套封闭答案立即吞没的公共条件。",
	endingPersonalRule: "驻地秩序系于一位具备个人正统性的现任者。一次危机由他的个人判断收束：那道无人能解释来源的旧命令摆在桌上，他没有向居民解释全部，只以本地责任公开拒绝执行；法警没有去执行它——司法部没有站在 IT 一边，哪怕它也没有站到他一边。当夜驻地安静，居民安睡在他们并不完全理解的秩序里。这个秩序会随一个人老去，而居民此刻不需要知道更多：被保护的睡眠，与一个知道代价的守夜人。《人治》成立。",
	endingExclusionist: "什么都没有毁灭，也什么都没有改变。封闭秩序不是靠镇压守住的，是靠习惯：证人老去，接收者调离，封闭的叙事逐年硬化，始终没有遇到它的对抗版本。危机到来时驻地集体选择了旧规则，是自愿的——提供可核验替代方案的最后窗口，就这样安静地关上了。任务没有战败，它失去了战场。《深闭》成立。",
	endingReset:        "驻地安静而有序——重置总是伴随'恢复正常'。有人喊邻居的名字，对方迟疑了一下才应答；新刷的墙面盖住了旧刻痕；官方记录里只有一次'燃气事故'，或者什么都没有。减口、抹忆与清档系统性完成了：你的任务赖以继续的公共事实，与能核验它们的人，被一并拆除。征兆其实从未缺席——变长的档案'维护'窗口、远超平常的请领、深夜的人数清点——它们被当成了噪音，或者反制窗口被花在了别处。你输掉的不是一场对抗，是整块记忆。《遗忘》成立。",
	endingFracture:     "撕碎驻地的不是攻击，是它自己的手。无人控制的破坏落到了维生基础上：轮班断裂，部门停止共享，关键岗位弃守——愤怒达到了它的目的，目的却跟着塌了。你点燃的是愤怒，没有来得及建起接住它的组织：期待跑得比组织快，而维存是一张协作网，每撕掉一条网眼，都不会因为任何一方'胜利'而自动复原。驻地的灯一层一层熄灭，不是因为攻击，是因为没有人再在开关旁边。《断层》成立。",
	endingDeath:        "驻地的最后时刻不是爆炸，是顺序：灯、门、静默。没有人剩下可以承接任何东西——里面没有人知道结束他们的东西叫什么。《寂堡》成立。",
	endingCompromised:  "你的身份先于任务死去了。每一次深度行动都在纸面上留下与过去对不上的痕迹：某年的空缺，某段对不上的履历，某次回指到你自己的暴露。痕迹从一开始就在那里，你一直赌下一次行动是最后一次——直到复查到来。抹除以本地名义包装：来历存疑、刑事罪名，或者无声失踪；没有人会知道你真正是什么。驻地以'一个来历存疑的人'的名义归档——档案合上的声音，就是任务合上的声音。《除名》成立。",
}

type endingScoreAccumulator struct {
	decision *model.EndingDecision
	pool     map[string]bool
}

func (a *endingScoreAccumulator) add(kind, id, name string, weights endingOutcomeWeights, scale float64) {
	if scale == 0 {
		return
	}
	var contribution *model.EndingEntityContribution
	for i := range a.decision.Contributions {
		entry := &a.decision.Contributions[i]
		if entry.EntityID == id {
			contribution = entry
			break
		}
	}
	if contribution == nil {
		a.decision.Contributions = append(a.decision.Contributions, model.EndingEntityContribution{
			EntityID: id, Kind: kind, Name: name, Scores: map[string]float64{},
		})
		contribution = &a.decision.Contributions[len(a.decision.Contributions)-1]
	}
	// P2: the four entity types weight only qualified candidates.
	for _, outcome := range endingOutcomeOrder {
		if !a.pool[outcome] {
			continue
		}
		delta := outcomeWeight(weights, outcome) * scale
		contribution.Scores[outcome] += delta
		a.decision.Scores[outcome] += delta
	}
}

// playerShadowAttributionKind labels the contribution entries that carry the
// player's attributed support after re-attribution. The player no longer votes
// as a standalone entity (28-player-as-shadow §6): its weighted support lives
// inside the departments it shaped.
const playerShadowAttributionKind = "department"

// attributePlayerToDepartments implements the P0 step of the shadow design:
// when at least one department carries a PlayerImprint, the standalone player
// contribution is removed and its per-outcome scores are redistributed across
// those departments in proportion to their imprint. Totals are preserved
// exactly (the last entry takes the remainder), so the selected ending and
// decision.Scores never change — only the audit attribution does. With zero
// imprint everywhere this is a no-op and the legacy player entry is kept
// bit-for-bit.
//
// Determinism: departments are copied and iterated by ascending ID; no RNG.
func attributePlayerToDepartments(station *model.Silo, decision *model.EndingDecision, playerID string) (departments int, deepest float64, attributed bool) {
	if station == nil || decision == nil {
		return 0, 0, false
	}
	index := -1
	for i := range decision.Contributions {
		if decision.Contributions[i].EntityID == playerID {
			index = i
			break
		}
	}
	if index < 0 {
		return 0, 0, false
	}
	type departmentShare struct {
		profession *model.Profession
		weight     float64
	}
	professions := append([]model.Profession(nil), station.Professions...)
	sort.SliceStable(professions, func(i, j int) bool { return professions[i].ID < professions[j].ID })
	shares := make([]departmentShare, 0, len(professions))
	total := 0.0
	for i := range professions {
		if professions[i].PlayerImprint <= 0 {
			continue
		}
		shares = append(shares, departmentShare{profession: &professions[i], weight: professions[i].PlayerImprint})
		total += professions[i].PlayerImprint
		if professions[i].PlayerImprint > deepest {
			deepest = professions[i].PlayerImprint
		}
	}
	if total <= 0 {
		return 0, 0, false
	}
	playerScores := decision.Contributions[index].Scores
	decision.Contributions = append(decision.Contributions[:index], decision.Contributions[index+1:]...)
	remaining := 1.0
	for i := range shares {
		share := shares[i].weight / total
		if i == len(shares)-1 {
			share = remaining
		} else {
			remaining -= share
		}
		scores := map[string]float64{}
		for outcome, value := range playerScores {
			if value == 0 {
				continue
			}
			scores[outcome] = value * share
		}
		decision.Contributions = append(decision.Contributions, model.EndingEntityContribution{
			EntityID: fmt.Sprintf("profession:%d", shares[i].profession.ID),
			Kind:     playerShadowAttributionKind,
			Name:     shares[i].profession.Name,
			Scores:   scores,
		})
	}
	return len(shares), deepest, true
}

// contentFactTriggered reports whether a content fact key (category:event_id)
// has fired for the given silo. Fact keys are the only way content chains
// register terminal facts such as reset_completed / fracture_confirmed.
func (s *GameService) contentFactTriggered(siloID uint, key string) bool {
	states := s.contentStates[siloID]
	if states == nil {
		return false
	}
	return states[key].Triggered
}

// spilloverSiloCount G7 + 16 §3.5 (Layer 3) 口径收紧：
//   - 通用跨堡信号 (Spillover=false)：维持 G7 口径——驻地发出且到达即计数，
//     旧档与既有测试逐位不变；
//   - 外溢包裹 (Spillover=true)：只计"到达且独立接收"的堡——链以 RootSilo
//     归属 (再复制代的 SourceSilo 是接收堡，不是驻地)。
//
// 读取的出站日志按确定性派发顺序追加。外溢不进资格，本计数只进加权。
func (s *GameService) spilloverSiloCount(stationID uint) int {
	if s.world == nil {
		return 0
	}
	reached := map[uint]bool{}
	for _, signal := range s.world.OutboundSignals {
		if signal.TargetSilo == stationID || signal.TargetSilo == 0 {
			continue
		}
		if signal.Spillover {
			if signal.RootSilo == stationID && signal.Received {
				reached[signal.TargetSilo] = true
			}
			continue
		}
		if signal.SourceSilo == stationID {
			reached[signal.TargetSilo] = true
		}
	}
	return len(reached)
}

// spilloverSignalCount counts outbound signals sent out from the station
// (deterministic log order): legacy station-originated cross signals keep the
// G7 arrival count; spillover packages count generation-1 arrivals (sent from
// the station and survived transit). Together with spilloverSiloCount it
// renders the spillover settlement line. Spillover never gates victory; this
// is settlement information only (25-information-endgame §3).
func (s *GameService) spilloverSignalCount(stationID uint) int {
	if s.world == nil {
		return 0
	}
	count := 0
	for _, signal := range s.world.OutboundSignals {
		if signal.TargetSilo == stationID || signal.TargetSilo == 0 {
			continue
		}
		if signal.Spillover {
			if signal.RootSilo == stationID && signal.Generation == 1 {
				count++
			}
			continue
		}
		if signal.SourceSilo == stationID {
			count++
		}
	}
	return count
}

// spilloverDeliveryStats 汇总驻地外溢投递事实供结算行 (16 §3.5)：投递尝试数
// (发送侧账本)、路上丢失数、独立接收的他堡数与链的最大代次。尝试数为 0 时
// 结算行维持旧口径逐位不变。
func (s *GameService) spilloverDeliveryStats(stationID uint) (attempts, lost, receivedSilos, maxGeneration int) {
	station := s.siloByID(stationID)
	if station == nil {
		return 0, 0, 0, 0
	}
	attempts = len(station.SpilloverPrep.Deliveries)
	if s.world == nil {
		return attempts, attempts, 0, 0
	}
	reached := map[uint]bool{}
	arrivedGen1 := 0
	for _, signal := range s.world.OutboundSignals {
		if !signal.Spillover || signal.RootSilo != stationID {
			continue
		}
		if signal.Generation == 1 {
			arrivedGen1++
		}
		if signal.Received {
			reached[signal.TargetSilo] = true
		}
		if signal.Generation > maxGeneration {
			maxGeneration = signal.Generation
		}
	}
	lost = attempts - arrivedGen1
	if lost < 0 {
		lost = 0
	}
	return attempts, lost, len(reached), maxGeneration
}

// exclusionistEligible reports whether the closed order still dominates the
// station. Silo 1 destruction alone also qualifies it as the non-victory
// convergence of last resort. Closed dominance is read from the population-
// weighted cohort ideologies (cohorts iterated in ascending ID order); with no
// readable population the closed order is not established.
func exclusionistEligible(station *model.Silo) bool {
	if station.Silo1Destroyed {
		return true
	}
	loyalty, proForeign, weight := cohortClosureSupport(station)
	if weight == 0 {
		return false
	}
	return loyalty/weight > proForeign/weight
}

// anchorClosedFallback 标记"锚点的封闭快照收敛"：1 号已覆灭，且覆灭前夕思潮
// 快照已取到、但思潮闸判定封闭秩序主导。此时《深闭》是"没有新的开放秩序
// 成立"的历史收敛，底分恰为最低分，允许以等号入池，避免锚点每月重提、每月
// 被拒（实测曾拖到第 110 月）。条件刻意收窄：开放快照仍由 TIME 竞争，未覆灭
// 的局完全不受影响。
func anchorClosedFallback(station *model.Silo) bool {
	return station != nil && station.Silo1Destroyed &&
		station.PreFallSnapshot.Taken && !station.PreFallSnapshot.OpenQualified
}

// cohortClosureSupport 把人口加权后的忠诚/亲外倾向与总权重一次算出来。
// 资格判定与审计门距读同一份计算，避免两处口径漂移。
func cohortClosureSupport(station *model.Silo) (loyalty, proForeign, weight float64) {
	cohorts := append([]model.PopulationCohort(nil), station.Cohorts...)
	sort.SliceStable(cohorts, func(i, j int) bool { return cohorts[i].ID < cohorts[j].ID })
	for i := range cohorts {
		cohort := &cohorts[i]
		if cohort.Count <= 0 {
			continue
		}
		w := float64(cohort.Count)
		loyalty += clampUnitIdeology(cohort.Ideologies[model.IdeologyLoyalty]) * w
		proForeign += clampUnitIdeology(cohort.Ideologies[model.IdeologyProForeign]) * w
		weight += w
	}
	return loyalty, proForeign, weight
}

func clampUnitIdeology(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// informationGateFactCount is the re-anchored structural bridge depth: every
// department must hold at least this many MATURED facts in its belief layer.
// TODO(balance): 5 → 3. Derivation (17-information-economy §5): one share
// absorbs B_player·transmit·receptivity ≈ 0.22–0.34, so a fact needs ~2 shares
// to cross the 0.30 floor; 3 facts × 9 departments keeps the fill cost inside
// the ~410 AP lifetime income while 5 facts does not. With constant forgetting
// live, staying above the floor is governed by the deep-fill/coast economy
// (fill to B₀ = 0.30 + 30·r, then coast the permeation window); the depth is
// unchanged. Permeation adds the time dimension without changing this depth.
// TODO(balance): 3 → 2。9 部门 × 1 条事实会让第一次发布单独触发《共证》
// 终局计时，把《公议》的“第二事实发布 + 3 个月窗口”挤到 12 个月窗口之外；
// 定为 2 后，第一次发布只完成一半结构门，第二次发布的事实才决定《共证》
// 的成熟时点。该常数与 engine.DefaultInformationConfig().PermeationMonths
// 由同一条校准事实源维护，改值必须同批跑《公议》三档与信息线回归。
//
// 单一声明源：engine.InformationConfig.GateFactCount。内容脚本
// victory_check (JS 主路径 + Go 兜底) 从同一配置读取，Go/JS 不各写一份数字。
var informationGateFactCount = engine.DefaultInformationConfig().GateFactCount

// 《共证》解耦（ADR-0023）：完成要件不再由"玩家发布"直接满足。发布只改变
// 公共领域知道什么（E/公开证据）；共证还要求事实在居民层被真正接受——
// 至少 informationGateFactCount 个非泄漏事实在 ≥ informationResidentAcceptShare
// 的居民中达到 B ≥ informationResidentAcceptB。单次发布只把居民推到 0.6，
// 达不到 0.75；需要扩散（分享/公开/曝光叠加）才会被共同承认。
// TODO(balance)：0.75 / 0.6 为开发期临时值，待 sim 校准。
const (
	informationResidentAcceptB     = 0.75
	informationResidentAcceptShare = 0.6
)

// allDepartmentsHoldFragments is the local public-fact structural bridge,
// reading permeation maturity after the time-permeation rework
// (18-time-permeation §3.1): every department must hold at least
// informationGateFactCount facts whose belief B stayed at or above the sharing
// floor for the full permeation window (engine.ApplyPermeation marks them
// Matured). Maturity is sticky — once a department has held a fact long
// enough it counts as usable evidence even if B later decays — so the gate is
// a planning target (permeate all 27 slots ahead of settlement), not a
// real-time juggling act (§3.4). The depth (3 facts) and the floor (QualRumor)
// are unchanged; only the time dimension is added.
//
// 解耦后：部门渗透之外，还要求居民层真的接受（见 residentsAcceptFacts）。
func allDepartmentsHoldFragments(station *model.Silo) bool {
	if len(station.Professions) == 0 {
		return false
	}
	for _, prof := range station.Professions {
		if engine.MaturedFactCount(&prof) < informationGateFactCount {
			return false
		}
	}
	return residentsAcceptFacts(station, informationGateFactCount)
}

// residentsAcceptFacts 统计在 ≥ informationResidentAcceptShare 的居民中
// B ≥ informationResidentAcceptB 的非泄漏事实数是否达到 need。
func residentsAcceptFacts(station *model.Silo, need int) bool {
	if need <= 0 || station == nil {
		return false
	}
	total := 0
	for i := range station.Residents {
		r := &station.Residents[i]
		if r.Alive && r.Influence > 0 {
			total++
		}
	}
	if total == 0 {
		return false
	}
	accepted := 0
	for _, factID := range model.ALL_FRAGMENTS {
		if engine.IsLeakFact(factID) || engine.IsFactionFact(factID) {
			continue
		}
		n := 0
		for i := range station.Residents {
			r := &station.Residents[i]
			if !r.Alive || r.Influence <= 0 {
				continue
			}
			if b := engine.BeliefIn(&r.Beliefs, factID); b != nil && b.B >= informationResidentAcceptB {
				n++
			}
		}
		if float64(n)/float64(total) >= informationResidentAcceptShare {
			accepted++
		}
	}
	return accepted >= need
}

// beliefCoverageFactCount 修复7：跨部门统计信念浓度达到分享地板的事实总数。
// 与 allDepartmentsHoldFragments 读同一层、同一地板——资格重锚到信念层后，
// 玩家加权贡献也必须读同一层 (旧 KnownFragments 层不再被 Share Info 写入)。
func beliefCoverageFactCount(station *model.Silo) int {
	qualRumor := engine.DefaultInformationConfig().QualRumor
	count := 0
	for _, prof := range station.Professions {
		for _, belief := range prof.Beliefs {
			if belief.B >= qualRumor {
				count++
			}
		}
	}
	return count
}

// ruleOfLawExplanation 补齐《公议》候选的四维解释 (10 §9 审计口径)：
// 证据 = Q 与独立合格事实；附着 = Judicial 的约章附着与锁定；介入 = Order
// 介入链阶段与 J；动机 = 推动公开规则的势力 (玩家威望与开放派系)。
func ruleOfLawExplanation(station *model.Silo, agent *model.Agent) string {
	judicial := station.Authority.Judicial
	evidence := fmt.Sprintf("证据: Q=%.2f, 合格独立事实 %d 项", judicial.PublicEvidenceQ, judicial.IndependentPublicFacts)
	if len(judicial.PublicFactKeys) > 0 {
		evidence += " (" + strings.Join(judicial.PublicFactKeys, ", ") + ")"
	}
	adhesion := fmt.Sprintf("附着: Judicial regime=%s, 约章附着=%.2f, 锁定=%v", judicial.Regime, judicial.Pact, judicial.PactLocked)
	stage := station.Protocol.InterventionStage
	if stage == "" {
		stage = "无接触"
	}
	intervention := fmt.Sprintf("介入: 介入链=%s, J=%.2f, 主任认知 G=%.2f", stage, station.Protocol.J, station.Protocol.G)
	openFactions := 0
	for _, faction := range station.Factions {
		if strings.Contains(faction.Signature, "pro_foreign:High") || strings.Contains(strings.ToLower(faction.Stance), "open") {
			openFactions++
		}
	}
	prestige := 0.0
	if agent != nil {
		prestige = engine.DerivedPrestige(agent.Ambition, agent.Influence)
	}
	motive := fmt.Sprintf("动机: 玩家威望=%.0f, 开放派系 %d 个", prestige, openFactions)
	return motive + "; " + intervention + "; " + evidence + "; " + adhesion
}

// excludeEnding 同时写旧 excluded 字符串与新的结构化 excluded_details。
// 字符串只保留给旧界面兜底，且必须是人话；新界面读 code/params/text。
func excludeEnding(decision *model.EndingDecision, ending, code, text string, params map[string]interface{}) {
	if decision == nil {
		return
	}
	if decision.Excluded == nil {
		decision.Excluded = map[string]string{}
	}
	if decision.ExcludedDetails == nil {
		decision.ExcludedDetails = map[string]model.EndingExclusion{}
	}
	decision.Excluded[ending] = text
	decision.ExcludedDetails[ending] = model.EndingExclusion{
		Code:   code,
		Params: params,
		Text:   text,
	}
}

// localizeEndingReason 把历史原因里的部门英文名换成中文展示名，避免
// decision.excluded 直接暴露 Mayor/Judicial/IT 这类内部键。
func localizeEndingReason(reason string) string {
	return strings.NewReplacer(
		"Mayor", "市长",
		"Judicial", "司法部",
		"IT", "信息技术部",
	).Replace(reason)
}

// personalRuleEligible implements the G12 ruling (02-personal-rule §4,
// 16-chain-personal-rule §4): PERSONAL_RULE rests on police obedience and the
// Mayor's personal legitimacy. The Judicial never attaches to the Mayor, so no
// judgment reads "Judicial belongs to the Mayor" — its neutrality or hostility
// does not block establishment; only its return to IT control does. Thresholds
// reuse the authority config's named bars (MayorOpenW doubles as the "low W"
// bar; PersonalRuleMinObedience mirrors the pre-ruling committed bar).
func personalRuleEligible(station *model.Silo) (bool, string) {
	cfg := engine.DefaultAuthorityConfig()
	authority := &station.Authority
	if station.Mayor.HolderResidentID == 0 {
		return false, "无现任具名 Mayor，秩序无人承载"
	}
	if authority.W > cfg.MayorOpenW {
		return false, "幕后威势未退，秩序仍由 IT 隐蔽调度"
	}
	if station.MayorLegitimacy() < cfg.MayorMinLegitimacy {
		return false, "Mayor 个人正统性不足"
	}
	if authority.PoliceObedience < cfg.PersonalRuleMinObedience {
		return false, "警察服从不足"
	}
	if authority.Judicial.Regime == "IT" {
		return false, "Judicial 已回到 IT 手里"
	}
	return true, ""
}

// resolveWeightedEnding arbitrates terminal evaluations requested by
// victory_check or content facts (G1/G9). It implements 结局体系 12 §6.2:
//
//	P0 hard-failure guardrails (DEATH → RESET → FRACTURE → AGENT_COMPROMISED),
//	reading the escape group first; P1 qualification pool; P2 four-entity
//	weighting restricted to the pool; P3 fixed tie-break order. A nil result
//	keeps the engine's status untouched; Selected == "" means "no qualified
//	candidate — continue simulating" and the engine clears the request.
//
// commonerPropagandaDepartments 返回"正在替玩家说话"的平民部门：它们被宣传
// 写入了思潮 (PropagandaLevel>0)，结局分按部门逐条计入。
func commonerPropagandaDepartments(station *model.Silo) []*model.Profession {
	var out []*model.Profession
	if station == nil {
		return out
	}
	for i := range station.Professions {
		prof := &station.Professions[i]
		if prof.ClassType == "COMMONER" && prof.PropagandaLevel > 0 {
			out = append(out, prof)
		}
	}
	return out
}

func (s *GameService) resolveWeightedEnding(station *model.Silo, agent *model.Agent) *model.EndingDecision {
	if station == nil || agent == nil {
		return nil
	}
	trigger := ""
	resetFact := s.contentFactTriggered(station.ID, resetFactKey)
	fractureFact := s.contentFactTriggered(station.ID, fractureFactKey)
	// Silo 1 reaction-chain settlements are DEATH facts: the engine's own DEATH
	// trigger (safeguard/population) OR a fired remote-termination /
	// remote-physical-strike settlement hook. Both keep the escape-group
	// exception below.
	terminationFact := s.contentFactTriggered(station.ID, terminationFactKey)
	strikeFact := s.contentFactTriggered(station.ID, strikeFactKey)
	if station.VictoryStatus != nil {
		trigger = strings.ToUpper(station.VictoryStatus.Type)
	} else if !resetFact && !terminationFact && !strikeFact {
		// Most endings still require a legacy victory_check request. RESET and
		// the Silo 1 termination/strike settlement hooks are content-only hard
		// failures and enter arbitration on their fact keys alone. 常态硬化只
		// 作为压力与阶段推进，不再自行进入结算。
		return nil
	}
	config := defaultEndingWeightConfig
	decision := &model.EndingDecision{
		ConfigVersion: config.Version,
		MinimumScore:  config.MinimumScore,
		Scores:        map[string]float64{},
		Contributions: []model.EndingEntityContribution{},
		Excluded:      map[string]string{},
		Explanations:  map[string]string{},
	}
	for _, outcome := range endingOutcomeOrder {
		decision.Scores[outcome] = 0
	}

	escapeAlive := station.EscapedGroup.SurvivingEscapeGroup()
	deathFact := trigger == endingDeath || terminationFact || strikeFact

	// P0 (结局体系 12 §6.2): the first three guardrails must read the escape
	// group before condemning anyone; a surviving group is never retroactively
	// killed with its origin silo.
	switch {
	case deathFact && !escapeAlive:
		decision.Reason = deathNarrative(s, station, trigger, terminationFact, strikeFact)
		return s.p0Settlement(decision, station, endingDeath,
			deathGuardrail(trigger, terminationFact, strikeFact, station))
	case resetFact && !escapeAlive:
		decision.Reason = endingDescriptions[endingReset] + fmt.Sprintf("重置之后驻地仍有居民 %d 人，历史包袱降至 %.2f——人还在，记忆不在了；任务死于接收者的消失，不是死于镇压。",
			station.TotalPopulation, station.HistoryBurden)
		return s.p0Settlement(decision, station, endingReset,
			"P0.2：重置完成键已点火，且无存续逃出群体")
	case fractureFact && !escapeAlive:
		decision.Reason = endingDescriptions[endingFracture] + fractureSettlementLine(station)
		return s.p0Settlement(decision, station, endingFracture,
			"P0.3：断层确认键已点火，且无存续逃出群体")
	case trigger == endingCompromised:
		decision.Reason = endingDescriptions[endingCompromised] + compromisedSettlementLine(station)
		return s.p0Settlement(decision, station, endingCompromised,
			"P0.4：特工身份暴露值封顶")
	case deathFact || resetFact || fractureFact:
		// escapeAlive == true here: the local fall becomes a pyrrhic epilogue.
		decision.Reason = "逃出群体已先成立并存续：原驻地的毁灭/重置/崩坏只作《越岭》惨胜尾声。" + rebellionSettlementLine(station)
		return s.p0Settlement(decision, station, endingRebellion,
			"P0 逃生例外：死亡/重置/断层事实 + 存续逃出群体，转为惨胜尾声")
	}

	// P1: build the qualification pool. Old triggers only request the terminal
	// evaluation; unqualified candidates never enter scoring (G9).
	pool := map[string]bool{}
	if allDepartmentsHoldFragments(station) {
		pool[endingInformation] = true
	} else {
		missingDepts := make([]map[string]interface{}, 0)
		missingParts := make([]string, 0)
		for _, prof := range station.Professions {
			mc := engine.MaturedFactCount(&prof)
			if mc < informationGateFactCount {
				missingDepts = append(missingDepts, map[string]interface{}{
					"department": prof.Name,
					"label":      agendaDeptLabel(prof.Name),
					"matured":    mc,
					"required":   informationGateFactCount,
				})
				missingParts = append(missingParts, fmt.Sprintf("%s %d/%d",
					agendaDeptLabel(prof.Name), mc, informationGateFactCount))
			}
		}
		if len(missingParts) > 0 {
			excludeEnding(decision, endingInformation, "information_gate_department",
				"跨部门公共事实未成立（部门层不足："+strings.Join(missingParts, "、")+"）",
				map[string]interface{}{
					"gate_fact_count":     informationGateFactCount,
					"missing_departments": missingDepts,
				})
		} else {
			// 部门层全过、居民层没过时必须点明，否则会出现
			// GateGaps 写“部门成熟证据 ok”而 Excluded 写“未成立的”自相矛盾。
			excludeEnding(decision, endingInformation, "information_gate_resident",
				fmt.Sprintf("跨部门公共事实未成立（部门层已满足 %d/%d；居民层不足：需 ≥%.2f 居民对 %d 条事实 B≥%.2f）",
					len(station.Professions), len(station.Professions),
					informationResidentAcceptShare, informationGateFactCount,
					informationResidentAcceptB),
				map[string]interface{}{
					"department_ready":             true,
					"resident_required_share":      informationResidentAcceptShare,
					"resident_required_fact_count": informationGateFactCount,
					"resident_required_b":          informationResidentAcceptB,
				})
		}
	}
	if escapeAlive {
		pool[endingRebellion] = true
	} else {
		excludeEnding(decision, endingRebellion, "rebellion_no_surviving_group",
			"无实际逃离并存续的成规模群体", nil)
	}
	switch {
	case !station.Silo1Destroyed:
		excludeEnding(decision, endingTime, "time_silo1_not_destroyed", "一号地堡尚未覆灭", nil)
	case !station.PreFallSnapshot.Taken:
		excludeEnding(decision, endingTime, "time_no_prefall_snapshot", "缺少覆灭前夕思潮快照", nil)
	case !station.PreFallSnapshot.OpenQualified:
		excludeEnding(decision, endingTime, "time_prefall_snapshot_closed",
			"覆灭前夕思潮闸未通过（纯种地堡思潮主导）", nil)
	default:
		pool[endingTime] = true
	}
	if station.Authority.Judicial.PactLocked {
		pool[endingRuleOfLaw] = true
	} else {
		excludeEnding(decision, endingRuleOfLaw, "pact_not_locked", "公开约章未锁定", nil)
	}
	// 子项 7：《公议》候选的四维审计解释 (动机/介入/证据/附着)，无论入池与否。
	decision.Explanations[endingRuleOfLaw] = ruleOfLawExplanation(station, agent)
	// 28-player-as-shadow / 公议优先：玩家推动的公开约章一旦进入可锁定窗口
	// (2 条独立公共事实、Q≥0.85、W≤18，且宪章起草已召集)，就先完成玩家
	// 自己推动的这条线，不让同一波决定性冲击顺带触发的即时人治抢在下一个月
	// 结算。冻结《人治》入池，不改它的资格口径；没有进行中宪章时行为不变。
	charterInProgress := !station.Authority.Judicial.PactLocked &&
		station.Authority.W <= 18 &&
		station.Authority.Judicial.PublicEvidenceQ >= 0.85 &&
		station.Authority.Judicial.IndependentPublicFacts >= 2 &&
		s.contentFactTriggered(station.ID, "special:charter_draft_convened")
	if ok, reason := personalRuleEligible(station); ok {
		if charterInProgress {
			excludeEnding(decision, endingPersonalRule, "charter_in_progress",
				"进行中的公开约章优先于即时人治（等待宪章锁定）", nil)
		} else {
			pool[endingPersonalRule] = true
		}
	} else {
		excludeEnding(decision, endingPersonalRule, "personal_rule_not_eligible",
			localizeEndingReason(reason), nil)
	}
	// EXCLUSIONIST eligibility (结局体系 12 §6.2 P1): the closed order still
	// dominates, or Silo 1 is destroyed without another qualified new order
	// (it then doubles as the non-victory historical convergence, tie-break
	// last). Closed dominance reads the population-weighted cohort ideologies.
	//
	// 公议优先的对称面：宪章进入锁定窗口后，《人治》被冻结；若此时封闭惯性
	// 仍可入池，它就会在约章动力学锁定的前一个月成为唯一候选，把局面判成
	// 《深闭》——恰好截断玩家自己推动的那条线（实测：磐石/荒年土著的公议线
	// 在 W 已压到 0、Q=1、2 条事实时仍于锁定前一月被《深闭》抢先）。因此锁定
	// 窗口内同样不让《深闭》抢先；窗口失效（W 回升/事实不足/起草未召集）后
	// 恢复原资格口径。
	if exclusionistEligible(station) {
		if charterInProgress {
			excludeEnding(decision, endingExclusionist, "charter_lock_window",
				"公开约章进入锁定窗口，封闭惯性不抢先结算", nil)
		} else {
			pool[endingExclusionist] = true
		}
	} else {
		excludeEnding(decision, endingExclusionist, "exclusionist_not_dominant",
			"封闭秩序未主导，且一号地堡尚未覆灭", nil)
	}

	decision.Pool = make([]string, 0, len(pool))
	for _, outcome := range endingOutcomeOrder {
		if pool[outcome] {
			decision.Pool = append(decision.Pool, outcome)
		}
	}
	// 请求被拒 (12 §6.2 G9)：一次"我准备好了"的终局请求，只有在它自己
	// 通过资格、进入 pool 时才进入加权。若请求指名的结局未入池（例如跨部门
	// 成熟事实刚够、居民接受层还没过，却已请求《共证》；或叛乱到顶但没有
	// 真实存续群体却请求《越岭》），这不是出局判决——放弃本次请求、继续
	// 模拟，玩家仍留在游戏里。
	//
	// 例外：Silo 1 覆灭后的 TIME 请求是 130 地平线的收束。即使 TIME 自己的
	// 思潮闸未过，也按原口径让封闭惯性落《深闭》，不把地平线无限推迟。
	// P0（DEATH/RESET/FRACTURE/AGENT_COMPROMISED）在上面已经独立结算，
	// 不受这条影响。
	horizonRequest := trigger == endingTime && station.Silo1Destroyed
	if trigger != "" && !horizonRequest && !pool[trigger] {
		decision.Selected = ""
		decision.Reason = "请求的结局尚未通过资格判定：继续模拟，不把未准备好的请求判成出局。"
		return s.finishArbitration(decision, station)
	}
	if len(decision.Pool) == 0 {
		decision.Selected = ""
		decision.Reason = "无合格候选：继续模拟，不硬凑结局。"
		return s.finishArbitration(decision, station)
	}

	// P2: four entity types weight only qualified candidates.
	accumulator := &endingScoreAccumulator{decision: decision, pool: pool}
	playerID := fmt.Sprintf("agent:%d", agent.ID)
	accumulator.add("player", playerID, agent.Name, config.PlayerBase, 1)
	prestige := engine.DerivedPrestige(agent.Ambition, agent.Influence) / config.PrestigeScale
	accumulator.add("player", playerID, agent.Name, config.PlayerPerPrestige, prestige)
	// 修复7：碎片贡献重锚到信念覆盖 (beliefCoverageFactCount)。旧口径读
	// agent.KnownFragments——该层不再被 Share Info 写入，低威望职业完成全部门
	// 信念门后贡献仍只有零点几分，会被 Silo 1 存续期的 EXCLUSIONIST 固定贡献
	// 以毫厘压过 (职业横评 Mechanical-40：3.985 vs 3.996)。
	accumulator.add("player", playerID, agent.Name, config.PlayerPerFragment, float64(beliefCoverageFactCount(station)))
	accumulator.add("player", playerID, agent.Name, config.PlayerPerSpilloverSilo, float64(s.spilloverSiloCount(station.ID)))
	// 16 Layer 2：群体质量 (老人/伤者/工匠/领头人的组合事实) 作为玩家贡献项。
	// add() 只对 pool 内候选计分——无存续群体时 REBELLION 不在 pool，质量
	// 不产生任何分数；资格判定本身不读质量。
	accumulator.add("player", playerID, agent.Name, config.PlayerEscapeGroupQuality, outsideGroupQuality(&station.EscapedGroup))

	factions := append([]model.Faction(nil), station.Factions...)
	sort.SliceStable(factions, func(i, j int) bool { return factions[i].ID < factions[j].ID })
	for _, faction := range factions {
		if faction.Signature == "special:unaffiliated" {
			continue
		}
		id := fmt.Sprintf("faction:%d", faction.ID)
		accumulator.add("faction", id, faction.Name, config.FactionPerInfluence, faction.Influence)
		openInfluence := 0.0
		if strings.Contains(faction.Signature, "pro_foreign:High") || strings.Contains(strings.ToLower(faction.Stance), "open") {
			openInfluence = faction.Influence
		}
		accumulator.add("faction", id, faction.Name, config.FactionPerOpenInfluence, openInfluence)
		lowCohesion := 1 - faction.Cohesion
		if lowCohesion < 0 {
			lowCohesion = 0
		}
		accumulator.add("faction", id, faction.Name, config.FactionPerLowCohesion, faction.Influence*lowCohesion)
	}

	residents := append([]model.Resident(nil), station.Residents...)
	sort.SliceStable(residents, func(i, j int) bool { return residents[i].ID < residents[j].ID })
	for _, resident := range residents {
		if !resident.Alive || (resident.Influence == 0 && !resident.IsRepresentative) {
			continue
		}
		id := fmt.Sprintf("resident:%d", resident.ID)
		accumulator.add("resident", id, resident.Name, config.ResidentPerInfluence, resident.Influence)
		openIdeology := resident.Ideologies[model.IdeologyProForeign]
		accumulator.add("resident", id, resident.Name, config.ResidentPerOpenIdeology, resident.Influence*openIdeology)
		accumulator.add("resident", id, resident.Name, config.ResidentPerAmbition, resident.Influence*resident.Ambition)
	}

	// 28 篇 P2 修正：宣传分按平民部门逐条计。贡献列表直接点名是哪个部门在
	// 替玩家说话；玩家自己的 PropagandaLevel 不再进入分数。
	for _, prof := range commonerPropagandaDepartments(station) {
		id := fmt.Sprintf("profession:%d", prof.ID)
		accumulator.add("department", id, prof.Name, config.DepartmentPerPropaganda, prof.PropagandaLevel)
	}

	// Silo 1 contributes external structural conditions. Its TIME weight only
	// reaches scoring when TIME is qualified (pool filter), so a failed
	// ideology gate automatically excludes the destruction contribution.
	silo1Alive := s.world != nil && s.world.Silo1.Alive
	if silo1Alive {
		accumulator.add("silo1", "silo:1", "1 号地堡", config.Silo1AliveBase, 1)
	} else {
		accumulator.add("silo1", "silo:1", "1 号地堡", config.Silo1DestroyedBase, 1)
	}
	if peer := s.fullSilo1(); peer != nil {
		accumulator.add("silo1", "silo:1", peer.Name, config.Silo1PerRebellion, peer.Rebellion)
		accumulator.add("silo1", "silo:1", peer.Name, config.Silo1PerCohesion, peer.Cohesion)
	}

	// 约章锁定是单向制度事实 (22-chain-cross-arbitration §3)：锁定成立时给
	// RULE_OF_LAW 结构性加分，使其能与《共证》同池竞争 (见
	// endingWeightConfig.PactLockedBonus 的推导注释)。
	if station.Authority.Judicial.PactLocked {
		decision.Scores[endingRuleOfLaw] += config.PactLockedBonus
	}
	// 《人治》继承抉择是本线收束的单向承诺 (30-nodes §4)：与约章锁定对称，
	// 给 PERSONAL_RULE 结构性加分 (见 PersonalRuleSuccessionBonus 注释)。
	if s.contentFactTriggered(station.ID, "player_actions:succession_pure_rule") {
		decision.Scores[endingPersonalRule] += config.PersonalRuleSuccessionBonus
	}

	// P0 步 (28-player-as-shadow §8)：玩家不再作为独立贡献实体。存在影子印记时，
	// 把玩家贡献按印记比例归因到承载它的部门；各结局总分与选中结果不变。
	// 没有印记时保留原玩家条目，旧行为逐位不变。
	shadowDepartments, shadowDeepest, shadowAttributed := attributePlayerToDepartments(station, decision, playerID)

	// P3: strict ">" in fixed tie-break order keeps earlier candidates on ties;
	// the minimum score only rejects qualified candidates without social support.
	//
	// 例外（只作用于锚点的封闭快照收敛）：覆灭 + 快照取到但思潮闸判封闭时，
	// 《深闭》是"新的开放秩序未成立"的历史收敛，不是社会支撑型胜利。它的底分
	// 是 MinimumScore，但开放派系/居民的开向贡献会把它压到地板以下（实测
	// seed 2304 净分为 -2.96），若坚持严格大于，会在"无社会支撑"的被动局里
	// 被每月重复拒绝，直到某月社会支撑偶然过线才结算（实测曾拖到第 110 月）。
	// 这里只允许这一个候选在"尚未有候选超过地板"时作为兜底入池，其它候选仍须
	// 严格大于地板；开放快照、未覆灭、以及已有更高分候选的局都不受影响。
	anchorFallback := anchorClosedFallback(station)
	best := ""
	bestScore := config.MinimumScore
	for _, outcome := range endingOutcomeOrder {
		if !pool[outcome] {
			continue
		}
		score := decision.Scores[outcome]
		if score > bestScore {
			best = outcome
			bestScore = score
			continue
		}
		if anchorFallback && outcome == endingExclusionist && bestScore == config.MinimumScore {
			best = outcome
			bestScore = score
		}
	}
	if best == "" {
		decision.Selected = ""
		decision.Reason = "合格候选均未达最低社会支撑分：继续模拟。"
		return s.finishArbitration(decision, station)
	}
	decision.Selected = best
	// Settlement narrative replaces the score formula on the ending screen:
	// the structured audit (scores, contributions, pool, exclusions) stays in
	// the decision fields, Reason carries the story (25-information-endgame
	// §2.2). INFORMATION appends the spillover settlement line and RULE_OF_LAW
	// appends the charter evidence-base line — neither gates victory; both are
	// settlement information only.
	narrative := endingDescriptions[best]
	if best == endingInformation {
		sent := s.spilloverSignalCount(station.ID)
		reached := s.spilloverSiloCount(station.ID)
		if sent == 0 {
			narrative += "本局没有信号送出驻地——外溢为零，不影响本次裁决。"
		} else {
			narrative += fmt.Sprintf("本局共有 %d 条信号送出驻地，到达 %d 座他堡。", sent, reached)
		}
		// 16 §3.5 (Layer 3)：外溢包裹投递明细——只在确有投递尝试时追加，
		// 无尝试时结算行维持旧口径逐位不变。外溢是评分项，不是资格。
		if attempts, lost, receivedSilos, maxGeneration := s.spilloverDeliveryStats(station.ID); attempts > 0 {
			line := fmt.Sprintf("外溢包裹：共 %d 次投递", attempts)
			if lost > 0 {
				line += fmt.Sprintf("，%d 次路上丢失", lost)
			}
			line += fmt.Sprintf("，%d 座他堡独立完成核验", receivedSilos)
			if maxGeneration > 1 {
				line += fmt.Sprintf("，链在宿主之外再复制到第 %d 代", maxGeneration)
			}
			narrative += line + "。"
		}
	}
	if best == endingRuleOfLaw {
		narrative += fmt.Sprintf("本局约章的证据底座为 %d 项独立公共事实，公开证据强度 Q=%.2f。",
			station.Authority.Judicial.IndependentPublicFacts, station.Authority.Judicial.PublicEvidenceQ)
		if ok, _ := personalRuleEligible(station); ok {
			narrative += "公开约章与人治并存：两种秩序同时成立，本次加权倾向公议一侧；同分时按既定序亦让《公议》。"
		}
	}
	if best == endingExclusionist {
		// Two settlement variants (03-exclusionist §5): with Silo 1 alive the
		// closed order keeps its external support; after the fall, local power
		// replicates the closure without orders — the order has internalized
		// its master. The settlement line reports what still runs: the station
		// survives, the possibility of change is what died.
		if s.world != nil && !s.world.Silo1.Alive {
			narrative += "主人没了，秩序却已经内化了它的主人：本地权力在没有命令的情况下执行封闭——为旧仪式发明本地理由，引用'祖制'。封闭从此不再需要外部命令，它自我维持，且连一个可以追责的外部对象都不存在。"
		} else {
			narrative += "若干年后，新一任 IT 主管在旧仪式中就职，背诵他不完全理解的词句。你的材料被归档为一个无害怪人的遗物。驻地运转良好。任务没有。"
		}
		narrative += fmt.Sprintf("结算时驻地仍有居民 %d 人，正统性 %.2f——驻地仍在运转，死掉的是改变的可能。",
			station.TotalPopulation, station.MayorLegitimacy())
	}
	if best == endingPersonalRule {
		narrative += personalRuleSettlementLine(station)
	}
	if best == endingTime {
		narrative += timeSettlementLine(s, station)
	}
	if best == endingRebellion {
		narrative += rebellionSettlementLine(station)
	}
	if shadowAttributed {
		narrative += fmt.Sprintf("你的支持没有记在你名下：共 %d 个部门带着影子印记（最深 %.2f）承载了它，此后它们按自己的判断行动。",
			shadowDepartments, shadowDeepest)
	}
	decision.Reason = narrative
	return s.finishArbitration(decision, station)
}

// finishArbitration records the audit copy on the world (结局体系 12 §9) and
// returns the decision for the engine hook. 结局回读在此收口：只有裁决出
// 具体结局 (Selected 非空) 时才投影本局关键抉择；空池"继续模拟"不生成。
// 投影只读事实，不参与仲裁与加权。
// p0Settlement records a P0 hard-failure decision with a complete audit trail:
// the guardrail is the sole qualified candidate, every weighted outcome is
// excluded before weighting starts, and the guardrail trigger is explained.
// Weighted Scores stay at zero because weighting never ran; the presenter hides
// the weight panel when no weighted score is positive.
func (s *GameService) p0Settlement(decision *model.EndingDecision, station *model.Silo, ending, guardrail string) *model.EndingDecision {
	decision.Selected = ending
	decision.Pool = append(decision.Pool, ending)
	decision.Contributions = append(decision.Contributions, model.EndingEntityContribution{
		EntityID: "guardrail:" + ending,
		Kind:     "guardrail",
		Name:     recapEndingNames[ending] + "（P0 硬失败）",
		// Guardrail weight lives on its own contribution entry; the weighted
		// outcome tally in decision.Scores stays untouched.
		Scores: map[string]float64{ending: 1},
	})
	for _, outcome := range endingOutcomeOrder {
		if outcome == ending {
			continue
		}
		excludeEnding(decision, outcome, "p0_hard_failure",
			"P0 硬失败「"+recapEndingNames[ending]+"」先于加权仲裁，未评分",
			map[string]interface{}{"preempted_by": ending})
	}
	decision.Explanations[ending] = guardrail
	return s.finishArbitration(decision, station)
}

// deathGuardrail names which P0.1 trigger fired so the decision audit can
// explain DEATH without re-reading the narrative.
func deathGuardrail(trigger string, terminationFact, strikeFact bool, station *model.Silo) string {
	switch {
	case terminationFact:
		return "P0.1：远程终止投放完成键已点火"
	case strikeFact:
		return "P0.1：远程物理投送完成键已点火"
	case trigger == endingDeath && station.SafeguardRisk >= 1.0:
		return "P0.1：保障风险封顶"
	default:
		return "P0.1：驻地人口归零"
	}
}

// endingGateGaps 给出每个候选距资格门还差多少 (只读审计，不改仲裁)。已入池的
// 候选写 "ok"，未入池的写数值缺口或未成立的事实，让"差一点"与"根本没在做"
// 在普查里可区分。连续量给带符号缺口：正数=还差多少，负数=已超过。
func endingGateGaps(station *model.Silo) map[string]string {
	gaps := make(map[string]string, len(endingOutcomeOrder))
	if station == nil {
		return gaps
	}
	// INFORMATION：每个部门至少 informationGateFactCount 条成熟证据。
	totalDepts := len(station.Professions)
	okDepts, minMatured := 0, 0
	for i := range station.Professions {
		mc := engine.MaturedFactCount(&station.Professions[i])
		if mc >= informationGateFactCount {
			okDepts++
		}
		if i == 0 || mc < minMatured {
			minMatured = mc
		}
	}
	switch {
	case totalDepts == 0:
		gaps[endingInformation] = "departments=0 (无部门信念层)"
	case okDepts == totalDepts:
		gaps[endingInformation] = fmt.Sprintf("ok: %d/%d 部门成熟证据≥%d (min=%d)",
			okDepts, totalDepts, informationGateFactCount, minMatured)
	default:
		gaps[endingInformation] = fmt.Sprintf("departments_ok=%d/%d min_matured=%d gate=%d",
			okDepts, totalDepts, minMatured, informationGateFactCount)
	}
	// REBELLION：存续逃出群体。
	g := station.EscapedGroup
	if g.SurvivingEscapeGroup() {
		gaps[endingRebellion] = fmt.Sprintf("ok: 存续群体 %d 人", g.Population)
	} else {
		gaps[endingRebellion] = fmt.Sprintf("无存续逃出群体 (init=%v surviving=%v pop=%d)",
			g.Initialized, g.Surviving, g.Population)
	}
	// TIME：一号堡覆灭 + 覆灭前夕思潮快照开放。
	timeLine := fmt.Sprintf("silo1_destroyed=%v snapshot=%v open_qualified=%v",
		station.Silo1Destroyed, station.PreFallSnapshot.Taken, station.PreFallSnapshot.OpenQualified)
	if station.Silo1Destroyed && station.PreFallSnapshot.Taken && station.PreFallSnapshot.OpenQualified {
		timeLine = "ok: " + timeLine
	}
	gaps[endingTime] = timeLine
	// RULE_OF_LAW：公开约章锁定。
	gaps[endingRuleOfLaw] = fmt.Sprintf("pact_locked=%v", station.Authority.Judicial.PactLocked)
	// PERSONAL_RULE：四道门，连续量给带符号缺口。
	cfg := engine.DefaultAuthorityConfig()
	legitimacy := station.MayorLegitimacy()
	obedience := station.Authority.PoliceObedience
	w := station.Authority.W
	gaps[endingPersonalRule] = fmt.Sprintf(
		"mayor=%d legitimacy=%.2f gate=%.2f short=%+.2f W=%.1f gate≤%.0f over=%+.1f obedience=%.2f gate=%.2f short=%+.2f judicial=%s",
		station.Mayor.HolderResidentID, legitimacy, cfg.MayorMinLegitimacy, cfg.MayorMinLegitimacy-legitimacy,
		w, cfg.MayorOpenW, w-cfg.MayorOpenW,
		obedience, cfg.PersonalRuleMinObedience, cfg.PersonalRuleMinObedience-obedience,
		station.Authority.Judicial.Regime)
	// EXCLUSIONIST：封闭秩序主导，或一号堡已覆灭。
	if station.Silo1Destroyed {
		gaps[endingExclusionist] = "ok: 1 号地堡已覆灭"
	} else if loyalty, proForeign, weight := cohortClosureSupport(station); weight > 0 {
		gaps[endingExclusionist] = fmt.Sprintf("loyalty=%.3f pro_foreign=%.3f gap=%+.3f",
			loyalty/weight, proForeign/weight, (loyalty-proForeign)/weight)
	} else {
		gaps[endingExclusionist] = "cohorts=0 (无人口加权思潮)"
	}
	return gaps
}

// endingScoreShares 按入池候选拆分玩家贡献与结构贡献。结构分 = 总分 − 玩家分，
// 因此派系/居民/1 号堡与直接写入 Scores 的约章锁定/继承加成都计入结构侧。
// 总分为 0 时两侧占比均为 0——表示该候选没有真正进入加权 (如 P0 硬失败护栏)。
func endingScoreShares(decision *model.EndingDecision) map[string]model.EndingScoreShare {
	shares := make(map[string]model.EndingScoreShare, len(decision.Pool))
	for _, outcome := range decision.Pool {
		player := 0.0
		for i := range decision.Contributions {
			if decision.Contributions[i].Kind == "player" {
				player += decision.Contributions[i].Scores[outcome]
			}
		}
		structural := decision.Scores[outcome] - player
		share := model.EndingScoreShare{Player: player, Structural: structural}
		if sum := player + structural; sum > 0 {
			share.PlayerShare = player / sum
			share.StructuralShare = structural / sum
		}
		shares[outcome] = share
	}
	return shares
}

// copyActionTypes 复制动作类型计数，避免审计字段与运行期 map 共享。
func copyActionTypes(src map[string]int) map[string]int {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]int, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func (s *GameService) finishArbitration(decision *model.EndingDecision, station *model.Silo) *model.EndingDecision {
	if decision != nil {
		decision.PoolSize = len(decision.Pool)
		decision.GateGaps = endingGateGaps(station)
		decision.ScoreShare = endingScoreShares(decision)
		decision.ActionTypes = copyActionTypes(s.actionTypeCounts)
	}
	if decision != nil && decision.Selected != "" {
		decision.Recap = s.buildEndingRecap(station, decision.Selected)
	}
	// Empty-pool "continue simulating" decisions are not settlements; they must
	// not overwrite the world's last real ending audit.
	if s.world != nil && decision != nil && decision.Selected != "" {
		s.world.LastEndingAudit = decision
	}
	return decision
}

// rebellionSettlementLine reports the departure facts as settled: how many
// left, how many survived the road, whether the group is fragile, and that
// nothing is left behind — canon: the origin silo is already destroyed at
// the moment of escape, so there is no one to report back to and no ongoing
// relationship with the station. It reads only EscapedGroup — the same
// facts arbitration reads (ADR-0008: stances and ledgers never reach the
// settlement screen).
func rebellionSettlementLine(station *model.Silo) string {
	g := station.EscapedGroup
	if !g.Initialized || g.Population <= 0 {
		return ""
	}
	loss := g.Departed - g.Population
	if loss < 0 {
		loss = 0
	}
	line := fmt.Sprintf("本局共有 %d 人出发，%d 人幸存落地，路上损耗 %d 人。", g.Departed, g.Population, loss)
	if g.Fragile {
		line += "群体的存续是脆弱的：照护、补给或追踪的压力在他们身上留下了印记。"
	}
	if g.DepartedYear > 0 {
		line += fmt.Sprintf("他们于 %d 年 %d 月离开。", g.DepartedYear, g.DepartedMonth)
	}
	// Layer 2 堡外事实：存续月数、追踪档位与群体组合 (结算只读事实)。
	out := g.Outside
	if out.MonthsOut > 0 {
		line += fmt.Sprintf("他们已在堡外存续 %d 个月，追踪档位：%s。", out.MonthsOut, trackingTierName(out.Tracking))
	}
	if out.Leaders > 0 || out.Artisans > 0 || out.Wounded > 0 || out.Elders > 0 {
		line += fmt.Sprintf("这支队伍不是一个人：%d 名领头人、%d 名工匠、%d 名伤者、%d 名老人——走出去的是群体，不是人群。",
			out.Leaders, out.Artisans, out.Wounded, out.Elders)
	}
	line += "逃出发生时原堡已被摧毁——没有人可以回传消息，也没有所谓后续关系；社会关系的延续只在堡外成了事实。"
	return line
}

// fractureSettlementLine reports what is left after the maintenance collapse:
// the people, the energy, the floors. Failure does not erase the world — the
// station is technically alive and has lost its tomorrow (05-fracture §5).
func fractureSettlementLine(station *model.Silo) string {
	energy := 0.0
	for _, res := range station.Resources {
		if res.Type == "Energy" {
			energy = res.Amount
		}
	}
	stability := 0.0
	if len(station.Floors) > 0 {
		for _, floor := range station.Floors {
			stability += floor.Stability
		}
		stability /= float64(len(station.Floors))
	}
	return fmt.Sprintf("断层之后驻地仍有居民 %d 人，剩余能源 %.0f，楼层平均稳定度 %.2f——技术上还活着，已经失去了明天。",
		station.TotalPopulation, energy, stability)
}

// compromisedSettlementLine reports that the station goes on without the
// agent (06-agent-compromised §4 bitter-epilogue variant): the residents,
// the running departments, and the shareable facts the agent planted — the
// method keeps being used by people who never learn where it came from.
func compromisedSettlementLine(station *model.Silo) string {
	shareableFacts := 0
	for _, prof := range station.Professions {
		for _, belief := range prof.Beliefs {
			if belief.B >= 0.30 {
				shareableFacts++
			}
		}
	}
	return fmt.Sprintf("驻地继续运转：%d 名居民，%d 个部门仍在履职，部门信念层里仍有 %d 份可被引用的事实——你教过的方法还在被人使用，只是没有人知道它来自哪里。",
		station.TotalPopulation, len(station.Professions), shareableFacts)
}

// personalRuleSettlementLine reports the order's factual basis at
// settlement: police obedience, the mayor's personal legitimacy, the
// withdrawn W, and the judicial three-state position — the Judicial never
// belongs to the mayor (ADR-0005), its stance is not an establishment
// condition. A locked charter coexists with personal rule; on ties the
// fixed order yields to RULE_OF_LAW (30-personal-rule-nodes §6).
func personalRuleSettlementLine(station *model.Silo) string {
	var regimeNote string
	switch station.Authority.Judicial.Regime {
	case "PACT":
		regimeNote = "附着约章"
	case "SWING":
		regimeNote = "处于争夺态"
	default:
		regimeNote = station.Authority.Judicial.Regime
	}
	line := fmt.Sprintf("结算时：警察服从 %.2f，市长正统性 %.2f，幕后威势 W=%.1f，司法部%s——它永不归属市长，其立场也不是成立条件。",
		station.Authority.PoliceObedience, station.MayorLegitimacy(), station.Authority.W, regimeNote)
	if station.Authority.Judicial.PactLocked {
		line += "公开约章与人治并存：两种秩序同时成立，本次加权倾向人治一侧；同分时按既定序让《公议》。"
	}
	return line
}

// timeSettlementLine reports the facts the TIME ending stands on and what
// remains after the fall (03-time §3, 33-time-nodes §2): the pre-fall
// snapshot that passed the open gate, whatever reached other silos (residual
// responses — no promises), and the population that stays to answer for
// itself. Failure does not erase the world; even victory leaves a silence.
func timeSettlementLine(s *GameService, station *model.Silo) string {
	snap := station.PreFallSnapshot
	axis := snap.DominantAxis
	switch axis {
	case model.IdeologyProForeign:
		axis = "亲外"
	case model.IdeologyLoyalty:
		axis = "忠诚"
	}
	line := fmt.Sprintf("覆灭前夕快照：亲外 %.2f 对忠诚 %.2f（主导轴：%s），快照人口 %d——硬条件在结算瞬间定格。",
		snap.Ideologies[model.IdeologyProForeign], snap.Ideologies[model.IdeologyLoyalty], axis, snap.Population)
	sent := s.spilloverSignalCount(station.ID)
	reached := s.spilloverSiloCount(station.ID)
	if sent == 0 {
		line += "外面：本局没有信号送出驻地——外部保持沉默。"
	} else {
		line += fmt.Sprintf("外面：本局共有 %d 条信号送出驻地，到达 %d 座他堡——残余应答不是建制恢复，也不许诺。", sent, reached)
	}
	line += fmt.Sprintf("驻地内仍有居民 %d 人，从今天起，没有人再替他们签批。", station.TotalPopulation)
	return line
}

// deathNarrative composes the P0.1 settlement story (07-death §4): a
// cause-specific sentence (which step went wrong), the restrained final
// moment, and what remains — the escape attempt that did not survive, the
// outside world, the facility itself. The residual-response motif is allowed
// but promises nothing.
func deathNarrative(s *GameService, station *model.Silo, trigger string, terminationFact, strikeFact bool) string {
	var cause string
	switch {
	case terminationFact:
		cause = "终止来自控制网的另一端——驻地的偏离招来了处置：外溢与高调叛乱送出的可操作观察，最终换来了这次关闭。"
	case strikeFact:
		cause = "侦察确认了责任链，物理摧毁随之到来——分渠道结算里，这是几乎无解的渠道：干扰一种终止手段，不豁免物理手段。"
	case trigger == endingDeath && station.SafeguardRisk >= 1.0:
		cause = "驻地自身的保障机制在冲突中被触发——旧秩序的最后装置，杀死了它要保护的驻地。过度干预把风险推到了封顶。"
	default:
		cause = "没有战争。最后一班没有人接——人口在叛乱、流失与沉寂里耗尽，驻地再也凑不齐下一轮轮值。"
	}
	narrative := cause + endingDescriptions[endingDeath]
	if g := station.EscapedGroup; g.Initialized && !g.Surviving && g.Outside.DemiseCause != "" {
		// Layer 2：堡外覆灭的群体——写明是哪种死法 (冻死/耗尽/被困/追捕)。
		narrative += fmt.Sprintf("曾有 %d 人离开，堡外存续 %d 个月后覆没：%s。",
			g.Departed, g.Outside.MonthsOut, demiseNarrative(g.Outside.DemiseCause))
	} else if g := station.EscapedGroup; g.Initialized && g.Population > 0 && !g.Surviving {
		narrative += fmt.Sprintf("曾有 %d 人离开，但他们没能存续到最后——逃离成了残酷的注脚。", g.Population)
	}
	if s.world != nil && !s.world.Silo1.Alive {
		narrative += "外面同样寂静：1 号地堡已经覆灭，没有人来清点这份寂静。"
	} else {
		narrative += "控制网的某一端，这座驻地被标记为已处理；Pact 的计数减一。"
	}
	if strikeFact {
		narrative += "堡体不再矗立，原地只剩残骸的形状。几十年后也许有人会碰到一条还给出微弱应答的线路——但那不是胜利，不改变这个结局。"
	} else {
		narrative += "驻地仍然矗立——作为正常运转的地堡，覆灭了。几十年后也许有人会碰到一条还给出微弱应答的线路——但那不是胜利，不改变这个结局。"
	}
	return narrative
}
