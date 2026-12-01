package service

import (
	"math"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"silo40/internal/engine"
	"silo40/internal/model"
)

func weightedEndingFixture(trigger string) (*GameService, *model.Silo, *model.Agent) {
	station := &model.Silo{ID: 1, Name: "10 号地堡", VictoryStatus: &model.VictoryStatus{IsWon: true, Type: trigger}}
	peer := &model.Silo{ID: 2, Name: "1 号地堡", Cohesion: 0.8, Rebellion: 0.1, Traits: []string{silo1FullTrait}}
	agent := &model.Agent{ID: 1, Name: "Operative", SiloID: 1}
	svc := &GameService{
		world: &model.World{PlayerSiloID: 1, Silo1: model.Silo1State{Alive: true}},
		silo:  station, silos: []*model.Silo{station, peer}, agent: agent,
	}
	return svc, station, agent
}

// permeationSeedB is the fixture seed for beliefs that must survive a full
// real permeation window: B ≥ floor + PermeationMonths·ForgetRateMonthly
// (0.30 + 30·0.01 = 0.60), with margin so the post-window coverage readings
// (B ≥ floor) that weighting consumes stay intact.
const permeationSeedB = 0.8

// matureStationBeliefsThroughRealMonths produces permeation maturity the way
// the game does: it runs the real monthly dispatch pair (constant forgetting
// then permeation, the exact EVENT_METRICS_UPDATE hook order) over the station
// for a full permeation window. Fair-retune discipline (18-time-permeation
// §7.2 判据 2): tests never write Matured / PermeationCounter directly —
// maturity is what the real mechanism produces from the seeded beliefs.
func matureStationBeliefsThroughRealMonths(station *model.Silo) {
	cfg := engine.DefaultInformationConfig()
	for i := 0; i < cfg.PermeationMonths; i++ {
		engine.ApplyBeliefForgetting(station, cfg)
		engine.ApplyPermeation(station, cfg)
	}
}

// qualifyInformationResidents 给 fixture 补上居民接受层。《共证》解耦后，部门
// 成熟事实只是结构门的一半；结局仲裁还要求 ≥ informationResidentAcceptShare
// 的居民对 informationGateFactCount 条事实达到 B ≥ informationResidentAcceptB。
// 居民门按 model.ALL_FRAGMENTS 统计，所以这里补的是真实事实 ID，而不是 fixture
// 用来跑成熟的 a/b/c 占位事实。门槛保持生产值不变。
func qualifyInformationResidents(station *model.Silo, facts ...string) {
	if len(facts) == 0 {
		facts = informationResidentFactIDs(informationGateFactCount)
	}
	station.Residents = append(station.Residents, model.Resident{
		ID: 9001, Name: "Public fact accepted", Alive: true, Influence: 1,
		Beliefs: informationResidentBeliefs(facts),
	})
}

// informationResidentFactIDs 取真实、非泄漏、非派系事实 ID，供居民接受层使用。
func informationResidentFactIDs(need int) []string {
	facts := make([]string, 0, need)
	for _, factID := range model.ALL_FRAGMENTS {
		if engine.IsLeakFact(factID) || engine.IsFactionFact(factID) {
			continue
		}
		facts = append(facts, factID)
		if len(facts) >= need {
			break
		}
	}
	return facts
}

// informationResidentBeliefs 把给定事实包成刚过接受门槛的居民信念。
func informationResidentBeliefs(facts []string) []model.FactBelief {
	beliefs := make([]model.FactBelief, 0, len(facts))
	for _, fact := range facts {
		beliefs = append(beliefs, model.FactBelief{FactID: fact, B: informationResidentAcceptB + 0.01})
	}
	return beliefs
}

func TestWeightedEndingRecordsAllEntityKinds(t *testing.T) {
	svc, station, _ := weightedEndingFixture("TIME")
	// Qualify several candidates so every entity kind can score: destruction
	// with an open snapshot (TIME + EXCLUSIONIST convergence), an escape group
	// (REBELLION), and department fragments (INFORMATION).
	svc.world.Silo1.Alive = false
	station.Silo1Destroyed = true
	station.PreFallSnapshot = model.PreFallIdeologySnapshot{Taken: true, OpenQualified: true, DominantAxis: model.IdeologyProForeign}
	station.EscapedGroup = model.EscapeGroup{Initialized: true, Population: 120, Surviving: true}
	for _, prof := range []model.Profession{{ID: 1, Name: "IT"}, {ID: 2, Name: "Judicial"}} {
		prof.KnownFragments = []string{"a", "b", "c", "d", "e"}
		// Gate reads permeation maturity: seed strong beliefs, then let the
		// real monthly dispatch (forgetting + permeation) mature them.
		prof.Beliefs = []model.FactBelief{
			{FactID: "a", B: permeationSeedB}, {FactID: "b", B: permeationSeedB}, {FactID: "c", B: permeationSeedB},
		}
		station.Professions = append(station.Professions, prof)
	}
	matureStationBeliefsThroughRealMonths(station)
	station.Factions = []model.Faction{{
		ID: 2, Name: "Open Circle", Signature: "pro_foreign:High", Influence: 1, Cohesion: 1,
	}}
	station.Residents = []model.Resident{{
		ID: 3, Name: "Named Resident", Alive: true, Influence: 1,
		Ideologies: map[string]float64{model.IdeologyProForeign: 1},
	}}
	decision := svc.resolveWeightedEnding(station, svc.agent)
	if decision == nil {
		t.Fatal("expected a weighted decision")
	}
	kinds := map[string]bool{}
	var total float64
	for _, contribution := range decision.Contributions {
		kinds[contribution.Kind] = true
		for _, outcome := range endingOutcomeOrder {
			total += contribution.Scores[outcome]
		}
	}
	for _, kind := range []string{"player", "faction", "resident", "silo1"} {
		if !kinds[kind] {
			t.Fatalf("missing %s contribution: %+v", kind, decision.Contributions)
		}
	}
	for _, outcome := range endingOutcomeOrder {
		var outcomeTotal float64
		for _, contribution := range decision.Contributions {
			outcomeTotal += contribution.Scores[outcome]
		}
		if math.Abs(outcomeTotal-decision.Scores[outcome]) > 1e-12 {
			t.Fatalf("score audit mismatch for %s: contributions=%v total=%v", outcome, outcomeTotal, decision.Scores[outcome])
		}
	}
	if total == 0 || decision.Selected == "" {
		t.Fatalf("empty decision: %+v", decision)
	}
}

