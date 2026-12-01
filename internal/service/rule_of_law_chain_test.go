package service

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"silo40/internal/engine"
	"silo40/internal/model"
)

// TestRuleOfLawEndingNarrativeReplacesFormula locks 28-rule-of-law-endgame
// §2: the RULE_OF_LAW settlement shows the story, not the P2 score formula,
// and the charter evidence-base line reports the fact count and Q (§3).
func TestRuleOfLawEndingNarrativeReplacesFormula(t *testing.T) {
	svc, station, _ := weightedEndingFixture("RULE_OF_LAW")
	station.Authority.Judicial.PactLocked = true
	station.Authority.Judicial.Regime = "PACT"
	station.Authority.Judicial.IndependentPublicFacts = 2
	station.Authority.Judicial.PublicEvidenceQ = 0.95
	svc.agent.Ambition = 1
	svc.agent.Influence = 1

	decision := svc.resolveWeightedEnding(station, svc.agent)
	if decision == nil || decision.Selected != endingRuleOfLaw {
		t.Fatalf("expected RULE_OF_LAW selection, got %+v", decision)
	}
	if strings.Contains(decision.Reason, "P2 加权") {
		t.Fatalf("score formula still on the ending screen: %q", decision.Reason)
	}
	if !strings.Contains(decision.Reason, "《公议》成立") {
		t.Fatalf("narrative missing: %q", decision.Reason)
	}
	if !strings.Contains(decision.Reason, "这条命令到底从哪里来") {
		t.Fatalf("honest epilogue (the question the charter cannot answer) missing: %q", decision.Reason)
	}
	if !strings.Contains(decision.Reason, "2 项独立公共事实，公开证据强度 Q=0.95") {
		t.Fatalf("charter evidence-base settlement line missing: %q", decision.Reason)
	}
}

// TestRuleOfLawAndPersonalRuleCoexistInPool locks the new three-state soft
// exclusion (26-nodes §6): a locked charter (Regime=PACT) does not block
// PERSONAL_RULE qualification — both candidates enter the pool, and the
// weighting plus fixed tie-break order settle the concurrence. No judgment
// reads the abolished "Judicial belongs to the Mayor" state.
func TestRuleOfLawAndPersonalRuleCoexistInPool(t *testing.T) {
	svc, station, _ := weightedEndingFixture("RULE_OF_LAW")
	station.Authority.Judicial.PactLocked = true
	station.Authority.Judicial.Regime = "PACT"
	station.Authority.Judicial.IndependentPublicFacts = 2
	station.Authority.Judicial.PublicEvidenceQ = 0.95
	// PERSONAL_RULE side: low W, legitimate incumbent, obedient police.
	station.Authority.W = 10
	station.Authority.PoliceObedience = 0.7
	station.SetMayorLegitimacy(0.6)
	station.Mayor.HolderResidentID = 7
	station.Mayor.HolderName = "Mayor"
	// An open-leaning resident pushes the charter score ahead of personal
	// rule (deterministic weighting, no tie involved).
	station.Residents = []model.Resident{
		{ID: 3, Name: "Open Voice", Alive: true, Influence: 1,
			Ideologies: map[string]float64{model.IdeologyProForeign: 1}},
	}
	svc.agent.Ambition = 1
	svc.agent.Influence = 1

	decision := svc.resolveWeightedEnding(station, svc.agent)
	if decision == nil {
		t.Fatal("no decision")
	}
	poolHas := func(want string) bool {
		for _, outcome := range decision.Pool {
			if outcome == want {
				return true
			}
		}
		return false
	}
	if !poolHas(endingRuleOfLaw) || !poolHas(endingPersonalRule) {
		t.Fatalf("charter lock and personal rule must coexist in the pool: pool=%v excluded=%v",
			decision.Pool, decision.Excluded)
	}
	if decision.Selected != endingRuleOfLaw {
		t.Fatalf("expected the charter candidate to win the open-voice weighting, got %s (%v)",
			decision.Selected, decision.Scores)
	}
}

// TestRuleOfLawLineContentLoads locks that the RULE_OF_LAW batch (27-spec §2
// "can write today" list) loads from events/ and passes validation alongside
// the rest of the content set.
func TestRuleOfLawLineContentLoads(t *testing.T) {
	svc := bootstrapRealContent(t)

	wantSpecials := []string{
		"special:order_chain_breach",
		"special:charter_draft_step",
		"special:charter_draft_convened",
		"special:charter_lock_day",
		"crisis:charter_window_expiry",
	}
	defs := map[string]engine.ContentEventDefinition{}
	for _, def := range svc.contentDefinitions {
		defs[def.Key] = def
	}
	for _, key := range wantSpecials {
		if _, ok := defs[key]; !ok {
			t.Fatalf("expected content definition %q to load from events/", key)
		}
	}
	for actionID, key := range map[string]string{
		"CHARTER_CONTACT_OFFER":   "player_actions:charter_contact_offer",
		"CHARTER_CONTACT_ACCEPT":  "player_actions:charter_contact_accept",
		"CHARTER_CONTACT_DECLINE": "player_actions:charter_contact_decline",
		"CHARTER_CONTACT_DEFER":   "player_actions:charter_contact_defer",
	} {
		def, ok := defs[key]
		if !ok {
			t.Fatalf("expected content definition %q to load from events/player_actions/", key)
		}
		if def.PlayerAction == nil || def.PlayerAction.ID != actionID {
			t.Fatalf("%s must expose a player_action spec with id %s", key, actionID)
		}
	}
}

