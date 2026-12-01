package service

// 玩家即影子 A/B 实测 harness (只读分析，不进生产路径)。
//
// 做法：同种子两份会话，A 每月执行同一类玩家动作，B 完全不动；逐月采集
// NPC 决策分布、部门/居民事实传播、部门关系、终局池候选与分数，并以
// A−B 的差值量化"玩家一个动作经由 NPC 改变了多少东西"。
//
// 同时逐次比对该动作前后的完整世界状态 (剔除 AP 与墙钟)，直接标出
// "执行成功但世界毫无变化"的死动作。
//
// 开关：SILO40_SHADOW_AB_DUMP=<file>。默认跳过。

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"silo40/internal/engine"
	"silo40/internal/model"
)

// ---------- NPC 决策观测 (engine.NpcPolicy，只读) ----------

type shadowAbRecorder struct {
	byType       map[string]int
	byActor      map[string]int
	byTarget     map[string]int
	byTypeTarget map[string]map[string]int
	byActorType  map[string]map[string]int
	bySiloActor  map[string]map[string]map[string]int
	executed     map[string]int
	committed    int
	seenImprint  map[string]float64
}

func newShadowAbRecorder() *shadowAbRecorder {
	return &shadowAbRecorder{}
}

func (r *shadowAbRecorder) reset() {
	r.byType = map[string]int{}
	r.byActor = map[string]int{}
	r.byTarget = map[string]int{}
	r.byTypeTarget = map[string]map[string]int{}
	r.byActorType = map[string]map[string]int{}
	r.bySiloActor = map[string]map[string]map[string]int{}
	r.executed = map[string]int{}
	r.committed = 0
}

func (r *shadowAbRecorder) Advise(view *engine.ActorView, silo *model.Silo, candidates []engine.CandidateInfo) *engine.NpcAdvice {
	return nil
}

func (r *shadowAbRecorder) Committed(view *engine.ActorView, silo *model.Silo, candidates []engine.CandidateInfo, advice *engine.NpcAdvice, chosenIndex int) {
	if chosenIndex < 0 || chosenIndex >= len(candidates) {
		return
	}
	c := candidates[chosenIndex]
	r.committed++
	r.byType[string(c.Type)]++
	r.byActor[string(view.Ref.Kind)]++
	if r.seenImprint == nil {
		r.seenImprint = map[string]float64{}
	}
	if view.Ref.ProfessionID != 0 {
		for i := range silo.Professions {
			if silo.Professions[i].ID == view.Ref.ProfessionID {
				name := silo.Professions[i].Name
				if silo.Professions[i].ChannelImprint > r.seenImprint[name] {
					r.seenImprint[name] = silo.Professions[i].ChannelImprint
				}
				if r.byActorType[name] == nil {
					r.byActorType[name] = map[string]int{}
				}
				r.byActorType[name][string(c.Type)]++
				siloName := silo.Name
				if r.bySiloActor[siloName] == nil {
					r.bySiloActor[siloName] = map[string]map[string]int{}
				}
				if r.bySiloActor[siloName][name] == nil {
					r.bySiloActor[siloName][name] = map[string]int{}
				}
				r.bySiloActor[siloName][name][string(c.Type)]++
				break
			}
		}
	}
	if c.TargetDept != "" {
		r.byTarget[c.TargetDept]++
		if r.byTypeTarget[string(c.Type)] == nil {
			r.byTypeTarget[string(c.Type)] = map[string]int{}
		}
		r.byTypeTarget[string(c.Type)][c.TargetDept]++
	}
}

func (r *shadowAbRecorder) NpcExecuted(view *engine.ActorView, silo *model.Silo, action model.AgentAction, result model.ActionResult) {
	if result.Executed {
		r.executed[string(action.Type)]++
	}
}

// ---------- 快照 ----------