func TestWeightedEndingFactionsAndNamedResidentsCanOverridePlayer(t *testing.T) {
	// REBELLION qualification needs a surviving escape group (G5); with it,
	// faction and resident weights can still override the player's direction.
	// Layer 2 注：存续群体带来群体质量贡献项 (REBELLION +2.0×0.4)，基线侧
	// 用 11×2 项信念覆盖 (+0.05×22) 把 INFORMATION 重新抬到基线之上。
	svc, station, _ := weightedEndingFixture("INFORMATION")
	station.EscapedGroup = model.EscapeGroup{Initialized: true, Population: 200, Surviving: true}
	beliefFacts := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"}
	for _, prof := range []model.Profession{{ID: 1, Name: "IT"}, {ID: 2, Name: "Judicial"}} {
		prof.KnownFragments = beliefFacts
		// Gate reads permeation maturity: seed strong beliefs (they must stay
		// above the floor after the real window so the coverage term in the
		// weighting arithmetic is unchanged), then mature through real months.
		beliefs := make([]model.FactBelief, 0, len(beliefFacts))
		for _, fact := range beliefFacts {
			beliefs = append(beliefs, model.FactBelief{FactID: fact, B: permeationSeedB})
		}
		prof.Beliefs = beliefs
		station.Professions = append(station.Professions, prof)
	}
	matureStationBeliefsThroughRealMonths(station)
	// 碎片桥重锚后《共证》入池还要求居民接受层：部门成熟事实只是一半。
	qualifyInformationResidents(station)
	baseline := svc.resolveWeightedEnding(station, svc.agent)
	if baseline.Selected != "INFORMATION" {
		t.Fatalf("baseline with qualified public facts should stay INFORMATION: %+v", baseline)
	}
	station.Factions = []model.Faction{{ID: 4, Name: "Revolutionaries", Influence: 20, Cohesion: 0}}
	withFaction := svc.resolveWeightedEnding(station, svc.agent)
	if withFaction.Selected != "REBELLION" || withFaction.Selected == baseline.Selected {
		t.Fatalf("faction weight did not change the outcome: baseline=%s faction=%s", baseline.Selected, withFaction.Selected)
	}

	svc2, station2, _ := weightedEndingFixture("INFORMATION")
	station2.EscapedGroup = model.EscapeGroup{Initialized: true, Population: 200, Surviving: true}
	// 请求的结局必须先自己入池（新的“请求被拒=继续模拟”语义）：先让《共证》
	// 的两层资格成立，再看具名居民能否把它改写成《越岭》。
	for _, prof := range []model.Profession{{ID: 1, Name: "IT"}, {ID: 2, Name: "Judicial"}} {
		prof.KnownFragments = beliefFacts
		beliefs := make([]model.FactBelief, 0, len(beliefFacts))
		for _, fact := range beliefFacts {
			beliefs = append(beliefs, model.FactBelief{FactID: fact, B: permeationSeedB})
		}
		prof.Beliefs = beliefs
		station2.Professions = append(station2.Professions, prof)
	}
	matureStationBeliefsThroughRealMonths(station2)
	qualifyInformationResidents(station2)
	station2.Residents = append(station2.Residents, model.Resident{
		ID: 5, Name: "Ambitious Resident", Alive: true, Influence: 50, Ambition: 1,
		Ideologies: map[string]float64{},
		Beliefs:    informationResidentBeliefs(informationResidentFactIDs(informationGateFactCount)),
	})
	withResident := svc2.resolveWeightedEnding(station2, svc2.agent)
	if withResident.Selected != "REBELLION" {
		t.Fatalf("named resident weight did not affect the outcome: %+v", withResident)
	}
}

// 请求被拒 = 继续模拟：一次《共证》请求只有在它自己通过两层资格、进入 pool
// 时才进入加权。未准备好时即便《深闭》可以入池，也不能把这次请求判成出局。
func TestUnqualifiedTerminalRequestContinuesSimulation(t *testing.T) {
	svc, station, _ := weightedEndingFixture("INFORMATION")
	station.EscapedGroup = model.EscapeGroup{Initialized: true, Population: 200, Surviving: true}
	// 1 号覆灭会让《深闭》有资格入池；这是旧行为下“请求被拒 → 深闭”的复现条件。
	station.Silo1Destroyed = true
	decision := svc.resolveWeightedEnding(station, svc.agent)
	if decision.Selected != "" {
		t.Fatalf("unqualified INFORMATION request must continue simulating, got %s: %+v", decision.Selected, decision)
	}
	if !contains(decision.Pool, endingExclusionist) {
		t.Fatalf("fixture should keep EXCLUSIONIST in pool to reproduce the old failure: %+v", decision.Pool)
	}
	if !contains(decision.Pool, endingRebellion) {
		t.Fatalf("fixture should keep REBELLION qualified: %+v", decision.Pool)
	}
}

// 地平线例外：Silo 1 覆灭后的 TIME 请求是 130 的收束；TIME 自己的思潮闸
// 未过时，封闭惯性仍按原口径落《深闭》，不把地平线无限推迟。
func TestHorizonTimeRequestStillSettlesExclusionist(t *testing.T) {
	svc, station, _ := weightedEndingFixture("TIME")
	station.Silo1Destroyed = true
	decision := svc.resolveWeightedEnding(station, svc.agent)
	if decision.Selected != endingExclusionist {
		t.Fatalf("horizon TIME request with failed gate should settle EXCLUSIONIST, got %q: %+v", decision.Selected, decision)
	}
}