// pickRuleOfLawDefs extracts the real charter definitions from the loaded
// content set so the chain test runs the shipped files, not fixtures.
func pickRuleOfLawDefs(t *testing.T, boot *GameService) []engine.ContentEventDefinition {
	t.Helper()
	want := []string{
		"special:order_chain_breach",
		"special:charter_draft_step",
		"special:charter_draft_convened",
		"special:charter_lock_day",
		"crisis:charter_window_expiry",
	}
	picked := []engine.ContentEventDefinition{}
	for _, key := range want {
		found := false
		for _, def := range boot.contentDefinitions {
			if def.Key == key {
				picked = append(picked, def)
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("definition %q not loaded", key)
		}
	}
	return picked
}

// TestRuleOfLawChainFires drives the charter chain end to end on the real bus
// wiring: a completed share under enough history burden ignites the breach,
// the seeded contact/accept keys open the drafting heartbeat, the convened
// milestone follows the second step, and the lock day lights once the engine
// lock window (W/Q/facts) is open. The lock fact itself (PactLocked) stays an
// engine dynamic and is deliberately not asserted here.
func TestRuleOfLawChainFires(t *testing.T) {
	boot := bootstrapRealContent(t)
	svc := chainTestService(pickRuleOfLawDefs(t, boot)...)

	svc.silo.CurrentYear, svc.silo.CurrentMonth = 122, 2
	svc.silo.HistoryBurden = 0.12
	svc.silo.Professions = []model.Profession{
		{ID: 1, SiloID: svc.silo.ID, Name: "Judicial", Population: 200},
	}
	// First completed share plus the contact trilemma resolved as accept
	// (completion-key emission is locked by the wiring tests; here we verify
	// the charter chain's own trigger wiring).
	states := svc.statesMapFor(svc.silo.ID)
	for _, key := range []string{
		"player_action:action_share_info",
		"player_action:charter_contact_offer",
		"player_action:charter_contact_accept",
	} {
		states[key] = model.ContentEventState{SiloID: svc.silo.ID, EventKey: key, Triggered: true, TriggerCount: 1}
	}

	// Six months: breach on the first sweep, the drafting heartbeat (cd 2)
	// fires at least twice and the convened milestone follows.
	for i := 0; i < 6; i++ {
		svc.silo.CurrentMonth++
		if svc.silo.CurrentMonth > 12 {
			svc.silo.CurrentMonth = 1
			svc.silo.CurrentYear++
		}
		svc.queueSystemContentEvents("TEST")
		svc.drainQueuedEvents()
	}

	for _, key := range []string{
		"special:order_chain_breach",
		"special:charter_draft_step",
		"special:charter_draft_convened",
	} {
		if !contentTriggered(svc, key) {
			t.Fatalf("%s never fired", key)
		}
	}
	if count := svc.contentStates[svc.silo.ID]["special:charter_draft_step"].TriggerCount; count < 2 {
		t.Fatalf("charter_draft_step fired %d times, want >= 2 for the convened milestone", count)
	}
	// Institutional feeding landed on the Judicial belief layer (rate lever).
	var judicial *model.Profession
	for i := range svc.silo.Professions {
		if svc.silo.Professions[i].Name == "Judicial" {
			judicial = &svc.silo.Professions[i]
		}
	}
	if judicial == nil {
		t.Fatal("Judicial department missing")
	}
	if belief := engine.BeliefIn(&judicial.Beliefs, "Judicial_1"); belief == nil || belief.B <= 0 {
		t.Fatalf("drafting steps did not feed the Judicial belief layer: %+v", judicial.Beliefs)
	}

	// The lock day waits for the engine lock window: low W plus the shared
	// bailiff supply (Q and independent facts). Seeded here; in play the W
	// side waits for the shock channel (27-spec §3 dependency).
	svc.silo.Authority.W = 10
	svc.silo.Authority.Judicial.PublicEvidenceQ = 0.9
	svc.silo.Authority.Judicial.IndependentPublicFacts = 2
	svc.silo.Rebellion = 0.2
	svc.silo.CurrentYear, svc.silo.CurrentMonth = 127, 3

	svc.queueSystemContentEvents("TEST")
	svc.drainQueuedEvents()

	if !contentTriggered(svc, "special:charter_lock_day") {
		t.Fatalf("charter_lock_day did not fire inside the open lock window (W=%v Q=%v facts=%v)",
			svc.silo.Authority.W, svc.silo.Authority.Judicial.PublicEvidenceQ,
			svc.silo.Authority.Judicial.IndependentPublicFacts)
	}
	// Effect direction sanity: the lock day calms the station.
	if svc.silo.Rebellion != 0.16 {
		t.Fatalf("lock day rebellion effect not applied: %v, want 0.16", svc.silo.Rebellion)
	}
}

// TestRuleOfLawLockDayWaitsForWindow locks the negative side: with the window
// closed (W still high) the lock day does not fire even after the time point.
func TestRuleOfLawLockDayWaitsForWindow(t *testing.T) {
	boot := bootstrapRealContent(t)
	svc := chainTestService(pickRuleOfLawDefs(t, boot)...)

	svc.silo.CurrentYear, svc.silo.CurrentMonth = 127, 3
	svc.silo.Authority.W = 60 // IT grip intact: window closed
	svc.silo.Authority.Judicial.PublicEvidenceQ = 0.9
	svc.silo.Authority.Judicial.IndependentPublicFacts = 2
	svc.statesMapFor(svc.silo.ID)["special:charter_draft_convened"] = model.ContentEventState{
		SiloID: svc.silo.ID, EventKey: "special:charter_draft_convened", Triggered: true,
	}

	svc.queueSystemContentEvents("TEST")
	svc.drainQueuedEvents()

	if contentTriggered(svc, "special:charter_lock_day") {
		t.Fatal("charter_lock_day fired while W was still high; content must wait for the engine window")
	}
}

// dispatchScheduledCrisis fires a schedule-only crisis exactly the way the
// delay queue does (bus name, no trigger check).
func dispatchScheduledCrisis(svc *GameService, key string) {
	stories := []model.StoryEvent{}
	logs := []string{}
	event := engine.CreateEvent("scheduled#"+key, key, map[string]interface{}{
		"silo":            svc.silo,
		"agent":           svc.agent,
		"content_source":  "SCHEDULED",
		"step_story_sink": &stories,
		"step_log_sink":   &logs,
	})
	svc.engine.Bus.Emit(event, engine.NewEventContext())
	svc.drainQueuedEvents()
}

// TestRuleOfLawGuardBranches locks the K-2 guard: dispatched unconditionally,
// it spins down when the lock day already fired and bleeds momentum otherwise.
func TestRuleOfLawGuardBranches(t *testing.T) {
	boot := bootstrapRealContent(t)

	var guard engine.ContentEventDefinition
	found := false
	for _, def := range boot.contentDefinitions {
		if def.Key == "crisis:charter_window_expiry" {
			guard, found = def, true
		}
	}
	if !found {
		t.Fatal("crisis:charter_window_expiry did not load from events/crisis/")
	}

	// A: unlocked branch — momentum bleeds.
	svc := chainTestService(guard)
	svc.silo.Professions = []model.Profession{
		{ID: 1, SiloID: svc.silo.ID, Name: "Judicial", Population: 200},
	}
	rebellionBefore := svc.silo.Rebellion
	dispatchScheduledCrisis(svc, "crisis:charter_window_expiry")
	if !contentTriggered(svc, "crisis:charter_window_expiry") {
		t.Fatal("guard timeout never fired from the delay dispatch")
	}
	if svc.silo.Rebellion != rebellionBefore+0.04 {
		t.Fatalf("unlocked branch must bleed momentum: rebellion %v, want %v", svc.silo.Rebellion, rebellionBefore+0.04)
	}
	if svc.silo.Professions[0].PanicValue != 0.04 {
		t.Fatalf("unlocked branch must raise panic: %v", svc.silo.Professions[0].PanicValue)
	}

	// B: locked branch — the guard spins down harmlessly.
	svc2 := chainTestService(guard)
	svc2.silo.Professions = []model.Profession{
		{ID: 1, SiloID: svc2.silo.ID, Name: "Judicial", Population: 200},
	}
	svc2.statesMapFor(svc2.silo.ID)["special:charter_lock_day"] = model.ContentEventState{
		SiloID: svc2.silo.ID, EventKey: "special:charter_lock_day", Triggered: true,
	}
	dispatchScheduledCrisis(svc2, "crisis:charter_window_expiry")
	if svc2.silo.Rebellion != 0 || svc2.silo.Professions[0].PanicValue != 0 {
		t.Fatalf("locked branch must be a no-op: rebellion %v panic %v",
			svc2.silo.Rebellion, svc2.silo.Professions[0].PanicValue)
	}
}

// 余量说明（观测，不参与判据）
//
// 这条线曾在 publishW=41.94 时擦着 W≤42 的门通过；一次 +0.5 的 W 平移就把它
// 打红。为避免"绿灯来自刀刃"，测试在每次结算时打印三个余量，并在低于预警线
// 时打 WARNING：
//
//   - W 余量 = 42 − 发布时 W；预警线 < 2.0。
//   - AP 余量 = 发布时 AP − 20（publish_evidence 成本）；预警线 < 2.0。
//   - 合格事实余量 = 合格公开事实数 − 2；本路线只发布两条核心事实，结构性
//     为 0，只有跌破 2（即约章门槛）时才预警。
//
// 当前三档实测（种子 2420，2026-11-30）：
//
//	bedrock: W 余量 +3.87 (publishW=38.13)，AP 余量 +1.0 (AP=21.0)，事实余量 0
//	rift:    W 余量 +1.83 (publishW=40.17)，AP 余量 +0.4 (AP=20.4)，事实余量 0
//	famine:  W 余量 +1.72 (publishW=40.28)，AP 余量 +1.6 (AP=21.6)，事实余量 0
//
// 读法：三档的 AP 余量都落在预警带内——决定性发布只在"刚好够付 20 AP"时发生，
// 这是当前真正的刀刃；W 侧 bedrock 尚有 3.87，rift/famine 只有 1.7–1.8。任何
// 抬高 W、抬高 verify/publish 成本或降低 AP 收入的改动，先看这里的余量再动。
//
// TestRuleOfLawLinePlayableFromNewGame drives the line from a real new game
// through the real gates: the breach ignites from circulation, the contact
// card unlocks through the Judicial relation, and the drafting heartbeat
// convenes the charter. Qualification supply lands through verify/publish.
// Everyday pressure is established before the second publication; that
// publication and a final exposure combine the large-scale-evidence decisive
// shock with an ordinary negative shock in one monthly settlement. The route
// also performs the real RESET countermeasure and must settle through weighted
// arbitration as RULE_OF_LAW, after which further actions are rejected.
func TestRuleOfLawLinePlayableFromNewGame(t *testing.T) {
	runPlayableArchetypeMatrix(t, testRuleOfLawLinePlayableFromNewGame)
}

func testRuleOfLawLinePlayableFromNewGame(t *testing.T, archetype string) {
	runRuleOfLawLine(t, archetype)
}

// runRuleOfLawLine 驱动整条法治线到约章锁定并返回服务，供可达性与确定性
// 回归共用（测试断言保持在内部）。
func runRuleOfLawLine(t *testing.T, archetype string) *GameService {
	svc := newGatedService(t, filepath.Join(t.TempDir(), "rule-of-law-playable.db"))
	req := threeSiloArchetypeRequest(2420, archetype)
	req.Profession = "Mines"
	// Start before the fixed archive broadcast so real tunnel actions have time
	// to build the resident support needed by weighted arbitration.
	req.StartYear = 120
	if _, err := svc.CreateGame(req); err != nil {
		t.Fatalf("create game: %v", err)
	}
	execute := func(action model.AgentAction) {
		t.Helper()
		outcome, err := svc.ExecuteAction(action)
		if err != nil {
			t.Fatalf("execute %+v: %v (AP=%v, known=%v)", action, err, svc.agent.ActionPoints, svc.agent.KnownFragments)
		}
		if !outcome.Result.Executed {
			t.Fatalf("execute %+v rejected: %+v (AP=%v, known=%v)", action, outcome.Result, svc.agent.ActionPoints, svc.agent.KnownFragments)
		}
	}

	// Opening: gather, then a first share — the breach needs the share key
	// plus history_burden >= 0.10 (archive broadcast + early circulation).
	execute(model.AgentAction{Type: model.ActionGatherInfo, TargetDept: "Mayor"})
	execute(model.AgentAction{
		Type: model.ActionShareInfo, TargetDept: "Mayor",
		FragmentIds: []string{svc.agent.KnownFragments[0]},
	})
	// Build the Judicial relation until the contact card unlocks (real gates).
	var offer *model.PlayerActionMeta
	for i := 0; i < 36; i++ {
		offer = actionByID(svc.availablePlayerActions(), "CHARTER_CONTACT_OFFER")
		if offer != nil && offer.Enabled {
			break
		}
		// 公开执行失败的 −8 W 冲击有 3 个月冷却：在等接触卡的这段时间就把
		// 冲击窗口跑起来，否则第一条核心事实公开后只有 12 个月 (部门信念
		// 成熟 → 《共证》请求) 到约章锁窗，W 来不及从 95 磨到 ≤42。
		expose := actionByID(svc.availablePlayerActions(), "expose_execution_failure")
		if expose != nil && expose.Enabled && svc.agent.ActionPoints >= 20 {
			if outcome, err := svc.ExecuteAction(model.AgentAction{
				Type: model.ActionPlayerEvent, ActionID: "expose_execution_failure",
			}); err == nil && outcome.Result.Executed {
				continue
			}
		}
		build := actionByID(svc.availablePlayerActions(), "action_build_connection")
		if build != nil && build.Enabled && svc.agent.ActionPoints >= model.ACTION_COSTS[model.ActionBuildConnection] {
			execute(model.AgentAction{Type: model.ActionBuildConnection, TargetDept: "Judicial"})
			continue
		}
		if _, err := svc.PassTime(1); err != nil {
			t.Fatalf("advance for contact card: %v", err)
		}
	}
	if offer == nil || !offer.Enabled {
		t.Fatalf("charter contact card never unlocked through real gates: %+v", offer)
	}
	execute(model.AgentAction{Type: model.ActionPlayerEvent, ActionID: "CHARTER_CONTACT_OFFER"})
	accept := actionByID(svc.availablePlayerActions(), "CHARTER_CONTACT_ACCEPT")
	if accept == nil || !accept.Enabled {
		t.Fatalf("accept choice not available after the contact offer: %+v", accept)
	}
	execute(model.AgentAction{Type: model.ActionPlayerEvent, ActionID: "CHARTER_CONTACT_ACCEPT"})

	windowOpenAt := 0
	startAbs := svc.silo.CurrentYear*12 + svc.silo.CurrentMonth
	exposes, lastExposeMonth := 0, -3
	shares := map[string]int{}
	tunnels := 0
	decisiveFired := false
	decisivePublishW, decisivePublishAP, decisiveImpactW := 0.0, 0.0, 0.0
	// 决定性发布 (−24 large_scale_evidence) 必须落在日常已经把 W 磨到 ≤42 的
	// 月份：−24 之后还要被 ±12 的日常夹取顶进约章窗 (W≤18)，publishW≈58 的
	// 冲击只落到 27，窗口一个月都不开。
	const decisiveWGate = 42.0
	// 余量预警线：只用于日志观测，不参与任何判据。发布时的 W/AP 余量低于这些
	// 值时打印 WARNING——说明路线又站回刀刃上，下一次数值微调很可能把它打红。
	// 阈值推导见 TestRuleOfLawLinePlayableFromNewGame 的「余量说明」。
	const (
		warnWMargin  = 2.0
		warnAPMargin = 2.0
	)
	// 《公议》锁定日 (charter_lock_day) 最早在 127-01 点火。开发期 AP=10000，
	// 若一开局就把 W 压进谷底，约章会在 123 年锁定并直接结算，游戏在 127 前
	// 就结束，锁定日永远不会出现。顺序改成：起草线先起手 (分享喂
	// charter_draft_step，在 W 还高时就 charter_draft_convened)，压力曝光与
	// 两条核心事实的公开推迟到 127-01 之后。这样决定性 −24 落在 127-01 之后，
	// W≤18/Q≥0.85/facts≥2/起草已召集 四个条件同月成立，《人治》被冻结，
	// 约章才有 3 个月的入窗期可比。
	windowAbs := 127*12 + 1
	// 6 次曝光 × 3 个月冷却 ≈ 18 个月；从 125-05 起跑，正好在窗口年前把 W
	// 磨进 ≤42 谷底带，又不会提前一个月掉进 W≤30 的人治带。
	exposeStartAbs := windowAbs - 20
	if archetype == engine.ArchetypeFamine {
		// 荒年档的 W 对曝光更敏感：从 125-05 起跑会在 126-10 就跌到 29，
		// 早于约章窗口一个月掉进 W≤30 的人治带（此时 facts 还没到 2，冻结
		// 不生效）。后移 6 个月，让 W 在 127-01 前保持在 30 以上。
		exposeStartAbs = windowAbs - 15
	}
	// 原型分流：压力曝光的次数上限按档拆开。磐石/灾荒的 W 高位平台要 6 次曝光
	// 才磨进 ≤42 谷底带；裂隙的秩序螺旋最早 (实测 crisis:fracture_point_of_no_return
	// 在 128-01 点火、128-05 rebellion=1.000 结算 FRACTURE)，第 3 次曝光就得停手，
	// 把 AP 让给探查、核验与决定性发布 (19 §6.3 重心迁移)。
	pressureExposes := 6
	if archetype == engine.ArchetypeFamine {
		// 荒年档 W 对曝光最敏感：6 次会在 126-11 就压到 29.9，早于约章窗口
		// 掉进 W≤30 的人治带；此时 facts 还没凑满两份，冻结不生效。4 次
		// 止于 126-08 (W≈34)，127-01 第二条公开后 −24 才把人治资格打掉。
		pressureExposes = 4
	}
	if archetype == engine.ArchetypeRift {
		// 裂隙档的 W 平台更低，3 次曝光只能到 ~45；推迟到 127 前压 W 后，
		// 需要多两次曝光才进 ≤42 谷底带。狡兔的怀疑度封顶靠下面的收手
		// 守卫处理，不再靠少曝光来躲。
		pressureExposes = 5
	}
	attempt := func(actionID string, cost float64) bool {
		if svc.agent.ActionPoints < cost {
			return false
		}
		outcome, err := svc.ExecuteAction(model.AgentAction{Type: model.ActionPlayerEvent, ActionID: actionID})
		return err == nil && outcome.Result.Executed
	}
	for month := 1; month <= 140 && !svc.gameOver(); month++ {
		if _, err := svc.PassTime(1); err != nil {
			t.Fatalf("advance RULE_OF_LAW line at month %d: %v", month, err)
		}
		if svc.gameOver() {
			break
		}
		// 路线现在要活到 127 年（锁定日的最早时点），裂隙档的检测系数会把
		// 怀疑度推到 1.0 封顶 (P0《除名》)。接近封顶时像 TIME 线一样彻底收手，
		// 只靠年度 5% 衰减拖到约章窗口。
		if svc.agent.SuspicionLevel >= 0.90 {
			continue
		}
		progressResetCountermeasureForRoute(t, svc, execute)
		if svc.gameOver() {
			break
		}
		// Publication can put every currently held core fact above the receiving
		// floor in every department, leaving the generic helper no "new" fact to
		// choose. The countermeasure only requires a real second Share, so reuse
		// any genuinely held fact rather than inventing a completion key.
		if contentTriggered(svc, "crisis:reset_omen_requisition") &&
			contentTriggered(svc, "player_action:RESET_COUNTERMEASURE_OFFER") &&
			!contentTriggered(svc, "player_action:reset_countermeasure_done") &&
			svc.agent.ActionPoints >= model.ACTION_COSTS[model.ActionShareInfo] {
			for _, belief := range svc.agent.Beliefs {
				if belief.B < 0.3 {
					continue
				}
				execute(model.AgentAction{
					Type: model.ActionShareInfo, TargetDept: "Mayor", FragmentIds: []string{belief.FactID},
				})
				break
			}
		}
		// Establish social support through the real Mines profession action before
		// concentrating AP on evidence; continue it after the pact locks as AP allows.
		// Rift retune (19 §6.3): the amplified order volatility matures the
		// rebellion spiral around Y126-127, so the pre-lock network stops at 5
		// tunnels — the ~60 AP of the last three tunnels is exactly the expose
		// fund the decisive sequence needs to land before the spiral does; the
		// network keeps growing after the pact locks as AP allows.
		tunnelTarget := 5
		if svc.silo.Authority.Judicial.PactLocked {
			tunnelTarget = 14
		}
		if tunnels < tunnelTarget && svc.agent.ActionPoints >= 20 {
			tunnel := actionByID(svc.availablePlayerActions(), "MINES_TUNNEL_NETWORK")
			if tunnel != nil && tunnel.Enabled {
				execute(model.AgentAction{Type: model.ActionProfession, ProfessionAction: "MINES_TUNNEL_NETWORK"})
				tunnels++
				continue
			}
		}
		// Rift retune (19 §6.3 重心迁移): the amplified order volatility matures
		// the rebellion spiral around Y126, so once the tunnels are done the
		// expose bursts outrank portfolio growth — investigate and the supply
		// shares only spend the true AP surplus while the expose fund is due.
		exposeReserve := 0.0
		if !decisiveFired && exposes < pressureExposes {
			exposeReserve = 25
		}
		// AP economy: income is only ~3/month, so the expose fund must not starve
		// the investigation — the second belief (>=0.9, a real publish prerequisite)
		// is what the whole decisive sequence waits for. Keep the investigation
		// funded while that belief is still missing so it matures *before* the W
		// trough; verifying inside the trough drains the 20 AP the publish needs
		// and the window closes again (bedrock measured: W<=42 months carried
		// AP<20 and the second fact never published). The portfolio shares keep
		// waiting for the true surplus.
		investigateReserve := exposeReserve
		if playerCoreBelief(svc, "Judicial_2") < 0.9 {
			investigateReserve = 0
		}
		gameMonth := svc.silo.CurrentYear*12 + svc.silo.CurrentMonth - startAbs
		absMonth := svc.silo.CurrentYear*12 + svc.silo.CurrentMonth
		if windowOpenAt == 0 && svc.silo.Authority.W <= 18 &&
			svc.silo.Authority.Judicial.PublicEvidenceQ >= 0.85 &&
			svc.silo.Authority.Judicial.IndependentPublicFacts >= 2 {
			windowOpenAt = month
		}

		// Verify the first chain and publish it before spending AP on the second.
		// The second release waits for three real exposures, never for a W value
		// produced by its own shock. Rift retune (19 §6.3): the AP cushion drops
		// from 40 to the publish cost itself — the final exposure can wait one
		// month for AP, but the decisive shock cannot wait for the rebellion
		// spiral, which matures two months earlier than the publish-40 timeline.
		// −24 必须落在日常磨到谷底带的 W 上 (≤42：−24−12 后落进 ≤18 锁定窗)；
		// 过早发布被高 W 回升吞掉窗口 (实测 publishW=58 → impactW=27，从未开窗)。
		secondPublishReady := exposes >= 3 && gameMonth-lastExposeMonth >= 3 &&
			svc.agent.ActionPoints >= 20 && svc.silo.Authority.W <= decisiveWGate &&
			absMonth >= windowAbs
		if playerCoreBelief(svc, "Judicial_1") >= 0.85 && !factVerified(svc.silo, "Judicial_1") &&
			svc.agent.ActionPoints >= 15 {
			attempt("verify_evidence", 15)
		}
		if !factVerified(svc.silo, "Judicial_2") &&
			playerCoreBelief(svc, "Judicial_2") >= 0.85 && svc.agent.ActionPoints >= 15 {
			attempt("verify_evidence", 15)
		}
		for _, fact := range []string{"Judicial_1", "Judicial_2"} {
			if fact == "Judicial_2" && !secondPublishReady {
				continue
			}
			// 第一条核心事实也必须等 W 磨进谷底带：publish_evidence 会给全部
			// 部门 0.85 吸收，满渗透月数后引擎发出《共证》请求；若公开时 W
			// 还在 95，12 个月内根本磨不到 ≤42，约章未锁就被 INFORMATION 结算。
			// 两条事实都在 W≤42 时公开，决定性 −24 才能把窗口打开。
			// 第一条不触发决定性 −24，可以提前两个月公开，好让第二条在大窗口
			// 首月就落地：−24 在 127-01 生效，约章 127-04 锁定，赶在裂隙档
			// 的《断层》点 (127-06, rebellion/pop 双门) 之前完成。
			if fact == "Judicial_1" && (svc.silo.Authority.W > decisiveWGate || absMonth < windowAbs-2) {
				continue
			}
			if playerCoreBelief(svc, fact) >= 0.9 && factVerified(svc.silo, fact) &&
				!factPublished(svc.silo, fact) && svc.agent.ActionPoints >= 20 {
				publishW := svc.silo.Authority.W
				publishAP := svc.agent.ActionPoints
				if attempt("publish_evidence", 20) && fact == "Judicial_2" {
					decisiveFired = true
					decisivePublishW = publishW
					decisivePublishAP = publishAP
				}
				break
			}
		}
		if svc.agent.ActionPoints >= 15+investigateReserve &&
			(playerCoreBelief(svc, "Judicial_1") < 0.9 || playerCoreBelief(svc, "Judicial_2") < 0.9) &&
			(playerCoreBelief(svc, "Judicial_1") >= 0.6 || playerCoreBelief(svc, "Judicial_2") >= 0.6) {
			attempt("investigate_dispatch", 15)
		}

		// 发布后窗口未开就继续补 expose：−24 谷底必须靠后续 2-3 个月的日常磨损
		// 顶住 (W 半衰 8 月，实测回补轨迹 ≈11→14→16→18)，否则"连续 3 月在窗"
		// 攒不齐、special:charter_lock_day 不点火。
		exposeForPressure := !decisiveFired && exposes < pressureExposes && svc.agent.ActionPoints >= 25 &&
			absMonth >= exposeStartAbs
		exposeForDecisive := decisiveFired && windowOpenAt == 0 && archetype != engine.ArchetypeRift &&
			svc.agent.ActionPoints >= 20
		if (exposeForPressure || exposeForDecisive) && gameMonth-lastExposeMonth >= 3 &&
			(playerCoreBelief(svc, "Judicial_1") >= 0.6 || playerCoreBelief(svc, "Judicial_2") >= 0.6) {
			if attempt("expose_execution_failure", 20) {
				exposes++
				lastExposeMonth = gameMonth
				if decisiveFired && decisiveImpactW == 0 {
					decisiveImpactW = svc.silo.Authority.W
				}
			}
		}
		// Judicial is the covenant evidence reader: re-circulate there too so
		// monthly forgetting cannot erase the two published qualifying facts.
		for _, dept := range []string{"Judicial", "Mechanical", "Supply"} {
			for _, fact := range []string{"Judicial_1", "Judicial_2"} {
				if playerCoreBelief(svc, fact) < 0.6 || svc.agent.ActionPoints < 25+exposeReserve ||
					shares[dept+":"+fact] >= 2 || (exposes >= pressureExposes && !decisiveFired) {
					continue
				}
				outcome, err := svc.ExecuteAction(model.AgentAction{
					Type: model.ActionShareInfo, TargetDept: dept, FragmentIds: []string{fact},
				})
				if err == nil && outcome.Result.Executed {
					shares[dept+":"+fact]++
				}
			}
		}
	}

	for _, key := range []string{
		"special:order_chain_breach",
		"player_actions:charter_contact_offer",
		"player_actions:charter_contact_accept",
		"special:charter_draft_step",
		"special:charter_draft_convened",
		"special:charter_lock_day",
	} {
		// 127-01 的日历闸只是锁定日的一条路径；约章窗口 (2 条事实、Q≥0.85、
		// W≤18) 打开后，引擎的约章动力学可以先行 PactLocked。日历闸未到达时
		// 以引擎锁定事实为准（与 trait_native_matrix 的既有口径一致），否则会把
		// “已经真实锁定”的局误判成未点火。
		if key == "special:charter_lock_day" && svc.silo.Authority.Judicial.PactLocked {
			continue
		}
		if !contentTriggered(svc, key) {
			t.Errorf("%s did not fire in the playable line (W=%v Q=%v facts=%v)", key,
				svc.silo.Authority.W, svc.silo.Authority.Judicial.PublicEvidenceQ,
				svc.silo.Authority.Judicial.IndependentPublicFacts)
		}
	}
	if count := svc.contentStates[svc.silo.ID]["special:charter_draft_step"].TriggerCount; count < 2 {
		t.Errorf("drafting heartbeat fired %d times, want at least 2", count)
	}
	// Shared supply chain must have registered the core dispatch facts.
	for _, factID := range []string{"Judicial_1", "Judicial_2"} {
		found := false
		for _, record := range svc.silo.PublicEvidence {
			if record.FactID == factID {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("shared supply did not register %s (evidence=%+v)", factID, svc.silo.PublicEvidence)
		}
	}
	if svc.silo.Authority.Judicial.PublicEvidenceQ <= 0 {
		t.Errorf("natural authority updates did not produce Q from the shared supply: Q=%v evidence=%+v",
			svc.silo.Authority.Judicial.PublicEvidenceQ, svc.silo.PublicEvidence)
	}
	if !svc.silo.Authority.Judicial.PactQualified {
		t.Errorf("qualifying facts did not set PactQualified (facts=%v)",
			svc.silo.Authority.Judicial.IndependentPublicFacts)
	}
	status := svc.silo.VictoryStatus
	ending, selected := "", ""
	var pool []string
	var scores map[string]float64
	if status != nil {
		ending = status.Type
		if status.Decision != nil {
			selected = status.Decision.Selected
			pool = status.Decision.Pool
			scores = status.Decision.Scores
		}
	}
	t.Logf("RULE_OF_LAW playable settled: ending=%s selected=%s date=%d-%02d W=%.2f Q=%.4f facts=%d pact_locked=%v rebellion=%.3f suspicion=%.3f window_open_month=%d exposes=%d tunnels=%d publishW=%.2f impactW=%.2f reset_countermeasure=%v reset_execution=%v shocks=%+v pool=%v scores=%v",
		ending, selected, svc.silo.CurrentYear, svc.silo.CurrentMonth, svc.silo.Authority.W, svc.silo.Authority.Judicial.PublicEvidenceQ,
		svc.silo.Authority.Judicial.IndependentPublicFacts, svc.silo.Authority.Judicial.PactLocked,
		svc.silo.Rebellion, svc.agent.SuspicionLevel, windowOpenAt, exposes, tunnels, decisivePublishW, decisiveImpactW,
		contentTriggered(svc, "player_action:reset_countermeasure_done"),
		contentTriggered(svc, "crisis:reset_execution"), svc.silo.Authority.DecisiveShocks, pool, scores)

	// 余量可观测化（只读，不改判据）：这条线此前以 publishW=41.94 擦着 42 门
	// 通过，+0.5 的 W 平移即打红——说明绿灯来自刀刃而非余量。这里把三个余量
	// 显式打到日志与失败信息里，让下一次数值微调在第一眼就能看出刀尖程度。
	facts := svc.silo.Authority.Judicial.IndependentPublicFacts
	if !decisiveFired {
		t.Fatalf("the second qualifying fact was never published through the real action; current W=%.2f (headroom %.2f vs gate %.2f), qualifyingFacts=%d (headroom %d vs threshold 2), AP=%.1f",
			svc.silo.Authority.W, decisiveWGate-svc.silo.Authority.W, decisiveWGate,
			facts, facts-2, svc.agent.ActionPoints)
	}
	wMargin := decisiveWGate - decisivePublishW
	apMargin := decisivePublishAP - 20.0
	factMargin := facts - 2
	marginNote := fmt.Sprintf(
		"margins: publishW=%.2f (headroom %+.2f vs gate %.2f, warn<%.1f); publishAP=%.1f (headroom %+.1f vs cost 20, warn<%.1f); qualifyingFacts=%d (headroom %d vs threshold 2)",
		decisivePublishW, wMargin, decisiveWGate, warnWMargin,
		decisivePublishAP, apMargin, warnAPMargin, facts, factMargin)
	t.Logf("RULE_OF_LAW %s", marginNote)
	if wMargin < warnWMargin {
		t.Logf("WARNING: W margin below the knife-edge line (%.2f < %.1f) — a small numeric shift can turn this route red", wMargin, warnWMargin)
	}
	if apMargin < warnAPMargin {
		t.Logf("WARNING: AP margin below the knife-edge line (%.1f < %.1f) — verify+publish may not fit the trough again", apMargin, warnAPMargin)
	}
	if factMargin < 0 {
		t.Logf("WARNING: qualifying facts below the pact threshold (%d < 2)", facts)
	}
	if windowOpenAt == 0 {
		t.Fatalf("the real decisive event never opened the covenant window; %s", marginNote)
	}
	if !contentTriggered(svc, "player_action:reset_countermeasure_done") {
		t.Fatal("the route did not complete the RESET countermeasure through real actions")
	}
	if contentTriggered(svc, resetFactKey) {
		t.Fatal("the completed RESET countermeasure still emitted reset_completed")
	}
	if !svc.silo.Authority.Judicial.PactLocked {
		t.Fatal("the playable route ended without a locked pact")
	}
	if status == nil || status.Decision == nil {
		t.Fatalf("playable route did not produce a real arbitration decision: status=%+v", status)
	}
	if status.Decision.Selected != endingRuleOfLaw {
		for _, contribution := range status.Decision.Contributions {
			t.Logf("contribution: kind=%s entity=%s name=%s scores=%v", contribution.Kind, contribution.EntityID, contribution.Name, contribution.Scores)
		}
		t.Fatalf("playable route selected %q instead of RULE_OF_LAW: pool=%v scores=%v excluded=%v",
			status.Decision.Selected, status.Decision.Pool, status.Decision.Scores, status.Decision.Excluded)
	}
	if outcome, err := svc.ExecuteAction(model.AgentAction{Type: model.ActionGatherInfo, TargetDept: "Mayor"}); err == nil {
		t.Fatalf("terminal RULE_OF_LAW state accepted another action: %+v", outcome.Result)
	}
	return svc
}