type shadowAbSnapshot struct {
	Label           string                               `json:"label"`
	SiloName        string                               `json:"silo_name"`
	Year            int                                  `json:"year"`
	Month           int                                  `json:"month"`
	WindowMonths    int                                  `json:"window_months"`
	NpcTotal        int                                  `json:"npc_total"`
	NpcByType       map[string]int                       `json:"npc_by_type"`
	NpcByActor      map[string]int                       `json:"npc_by_actor"`
	NpcByTarget     map[string]int                       `json:"npc_by_target"`
	NpcByTypeTarget map[string]map[string]int            `json:"npc_by_type_target"`
	NpcByActorType  map[string]map[string]int            `json:"npc_by_actor_type"`
	NpcBySiloActor  map[string]map[string]map[string]int `json:"npc_by_silo_actor_type"`
	NpcExecuted     map[string]int                       `json:"npc_executed"`

	DeptKnown     map[string]int     `json:"dept_known_fragments"`
	DeptFacts     map[string]int     `json:"dept_fact_count_b30"`
	DeptBeliefSum map[string]float64 `json:"dept_belief_sum"`
	Imprint       map[string]float64 `json:"dept_player_imprint"`
	ImprintSum    float64            `json:"imprint_sum"`

	ResidentWithBeliefs int     `json:"resident_with_beliefs"`
	ResidentFactCount   int     `json:"resident_fact_count_b30"`
	ResidentKnown       int     `json:"resident_known_fragments"`
	ResidentMaxB        float64 `json:"resident_max_b"`

	RelationSum    float64 `json:"dept_relation_sum"`
	RelationPair   int     `json:"dept_relation_pairs"`
	ConnSum        float64 `json:"agent_connection_sum"`
	FactionCount   int     `json:"faction_count"`
	FactionMembers int     `json:"faction_members"`

	Rebellion     float64 `json:"rebellion"`
	Cohesion      float64 `json:"cohesion"`
	Legitimacy    float64 `json:"legitimacy"`
	PanicMean     float64 `json:"panic_mean"`
	DeptTension   float64 `json:"dept_tension"`
	HistoryBurden float64 `json:"history_burden"`
	Population    int     `json:"population"`

	Pool     []string           `json:"pool"`
	Scores   map[string]float64 `json:"scores"`
	Gaps     map[string]string  `json:"gaps"`
	Excluded map[string]string  `json:"excluded"`
}

type shadowDeadAction struct {
	Arm      string  `json:"arm"`
	Action   string  `json:"action"`
	Target   string  `json:"target,omitempty"`
	Year     int     `json:"year"`
	Month    int     `json:"month"`
	Executed bool    `json:"executed"`
	Logs     int     `json:"logs"`
	Stories  int     `json:"stories"`
	APBefore float64 `json:"ap_before"`
	APAfter  float64 `json:"ap_after"`
}

type shadowAbDump struct {
	Seed           int64          `json:"seed"`
	Arm            string         `json:"arm"`
	Months         int            `json:"months"`
	ActionAttempts int            `json:"action_attempts"`
	ActionExecuted int            `json:"action_executed"`
	DeadByKey      map[string]int `json:"dead_by_key"`
	ChangedByKey   map[string]int `json:"changed_by_key"`
	// Silo 层：只认世界状态 (部门/居民/派系/指标)，不含玩家 AP/信念/人脉。
	// ImprintOnlyByKey 是"只改了影子印记、世界其余字段没动"的动作数。
	SiloDeadByKey    map[string]int     `json:"silo_dead_by_key"`
	SiloChangedByKey map[string]int     `json:"silo_changed_by_key"`
	ImprintOnlyByKey map[string]int     `json:"imprint_only_by_key"`
	SeenImprint      map[string]float64 `json:"seen_imprint"`
	DeadExamples     []shadowDeadAction `json:"dead_examples"`
	Failures         map[string]int     `json:"failures"`
	A                []shadowAbSnapshot `json:"a"`
	B                []shadowAbSnapshot `json:"b"`
}

// ---------- 工具 ----------

func shadowMonthIndex(silo *model.Silo) int {
	return silo.CurrentYear*12 + silo.CurrentMonth
}

func shadowDeepCopySilo(silo *model.Silo) *model.Silo {
	if silo == nil {
		return nil
	}
	raw, err := json.Marshal(silo)
	if err != nil {
		return nil
	}
	var cp model.Silo
	if err := json.Unmarshal(raw, &cp); err != nil {
		return nil
	}
	return &cp
}