func contains(list []string, want string) bool {
	for _, got := range list {
		if got == want {
			return true
		}
	}
	return false
}

func TestWeightedEndingUsesSilo1AndDeterministicTieOrder(t *testing.T) {
	// Silo 1 destruction only feeds TIME after the pre-fall ideology gate passes.
	svc, station, _ := weightedEndingFixture("TIME")
	svc.world.Silo1.Alive = false
	station.Silo1Destroyed = true
	station.PreFallSnapshot = model.PreFallIdeologySnapshot{Taken: true, OpenQualified: true, DominantAxis: model.IdeologyProForeign}
	first := svc.resolveWeightedEnding(station, svc.agent)
	second := svc.resolveWeightedEnding(station, svc.agent)
	if first.Selected != "TIME" {
		t.Fatalf("Silo 1 destruction with a qualified snapshot did not contribute to TIME: %+v", first)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("identical entities produced different decisions: %+v vs %+v", first, second)
	}

	// Same destruction, failed ideology gate: TIME is excluded and Silo 1's
	// destruction contribution must not leak into scoring (结局体系 12 §6.2).
	svc2, station2, _ := weightedEndingFixture("TIME")
	svc2.world.Silo1.Alive = false
	station2.Silo1Destroyed = true
	station2.PreFallSnapshot = model.PreFallIdeologySnapshot{Taken: true, OpenQualified: false, DominantAxis: model.IdeologyLoyalty}
	gated := svc2.resolveWeightedEnding(station2, svc2.agent)
	if gated.Selected == "TIME" {
		t.Fatalf("pure-silo ideology snapshot must not qualify TIME: %+v", gated)
	}
	if gated.Scores["TIME"] != 0 {
		t.Fatalf("excluded TIME still received score: %+v", gated)
	}
}

func TestWeightedEndingTieBreaksInFixedOrder(t *testing.T) {
	// INFORMATION and REBELLION receive identical player base and faction
	// influence weights; with a surviving escape group and public facts both
	// qualify and tie, so the fixed order must pick INFORMATION. 修复7 后玩家
	// 碎片贡献读信念覆盖，用一个具名居民的野心项 (0.8 × 0.75 × 0.5 = +0.3)
	// 给 REBELLION 补回同分；Layer 2 的群体质量项 (2.0 × 0.4 = +0.8) 再用
	// 16 项信念覆盖 (0.05 × 16) 给 INFORMATION 补回同分。
	svc, station, _ := weightedEndingFixture("REBELLION")
	station.EscapedGroup = model.EscapeGroup{Initialized: true, Population: 150, Surviving: true}
	beliefFacts := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"}
	for _, prof := range []model.Profession{{ID: 1, Name: "IT"}, {ID: 2, Name: "Judicial"}} {
		prof.KnownFragments = beliefFacts
		// Gate reads permeation maturity: seed strong beliefs (they must stay
		// above the floor after the real window so the coverage term in the
		// weighting arithmetic is unchanged), then mature through real months.
		beliefs := make([]model.FactBelief, 0, len(beliefFacts))
		for _, fact := range beliefFacts {
			beliefs = append(beliefs, model.FactBelief{FactID: fact, B: permeationSeedB})
		}
		prof.Beliefs = beliefs
		station.Professions = append(station.Professions, prof)
	}
	matureStationBeliefsThroughRealMonths(station)
	station.Factions = []model.Faction{{ID: 7, Name: "Charter Circle", Influence: 20, Cohesion: 1}}
	station.Residents = []model.Resident{{
		ID: 8, Name: "Ambitious Balancer", Alive: true, Influence: 0.75, Ambition: 0.5,
		Ideologies: map[string]float64{},
		// 居民接受层：用具名居民本人承接真实事实的接受面，而不是另加一个人
		// （另加会改变接受比例与野心权重，打乱本用例要测的同分平局）。
		Beliefs: informationResidentBeliefs(informationResidentFactIDs(informationGateFactCount)),
	}}
	svc.world.Silo1.Alive = false
	if peer := svc.silos[1]; peer != nil {
		peer.Cohesion = 0
		peer.Rebellion = 0
	}
	decision := svc.resolveWeightedEnding(station, svc.agent)
	if decision.Scores["INFORMATION"] != decision.Scores["REBELLION"] || decision.Scores["INFORMATION"] == 0 {
		t.Fatalf("expected a non-zero tie, got %+v", decision.Scores)
	}
	if decision.Selected != "INFORMATION" {
		t.Fatalf("tie must resolve to the earlier candidate in fixed order: %+v", decision)
	}
	wantOrder := []string{"INFORMATION", "REBELLION", "RULE_OF_LAW", "TIME", "PERSONAL_RULE", "EXCLUSIONIST"}
	if !reflect.DeepEqual(endingOutcomeOrder, wantOrder) {
		t.Fatalf("tie-break order changed: %v", wantOrder)
	}
}

// TestCompletedBeliefGateOutweighsLivingSilo1Exclusionist locks 修复7: an agent
// who completes the belief gate must win on the INFORMATION weighting even with
// zero prestige and no legacy fragments — the old KnownFragments-based player
// term scored ~0 for commoner professions and let Silo 1's standing
// EXCLUSIONIST contribution (base 2 + cohesion) steal the settlement by a hair
// (职业横评 Mechanical-40: 3.985 vs 3.996).
func TestCompletedBeliefGateOutweighsLivingSilo1Exclusionist(t *testing.T) {
	svc, station, _ := weightedEndingFixture("INFORMATION")
	svc.agent.Ambition = 0
	svc.agent.Influence = 0
	svc.agent.KnownFragments = nil
	names := []string{"Mayor", "Judicial", "IT", "Police", "Medical", "Supply", "Mechanical", "Mines", "Agricultural"}
	for i, name := range names {
		station.Professions = append(station.Professions, model.Profession{
			ID:   uint(i + 1),
			Name: name,
			Beliefs: []model.FactBelief{
				{FactID: "a", B: permeationSeedB}, {FactID: "b", B: permeationSeedB}, {FactID: "c", B: permeationSeedB},
			},
		})
	}
	matureStationBeliefsThroughRealMonths(station)
	// 居民层：完成信念门的玩家仍要走居民接受面，否则《共证》不入池。
	qualifyInformationResidents(station)
	// Closed order still dominates: EXCLUSIONIST qualifies, and Silo 1 alive
	// gives it its standing base+cohesion contribution.
	station.Cohorts = []model.PopulationCohort{{
		ID: 1, Count: 100,
		Ideologies: map[string]float64{model.IdeologyLoyalty: 0.8, model.IdeologyProForeign: 0.1},
	}}

	decision := svc.resolveWeightedEnding(station, svc.agent)
	if decision == nil || decision.Selected != endingInformation {
		t.Fatalf("completed belief gate must settle INFORMATION, got %+v", decision)
	}
	if decision.Scores[endingInformation] <= decision.Scores[endingExclusionist] {
		t.Fatalf("INFORMATION must outscore the living-Silo1 EXCLUSIONIST base: %+v", decision.Scores)
	}
}

