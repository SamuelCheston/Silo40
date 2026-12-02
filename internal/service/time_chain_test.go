package service

import (
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"silo40/internal/engine"
	"silo40/internal/model"
)

// TestTimeLineContentLoads locks that the TIME batch still loads from events/
// after the 2026-12-02 Y130 anchor removal. pre_fall_choice is dead content:
// it must no longer carry a calendar fallback deadline, while its archival
// definitions (and the three response actions) remain loadable for a future
// non-calendar TIME restoration.
func TestTimeLineContentLoads(t *testing.T) {
	svc := bootstrapRealContent(t)

	defs := map[string]engine.ContentEventDefinition{}
	for _, def := range svc.contentDefinitions {
		defs[def.Key] = def
	}
	for _, key := range []string{
		"special:open_discourse_milestone",
		"special:pre_fall_choice",
	} {
		if _, ok := defs[key]; !ok {
			t.Fatalf("expected content definition %q to load from events/", key)
		}
	}
	choice := defs["special:pre_fall_choice"]
	if choice.DeadlineYear != 0 || choice.DeadlineMonth != 0 {
		t.Fatalf("dead pre_fall_choice must not carry a calendar fallback deadline: %+v", choice)
	}
	for actionID, key := range map[string]string{
		"PRE_FALL_LOYALTY_MOBILIZATION": "player_actions:pre_fall_loyalty_mobilization",
		"PRE_FALL_TOTAL_RIOT":           "player_actions:pre_fall_total_riot",
		"PRE_FALL_OPEN_INQUIRY":         "player_actions:pre_fall_open_inquiry",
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

// TestTimeChainFires drives the line on the real bus wiring after the anchor
// removal: open discourse still lights under pro-foreign departments, but the
// pre-fall moment is dead content and must not fire at Y7 nor be force-raised
// by a calendar deadline. This locks the "no new written year window" rule.
func TestTimeChainFires(t *testing.T) {
	boot := bootstrapRealContent(t)
	svc := chainTestService(
		pickContentDef(t, boot, "special:open_discourse_milestone"),
		pickContentDef(t, boot, "special:pre_fall_choice"),
	)

	svc.silo.CurrentYear, svc.silo.CurrentMonth = 129, 1
	for i := 1; i <= 2; i++ {
		svc.silo.Professions = append(svc.silo.Professions, model.Profession{
			ID: uint(i), SiloID: svc.silo.ID, Name: string(rune('A' + i)),
			Ideologies: map[string]float64{"pro_foreign": 0.6},
		})
	}

	svc.queueSystemContentEvents("TEST")
	svc.drainQueuedEvents()
	if !contentTriggered(svc, "special:open_discourse_milestone") {
		t.Fatal("open_discourse_milestone did not fire under pro-foreign departments")
	}
	if contentTriggered(svc, "special:pre_fall_choice") {
		t.Fatal("dead pre_fall_choice must not fire at the old Y7 time point")
	}

	// No calendar fallback: even past the old Y7M10 deadline, dead content
	// must stay unlit.
	svc2 := chainTestService(pickContentDef(t, boot, "special:pre_fall_choice"))
	svc2.silo.CurrentYear, svc2.silo.CurrentMonth = 129, 11
	svc2.queueSystemContentEvents("TEST")
	svc2.drainQueuedEvents()
	if contentTriggered(svc2, "special:pre_fall_choice") {
		t.Fatal("dead pre_fall_choice must not be force-raised by a calendar deadline")
	}
}

// TestPreFallChoicesEffects locks the three response effects (34-spec §1 T-2):
// loyalty mobilization writes the cohort loyalty tilt, total riot damages
// sustenance, open inquiry records the moment. Runs on a real gated service
// (ExecuteAction persists).
func TestPreFallChoicesEffects(t *testing.T) {
	newGame := func(name string) *GameService {
		svc := newGatedService(t, filepath.Join(t.TempDir(), name))
		req := threeSiloRequest(3301)
		req.Profession = "Supply"
		if _, err := svc.CreateGame(req); err != nil {
			t.Fatalf("create game: %v", err)
		}
		// Let the opening cascade (archive broadcast and its followers) settle
		// before measuring choice effects: one extra sweep drains the lagging
		// history_burden_awakened follow-up.
		if _, err := svc.PassTime(1); err != nil {
			t.Fatalf("settle opening month: %v", err)
		}
		svc.queueSystemContentEvents("TEST")
		svc.drainQueuedEvents()
		svc.silo.Rebellion = 0.2 // headroom so the calming delta is not clamped
		// The pre-fall moment has arrived: unlock the three responses.
		svc.statesMapFor(svc.silo.ID)["special:pre_fall_choice"] = model.ContentEventState{
			SiloID: svc.silo.ID, EventKey: "special:pre_fall_choice", Triggered: true,
		}
		svc.refreshActionProgress()
		return svc
	}
	executeChoice := func(svc *GameService, actionID string) {
		t.Helper()
		outcome, err := svc.ExecuteAction(model.AgentAction{Type: model.ActionPlayerEvent, ActionID: actionID})
		if err != nil {
			t.Fatalf("execute %s: %v", actionID, err)
		}
		if !outcome.Result.Executed {
			t.Fatalf("%s rejected: %+v", actionID, outcome.Result)
		}
	}

	// Loyalty mobilization: calms the station, tilts every cohort loyal.
	svc := newGame("prefall-loyalty.db")
	before := svc.silo.Rebellion
	cohortBefore := svc.silo.Cohorts[0].Ideologies[model.IdeologyLoyalty]
	cohortWant := cohortBefore + 0.10
	if cohortWant > 1 {
		cohortWant = 1 // clampUnit
	}
	executeChoice(svc, "PRE_FALL_LOYALTY_MOBILIZATION")
	if !contentTriggered(svc, "player_actions:pre_fall_loyalty_mobilization") {
		t.Fatal("loyalty mobilization completion key missing")
	}
	if svc.silo.Rebellion != before-0.05 {
		t.Fatalf("loyalty mobilization must calm rebellion: %v, want %v", svc.silo.Rebellion, before-0.05)
	}
	if got := svc.silo.Cohorts[0].Ideologies[model.IdeologyLoyalty]; got != cohortWant {
		t.Fatalf("cohort loyalty tilt not applied: %v, want %v", got, cohortWant)
	}

	// Total riot: raises rebellion, damages every floor.
	svc2 := newGame("prefall-riot.db")
	before2 := svc2.silo.Rebellion
	floorsBefore := make([]float64, len(svc2.silo.Floors))
	for i, floor := range svc2.silo.Floors {
		floorsBefore[i] = floor.Stability
	}
	executeChoice(svc2, "PRE_FALL_TOTAL_RIOT")
	if svc2.silo.Rebellion != before2+0.15 {
		t.Fatalf("total riot must raise rebellion: %v, want %v", svc2.silo.Rebellion, before2+0.15)
	}
	for i, floor := range svc2.silo.Floors {
		want := floorsBefore[i] - 0.1
		if want < 0 {
			want = 0
		}
		if floor.Stability != want {
			t.Fatalf("total riot must damage every floor by 0.1: floor %d got %v want %v", i, floor.Stability, want)
		}
	}

	// Open inquiry: records the moment in the history burden. Keep the burden
	// low enough that the choice's +0.03 does not trip archive_purge_order
	// (hb >= 0.12) during the same sweep.
	svc3 := newGame("prefall-inquiry.db")
	svc3.silo.HistoryBurden = 0.05
	before3 := svc3.silo.HistoryBurden
	executeChoice(svc3, "PRE_FALL_OPEN_INQUIRY")
	if svc3.silo.HistoryBurden != before3+0.03 {
		t.Fatalf("open inquiry must record the moment: %v, want %v", svc3.silo.HistoryBurden, before3+0.03)
	}
}

// TestTimeEndingNarrativeAndOverlap locks 35-time-endgame: the TIME
// settlement tells the no-one-left-to-sign story with the snapshot facts,
// and the INFORMATION/TIME overlap settles in one pool — different facts,
// no substitution, fixed tie-break.
func TestTimeEndingNarrativeAndOverlap(t *testing.T) {
	newTimeStation := func() (*GameService, *model.Silo) {
		svc, station, _ := weightedEndingFixture("TIME")
		// Consistent world state: the station reports the destruction and the
		// world agrees Silo 1 is gone (destroyed-base weighting).
		svc.world.Silo1.Alive = false
		station.Silo1Destroyed = true
		station.PreFallSnapshot = model.PreFallIdeologySnapshot{
			Taken: true, Year: 130, Month: 1, Population: 5000,
			Ideologies:    map[string]float64{model.IdeologyProForeign: 0.55, model.IdeologyLoyalty: 0.35},
			DominantAxis:  model.IdeologyProForeign,
			OpenQualified: true,
		}
		station.TotalPopulation = 5000
		svc.agent.Ambition = 1
		svc.agent.Influence = 1
		return svc, station
	}

	svc, station := newTimeStation()
	decision := svc.resolveWeightedEnding(station, svc.agent)
	if decision == nil || decision.Selected != endingTime {
		t.Fatalf("expected TIME selection, got %+v", decision)
	}
	if strings.Contains(decision.Reason, "P2 加权") {
		t.Fatalf("score formula still on the ending screen: %q", decision.Reason)
	}
	for _, want := range []string{
		"《无人裁决》成立",
		"没有后续签批",
		"亲外 0.55 对忠诚 0.35",
		"外部保持沉默",
		"仍有居民 5000 人",
	} {
		if !strings.Contains(decision.Reason, want) {
			t.Fatalf("narrative missing %q: %q", want, decision.Reason)
		}
	}

	// Overlap: the same station also holds the INFORMATION gate facts — both
	// candidates share one pool; neither qualification substitutes the other.
	// The gate reads maturity: mature the seeded beliefs through the real
	// monthly dispatch (forgetting + permeation).
	svc2, station2 := newTimeStation()
	for _, prof := range []model.Profession{{ID: 1, Name: "IT"}, {ID: 2, Name: "Judicial"}} {
		prof.Beliefs = []model.FactBelief{
			{FactID: "a", B: permeationSeedB}, {FactID: "b", B: permeationSeedB}, {FactID: "c", B: permeationSeedB},
		}
		station2.Professions = append(station2.Professions, prof)
	}
	matureStationBeliefsThroughRealMonths(station2)
	qualifyInformationResidents(station2)
	decision2 := svc2.resolveWeightedEnding(station2, svc2.agent)
	if decision2 == nil {
		t.Fatal("no decision")
	}
	poolHas := func(want string) bool {
		for _, outcome := range decision2.Pool {
			if outcome == want {
				return true
			}
		}
		return false
	}
	if !poolHas(endingInformation) || !poolHas(endingTime) {
		t.Fatalf("INFORMATION and TIME must share the pool when both facts hold: pool=%v excluded=%v",
			decision2.Pool, decision2.Excluded)
	}
	if decision2.Selected != endingInformation && decision2.Selected != endingTime {
		t.Fatalf("overlap must settle to one of the two: %+v", decision2)
	}

	// Pure-silo snapshot: TIME excluded, the post-fall replication converges
	// to EXCLUSIONIST (Silo 1 destroyed makes it eligible).
	svc3, station3 := newTimeStation()
	station3.PreFallSnapshot.OpenQualified = false
	station3.PreFallSnapshot.DominantAxis = model.IdeologyLoyalty
	station3.PreFallSnapshot.Ideologies = map[string]float64{model.IdeologyProForeign: 0.2, model.IdeologyLoyalty: 0.7}
	decision3 := svc3.resolveWeightedEnding(station3, svc3.agent)
	if decision3 == nil || decision3.Selected != endingExclusionist {
		t.Fatalf("pure-silo snapshot must fall to post-fall replication, got %+v", decision3)
	}
	if _, excluded := decision3.Excluded[endingTime]; !excluded {
		t.Fatalf("TIME must carry an exclusion reason under a pure-silo snapshot: %+v", decision3.Excluded)
	}
}

// TestTimeLineUnreachableAfterAnchorRemoval drives the former TIME route through
// real play only. Y130 终局锚点 (silo1_destroyed_signal + 18-chain N9) 移除后，
// 这条路线仍能走到覆灭前夕的公共讨论，但不会再有任何日历事实令 1 号覆灭，因此
// TIME 不再能从新局结算——本测试把这一新事实钉住，而不是把路线剪掉。仲裁/加权
// 语义仍由 TestTimeEndingNarrativeAndOverlap 覆盖。
func TestTimeLineUnreachableAfterAnchorRemoval(t *testing.T) {
	runPlayableArchetypeMatrix(t, testTimeLineUnreachableAfterAnchorRemoval)
}

func testTimeLineUnreachableAfterAnchorRemoval(t *testing.T, archetype string) {
	svc := newGatedService(t, filepath.Join(t.TempDir(), "time-playable.db"))
	req := threeSiloArchetypeRequest(3401, archetype)
	req.Profession = "Supply"
	if _, err := svc.CreateGame(req); err != nil {
		t.Fatalf("create game: %v", err)
	}
	execute := func(action model.AgentAction) bool {
		outcome, err := svc.ExecuteAction(action)
		return err == nil && outcome != nil && outcome.Result.Executed
	}
	bestFact := func() string {
		best, bestB := "", 0.0
		for _, belief := range svc.agent.Beliefs {
			if belief.B >= engine.DefaultInformationConfig().QualRumor &&
				(belief.B > bestB || (belief.B == bestB && belief.FactID < best)) {
				best, bestB = belief.FactID, belief.B
			}
		}
		// 保底：确信度还没过 QualRumor 时，用已知碎片照常分享，避免整条
		// 路线卡在 fact=="" 的 gather 上、shares 永远为 0。
		if best == "" && len(svc.agent.KnownFragments) > 0 {
			best = svc.agent.KnownFragments[0]
		}
		return best
	}
	deptPopulation := func(silo *model.Silo, professionID uint) float64 {
		total := 0.0
		for _, cohort := range silo.Cohorts {
			if cohort.Count > 0 && cohort.ProfessionID == professionID {
				total += float64(cohort.Count)
			}
		}
		return total
	}
	weightedIdeology := func(silo *model.Silo, axis string) float64 {
		total, sum := 0.0, 0.0
		for _, cohort := range silo.Cohorts {
			if cohort.Count <= 0 {
				continue
			}
			total += float64(cohort.Count)
			sum += cohort.Ideologies[axis] * float64(cohort.Count)
		}
		if total == 0 {
			return 0
		}
		return sum / total
	}

	execute(model.AgentAction{Type: model.ActionGatherInfo, TargetDept: "Mayor"})
	shares, rations := 0, 0
	if fact := bestFact(); fact != "" {
		if execute(model.AgentAction{Type: model.ActionShareInfo, TargetDept: "Mayor", FragmentIds: []string{fact}}) {
			shares++
		}
		if execute(model.AgentAction{Type: model.ActionShareInfo, TargetDept: "Supply", FragmentIds: []string{fact}}) {
			shares++
		}
	}

	for month := 1; month <= 100 && !svc.gameOver(); month++ {
		if _, err := svc.PassTime(1); err != nil {
			t.Fatalf("advance TIME line at month %d: %v", month, err)
		}
		if svc.gameOver() {
			break
		}
		countermeasure := actionByID(svc.availablePlayerActions(), "RESET_COUNTERMEASURE_OFFER")
		inquiry := actionByID(svc.availablePlayerActions(), "PRE_FALL_OPEN_INQUIRY")
		switch {
		case countermeasure != nil && countermeasure.Enabled:
			if !execute(model.AgentAction{Type: model.ActionPlayerEvent, ActionID: "RESET_COUNTERMEASURE_OFFER"}) {
				t.Fatal("real reset countermeasure offer was rejected")
			}
			continue
		case inquiry != nil && inquiry.Enabled:
			if !execute(model.AgentAction{Type: model.ActionPlayerEvent, ActionID: "PRE_FALL_OPEN_INQUIRY"}) {
				t.Fatal("real pre-fall public inquiry was rejected")
			}
			continue
		case svc.silo.Rebellion >= 0.7:
			// Lie low: the lethal routes all feed on rebellion >= 0.8.
			continue
		}

		resource := ""
		lowest := 1200.0
		for _, candidate := range []string{"Supplies", "Energy", "Materials"} {
			if amount := resourceAmount(svc.silo, candidate); amount < lowest {
				resource, lowest = candidate, amount
			}
		}
		if resource != "" && svc.agent.ActionPoints >= 15 {
			if execute(model.AgentAction{
				Type: model.ActionProfession, ProfessionAction: "SUPPLY_RATION", ResourceTarget: resource,
			}) {
				rations++
			}
			// 配给不是本月的终点：AP 充足时同月仍可完成一次真实流通，
			// 否则资源长期低于 1200 会让流通永远排不上队（shares=0）。
		}

		fact := bestFact()
		if fact == "" {
			execute(model.AgentAction{Type: model.ActionGatherInfo, TargetDept: "Mayor"})
			continue
		}
		// 人口加权亲外已经压倒忠诚后就不再继续推：把问题留在桌面上，
		// 让它随覆灭自行烂掉，不把 TIME 做成一条持续经营的主动线。
		proForeign, loyalty := weightedIdeology(svc.silo, model.IdeologyProForeign), weightedIdeology(svc.silo, model.IdeologyLoyalty)
		if proForeign >= loyalty+0.02 {
			continue
		}
		// 快照按人口加权；只把材料交给人口最多的几个非观察者部门，
		// 用最少的流通把加权亲外推过忠诚，而不是把每个部门都刷一遍。
		// IT/Judicial 是反制观察者，交给他们只会提前换来《除名》
		//（TIME 要的是问题被摆上桌，不是被抓）。
		targets := make([]model.Profession, 0, len(svc.silo.Professions))
		for _, profession := range svc.silo.Professions {
			if profession.Name == "IT" || profession.Name == "Judicial" {
				continue
			}
			if profession.Alertness >= 0.50 {
				continue
			}
			if professionProForeign(svc.silo, profession.Name) >= 0.75 {
				continue
			}
			targets = append(targets, profession)
		}
		sort.SliceStable(targets, func(i, j int) bool {
			pi, pj := deptPopulation(svc.silo, targets[i].ID), deptPopulation(svc.silo, targets[j].ID)
			if pi != pj {
				return pi > pj
			}
			return targets[i].Name < targets[j].Name
		})
		for idx, profession := range targets {
			if idx >= 4 {
				break
			}
			share := model.AgentAction{Type: model.ActionShareInfo, TargetDept: profession.Name, FragmentIds: []string{fact}}
			if err := svc.resolveActionCost(&share); err != nil {
				t.Fatalf("resolve share cost for %s: %v", profession.Name, err)
			}
			if svc.agent.ActionPoints < share.Cost {
				break
			}
			if execute(share) {
				shares++
			}
		}
		if len(targets) == 0 {
			// 保底：全部非观察者部门都被高 Alertness 或高亲外筛掉时，仍向
			// 最开放的一个分享一次，避免整条路线卡在 targets==0、shares=0。
			fallback, leastOpen := "", 2.0
			for _, profession := range svc.silo.Professions {
				if profession.Name == "IT" || profession.Name == "Judicial" {
					continue
				}
				if openness := professionProForeign(svc.silo, profession.Name); openness < leastOpen {
					fallback, leastOpen = profession.Name, openness
				}
			}
			if fallback != "" {
				share := model.AgentAction{Type: model.ActionShareInfo, TargetDept: fallback, FragmentIds: []string{fact}}
				if err := svc.resolveActionCost(&share); err != nil {
					t.Fatalf("resolve share cost for %s: %v", fallback, err)
				}
				if svc.agent.ActionPoints >= share.Cost && execute(share) {
					shares++
				}
			}
		}
	}
	if shares == 0 || rations == 0 {
		t.Fatalf("route did not exercise its real maintenance levers: shares=%d rations=%d", shares, rations)
	}

	if !contentTriggered(svc, "special:open_discourse_milestone") {
		t.Error("real TIME route did not produce special:open_discourse_milestone")
	}
	// 锚点移除后 pre_fall_choice/pre_fall_echo 已标为 dead content，不再有
	// 任何可衔接的覆灭时刻；真实路线必须证明它们不会自行点火。
	for _, dead := range []string{
		"special:pre_fall_choice",
		"special:pre_fall_echo",
		"player_actions:pre_fall_open_inquiry",
	} {
		if contentTriggered(svc, dead) {
			t.Errorf("dead pre-fall content must not fire, got %s", dead)
		}
	}
	if svc.silo.Silo1Destroyed {
		t.Fatalf("Y130 anchor removed: TIME must not be triggered by a calendar destruction at %d-%02d",
			svc.silo.CurrentYear, svc.silo.CurrentMonth)
	}
	if svc.silo.PreFallSnapshot.Taken {
		t.Fatal("without a destruction fact there must be no pre-fall snapshot")
	}
	if svc.silo.VictoryStatus != nil && strings.EqualFold(svc.silo.VictoryStatus.Type, endingTime) {
		t.Fatalf("TIME settled without the removed anchor: %+v", svc.silo.VictoryStatus)
	}
	t.Logf("TIME unreachable after anchor removal: date=%d-%02d gameOver=%v victory=%v shares=%d rations=%d",
		svc.silo.CurrentYear, svc.silo.CurrentMonth, svc.gameOver(), svc.silo.VictoryStatus, shares, rations)
}