// shadowWorldState 复用确定性契约的完整状态序列化；唯一的剔除项是玩家 AP
// (动作成本不是世界变化)。信封里的墙钟已在 fullStateBytes 中剔除。
func shadowWorldState(svc *GameService) []byte {
	if svc == nil || svc.agent == nil {
		return nil
	}
	ap := svc.agent.ActionPoints
	svc.agent.ActionPoints = 0
	state := fullStateBytes(svc)
	svc.agent.ActionPoints = ap
	return state
}

// shadowSiloState 只序列化世界状态 (Silo)，不含玩家 AP/信念/人脉。
func shadowSiloState(svc *GameService) []byte {
	if svc == nil || svc.silo == nil {
		return nil
	}
	return shadowCanonicalJSON(struct{ Silo *model.Silo }{svc.silo})
}

// shadowSiloNoImprintState 同上去掉影子印记，用来区分"只改了印记"与"真的
// 改了部门/居民/派系状态"。
func shadowSiloNoImprintState(svc *GameService) []byte {
	cp := shadowDeepCopySilo(svc.silo)
	if cp == nil {
		return nil
	}
	for i := range cp.Professions {
		cp.Professions[i].PlayerImprint = 0
	}
	return shadowCanonicalJSON(struct{ Silo *model.Silo }{cp})
}

func shadowCanonicalJSON(payload interface{}) []byte {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil
	}
	var generic interface{}
	if err := json.Unmarshal(raw, &generic); err != nil {
		return nil
	}
	stripWallClock(generic)
	out, err := json.Marshal(generic)
	if err != nil {
		return nil
	}
	return out
}

func shadowDeptNames(silo *model.Silo) []string {
	names := make([]string, 0, len(silo.Professions))
	for i := range silo.Professions {
		names = append(names, silo.Professions[i].Name)
	}
	sort.Strings(names)
	return names
}

func shadowTakeSnapshot(svc *GameService, rec *shadowAbRecorder, label string, window int) shadowAbSnapshot {
	snap := shadowAbSnapshot{
		Label:           label,
		SiloName:        svc.silo.Name,
		Year:            svc.silo.CurrentYear,
		Month:           svc.silo.CurrentMonth,
		WindowMonths:    window,
		NpcTotal:        rec.committed,
		NpcByType:       rec.byType,
		NpcByActor:      rec.byActor,
		NpcByTarget:     rec.byTarget,
		NpcByTypeTarget: rec.byTypeTarget,
		NpcByActorType:  rec.byActorType,
		NpcBySiloActor:  rec.bySiloActor,
		NpcExecuted:     rec.executed,
		DeptKnown:       map[string]int{},
		DeptFacts:       map[string]int{},
		DeptBeliefSum:   map[string]float64{},
		Imprint:         map[string]float64{},
		Rebellion:       svc.silo.Rebellion,
		Cohesion:        svc.silo.Cohesion,
		Legitimacy:      svc.silo.MayorLegitimacy(),
		DeptTension:     svc.silo.DeptTension,
		HistoryBurden:   svc.silo.HistoryBurden,
		Population:      svc.silo.TotalPopulation,
	}
	if rec.byType == nil {
		snap.NpcByType = map[string]int{}
		snap.NpcByActor = map[string]int{}
		snap.NpcByTarget = map[string]int{}
		snap.NpcByTypeTarget = map[string]map[string]int{}
		snap.NpcByActorType = map[string]map[string]int{}
		snap.NpcBySiloActor = map[string]map[string]map[string]int{}
		snap.NpcExecuted = map[string]int{}
	}
	for i := range svc.silo.Professions {
		prof := &svc.silo.Professions[i]
		snap.DeptKnown[prof.Name] = len(prof.KnownFragments)
		facts := 0
		sum := 0.0
		for _, belief := range prof.Beliefs {
			sum += belief.B
			if belief.B >= 0.30 {
				facts++
			}
		}
		snap.DeptFacts[prof.Name] = facts
		snap.DeptBeliefSum[prof.Name] = sum
		snap.Imprint[prof.Name] = prof.PlayerImprint
		snap.ImprintSum += prof.PlayerImprint
		snap.PanicMean += prof.PanicValue
		relKeys := make([]string, 0, len(prof.Relations))
		for key := range prof.Relations {
			relKeys = append(relKeys, key)
		}
		sort.Strings(relKeys)
		for _, key := range relKeys {
			snap.RelationSum += prof.Relations[key]
			snap.RelationPair++
		}
	}
	if n := len(svc.silo.Professions); n > 0 {
		snap.PanicMean /= float64(n)
	}
	for _, conn := range svc.agent.Connections {
		snap.ConnSum += conn.Value
	}
	for i := range svc.silo.Residents {
		res := &svc.silo.Residents[i]
		if len(res.Beliefs) > 0 {
			snap.ResidentWithBeliefs++
		}
		snap.ResidentKnown += len(res.KnownFragments)
		for _, belief := range res.Beliefs {
			if belief.B >= 0.30 {
				snap.ResidentFactCount++
			}
			if belief.B > snap.ResidentMaxB {
				snap.ResidentMaxB = belief.B
			}
		}
	}
	snap.FactionCount = len(svc.silo.Factions)
	for i := range svc.silo.Factions {
		snap.FactionMembers += svc.silo.Factions[i].MemberCount
	}
	snap.Pool, snap.Scores, snap.Gaps, snap.Excluded = shadowPoolSnapshot(svc)
	return snap
}