func TestWeightedEndingAcceptsLowercaseEngineTrigger(t *testing.T) {
	svc, station, _ := weightedEndingFixture("time")
	if decision := svc.resolveWeightedEnding(station, svc.agent); decision == nil {
		t.Fatal("lowercase JS victory trigger was not arbitrated")
	}
}

func TestEndingDecisionSurvivesSaveResume(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "weighted-ending.db")
	svc := newTwoSiloService(t, dbPath)
	if _, err := svc.CreateGame(threeSiloRequest(103)); err != nil {
		t.Fatalf("create game: %v", err)
	}
	decision := &model.EndingDecision{
		ConfigVersion: 1, Selected: "TIME", MinimumScore: 1,
		Scores:        map[string]float64{"TIME": 4},
		Contributions: []model.EndingEntityContribution{{EntityID: "silo:1", Kind: "silo1", Name: "1 号地堡", Scores: map[string]float64{"TIME": 4}}},
	}
	svc.silo.VictoryStatus = &model.VictoryStatus{IsWon: true, Type: "TIME", Decision: decision}
	if err := svc.persist(); err != nil {
		t.Fatalf("persist: %v", err)
	}
	fresh := newTwoSiloService(t, dbPath)
	if err := fresh.Resume(); err != nil {
		t.Fatalf("resume: %v", err)
	}
	if fresh.silo.VictoryStatus == nil || !reflect.DeepEqual(fresh.silo.VictoryStatus.Decision, decision) {
		t.Fatalf("ending decision was not restored: %+v", fresh.silo.VictoryStatus)
	}
}

// TestSyncSilo1PeerCapturesPreFallSnapshot locks the G4 fix: when Silo 1 dies
// through its own local ending (peer-sync path), the player station still gets
// a pre-panic ideology snapshot at the destruction tick, so TIME keeps the
// qualification it built before the fall instead of being permanently excluded.
func TestSyncSilo1PeerCapturesPreFallSnapshot(t *testing.T) {
	svc, station, _ := weightedEndingFixture("")
	station.CurrentYear, station.CurrentMonth = 80, 6
	station.Cohorts = []model.PopulationCohort{{
		ID: 1, Count: 120,
		Ideologies: map[string]float64{model.IdeologyProForeign: 0.7, model.IdeologyLoyalty: 0.2},
	}}
	svc.world.Silo1.Alive = false
	svc.world.Flags = map[string]bool{}
	svc.syncSilo1Peer()

	if !station.Silo1Destroyed {
		t.Fatal("peer destruction did not mirror silo1_destroyed onto the player station")
	}
	snap := station.PreFallSnapshot
	if !snap.Taken || !snap.OpenQualified || snap.Year != 80 || snap.Month != 6 {
		t.Fatalf("pre-fall snapshot not captured at destruction tick: %+v", snap)
	}

	station.VictoryStatus = &model.VictoryStatus{IsWon: true, Type: endingTime}
	decision := svc.resolveWeightedEnding(station, svc.agent)
	if decision == nil || decision.Selected != endingTime {
		t.Fatalf("TIME must settle from the destruction-tick snapshot, got %+v", decision)
	}
}

// TestP0SettlementCarriesAuditTrail locks the hard-failure audit contract:
// the guardrail is the sole pool entry, its contribution and explanation are
// recorded, every weighted candidate is explicitly excluded, and the weighted
// score tally stays untouched (weighting never runs).
func TestP0SettlementCarriesAuditTrail(t *testing.T) {
	cases := []struct {
		name    string
		fixture string
		fact    string
		want    string
	}{
		{"death", endingDeath, "", endingDeath},
		{"reset", endingTime, resetFactKey, endingReset},
		{"fracture", endingTime, fractureFactKey, endingFracture},
		{"compromised", endingCompromised, "", endingCompromised},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, station, _ := weightedEndingFixture(tc.fixture)
			if tc.fact != "" {
				svc.contentStates = map[uint]map[string]model.ContentEventState{
					station.ID: {tc.fact: {Triggered: true}},
				}
			}
			decision := svc.resolveWeightedEnding(station, svc.agent)
			if decision == nil || decision.Selected != tc.want {
				t.Fatalf("selected = %+v, want %s", decision, tc.want)
			}
			if len(decision.Pool) != 1 || decision.Pool[0] != tc.want {
				t.Fatalf("pool = %v, want [%s]", decision.Pool, tc.want)
			}
			if len(decision.Contributions) != 1 || decision.Contributions[0].Kind != "guardrail" {
				t.Fatalf("guardrail contribution missing: %+v", decision.Contributions)
			}
			if decision.Contributions[0].Scores[tc.want] != 1 {
				t.Fatalf("guardrail contribution score missing: %+v", decision.Contributions[0])
			}
			if decision.Explanations[tc.want] == "" {
				t.Fatalf("guardrail explanation missing: %+v", decision.Explanations)
			}
			for _, outcome := range endingOutcomeOrder {
				if outcome == tc.want {
					if _, ok := decision.Scores[outcome]; !ok || decision.Scores[outcome] != 0 {
						t.Fatalf("weighted score for selected %s = %v, want 0", outcome, decision.Scores[outcome])
					}
					continue
				}
				if decision.Excluded[outcome] == "" {
					t.Fatalf("candidate %s not excluded in P0 audit: %+v", outcome, decision.Excluded)
				}
			}
		})
	}

	// Escape-group pyrrhic conversion: REBELLION is selected by P0, so it is
	// the only pool entry and is not listed as excluded.
	svc, station, _ := weightedEndingFixture(endingDeath)
	station.EscapedGroup = model.EscapeGroup{Initialized: true, Population: 300, Surviving: true}
	pyrrhic := svc.resolveWeightedEnding(station, svc.agent)
	if pyrrhic == nil || pyrrhic.Selected != endingRebellion {
		t.Fatalf("pyrrhic conversion missing: %+v", pyrrhic)
	}
	if len(pyrrhic.Pool) != 1 || pyrrhic.Pool[0] != endingRebellion {
		t.Fatalf("pyrrhic pool = %v", pyrrhic.Pool)
	}
	if _, ok := pyrrhic.Excluded[endingRebellion]; ok {
		t.Fatalf("selected pyrrhic REBELLION must not be listed as excluded: %+v", pyrrhic.Excluded)
	}
	if pyrrhic.Explanations[endingRebellion] == "" {
		t.Fatalf("pyrrhic explanation missing: %+v", pyrrhic.Explanations)
	}
}

