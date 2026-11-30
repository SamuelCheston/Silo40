package service

import (
	"path/filepath"
	"testing"

	"silo40/internal/engine"
	"silo40/internal/model"
)

// TestInformationActiveDualFactRoute is the active-line acceptance that pairs
// with the passive-line acceptance (TestBedrockInformationLinePlayable,
// TestRiftInformationReachable, TestFamineReachabilityInformationLine,
// TestInformationEndingPlayableFromNewGame). The passive line only waits for
// the 12-month bailiff observation chain, so exactly one fact per department
// matures and the game settles as the designed EXCLUSIONIST. This test is the
// other half: a player who actually focuses on the dispatch evidence must be
// able to mature TWO facts per department inside the 18-month permeation
// window and settle as 《公议》 (RULE_OF_LAW).
//
// Mechanics the route has to respect (measured, not injected):
//   - investigate_dispatch observes the weaker core chain at 0.90. Two
//     consecutive investigations in the first two action months raise
//     Judicial_1 and Judicial_2 to the publish floor.
//   - publish_evidence has a 2-month cooldown. Two publications therefore
//     cannot happen in the same month; the second fact's department clock is
//     started early by sharing it into every department in the same month as
//     the first publication (the publication of the second fact then keeps it
//     above the floor through the rest of the window).
//   - The monthly victory_check requests INFORMATION as soon as ONE matured
//     fact per department exists. If the charter were not locked that month,
//     arbitration would fall through to EXCLUSIONIST and the run would end
//     before the second fact matures. The charter lock must therefore land in
//     the same month both facts mature: the second publication (the mass-
//     evidence decisive shock) is deliberately timed to the end of the
//     window, and the 3-month pact window closes exactly on the maturity
//     month.
func TestInformationActiveDualFactRoute(t *testing.T) {
	const seed = int64(2452)
	svc := newGatedService(t, filepath.Join(t.TempDir(), "information-active-dual-fact.db"))
	req := threeSiloRequest(seed)
	req.Profession = "Judicial"
	req.StartYear = 122
	if _, err := svc.CreateGame(req); err != nil {
		t.Fatalf("create game: %v", err)
	}

	abs := func() int { return svc.silo.CurrentYear*12 + svc.silo.CurrentMonth }
	startAbs := abs()
	publishFloor := engine.DefaultInformationConfig().QualPublish
	reportFloor := engine.DefaultInformationConfig().QualReport

	execute := func(action model.AgentAction) {
		t.Helper()
		outcome, err := svc.ExecuteAction(action)
		if err != nil {
			t.Fatalf("execute %+v: %v (AP=%v)", action, err, svc.agent.ActionPoints)
		}
		if !outcome.Result.Executed {
			t.Fatalf("execute %+v rejected: %+v (AP=%v)", action, outcome.Result, svc.agent.ActionPoints)
		}
	}
	tryExecute := func(action model.AgentAction) bool {
		outcome, err := svc.ExecuteAction(action)
		return err == nil && outcome.Result.Executed
	}
	attempt := func(actionID string, cost float64) bool {
		if svc.agent.ActionPoints < cost {
			return false
		}
		outcome, err := svc.ExecuteAction(model.AgentAction{Type: model.ActionPlayerEvent, ActionID: actionID})
		return err == nil && outcome.Result.Executed
	}
	eventReady := func(id string) bool {
		meta := actionByID(svc.availablePlayerActions(), id)
		return meta != nil && meta.Enabled
	}

	// Opening: a real Gather opens first_signal, a real Share opens
	// archive_awakened and fires action_share_info (the charter breach needs it).
	execute(model.AgentAction{Type: model.ActionGatherInfo, TargetDept: "Mayor"})
	execute(model.AgentAction{
		Type: model.ActionShareInfo, TargetDept: "Mayor",
		FragmentIds: []string{svc.agent.KnownFragments[0]},
	})

	// Active investigation: the first two action months. investigate_dispatch
	// has duration 1, so these two actions are exactly months 1 and 2.
	for i := 0; i < 2; i++ {
		if !eventReady("investigate_dispatch") {
			t.Fatalf("investigate_dispatch not available for active month %d: AP=%v actions=%+v",
				i+1, svc.agent.ActionPoints, svc.availablePlayerActions())
		}
		execute(model.AgentAction{Type: model.ActionPlayerEvent, ActionID: "investigate_dispatch"})
	}
	if elapsed := abs() - startAbs; elapsed > 2 {
		t.Fatalf("active investigation took %d months, want within the first 2", elapsed)
	}
	if got := playerCoreBelief(svc, "Judicial_2"); got < publishFloor {
		t.Fatalf("investigate_dispatch did not raise Judicial_2 to the publish floor in 2 months: B=%.3f", got)
	}
	if got := playerCoreBelief(svc, "Judicial_1"); got < publishFloor {
		t.Fatalf("the first investigate_dispatch did not raise Judicial_1 to the publish floor: B=%.3f", got)
	}

	// Charter: open the contact as soon as the breach exists, then let the
	// drafting heartbeat convene. The drafting convention is what freezes
	// PERSONAL_RULE when the pact window opens (charterInProgress), so it must
	// exist before the decisive publication.
	offerAccepted := false
	tryCharter := func() {
		if !contentTriggered(svc, "special:order_chain_breach") {
			return
		}
		if offer := actionByID(svc.availablePlayerActions(), "CHARTER_CONTACT_OFFER"); offer != nil && offer.Enabled {
			attempt("CHARTER_CONTACT_OFFER", 1)
		}
		if accept := actionByID(svc.availablePlayerActions(), "CHARTER_CONTACT_ACCEPT"); accept != nil && accept.Enabled {
			if attempt("CHARTER_CONTACT_ACCEPT", 0) {
				offerAccepted = true
			}
		}
	}

	// Deep-fill BOTH core facts into every department in the same month as the
	// first publication. 解耦后发布不再给全部门铺 0.85：两个渗透时钟都必须由
	// 玩家在发布当月显式分享起步（目标 0.45，足以滑行 ~15 个月到第二次发布），
	// 否则第二条事实的时钟启动太晚，18 月窗内来不及成熟。Mayor 零人口、吸收
	// 最弱，也在同一轮里把两条事实都铺过地板。这是路线内的真实 ShareInfo，
	// 不是恢复发布动作的全局铺确信。
	deepFillCoreFacts := func() bool {
		const target = 0.45
		for i := range svc.silo.Professions {
			dept := &svc.silo.Professions[i]
			for _, fact := range []string{"Judicial_2", "Judicial_1"} {
				for attempt := 0; attempt < 4; attempt++ {
					belief := professionBelief(dept, fact)
					if belief != nil && belief.B >= target {
						break
					}
					probe := model.AgentAction{Type: model.ActionShareInfo, TargetDept: dept.Name, FragmentIds: []string{fact}}
					if err := svc.resolveActionCost(&probe); err != nil {
						return false
					}
					if svc.agent.ActionPoints < probe.Cost+20 {
						return false
					}
					if !tryExecute(probe) {
						return false
					}
				}
				if belief := professionBelief(dept, fact); belief == nil || belief.B < target {
					return false
				}
			}
		}
		return true
	}

	spreadMonthly := func() {
		// Real play after publication: keep pushing the high-confidence fact out
		// every month. Beyond keeping the permeation streak alive, this is what
		// opens the receiving departments' pro-foreign ideology (each absorption
		// raises it) — without it the closed-order candidate keeps a positive
		// score and would settle as 《深闭》 during the three-month pact window.
		// Sharing with IT/Judicial is also the leak channel that exercises the
		// T1-3 relation cooldown (leak B >= 0.45), which the short passive line
		// can no longer reach.
		for _, dept := range []string{"IT", "Judicial", "Mayor", "Police", "Medical", "Supply", "Mechanical", "Mines", "Agricultural"} {
			for _, fact := range []string{"Judicial_2", "Judicial_1"} {
				if _, err := svc.ExecuteAction(model.AgentAction{
					Type: model.ActionShareInfo, TargetDept: dept, FragmentIds: []string{fact},
				}); err == nil {
					// 解耦后发布不再给全部门铺确信：Mayor 需要两条事实才成熟，
					// 因此对 Mayor 继续铺第二件，其余部门保持每轮一条。
					if dept != "Mayor" {
						break
					}
				}
			}
		}
	}

	clocksStarted := false
	clocksStartedAt := 0
	secondPublished := false
	secondPublishedAt := 0
	lastLog := -99
	for iteration := 0; iteration < 160 && !svc.gameOver(); iteration++ {
		tryCharter()

		// The decisive second publication is timed to the end of the permeation
		// window: the mass-evidence shock is the only channel that can open the
		// pact window (W <= 18) without first crossing the 18–30 band where
		// PERSONAL_RULE qualifies. Publishing it two months after the first one
		// would lock the charter ~14 months before the facts mature, and the
		// monthly INFORMATION request would settle the run before either clock
		// reached 18.
		if clocksStarted && !secondPublished && abs()-clocksStartedAt >= 15 &&
			factVerified(svc.silo, "Judicial_2") {
			if attempt("publish_evidence", 20) {
				secondPublished = true
				secondPublishedAt = abs()
				t.Logf("second publication at %d-%02d (month %d after first): W=%.2f Q=%.3f facts=%d",
					svc.silo.CurrentYear, svc.silo.CurrentMonth, abs()-clocksStartedAt,
					svc.silo.Authority.W, svc.silo.Authority.Judicial.PublicEvidenceQ,
					svc.silo.Authority.Judicial.IndependentPublicFacts)
			}
		}

		progressed := false
		if !clocksStarted {
			switch {
			case !factVerified(svc.silo, "Judicial_1") &&
				playerCoreBelief(svc, "Judicial_1") >= reportFloor:
				progressed = attempt("verify_evidence", 15)
			case !factVerified(svc.silo, "Judicial_2") &&
				playerCoreBelief(svc, "Judicial_2") >= reportFloor:
				progressed = attempt("verify_evidence", 15)
			default:
				// Deep-fill first: the same calendar month must start both clocks.
				if deepFillCoreFacts() && attempt("publish_evidence", 20) {
					clocksStarted = true
					clocksStartedAt = abs()
					progressed = true
					t.Logf("active clocks started at %d-%02d (month %d): J1 published, J1+J2 deep-filled; W=%.2f Q=%.3f facts=%d",
						svc.silo.CurrentYear, svc.silo.CurrentMonth, abs()-startAbs,
						svc.silo.Authority.W, svc.silo.Authority.Judicial.PublicEvidenceQ,
						svc.silo.Authority.Judicial.IndependentPublicFacts)
				}
			}
		} else {
			if !secondPublished && svc.silo.Authority.W > 40 {
				// Grind the authority into the decisive publish band (<=42, but
				// keep it above the PERSONAL_RULE band until the shock lands).
				progressed = attempt("expose_execution_failure", 20)
			}
			if !progressed {
				spreadMonthly()
			}
		}

		if svc.gameOver() {
			break
		}
		if !progressed {
			if _, err := svc.PassTime(1); err != nil {
				t.Fatalf("advance active line: %v", err)
			}
		}
		if svc.gameOver() {
			break
		}
		if abs()-lastLog >= 3 || svc.silo.Authority.Judicial.PactLocked {
			lastLog = abs()
			t.Logf("active month %d (%d-%02d): W=%.2f Q=%.3f facts=%d locked=%v matured=%d AP=%.1f offices=%d",
				abs()-startAbs, svc.silo.CurrentYear, svc.silo.CurrentMonth,
				svc.silo.Authority.W, svc.silo.Authority.Judicial.PublicEvidenceQ,
				svc.silo.Authority.Judicial.IndependentPublicFacts,
				svc.silo.Authority.Judicial.PactLocked, informationMaturedFacts(&svc.silo.Professions[0]),
				svc.agent.ActionPoints, contentStateCount(svc, "special:charter_draft_step"))
		}
	}

	if !clocksStarted {
		t.Fatalf("active line never published the first fact (AP=%v verified=%v evidence=%+v)",
			svc.agent.ActionPoints, svc.silo.VerifiedEvidence, svc.silo.PublicEvidence)
	}
	status := svc.silo.VictoryStatus
	if status == nil || status.Decision == nil {
		t.Fatalf("active line produced no arbitration decision at %d-%02d: status=%+v",
			svc.silo.CurrentYear, svc.silo.CurrentMonth, status)
	}
	if !offerAccepted {
		t.Fatal("the charter contact was never accepted through real gates")
	}
	if !svc.silo.Authority.Judicial.PactLocked {
		loyalty, proForeign, weight := cohortClosureSupport(svc.silo)
		t.Fatalf("active line settled without a locked pact: selected=%s W=%.2f Q=%.3f facts=%d pool=%v scores=%v excluded=%v closure(loyalty=%.2f proForeign=%.2f weight=%.0f)",
			status.Decision.Selected, svc.silo.Authority.W,
			svc.silo.Authority.Judicial.PublicEvidenceQ,
			svc.silo.Authority.Judicial.IndependentPublicFacts,
			status.Decision.Pool, status.Decision.Scores, status.Decision.Excluded,
			loyalty, proForeign, weight)
	}
	if status.Decision.Selected != endingRuleOfLaw {
		t.Fatalf("active line selected %q instead of RULE_OF_LAW: pool=%v scores=%v excluded=%v",
			status.Decision.Selected, status.Decision.Pool, status.Decision.Scores, status.Decision.Excluded)
	}
	for i := range svc.silo.Professions {
		dept := &svc.silo.Professions[i]
		if got := informationMaturedFacts(dept); got < informationGateFactCount {
			t.Fatalf("department %s matured %d facts at settlement, want %d (settled %d-%02d)",
				dept.Name, got, informationGateFactCount, svc.silo.CurrentYear, svc.silo.CurrentMonth)
		}
	}
	if len(svc.silo.Countermeasure.RelationCooldown) == 0 {
		t.Fatalf("continuous post-publication sharing never reached the T1-3 leak threshold (leak B >= 0.45): countermeasure=%+v",
			svc.silo.Countermeasure)
	}
	t.Logf("active dual-fact route: seed=%d settled %s at %d-%02d (clocks started %d months in, second publication %d months later); W=%.2f Q=%.3f facts=%d pool=%v relationCooldown=%v",
		seed, status.Decision.Selected, svc.silo.CurrentYear, svc.silo.CurrentMonth,
		clocksStartedAt-startAbs, secondPublishedAt-clocksStartedAt,
		svc.silo.Authority.W, svc.silo.Authority.Judicial.PublicEvidenceQ,
		svc.silo.Authority.Judicial.IndependentPublicFacts, status.Decision.Pool,
		svc.silo.Countermeasure.RelationCooldown)
}

// contentStateCount returns a content state's trigger count (0 when unset).
func contentStateCount(svc *GameService, key string) int {
	state := svc.contentStates[svc.silo.ID][key]
	return state.TriggerCount
}