// shadowPoolSnapshot 只读地推演"此刻若请求终局仲裁，池子里有什么候选、各多少分"。
// 沙盘 Silo 的副本上补一个中性请求，避免改动真实会话；仲裁函数唯一的外部写入
// (world.LastEndingAudit) 在调用前后保存/恢复。
func shadowPoolSnapshot(svc *GameService) ([]string, map[string]float64, map[string]string, map[string]string) {
	if svc == nil || svc.silo == nil || svc.agent == nil {
		return nil, nil, nil, nil
	}
	cp := shadowDeepCopySilo(svc.silo)
	if cp == nil {
		return nil, nil, nil, nil
	}
	if cp.VictoryStatus == nil {
		cp.VictoryStatus = &model.VictoryStatus{IsWon: true, Type: "TIME"}
	}
	var saved *model.EndingDecision
	if svc.world != nil {
		saved = svc.world.LastEndingAudit
	}
	decision := svc.resolveWeightedEnding(cp, svc.agent)
	if svc.world != nil {
		svc.world.LastEndingAudit = saved
	}
	if decision == nil {
		return nil, nil, nil, nil
	}
	return decision.Pool, decision.Scores, decision.GateGaps, decision.Excluded
}

// ---------- 动作剧本 ----------

func shadowArmStep(arm string) int {
	if arm == "incite" {
		return 2 // 煽动耗时 2 月
	}
	return 1
}