// TestTerminationFactsSettleWithoutVictoryRequest locks the Silo 1 settlement
// contract: termination_release / bombing_terminal are content-only DEATH
// facts and must enter arbitration even when no legacy victory_check request
// is present.
func TestTerminationFactsSettleWithoutVictoryRequest(t *testing.T) {
	for _, fact := range []string{terminationFactKey, strikeFactKey} {
		t.Run(fact, func(t *testing.T) {
			svc, station, _ := weightedEndingFixture("")
			station.VictoryStatus = nil
			svc.contentStates = map[uint]map[string]model.ContentEventState{
				station.ID: {fact: {Triggered: true}},
			}
			decision := svc.resolveWeightedEnding(station, svc.agent)
			if decision == nil || decision.Selected != endingDeath {
				t.Fatalf("%s alone must settle DEATH, got %+v", fact, decision)
			}
			if decision.Reason == "" || len(decision.Pool) != 1 || decision.Pool[0] != endingDeath {
				t.Fatalf("%s DEATH audit incomplete: %+v", fact, decision)
			}
		})
	}

	// A surviving escape group still converts the terminal fact into the
	// REBELLION pyrrhic epilogue.
	svc, station, _ := weightedEndingFixture("")
	station.VictoryStatus = nil
	station.EscapedGroup = model.EscapeGroup{Initialized: true, Population: 80, Surviving: true}
	svc.contentStates = map[uint]map[string]model.ContentEventState{
		station.ID: {terminationFactKey: {Triggered: true}},
	}
	decision := svc.resolveWeightedEnding(station, svc.agent)
	if decision == nil || decision.Selected != endingRebellion {
		t.Fatalf("termination fact + escape group must settle REBELLION, got %+v", decision)
	}
}

// TestFinishArbitrationSkipsEmptyAudit locks that "continue simulating" does
// not leave an empty LastEndingAudit record behind.
func TestFinishArbitrationSkipsEmptyAudit(t *testing.T) {
	svc, station, _ := weightedEndingFixture(endingRebellion)
	station.Rebellion = 1.0
	svc.world.LastEndingAudit = nil
	decision := svc.resolveWeightedEnding(station, svc.agent)
	if decision == nil || decision.Selected != "" {
		t.Fatalf("expected an empty-pool continue decision, got %+v", decision)
	}
	if svc.world.LastEndingAudit != nil {
		t.Fatalf("empty-pool decision overwrote LastEndingAudit: %+v", svc.world.LastEndingAudit)
	}
}

func TestWeightedEndingPreservesCatastrophicFailure(t *testing.T) {
	// P0 guardrails settle before any weighting and are never overridden.
	svc, station, _ := weightedEndingFixture("DEATH")
	station.VictoryStatus.IsWon = false
	decision := svc.resolveWeightedEnding(station, svc.agent)
	if decision == nil || decision.Selected != "DEATH" {
		t.Fatalf("death fact must settle as P0.1: %+v", decision)
	}
	for _, score := range decision.Scores {
		if score != 0 {
			t.Fatalf("hard failure must not enter weighted scoring: %+v", decision.Scores)
		}
	}

	// A surviving escape group turns the local destruction into a REBELLION
	// pyrrhic victory instead of DEATH (结局体系 12 §8).
	svc2, station2, _ := weightedEndingFixture("DEATH")
	station2.VictoryStatus.IsWon = false
	station2.EscapedGroup = model.EscapeGroup{Initialized: true, Population: 300, Surviving: true}
	pyrrhic := svc2.resolveWeightedEnding(station2, svc2.agent)
	if pyrrhic == nil || pyrrhic.Selected != "REBELLION" {
		t.Fatalf("surviving escape group must avert DEATH into REBELLION: %+v", pyrrhic)
	}

	// AGENT_COMPROMISED still outranks the pyrrhic conversion (P0.4 precedes P1).
	svc3, station3, _ := weightedEndingFixture("AGENT_COMPROMISED")
	station3.VictoryStatus.IsWon = false
	station3.EscapedGroup = model.EscapeGroup{Initialized: true, Population: 300, Surviving: true}
	compromised := svc3.resolveWeightedEnding(station3, svc3.agent)
	if compromised == nil || compromised.Selected != "AGENT_COMPROMISED" {
		t.Fatalf("identity exposure must outrank the pyrrhic conversion: %+v", compromised)
	}
}