// shadowArmActions 返回本月要执行的玩家动作；完全确定，不含随机。
// bootstrapped=false 时先做一次 Gather：真实开局只有 Gather 可用，分享/建联
// 要等 first_signal 阶段解锁；不先探查，后面的动作在界面上根本不可点。
func shadowArmActions(svc *GameService, arm string, iter int, bootstrapped bool) []model.AgentAction {
	depts := shadowDeptNames(svc.silo)
	pick := func() string {
		if len(depts) == 0 {
			return ""
		}
		return depts[iter%len(depts)]
	}
	if arm != "idle" && !bootstrapped {
		return []model.AgentAction{{Type: model.ActionGatherInfo, TargetDept: pick()}}
	}
	shareTo := func(name string) (model.AgentAction, bool) {
		prof := departmentByAddress(svc.silo, name)
		fact, ok := strongestShareableFactFor(svc.agent, prof)
		if !ok {
			return model.AgentAction{}, false
		}
		return model.AgentAction{Type: model.ActionShareInfo, TargetDept: name, FragmentIds: []string{fact}}, true
	}
	switch arm {
	case "idle":
		return nil
	case "unlock":
		// 只做一次开局探查解锁 first_signal，此后完全不动。这是"动作本身
		// 有没有用"的对照组 C。
		return nil
	case "gather":
		return []model.AgentAction{{Type: model.ActionGatherInfo, TargetDept: pick()}}
	case "silent_probe":
		return []model.AgentAction{{Type: model.ActionSilentProbe, TargetDept: pick()}}
	case "share":
		if act, ok := shareTo(pick()); ok {
			return []model.AgentAction{act}
		}
		return []model.AgentAction{{Type: model.ActionGatherInfo, TargetDept: pick()}}
	case "build":
		return []model.AgentAction{{Type: model.ActionBuildConnection, TargetDept: pick()}}
	case "build_focus", "build_focus_off":
		// 专注经营同一个部门 (Mayor)：用于灵敏度实验，回答"投多少次建联
		// 才能让这个部门的 NPC 行为出现稳定差异"。_off 是对照臂：执行同样
		// 的建联，但每月 NPC 决策前把印记清零，隔离出"印记"这一项。
		return []model.AgentAction{{Type: model.ActionBuildConnection, TargetDept: "Mayor"}}
	case "incite":
		return []model.AgentAction{{Type: model.ActionInciteRebellion}}
	case "propaganda":
		return []model.AgentAction{{Type: model.ActionConductPropaganda}}
	case "profession":
		return []model.AgentAction{{Type: model.ActionProfession, ProfessionAction: "IT_SURVEILLANCE", TargetDept: pick()}}
	case "content":
		// 真实开局解锁后的内容/驻地/职务动作 (排除已单独成臂的核心三动词)。
		var acts []model.AgentAction
		for _, meta := range svc.availablePlayerActions() {
			if !meta.Enabled {
				continue
			}
			switch meta.ActionType {
			case model.ActionPlayerEvent, model.ActionStationOperation, model.ActionSilo1Operation:
				acts = append(acts, model.AgentAction{Type: meta.ActionType, ActionID: meta.ID, Cost: float64(meta.APCost)})
			case model.ActionProfession:
				if meta.ID == "IT_COVER_UP" {
					acts = append(acts, model.AgentAction{Type: model.ActionProfession, ProfessionAction: meta.ID, TargetDept: pick()})
				}
			}
		}
		return acts
	case "found_faction":
		return []model.AgentAction{{Type: model.ActionFoundFaction}}
	case "flood":
		// 语义说明：这条臂测的是"玩家系统地传播多条不同真相"，不是"把同一
		// 条事实重复灌满"。同一事实重复分享不产生第二条成熟事实，旧 flood
		// 读数不能与本臂直接对比。
		var acts []model.AgentAction
		for _, name := range depts {
			prof := departmentByAddress(svc.silo, name)
			if prof == nil {
				continue
			}
			held := map[string]bool{}
			for _, belief := range prof.Beliefs {
				if belief.B >= 0.30 {
					held[belief.FactID] = true
				}
			}
			type factScore struct {
				id string
				b  float64
			}
			var candidates []factScore
			for _, belief := range svc.agent.Beliefs {
				if belief.B < 0.30 || held[belief.FactID] {
					continue
				}
				if engine.IsLeakFact(belief.FactID) || engine.IsFactionFact(belief.FactID) {
					continue
				}
				candidates = append(candidates, factScore{id: belief.FactID, b: belief.B})
			}
			sort.Slice(candidates, func(i, j int) bool {
				if candidates[i].b == candidates[j].b {
					return candidates[i].id < candidates[j].id
				}
				return candidates[i].b > candidates[j].b
			})
			take := 2
			if len(candidates) < take {
				take = len(candidates)
			}
			for _, candidate := range candidates[:take] {
				acts = append(acts, model.AgentAction{
					Type: model.ActionShareInfo, TargetDept: name,
					FragmentIds: []string{candidate.id},
				})
			}
		}
		acts = append(acts, model.AgentAction{Type: model.ActionGatherInfo, TargetDept: pick()})
		acts = append(acts, model.AgentAction{Type: model.ActionBuildConnection, TargetDept: pick()})
		return acts
	}
	return nil
}