func TestWeightedEndingP0FactKeyOrder(t *testing.T) {
	// reset_completed and fracture_confirmed are content fact keys; RESET
	// precedes FRACTURE, both precede AGENT_COMPROMISED and all weighting.
	svc, station, _ := weightedEndingFixture("AGENT_COMPROMISED")
	station.VictoryStatus.IsWon = false
	svc.contentStates = map[uint]map[string]model.ContentEventState{
		station.ID: {
			resetFactKey:    {Triggered: true},
			fractureFactKey: {Triggered: true},
		},
	}
	decision := svc.resolveWeightedEnding(station, svc.agent)
	if decision == nil || decision.Selected != "RESET" {
		t.Fatalf("RESET must precede FRACTURE and AGENT_COMPROMISED: %+v", decision)
	}

	// With a surviving escape group the reset demotes to a REBELLION pyrrhic
	// epilogue — unless the agent is already exposed: identity exposure (P0.4)
	// outranks every station-side convergence (结局体系 12 §8).
	station.VictoryStatus = &model.VictoryStatus{IsWon: true, Type: "TIME"}
	station.EscapedGroup = model.EscapeGroup{Initialized: true, Population: 100, Surviving: true}
	averted := svc.resolveWeightedEnding(station, svc.agent)
	if averted == nil || averted.Selected != "REBELLION" {
		t.Fatalf("escape group must avert RESET into REBELLION: %+v", averted)
	}
	station.VictoryStatus = &model.VictoryStatus{IsWon: false, Type: "AGENT_COMPROMISED"}
	compromised := svc.resolveWeightedEnding(station, svc.agent)
	if compromised == nil || compromised.Selected != "AGENT_COMPROMISED" {
		t.Fatalf("exposure must outrank the reset pyrrhic conversion: %+v", compromised)
	}
}

// personalRuleStation builds a station standing on the G12 ruling: a named
// Mayor with personal legitimacy, high police obedience, low W, and a Judicial
// in the contested state (neutral — neither IT's nor the Mayor's).
func personalRuleStation() *model.Silo {
	station := &model.Silo{ID: 1, Name: "10 号地堡"}
	station.Mayor = model.MayorOffice{Initialized: true, HolderResidentID: 7, HolderName: "Named Mayor", Legitimacy: 0.6}
	station.Authority = model.ShadowAuthority{
		Initialized: true, W: 20, PoliceObedience: 0.7,
		Judicial: model.JudicialAttachment{IT: 1, Regime: "SWING"},
	}
	return station
}

// TestPersonalRuleEligibilityFollowsRuling locks the G12 qualification: police
// obedience + Mayor legitimacy, with the Judicial's neutrality no obstacle —
// only its return to IT control blocks. No judgment reads "Judicial belongs to
// the Mayor" (02-personal-rule §4, 16-chain-personal-rule §4).
func TestPersonalRuleEligibilityFollowsRuling(t *testing.T) {
	if ok, reason := personalRuleEligible(personalRuleStation()); !ok {
		t.Fatalf("obedience + legitimacy + neutral Judicial must qualify: %s", reason)
	}

	cases := []struct {
		name   string
		mutate func(*model.Silo)
	}{
		{"Judicial back in IT hands", func(s *model.Silo) { s.Authority.Judicial.Regime = "IT" }},
		{"W still high", func(s *model.Silo) { s.Authority.W = 40 }},
		{"obedience too low", func(s *model.Silo) { s.Authority.PoliceObedience = 0.4 }},
		{"legitimacy too low", func(s *model.Silo) { s.Mayor.Legitimacy = 0.2 }},
		{"no named holder", func(s *model.Silo) { s.Mayor.HolderResidentID = 0 }},
	}
	for _, tc := range cases {
		station := personalRuleStation()
		tc.mutate(station)
		if ok, reason := personalRuleEligible(station); ok {
			t.Fatalf("%s must disqualify PERSONAL_RULE", tc.name)
		} else if reason == "" {
			t.Fatalf("%s must carry an exclusion reason", tc.name)
		}
	}

	// A locked pact does not block PERSONAL_RULE; the two convergences may
	// coexist and the fixed tie order prefers RULE_OF_LAW (02 §4 last row).
	pacted := personalRuleStation()
	pacted.Authority.Judicial.Regime = "PACT"
	pacted.Authority.Judicial.PactLocked = true
	if ok, reason := personalRuleEligible(pacted); !ok {
		t.Fatalf("pact lock must not disqualify PERSONAL_RULE: %s", reason)
	}
}

// TestWeightedEndingPersonalRuleArbitratesWithoutJudicialAttachment locks the
// end-to-end path: the ruling-state station enters the pool and wins on its
// own support, and the same station with the Judicial back in IT hands no
// longer qualifies.
func TestWeightedEndingPersonalRuleArbitratesWithoutJudicialAttachment(t *testing.T) {
	svc, station, agent := weightedEndingFixture("PERSONAL_RULE")
	*station = *personalRuleStation()
	station.VictoryStatus = &model.VictoryStatus{IsWon: true, Type: "PERSONAL_RULE"}
	agent.Ambition = 1
	agent.Influence = 1 // pushes the personal-rule score past the minimum

	decision := svc.resolveWeightedEnding(station, agent)
	if decision == nil || decision.Selected != "PERSONAL_RULE" {
		t.Fatalf("ruling-state station must arbitrate PERSONAL_RULE: %+v", decision)
	}

	station.Authority.Judicial.Regime = "IT"
	blocked := svc.resolveWeightedEnding(station, agent)
	if blocked != nil && blocked.Selected == "PERSONAL_RULE" {
		t.Fatalf("Judicial back in IT hands must block PERSONAL_RULE: %+v", blocked)
	}
}