// ---------- 单臂 A/B 跑数 ----------
//
// 注意：引擎的随机源是包级全局流 (engine.rng)，两个会话交错推进会互相偷
// 随机数。因此这里必须顺序跑：先跑 A 并记录逐月快照，再用同一种子重新
// CreateGame 让随机源回到同一起点，跑完全空转的 B 并在相同日历月取快照。

func runShadowAbArm(t *testing.T, seed int64, arm string, totalMonths int) shadowAbDump {
	t.Helper()
	// "_off" 对照臂：执行与主臂完全相同的玩家动作，只把印记决策斜率置 0，
	// 从而把"印记改变 NPC 决策"与"玩家动作本身扰动 RNG"分开。
	prevScale := engine.PlayerImprintGainScale
	if strings.HasSuffix(arm, "_off") {
		engine.PlayerImprintGainScale = 0
	}
	defer func() { engine.PlayerImprintGainScale = prevScale }()
	dump := shadowAbDump{
		Seed:             seed,
		Arm:              arm,
		Months:           totalMonths,
		DeadByKey:        map[string]int{},
		ChangedByKey:     map[string]int{},
		SiloDeadByKey:    map[string]int{},
		SiloChangedByKey: map[string]int{},
		ImprintOnlyByKey: map[string]int{},
		Failures:         map[string]int{},
	}

	// 阶段 1：A 局 (玩家持续动作)。用真实内容 + 真实动作门控，避免把"界面
	// 上被隐藏/锁住的动作"误算成玩家可点的死动作。
	a := newGatedService(t, filepath.Join(t.TempDir(), "shadow-ab-a.db"))
	req := threeSiloRequest(seed)
	req.AgentName = "Shadow"
	if _, err := a.CreateGame(req); err != nil {
		t.Fatalf("create A seed %d: %v", seed, err)
	}
	recA := newShadowAbRecorder()
	a.engine.NpcPolicy = recA

	step := shadowArmStep(arm)
	elapsed := 0
	iter := 0
	bootstrapped := arm == "idle"
	checkpoints := []int{}
	for elapsed < totalMonths && !a.gameOver() {
		recA.reset()
		startMonth := shadowMonthIndex(a.silo)

		for _, action := range shadowArmActions(a, arm, iter, bootstrapped) {
			dump.ActionAttempts++
			before := shadowWorldState(a)
			siloBefore := shadowSiloState(a)
			noImprintBefore := shadowSiloNoImprintState(a)
			apBefore := a.agent.ActionPoints
			out, err := a.ExecuteAction(action)
			key := string(action.Type)
			if action.ProfessionAction != "" {
				key += ":" + action.ProfessionAction
			}
			if err != nil {
				dump.Failures[key+":err"]++
				continue
			}
			if out.Result.Executed {
				dump.ActionExecuted++
			} else {
				dump.Failures[key+":"+out.Result.Message]++
			}
			after := shadowWorldState(a)
			if bytes.Equal(siloBefore, shadowSiloState(a)) {
				dump.SiloDeadByKey[key]++
			} else {
				dump.SiloChangedByKey[key]++
				if out.Result.Executed && bytes.Equal(noImprintBefore, shadowSiloNoImprintState(a)) {
					dump.ImprintOnlyByKey[key]++
				}
			}
			if bytes.Equal(before, after) {
				dump.DeadByKey[key]++
				if len(dump.DeadExamples) < 40 {
					dump.DeadExamples = append(dump.DeadExamples, shadowDeadAction{
						Arm: arm, Action: key, Target: action.TargetDept,
						Year: a.silo.CurrentYear, Month: a.silo.CurrentMonth,
						Executed: out.Result.Executed,
						Logs:     len(out.Logs), Stories: len(out.Stories),
						APBefore: apBefore, APAfter: a.agent.ActionPoints,
					})
				}
			} else {
				dump.ChangedByKey[key]++
			}
			if a.gameOver() {
				break
			}
		}
		if a.gameOver() {
			dump.A = append(dump.A, shadowTakeSnapshot(a, recA, arm, step))
			checkpoints = append(checkpoints, shadowMonthIndex(a.silo))
			break
		}
		// 动作自身推进的月份 (Build=1/Incite=2/Profession=1) 计入本步，
		// 不足 step 的部分由 PassTime 补齐，保证 A/B 日历对齐。
		advanced := shadowMonthIndex(a.silo) - startMonth
		if advanced < step {
			if _, err := a.PassTime(step - advanced); err != nil {
				t.Fatalf("A pass time: %v", err)
			}
		}
		dump.A = append(dump.A, shadowTakeSnapshot(a, recA, arm, step))
		checkpoints = append(checkpoints, shadowMonthIndex(a.silo))
		elapsed += step
		iter++
		bootstrapped = true
	}

	dump.SeenImprint = recA.seenImprint

	// 阶段 2：B 局 (完全不动)，重新建档把全局随机源复位到同一种子。
	b := newGatedService(t, filepath.Join(t.TempDir(), "shadow-ab-b.db"))
	reqB := threeSiloRequest(seed)
	reqB.AgentName = "Shadow"
	if _, err := b.CreateGame(reqB); err != nil {
		t.Fatalf("create B seed %d: %v", seed, err)
	}
	recB := newShadowAbRecorder()
	b.engine.NpcPolicy = recB

	last := shadowMonthIndex(b.silo)
	for _, target := range checkpoints {
		if b.gameOver() {
			break
		}
		recB.reset()
		if delta := target - last; delta > 0 {
			if _, err := b.PassTime(delta); err != nil {
				t.Fatalf("B pass time: %v", err)
			}
			last = target
		}
		dump.B = append(dump.B, shadowTakeSnapshot(b, recB, "idle", step))
	}
	return dump
}

// TestShadowActionInventory 打印开局玩家实际能看到的动作及可用性，用于把
// "隐藏/条件禁用"与"可点但无效"区分开 (死动作清单只算后者)。
func TestShadowActionInventory(t *testing.T) {
	if os.Getenv("SILO40_SHADOW_INVENTORY") == "" {
		t.Skip("set SILO40_SHADOW_INVENTORY=1 to print the player action inventory")
	}
	svc := newGatedService(t, filepath.Join(t.TempDir(), "shadow-inventory.db"))
	if _, err := svc.CreateGame(threeSiloRequest(7)); err != nil {
		t.Fatalf("create game: %v", err)
	}
	for month := 0; month <= 6; month++ {
		if month > 0 {
			if os.Getenv("SILO40_SHADOW_INVENTORY_GATHER") != "" {
				depts := shadowDeptNames(svc.silo)
				if len(depts) > 0 {
					_, _ = svc.ExecuteAction(model.AgentAction{
						Type: model.ActionGatherInfo, TargetDept: depts[(month-1)%len(depts)],
					})
				}
			}
			if _, err := svc.PassTime(1); err != nil {
				t.Fatalf("pass time: %v", err)
			}
		}
		enabled := map[string]bool{}
		for _, meta := range svc.availablePlayerActions() {
			if meta.Enabled {
				enabled[meta.ID] = true
			}
		}
		t.Logf("month=%d visible_enabled=%d gather=%v share=%v build=%v propaganda=%v incite=%v found=%v silent=%v",
			month, len(enabled), enabled["action_gather_info"], enabled["action_share_info"],
			enabled["action_build_connection"], enabled["action_conduct_propaganda"],
			enabled["action_incite_rebellion"], enabled["action_found_faction"], enabled["action_silent_probe"])
		if month == 1 && os.Getenv("SILO40_SHADOW_INVENTORY_LIST") != "" {
			names := make([]string, 0, len(enabled))
			for id := range enabled {
				names = append(names, id)
			}
			sort.Strings(names)
			t.Logf("  enabled: %v", names)
		}
	}
}