// TestCharterWindowDoesNotCedeToExclusionist 回归：宪章已进入锁定窗口
// (W≤18、Q≥0.85、2 条独立公共事实、起草已召集) 时，《人治》被冻结；此时
// 《深闭》不能因此成为唯一候选并在契约锁定前一月抢先结算。冻结期应返回
// 空池继续模拟；窗口失效（W 回升）后《深闭》恢复原资格。
//
// 实测断点：磐石/荒年土著的公议线在 W 已压到 0、Q=1、2 条事实时，因
// PERSONAL_RULE 请求触发仲裁，而冻结只剩 EXCLUSIONIST 入池，于锁定前一月
// 被《深闭》结算，公议线永远锁不上。
// charterWindowStation 构造"玩家推动的宪章进入锁定窗口"的站点：W/Q/事实
// 达标、起草已召集、契约尚未锁定；具名 Mayor 使《人治》本可入池，封闭队列
// 主导使《深闭》本可入池——两者都必须被公议优先挡住。
func charterWindowStation() *model.Silo {
	station := personalRuleStation()
	station.Authority.W = 15
	station.Authority.Judicial.PublicEvidenceQ = 0.95
	station.Authority.Judicial.IndependentPublicFacts = 2
	station.Authority.Judicial.PactQualified = true
	station.Authority.Judicial.Pact = 0.9
	station.Cohorts = []model.PopulationCohort{{
		ID: 1, Count: 100,
		Ideologies: map[string]float64{
			model.IdeologyLoyalty:    0.7,
			model.IdeologyProForeign: 0.2,
		},
	}}
	// 引擎每月会刷新 Mayor 持有者；补上具名居民，避免 fixture 里被清空。
	station.Residents = []model.Resident{{ID: 7, Name: "Named Mayor", Profession: "Mayor", Alive: true}}
	return station
}

func markCharterDraftConvened(svc *GameService, station *model.Silo) {
	svc.contentStates = map[uint]map[string]model.ContentEventState{
		station.ID: {
			"special:charter_draft_convened": {
				SiloID: station.ID, EventKey: "special:charter_draft_convened", Triggered: true,
			},
		},
	}
}

func charterWindowFixture() (*GameService, *model.Silo, *model.Agent) {
	svc, station, agent := weightedEndingFixture(endingPersonalRule)
	*station = *charterWindowStation()
	station.VictoryStatus = &model.VictoryStatus{IsWon: true, Type: endingPersonalRule}
	markCharterDraftConvened(svc, station)
	agent.Ambition = 1
	agent.Influence = 1
	return svc, station, agent
}

func TestCharterWindowDoesNotCedeToExclusionist(t *testing.T) {
	svc, station, agent := charterWindowFixture()
	if !exclusionistEligible(station) {
		t.Fatal("fixture must keep closed-order dominance so EXCLUSIONIST would qualify")
	}

	decision := svc.resolveWeightedEnding(station, agent)
	if decision == nil {
		t.Fatal("expected an audit decision")
	}
	if decision.Selected != "" {
		t.Fatalf("active charter window must defer settlement instead of ceding to EXCLUSIONIST: %+v", decision)
	}
	if len(decision.Pool) != 0 {
		t.Fatalf("active charter window must leave no qualified pool: %v", decision.Pool)
	}
	if decision.Excluded[endingExclusionist] == "" || decision.Excluded[endingPersonalRule] == "" {
		t.Fatalf("frozen candidates must carry exclusion reasons: %v", decision.Excluded)
	}
}

// TestCharterWindowLocksPactInsteadOfLooping 锁住"空池继续模拟"的出口：
// 窗口持续成立时，契约动力学必须在 PactEntryMonths 内自然锁定，随后的
// RULE_OF_LAW 请求直接结算——不能变成无限空池。
func TestCharterWindowLocksPactInsteadOfLooping(t *testing.T) {
	svc, station, agent := charterWindowFixture()
	cfg := engine.DefaultAuthorityConfig()
	lockedAt := 0
	for month := 1; month <= cfg.PactEntryMonths+1 && lockedAt == 0; month++ {
		decision := svc.resolveWeightedEnding(station, agent)
		if decision == nil || decision.Selected != "" {
			t.Fatalf("窗口第 %d 月必须继续模拟，实际 %+v", month, decision)
		}
		// 真实月度权威推进：高曝光把 W 平衡点压到 10，窗口保持成立。
		engine.AdvanceAuthority(station, engine.AuthorityInputs{Exposure: 1})
		if station.Authority.W > cfg.PactOpenW {
			t.Fatalf("窗口应在第 %d 月保持成立，但 W=%.2f", month, station.Authority.W)
		}
		if station.Authority.Judicial.PactLocked {
			lockedAt = month
		}
	}
	if lockedAt == 0 || lockedAt > cfg.PactEntryMonths {
		t.Fatalf("宪章窗口持续成立时必须在 %d 月内锁约章，实际 lockedAt=%d (locked=%v)",
			cfg.PactEntryMonths, lockedAt, station.Authority.Judicial.PactLocked)
	}

	station.VictoryStatus = &model.VictoryStatus{IsWon: true, Type: endingRuleOfLaw}
	decision := svc.resolveWeightedEnding(station, agent)
	if decision == nil || decision.Selected != endingRuleOfLaw {
		t.Fatalf("锁定后应结算 RULE_OF_LAW，实际 %+v", decision)
	}
}

// TestCharterWindowGuardReleasesWhenWindowCloses 锁住窗口合法性的三个出口：
// W 回升、事实不足、起草未召集时，公议优先不再冻结《深闭》，其资格恢复。
func TestCharterWindowGuardReleasesWhenWindowCloses(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*GameService, *model.Silo)
	}{
		{"W 回升", func(_ *GameService, s *model.Silo) { s.Authority.W = 40 }},
		{"事实不足", func(_ *GameService, s *model.Silo) { s.Authority.Judicial.IndependentPublicFacts = 1 }},
		{"起草未召集", func(svc *GameService, s *model.Silo) { svc.contentStates = nil }},
	}
	for _, tc := range cases {
		svc, station, agent := charterWindowFixture()
		tc.mutate(svc, station)
		decision := svc.resolveWeightedEnding(station, agent)
		if decision == nil {
			t.Fatalf("%s: expected an audit decision", tc.name)
		}
		if decision.Excluded[endingExclusionist] != "" {
			t.Fatalf("%s: 窗口合法性失效后《深闭》必须恢复资格: %v", tc.name, decision.Excluded)
		}
		qualified := false
		for _, ending := range decision.Pool {
			if ending == endingExclusionist {
				qualified = true
			}
		}
		if !qualified {
			t.Fatalf("%s: 窗口失效后《深闭》应在池中，实际 %v", tc.name, decision.Pool)
		}
	}
}