// TestShadowImprintProbe 打印一个真实局长部门在三种印记下的候选权重，
// 用来判断"权重抬了但行为没变"是候选不存在、AP 不足还是权重占比不够。
func TestShadowImprintProbe(t *testing.T) {
	if os.Getenv("SILO40_SHADOW_PROBE") == "" {
		t.Skip("set SILO40_SHADOW_PROBE=1 to print candidate weights")
	}
	svc := newGatedService(t, filepath.Join(t.TempDir(), "shadow-probe.db"))
	if _, err := svc.CreateGame(threeSiloRequest(7)); err != nil {
		t.Fatalf("create game: %v", err)
	}
	depts := shadowDeptNames(svc.silo)
	if len(depts) == 0 {
		t.Fatal("no departments")
	}
	_, _ = svc.ExecuteAction(model.AgentAction{Type: model.ActionGatherInfo, TargetDept: depts[0]})
	if _, err := svc.PassTime(1); err != nil {
		t.Fatalf("pass time: %v", err)
	}
	mayor := departmentByAddress(svc.silo, "Mayor")
	if mayor == nil {
		t.Fatal("no Mayor")
	}
	view, err := engine.CreateActorView(engine.CreateActorRefForProfession(mayor), svc.silo, svc.agent)
	if err != nil {
		t.Fatalf("create view: %v", err)
	}
	for _, imprint := range []float64{0, 0.5, 0.75, 1.0} {
		mayor.ChannelImprint = imprint
		var total float64
		for _, c := range engine.PredictCandidates(view, svc.silo) {
			total += c.BaseWeight
			if c.Type == model.ActionShareInfo || c.Type == model.ActionBuildConnection || c.Type == model.ActionGatherInfo {
				t.Logf("imprint=%.1f type=%-18s target=%-12s weight=%.3f", imprint, c.Type, c.TargetDept, c.BaseWeight)
			}
		}
		t.Logf("imprint=%.1f total_weight=%.3f ap=%.1f known=%v", imprint, total, mayor.ActionPoints, mayor.KnownFragments)
	}
	// 同一 RNG 起点、不同印记下，实际抽中的动作分布。
	for _, imprint := range []float64{0, 0.5, 0.75, 1.0} {
		mayor.ChannelImprint = imprint
		engine.SetRNG(rand.New(rand.NewSource(4242)))
		counts := map[string]int{}
		for i := 0; i < 48; i++ {
			if decision := (engine.NpcBrain{}).Decide(view, svc.silo, 1.0); decision != nil {
				counts[string(decision.Action.Type)]++
			}
		}
		t.Logf("decide imprint=%.1f %v", imprint, counts)
	}
}

func TestShadowAbDump(t *testing.T) {
	outPath := os.Getenv("SILO40_SHADOW_AB_DUMP")
	if outPath == "" {
		t.Skip("set SILO40_SHADOW_AB_DUMP=<file> to dump the shadow A/B measurements")
	}
	arms := []string{"idle", "unlock", "gather", "share", "build", "build_focus", "propaganda", "incite", "profession", "content", "found_faction", "silent_probe", "flood"}
	if only := os.Getenv("SILO40_SHADOW_AB_ARMS"); only != "" {
		arms = nil
		for _, name := range strings.Split(only, ",") {
			if name = strings.TrimSpace(name); name != "" {
				arms = append(arms, name)
			}
		}
	}
	seeds := []int64{7, 8}
	if only := os.Getenv("SILO40_SHADOW_AB_SEEDS"); only != "" {
		seeds = nil
		for _, raw := range strings.Split(only, ",") {
			var v int64
			if _, err := fmt.Sscan(strings.TrimSpace(raw), &v); err != nil {
				t.Fatalf("bad seed %q: %v", raw, err)
			}
			seeds = append(seeds, v)
		}
	}
	months := 36
	if raw := os.Getenv("SILO40_SHADOW_AB_MONTHS"); raw != "" {
		var v int
		if _, err := fmt.Sscan(raw, &v); err != nil || v <= 0 {
			t.Fatalf("bad months %q", raw)
		}
		months = v
	}
	var out []shadowAbDump
	for _, seed := range seeds {
		for _, arm := range arms {
			dump := runShadowAbArm(t, seed, arm, months)
			out = append(out, dump)
			t.Logf("seed=%d arm=%-13s attempts=%d executed=%d dead=%v changed=%v",
				seed, arm, dump.ActionAttempts, dump.ActionExecuted, dump.DeadByKey, dump.ChangedByKey)
		}
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if err := os.WriteFile(outPath, data, 0o644); err != nil {
		t.Fatalf("write %s: %v", outPath, err)
	}
}