// TestRuleOfLawExplanationCoversFourDimensions locks 子项 7: the RULE_OF_LAW
// arbitration carries the four-dimension audit explanation (motive /
// intervention / evidence / adhesion, 10 §9), whether or not it qualifies.
func TestRuleOfLawExplanationCoversFourDimensions(t *testing.T) {
	svc, station, agent := weightedEndingFixture("RULE_OF_LAW")
	decision := svc.resolveWeightedEnding(station, agent)
	if decision == nil {
		t.Fatal("expected a decision")
	}
	explanation := decision.Explanations["RULE_OF_LAW"]
	for _, dimension := range []string{"动机:", "介入:", "证据:", "附着:"} {
		if !strings.Contains(explanation, dimension) {
			t.Fatalf("RULE_OF_LAW explanation missing %s: %q", dimension, explanation)
		}
	}
}

func TestWeightedEndingEmptyPoolContinuesSimulation(t *testing.T) {
	// A rebellion peak without escape, fracture, or other qualified candidates
	// must not force an ending: the request is rejected and simulation goes on.
	svc, station, _ := weightedEndingFixture("REBELLION")
	station.Rebellion = 1.0
	decision := svc.resolveWeightedEnding(station, svc.agent)
	if decision == nil {
		t.Fatal("expected an audit decision even for a rejected request")
	}
	if decision.Selected != "" {
		t.Fatalf("unqualified rebellion must continue simulating, got %+v", decision)
	}
}

// TestAnchorClosedSnapshotSettlesAtMinimum 回归：覆灭 + 封闭快照 + 无社会支撑的
// 锚点局必须在锚点评估当月结算为《深闭》，而不是每月被拒、拖到第 110 月。
//
// 旧行为：EXCLUSIONIST 底分恰为 MinimumScore=1，P3 用严格 ">" 选人，池里唯一
// 候选被拒 → VictoryStatus 清空 → 下月 victory_check 再次请求 TIME，直到社会
// 支撑偶然过线。实测（docs/research/29 §11.5）曾拖到第 110 月。
//
// 修复只在"覆灭 + 快照取到 + 思潮闸判封闭"时允许《深闭》以等号入池。本测试同时
// 锁住两个边界：开放快照仍归 TIME、未覆灭不强制结算、有其它线支撑时不抢。
func TestAnchorClosedSnapshotSettlesAtMinimum(t *testing.T) {
	// A. 目标场景：锚点请求 + 封闭快照 + 开放派系把《深闭》净分压到地板以下。
	svc, station, _ := weightedEndingFixture(endingTime)
	svc.world.Silo1.Alive = false
	svc.silos[1].Cohesion = 0 // 去掉 peer 给《深闭》的结构分
	station.Silo1Destroyed = true
	station.PreFallSnapshot = model.PreFallIdeologySnapshot{Taken: true, OpenQualified: false}
	// 《深闭》底分是 MinimumScore，但开向居民会把它压成负值（实测 seed 2304 为
	// -2.96）；这正是"无社会支撑"的真实形态，不能只处理"恰为 1"。
	station.Residents = []model.Resident{
		{ID: 1, Name: "开放居民 A", Alive: true, Influence: 5, Ideologies: map[string]float64{model.IdeologyProForeign: 1}},
		{ID: 2, Name: "开放居民 B", Alive: true, Influence: 5, Ideologies: map[string]float64{model.IdeologyProForeign: 1}},
	}

	decision := svc.resolveWeightedEnding(station, svc.agent)
	if decision == nil || decision.Selected != endingExclusionist {
		t.Fatalf("锚点封闭快照必须当次结算为《深闭》，实际 Selected=%q (%+v)", decision.Selected, decision)
	}
	if got := decision.Scores[endingExclusionist]; got >= defaultEndingWeightConfig.MinimumScore {
		t.Fatalf("回归前提失效：开放居民应把《深闭》净分压到地板以下，实际 %.6f", got)
	}

	// B. 开放快照仍由 TIME 竞争，修复不得越界。
	open, openStation, _ := weightedEndingFixture(endingTime)
	open.world.Silo1.Alive = false
	open.silos[1].Cohesion = 0
	openStation.Silo1Destroyed = true
	openStation.PreFallSnapshot = model.PreFallIdeologySnapshot{Taken: true, OpenQualified: true}
	if d := open.resolveWeightedEnding(openStation, open.agent); d == nil || d.Selected != endingTime {
		t.Fatalf("开放快照应仍结算 TIME，实际 %+v", d)
	}

	// C. 未覆灭不得被锚点兜底强制结算。
	alive, aliveStation, _ := weightedEndingFixture(endingTime)
	aliveStation.PreFallSnapshot = model.PreFallIdeologySnapshot{Taken: true, OpenQualified: false}
	if d := alive.resolveWeightedEnding(aliveStation, alive.agent); d == nil || d.Selected != "" {
		t.Fatalf("未覆灭的局不得强制结算，实际 %+v", d)
	}

	// D. 有其它线支撑时不抢：存续逃出群体应结算《越岭》。
	supported, supStation, _ := weightedEndingFixture(endingTime)
	supported.world.Silo1.Alive = false
	supported.silos[1].Cohesion = 0
	supStation.Silo1Destroyed = true
	supStation.PreFallSnapshot = model.PreFallIdeologySnapshot{Taken: true, OpenQualified: false}
	supStation.EscapedGroup = model.EscapeGroup{Initialized: true, Population: 100, Surviving: true}
	if d := supported.resolveWeightedEnding(supStation, supported.agent); d == nil || d.Selected != endingRebellion {
		t.Fatalf("有存续逃出群体时应结算《越岭》，实际 %+v", d)
	}
}
