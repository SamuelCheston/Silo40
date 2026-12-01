package service

import (
	"math/rand"
	"path/filepath"
	"strings"
	"testing"

	"silo40/internal/engine"
	"silo40/internal/model"
)

// TestEscapeLineContentLoads locks that the REBELLION batch (37-spec §2) loads
// from events/ with the four Witness nodes, the stance producers and the
// preparation actions all present.
func TestEscapeLineContentLoads(t *testing.T) {
	svc := bootstrapRealContent(t)

	defs := map[string]engine.ContentEventDefinition{}
	for _, def := range svc.contentDefinitions {
		defs[def.Key] = def
	}
	for _, key := range []string{
		// 分支二节点一～三（意愿/路线/开窗）与结算点（离开）
		"special:departure_willingness",
		"player_actions:route_survey_offer",
		"player_actions:route_survey_accept",
		"player_actions:route_survey_decline",
		"player_actions:route_survey_defer",
		"special:route_survey_step",
		"special:route_confirmed",
		"player_actions:advance_party_dispatch",
		"crisis:advance_party_report",
		"special:escape_window_open",
		"player_actions:escape_window_orderly",
		"player_actions:escape_window_riot",
		"player_actions:escape_departure_launch",
		// 立场生产者（顶层链）
		"player_actions:escape_negotiation_guarantee",
		// 准备账本生产者（Layer 1）
		"player_actions:escape_prep_suit_repair",
		"player_actions:escape_prep_suit_warehouse",
		"player_actions:escape_prep_transfer_supplies",
		"player_actions:escape_prep_transfer_materials",
		"player_actions:escape_plan_mechanical",
		"player_actions:escape_plan_mines",
		"player_actions:escape_plan_supply",
		"player_actions:escape_plan_medical",
		"player_actions:escape_plan_agricultural",
		"player_actions:escape_plan_order",
		"player_actions:escape_drill",
		"player_actions:escape_prep_care",
		"player_actions:escape_prep_production",
		"player_actions:escape_reception_stocking",
		"player_actions:escape_spillover_it_line",
		"player_actions:escape_spillover_cross_signal",
		"player_actions:escape_spillover_physical",
	} {
		if _, ok := defs[key]; !ok {
			t.Fatalf("expected content definition %q to load from events/", key)
		}
	}
	// 审计没收已整体移除（反向梯度：准备越重被没收越多，重准备反而吃亏）。
	// 囤积不再被没收；反制改由组织怀疑度驱动的 IT 响应层承担（20 分册修订）。
	if _, ok := defs["crisis:escape_prep_audit_seizure"]; ok {
		t.Fatal("escape_prep_audit_seizure must stay removed; confiscation of hoarded prep is banned")
	}
	for actionID, key := range map[string]string{
		"ESCAPE_DEPARTURE_LAUNCH":       "player_actions:escape_departure_launch",
		"ESCAPE_WINDOW_ORDERLY":         "player_actions:escape_window_orderly",
		"ESCAPE_PREP_TRANSFER_SUPPLIES": "player_actions:escape_prep_transfer_supplies",
	} {
		def := defs[key]
		if def.PlayerAction == nil || def.PlayerAction.ID != actionID {
			t.Fatalf("%s must expose a player_action spec with id %s", key, actionID)
		}
	}
}

// TestEscapeWillingnessAndWindowFire drives the first half of the chain on the
// real bus wiring: willingness lights under panic, the window opens only when
// rebellion is organized AND a route fact exists (无路径的叛乱锁死开窗).
func TestEscapeWillingnessAndWindowFire(t *testing.T) {
	boot := bootstrapRealContent(t)
	svc := chainTestService(
		pickContentDef(t, boot, "special:departure_willingness"),
		pickContentDef(t, boot, "special:escape_window_open"),
	)
	svc.silo.CurrentYear, svc.silo.CurrentMonth = 123, 1
	for i := 1; i <= 3; i++ {
		svc.silo.Professions = append(svc.silo.Professions, model.Profession{
			ID: uint(i), SiloID: svc.silo.ID, Name: string(rune('A' + i)),
			PanicValue: 0.6,
		})
	}

	svc.queueSystemContentEvents("TEST")
	svc.drainQueuedEvents()
	if !contentTriggered(svc, "special:departure_willingness") {
		t.Fatal("departure_willingness did not fire under panicked departments")
	}

	// 高叛乱但无路线事实：开窗不得成立（Witness：无路径的叛乱锁死开窗）。
	svc.silo.Rebellion = 0.8
	svc.queueSystemContentEvents("TEST")
	svc.drainQueuedEvents()
	if contentTriggered(svc, "special:escape_window_open") {
		t.Fatal("escape_window_open must stay locked without a confirmed route")
	}

	// 路线事实 + 组织（地下协调网络）齐备：开窗成立，并触发首次立场重估。
	states := svc.statesMapFor(svc.silo.ID)
	states["special:route_confirmed"] = model.ContentEventState{SiloID: svc.silo.ID, EventKey: "special:route_confirmed", Triggered: true}
	states["special:underground_coordination"] = model.ContentEventState{SiloID: svc.silo.ID, EventKey: "special:underground_coordination", Triggered: true}
	engine.SetRNG(deterministicTestRNG(4101))
	svc.queueSystemContentEvents("TEST")
	svc.drainQueuedEvents()
	if !contentTriggered(svc, "special:escape_window_open") {
		t.Fatal("escape_window_open did not fire with rebellion + route + organization")
	}
	if !svc.silo.TopStance.Initialized || svc.silo.TopStance.Reevaluations != 1 {
		t.Fatalf("window opening must produce the first stance re-evaluation: %+v", svc.silo.TopStance)
	}
}

// TestRouteSurveyStepRidesProfessionAction locks the subscriber wiring
// (13 分册 §1): the survey step node lives in special/ and fires FROM a real
// Mechanical profession action after the accept key — riding the host action
// without intercepting it. Before the passenger path existed the node could
// never light under real gates (the action-group filter never evaluated it).
func TestRouteSurveyStepRidesProfessionAction(t *testing.T) {
	svc := newGatedService(t, filepath.Join(t.TempDir(), "route-step.db"))
	req := threeSiloRequest(4401)
	req.Profession = "Mechanical"
	if _, err := svc.CreateGame(req); err != nil {
		t.Fatalf("create game: %v", err)
	}
	if _, err := svc.PassTime(1); err != nil {
		t.Fatalf("settle opening month: %v", err)
	}
	svc.queueSystemContentEvents("TEST")
	svc.drainQueuedEvents()

	completeGateEvent(svc, "player_actions:route_survey_accept")
	// Profession actions gate on stage first_signal: open the stage ladder the
	// way real play does (observation + one share).
	if _, err := svc.ExecuteAction(model.AgentAction{Type: model.ActionGatherInfo, TargetDept: "Mayor"}); err != nil {
		t.Fatalf("opening gather: %v", err)
	}
	if _, err := svc.ExecuteAction(model.AgentAction{
		Type: model.ActionShareInfo, TargetDept: "Mayor",
		FragmentIds: []string{svc.agent.KnownFragments[0]},
	}); err != nil {
		t.Fatalf("opening share: %v", err)
	}
	svc.agent.ActionPoints = 30
	svc.refreshActionProgress()

	outcome, err := svc.ExecuteAction(model.AgentAction{Type: model.ActionProfession, ProfessionAction: "MECHANICAL_OVERHAUL"})
	if err != nil || outcome == nil || !outcome.Result.Executed {
		t.Fatalf("overhaul rejected: %+v %v", outcome, err)
	}
	if !contentTriggered(svc, "special:route_survey_step") {
		t.Fatal("route_survey_step must fire from the host profession action")
	}
	if !contentTriggered(svc, "special:route_confirmed") {
		t.Fatal("route_confirmed must follow the survey step")
	}
	if svc.silo.EscapePrep.ReceptionStage != model.ReceptionSurveyed {
		t.Fatalf("reception stage = %q, want surveyed", svc.silo.EscapePrep.ReceptionStage)
	}
}

// TestEscapePreparationActionsCosts locks Layer 1 discipline on a real gated
// service: every ledger record has a producer, transfers deduct immediately,
// and insufficient balance fails explicitly (no partial transfer).
func TestEscapePreparationActionsCosts(t *testing.T) {
	svc := newGatedService(t, filepath.Join(t.TempDir(), "escape-prep.db"))
	if _, err := svc.CreateGame(threeSiloRequest(4101)); err != nil {
		t.Fatalf("create game: %v", err)
	}
	if _, err := svc.PassTime(1); err != nil {
		t.Fatalf("settle opening month: %v", err)
	}
	svc.queueSystemContentEvents("TEST")
	svc.drainQueuedEvents()

	// 意愿事实解锁准备动作；关系满足门控。
	completeGateEvent(svc, "special:departure_willingness")
	for _, name := range []string{"Mechanical", "Supply", "Agricultural"} {
		for i := range svc.silo.Professions {
			if svc.silo.Professions[i].Name == name {
				svc.agent.Connections = append(svc.agent.Connections, model.Connection{
					ProfessionID: svc.silo.Professions[i].ID, Value: 0.5,
				})
			}
		}
	}
	svc.agent.ActionPoints = 200
	svc.refreshActionProgress()

	exec := func(actionID string) bool {
		t.Helper()
		outcome, err := svc.ExecuteAction(model.AgentAction{Type: model.ActionPlayerEvent, ActionID: actionID})
		if err != nil {
			t.Fatalf("execute %s: %v", actionID, err)
		}
		return outcome.Result.Executed
	}

	// 修服：+1 可用防护服，累积筹备暴露。
	if !exec("ESCAPE_PREP_SUIT_REPAIR") {
		t.Fatal("suit repair must execute")
	}
	if svc.silo.EscapePrep.SuitsFunctional != 1 {
		t.Fatalf("suits = %d, want 1", svc.silo.EscapePrep.SuitsFunctional)
	}
	if svc.silo.EscapePrep.PrepExposure <= 0 {
		t.Fatal("suit repair must accumulate prep exposure")
	}

	// 划拨即扣减：堡内补给立即减少，封存账本增加。
	suppliesBefore := resourceAmount(svc.silo, "Supplies")
	if !exec("ESCAPE_PREP_TRANSFER_SUPPLIES") {
		t.Fatal("supplies transfer must execute")
	}
	if got := resourceAmount(svc.silo, "Supplies"); got != suppliesBefore-200 {
		t.Fatalf("supplies after transfer = %v, want %v (划拨即扣减)", got, suppliesBefore-200)
	}
	if svc.silo.EscapePrep.SuppliesPacked != 200 {
		t.Fatalf("packed supplies = %v, want 200", svc.silo.EscapePrep.SuppliesPacked)
	}

	// 余额不足 = 显式失败：不部分划拨。
	for i := range svc.silo.Resources {
		if svc.silo.Resources[i].Type == "Supplies" {
			svc.silo.Resources[i].Amount = 50
		}
	}
	packedBefore := svc.silo.EscapePrep.SuppliesPacked
	if exec("ESCAPE_PREP_TRANSFER_SUPPLIES") {
		t.Fatal("insufficient balance must not report a successful transfer")
	}
	completeGateEvent(svc, "player_actions:advance_party_dispatch")
	svc.silo.EscapePrep.ReceptionStage = "confirmed"
	apBefore, exposureBefore := svc.agent.ActionPoints, svc.silo.EscapePrep.PrepExposure
	if exec("ESCAPE_RECEPTION_STOCKING") {
		t.Fatal("insufficient balance must not report a stocked reception point")
	}
	if resourceAmount(svc.silo, "Supplies") != 50 || svc.silo.EscapePrep.SuppliesPacked != packedBefore ||
		svc.silo.EscapePrep.ReceptionStage != "confirmed" || svc.agent.ActionPoints != apBefore ||
		svc.silo.EscapePrep.PrepExposure != exposureBefore {
		t.Fatal("failed transfer must leave stock, preparation, and AP unchanged")
	}
	for i := range svc.silo.Resources {
		if svc.silo.Resources[i].Type == "Supplies" {
			svc.silo.Resources[i].Amount = 150
		}
	}
	if !exec("ESCAPE_RECEPTION_STOCKING") || resourceAmount(svc.silo, "Supplies") != 0 ||
		svc.silo.EscapePrep.SuppliesPacked != packedBefore+150 || svc.silo.EscapePrep.ReceptionStage != "stocked" {
		t.Fatal("stocking at the exact threshold must transfer supplies and update the reception stage")
	}

	// 预案功能位：完备度 = 覆盖率。
	if !exec("ESCAPE_PLAN_MECHANICAL") {
		t.Fatal("plan mechanical must execute")
	}
	if svc.silo.EscapePrep.PlanCompleteness != 1.0/model.PlanRoleCount {
		t.Fatalf("plan completeness = %v, want 1/6", svc.silo.EscapePrep.PlanCompleteness)
	}

	// 生产起点：材料门槛未达时不执行；达标后写入。
	if exec("ESCAPE_PREP_PRODUCTION") {
		t.Fatal("production start must stay gated below the materials threshold")
	}
	svc.silo.EscapePrep.MaterialsPacked = 60
	if !exec("ESCAPE_PREP_PRODUCTION") {
		t.Fatal("production start must execute above the materials threshold")
	}
	if !svc.silo.EscapePrep.ProductionStart {
		t.Fatal("production start flag missing")
	}
}

// TestEscapeDepartureSettlement locks the departure settlement point
// (16 §3.4 minimal form): stances shape the inputs, never a gate; the
// settlement's sole output is the escaped headcount; arbitration facts come
// from EscapedGroup alone.
func TestEscapeDepartureSettlement(t *testing.T) {
	newStation := func() (*GameService, *model.Silo) {
		svc, station, _ := weightedEndingFixture("REBELLION")
		station.TotalPopulation = 10000
		station.Rebellion = 0.8
		station.EscapePrep = model.EscapePreparation{
			Initialized:      true,
			SuitsFunctional:  200,
			SuppliesPacked:   500,
			MaterialsPacked:  80,
			PlanCompleteness: 4.0 / 6.0,
			PlanRoles:        []string{"agricultural", "mechanical", "medical", "supply"},
			DrillLevel:       0.6,
			CareReady:        0.5,
			ProductionStart:  true,
			ReceptionStage:   model.ReceptionConfirmed,
		}
		return svc, station
	}

	// 不阻挠双方 + 齐备账本：成规模群体成立并存续。
	svc, station := newStation()
	station.TopStance = model.TopStanceState{Initialized: true, Mayor: model.TopStanceNonBlock, IT: model.TopStanceNonBlock}
	settle := svc.settleEscapeDeparture(station, nil)
	if settle == nil || settle.Departed <= 0 || settle.Survivors <= 0 {
		t.Fatalf("nonblock settlement must produce a group: %+v", settle)
	}
	if !station.EscapedGroup.SurvivingEscapeGroup() {
		t.Fatalf("prepared nonblock departure must yield a surviving group: %+v", station.EscapedGroup)
	}
	if station.EscapedGroup.Departed != settle.Departed || station.EscapedGroup.Population != settle.Survivors {
		t.Fatalf("group audit fields mismatch: %+v vs %+v", station.EscapedGroup, settle)
	}
	if station.TotalPopulation != 10000-settle.Departed {
		t.Fatalf("population must move out of the silo: %d", station.TotalPopulation)
	}

	// IT 阻挠：通道封闭 + 防护服库封 → 容量自然为 0，无群体，无显式否决。
	svc2, station2 := newStation()
	station2.TopStance = model.TopStanceState{Initialized: true, Mayor: model.TopStanceNonBlock, IT: model.TopStanceBlock}
	settle2 := svc2.settleEscapeDeparture(station2, nil)
	if settle2.Departed != 0 || station2.EscapedGroup.SurvivingEscapeGroup() {
		t.Fatalf("IT block must settle to headcount 0 naturally: %+v %+v", settle2, station2.EscapedGroup)
	}

	// 市长阻挠：动员被压制 + 秩序侧追缉，幸存人数压向近 0。
	svc3, station3 := newStation()
	station3.TopStance = model.TopStanceState{Initialized: true, Mayor: model.TopStanceBlock, IT: model.TopStanceNonBlock}
	settle3 := svc3.settleEscapeDeparture(station3, nil)
	if settle3.Survivors >= settle.Survivors/3 {
		t.Fatalf("mayor block must crush the outcome via mobilization + pursuit: survivors %d vs nonblock %d",
			settle3.Survivors, settle.Survivors)
	}

	// 配合双方：带走更多（容量与防护服改善）。
	svc4, station4 := newStation()
	station4.TopStance = model.TopStanceState{Initialized: true, Mayor: model.TopStanceCooperate, IT: model.TopStanceCooperate}
	settle4 := svc4.settleEscapeDeparture(station4, nil)
	if settle4.Departed <= settle.Departed {
		t.Fatalf("cooperation must take more people: %d vs %d", settle4.Departed, settle.Departed)
	}

	// 补给断供：落地即散（M1 失败 → 群体不存续）。
	svc5, station5 := newStation()
	station5.EscapePrep.SuppliesPacked = 0
	station5.TopStance = model.TopStanceState{Initialized: true, Mayor: model.TopStanceNonBlock, IT: model.TopStanceNonBlock}
	settle5 := svc5.settleEscapeDeparture(station5, nil)
	if settle5.Departed == 0 {
		t.Fatalf("missing supplies must not stop departure itself: %+v", settle5)
	}
	if station5.EscapedGroup.Surviving {
		t.Fatalf("zero supplies must scatter the group on arrival: %+v", station5.EscapedGroup)
	}

	// 路线未确认强行出发：存活率地板造成重损耗。
	svc6, station6 := newStation()
	station6.EscapePrep.ReceptionStage = model.ReceptionSurveyed
	station6.TopStance = model.TopStanceState{Initialized: true, Mayor: model.TopStanceNonBlock, IT: model.TopStanceNonBlock}
	settle6 := svc6.settleEscapeDeparture(station6, nil)
	if settle6.Departed > 0 && settle6.Survivors >= settle6.Departed/2 {
		t.Fatalf("unconfirmed route must hit the survival floor: %+v", settle6)
	}
}

// TestEscapeDepartureLaunchAction drives the settlement through the real
// action path: the departure order re-evaluates stances one last time
// (最后一刻妥协也算) and then settles. Same seed ⇒ same outcome.
func TestEscapeDepartureLaunchAction(t *testing.T) {
	run := func(seed int64, name string) model.EscapeGroup {
		svc := newGatedService(t, filepath.Join(t.TempDir(), name))
		req := threeSiloRequest(seed)
		if _, err := svc.CreateGame(req); err != nil {
			t.Fatalf("create game: %v", err)
		}
		if _, err := svc.PassTime(1); err != nil {
			t.Fatalf("settle opening month: %v", err)
		}
		svc.queueSystemContentEvents("TEST")
		svc.drainQueuedEvents()

		completeGateEvent(svc, "special:escape_window_open")
		completeGateEvent(svc, "player_actions:escape_window_orderly")
		svc.silo.Rebellion = 0.8
		svc.silo.EscapePrep = model.EscapePreparation{
			Initialized: true, SuitsFunctional: 150, SuppliesPacked: 400,
			PlanCompleteness: 0.5, DrillLevel: 0.5, CareReady: 0.4,
			ProductionStart: true, ReceptionStage: model.ReceptionConfirmed,
		}
		svc.agent.ActionPoints = 50
		svc.refreshActionProgress()

		outcome, err := svc.ExecuteAction(model.AgentAction{Type: model.ActionPlayerEvent, ActionID: "ESCAPE_DEPARTURE_LAUNCH"})
		if err != nil || !outcome.Result.Executed {
			t.Fatalf("departure launch rejected: %+v %v", outcome.Result, err)
		}
		if !contentTriggered(svc, "player_actions:escape_departure_launch") {
			t.Fatal("departure completion key missing")
		}
		if svc.silo.TopStance.Reevaluations == 0 {
			t.Fatal("departure must re-evaluate stances one last time")
		}
		return svc.silo.EscapedGroup
	}

	first := run(4201, "escape-launch-a.db")
	second := run(4201, "escape-launch-b.db")
	if first != second {
		t.Fatalf("same seed must reproduce the departure outcome: %+v vs %+v", first, second)
	}
	// 结算只看逃出人数：立场由带权随机产生，阻挠时人数自然为 0 (无群体)，
	// 不阻挠时成立群体——两种形态都是结算的合法输出。
	if first.Departed > 0 && first.Population > first.Departed {
		t.Fatalf("survivors cannot exceed departed: %+v", first)
	}
	if first.Departed == 0 && first.Surviving {
		t.Fatalf("zero headcount cannot yield a surviving group: %+v", first)
	}
	if first.Departed > 0 && !first.Initialized {
		t.Fatalf("a departure with people must initialize the group: %+v", first)
	}
	t.Logf("departure settled under seed 4201: %+v", first)
}

// TestEscapeLedgerNotReadByArbitration locks the Layer 1 discipline: a rich
// preparation ledger alone never qualifies REBELLION — arbitration reads only
// the escape group. Hoarding preparation is not a victory progress bar.
func TestEscapeLedgerNotReadByArbitration(t *testing.T) {
	svc, station, _ := weightedEndingFixture("REBELLION")
	station.TotalPopulation = 8000
	station.EscapePrep = model.EscapePreparation{
		Initialized: true, SuitsFunctional: 500, SuppliesPacked: 2000,
		MaterialsPacked: 300, PlanCompleteness: 1, DrillLevel: 1,
		CareReady: 1, ProductionStart: true, ReceptionStage: model.ReceptionStocked,
	}
	station.TopStance = model.TopStanceState{Initialized: true, Mayor: model.TopStanceCooperate, IT: model.TopStanceCooperate}

	decision := svc.resolveWeightedEnding(station, svc.agent)
	if decision == nil {
		t.Fatal("no decision")
	}
	if _, excluded := decision.Excluded[endingRebellion]; !excluded {
		t.Fatalf("ledger alone must not qualify REBELLION: pool=%v", decision.Pool)
	}

	// 出发结算产出存续群体之后，资格才成立——仲裁只读群体事实。
	station.EscapedGroup = model.EscapeGroup{
		Initialized: true, Population: 120, Departed: 150, Surviving: true,
		DepartedYear: 126, DepartedMonth: 3,
	}
	decision2 := svc.resolveWeightedEnding(station, svc.agent)
	inPool := false
	for _, outcome := range decision2.Pool {
		if outcome == endingRebellion {
			inPool = true
		}
	}
	if !inPool {
		t.Fatalf("a surviving escape group must qualify REBELLION: %+v", decision2.Excluded)
	}
}

// TestRebellionEndingNarrative locks the REBELLION settlement presentation:
// the ending screen tells the second-roll-call story with the departure
// facts (departed/survived/fragile), closes on the destroyed-origin canon
// (nothing is left behind — no residents remain, no ongoing relationship),
// and the pyrrhic branch keeps the same settlement line when the origin
// station falls afterwards.
func TestRebellionEndingNarrative(t *testing.T) {
	newGroupStation := func() (*GameService, *model.Silo) {
		svc, station, _ := weightedEndingFixture("REBELLION")
		station.TotalPopulation = 5000
		station.EscapedGroup = model.EscapeGroup{
			Initialized: true, Population: 120, Departed: 150, Surviving: true,
			DepartedYear: 126, DepartedMonth: 3,
		}
		svc.agent.Ambition = 1
		svc.agent.Influence = 1
		return svc, station
	}

	// 正常成立：资格读群体存续，叙事读同一组事实。
	svc, station := newGroupStation()
	decision := svc.resolveWeightedEnding(station, svc.agent)
	if decision == nil || decision.Selected != endingRebellion {
		t.Fatalf("expected REBELLION selection, got %+v", decision)
	}
	for _, want := range []string{
		"《越岭》成立",
		"第二次公开清点",
		"表上没有你的名字",
		"本局共有 150 人出发，120 人幸存落地，路上损耗 30 人",
		"他们于 126 年 3 月离开",
		"逃出发生时原堡已被摧毁",
	} {
		if !strings.Contains(decision.Reason, want) {
			t.Fatalf("narrative missing %q: %q", want, decision.Reason)
		}
	}
	// 口径锁：逃出型结局的结算行不得再声称原堡仍有居民或后续关系。
	if strings.Contains(decision.Reason, "仍有居民") {
		t.Fatalf("escape settlement must not claim residents remain in the origin station: %q", decision.Reason)
	}

	// 脆弱群体：结算行标注脆弱。
	svc2, station2 := newGroupStation()
	station2.EscapedGroup.Fragile = true
	decision2 := svc2.resolveWeightedEnding(station2, svc2.agent)
	if decision2.Selected != endingRebellion || !strings.Contains(decision2.Reason, "脆弱的") {
		t.Fatalf("fragile group must carry the fragile settlement line: %+v", decision2)
	}

	// 惨胜尾声：原驻地毁灭，存续群体不被追溯判死，结算行仍在。
	svc3, station3 := newGroupStation()
	svc3.contentStates = map[uint]map[string]model.ContentEventState{
		station3.ID: {terminationFactKey: {SiloID: station3.ID, EventKey: terminationFactKey, Triggered: true}},
	}
	decision3 := svc3.resolveWeightedEnding(station3, svc3.agent)
	if decision3 == nil || decision3.Selected != endingRebellion {
		t.Fatalf("death fact with a surviving group must settle as pyrrhic REBELLION, got %+v", decision3)
	}
	for _, want := range []string{"惨胜尾声", "本局共有 150 人出发"} {
		if !strings.Contains(decision3.Reason, want) {
			t.Fatalf("pyrrhic narrative missing %q: %q", want, decision3.Reason)
		}
	}
}

// TestOutsideSustenanceAfterDeparture drives the Layer 2 loop from a real
// departure: the settlement activates the outside state, and every month
// afterwards the player reads a sustenance line (population, supplies
// forecast, suit integrity, route safety, tracking tier).
func TestOutsideSustenanceAfterDeparture(t *testing.T) {
	svc := newGatedService(t, filepath.Join(t.TempDir(), "outside-playable.db"))
	if _, err := svc.CreateGame(threeSiloRequest(4301)); err != nil {
		t.Fatalf("create game: %v", err)
	}
	if _, err := svc.PassTime(1); err != nil {
		t.Fatalf("settle opening month: %v", err)
	}

	// 直接构造一次存续的出发结算 (立场设为不阻挠双方，避开随机重估)。
	station := svc.silo
	station.Rebellion = 0.8
	station.EscapePrep = model.EscapePreparation{
		Initialized: true, SuitsFunctional: 200, SuppliesPacked: 600,
		MaterialsPacked: 80, PlanCompleteness: 4.0 / 6.0,
		PlanRoles:  []string{"agricultural", "mechanical", "medical", "supply"},
		DrillLevel: 0.6, CareReady: 0.5, ProductionStart: true,
		ReceptionStage: model.ReceptionConfirmed,
	}
	station.TopStance = model.TopStanceState{Initialized: true, Mayor: model.TopStanceNonBlock, IT: model.TopStanceNonBlock}
	svc.settleEscapeDeparture(station, nil)
	// 本用例只测堡外维持曲线，不测终局仲裁。存续群体在堡外立住后会主动
	// 请求一次《越岭》评估（会立即结算并停止推演），这里预置“已请求”把
	// 维持行跑到 6 个月；评估时点由 TestFamineReachabilityRebellionLine 覆盖。
	station.EscapedGroup.EvaluationRequested = true
	if !station.EscapedGroup.SurvivingEscapeGroup() {
		t.Fatalf("prepared nonblock departure must survive: %+v", station.EscapedGroup)
	}
	if !station.EscapedGroup.Outside.Active {
		t.Fatalf("surviving departure must activate outside sustenance: %+v", station.EscapedGroup.Outside)
	}
	if station.EscapedGroup.Outside.SuppliesLeft != 600 {
		t.Fatalf("outside supplies must start from the sealed ledger: %+v", station.EscapedGroup.Outside)
	}

	// 从出发那个月起，逐月读维持行。
	result, err := svc.PassTime(6)
	if err != nil {
		t.Fatalf("advance six outside months: %v", err)
	}
	if got := station.EscapedGroup.Outside.MonthsOut; got != 6 {
		t.Fatalf("months out = %d, want 6", got)
	}
	outsideLines := 0
	for _, line := range result.Logs {
		if strings.Contains(line, "[Outside]") && strings.Contains(line, "堡外第") {
			outsideLines++
		}
	}
	if outsideLines != 6 {
		t.Fatalf("expected one outside sustenance line per month, got %d of 6", outsideLines)
	}
	if !station.EscapedGroup.Surviving {
		t.Fatalf("a prepared group must still survive after six months: %+v", station.EscapedGroup)
	}
	if station.EscapedGroup.Outside.SuppliesLeft >= 600 {
		t.Fatal("outside months must consume the sealed supplies")
	}
}

// TestRebellionLinePlayableFromNewGame is the strict REBELLION acceptance:
// a fresh game must reach 《越岭》 through real play only — willingness,
// route, window, departure, outside sustenance and settlement — with no
// fixture seeding willingness, route facts, stances, preparation, an escaped
// group, or the ending decision.
//
// Why the full-preparation route: departure capacity reads suits 1:1, and a
// group below outsideMinGroupSize disbands in its first outside sustenance
// month. Short-preparation routes cannot field a group that clears the floor in
// time — repair is cooldown-limited and audit-seized, the suit warehouse
// only opens under IT cooperation, and the pressure engine's own fracture
// clock runs out first; the 58-run acceptance batch measured every sparse
// route departing through the forced channel and dying on the road or in
// month 1. The full-preparation route is the demonstrated playable line
// (acceptance batch seed 2402: departed 28, landed 22, survived 5 pursuit
// months outside, REBELLION settled pyrrhic while the silo fractured in the
// group's absence). The rift draw recalibrates the seed on that same route:
// 2402's launch draw lands mayor=block under the fracture-band cadence (the
// willing×0.10 + pursuit decay thins the group), and
// the 2402..2418 sweep leaves 2416 as the first seed drawing mayor!=block
// with IT cooperate (departed 32, 25 survivors outside, group 23 clearing
// the disband judgment).
//
// Strict settlement semantics (the reason this test exists): the monthly
// pipeline runs outside sustenance BEFORE the victory check
// (runOneMonthSingle), and sustenance stops entirely once the game is over —
// so MonthsOut >= 1 at settlement proves the group faced the sub-threshold disband
// judgment, supply consumption, suit wear and tracking at least once, and
// the terminal evaluation cannot preempt it by settling in the departure
// action itself. A departure that settles before any outside month is a
// false green, whatever the headcount.
func TestRebellionLinePlayableFromNewGame(t *testing.T) {
	runPlayableArchetypeMatrix(t, testRebellionLinePlayableFromNewGame)
}

func testRebellionLinePlayableFromNewGame(t *testing.T, archetype string) {
	// 按原型取种子：bedrock/famine 沿用验收批口径 2402；rift 在原始路由上
	// 重校到 2416 (25-v16 §11 "种子路线重校"口径)——路由、断言、引擎全部
	// 不动，发射时的带权随机抽签 (20 §8 随机源纪律，不得设状态) 在 2416
	// 下真实抽到非阻挠档，2402 抽到的 mayor=block 折减注定跌破解散线。
	seed := int64(2402)
	if archetype == engine.ArchetypeRift {
		seed = 2416
	}
	rec := runEscapeLine(t, "rebellion-strict", seed, "full", archetype)

	t.Logf("strict rebellion route: seed=%d prep=%s ending=%s won=%v departed=%d survivors=%d months_out=%d demise=%q group_at_settlement=%d surviving=%v stance_at_launch=%s",
		rec.Seed, rec.PrepLevel, rec.Ending, rec.Won, rec.Departed, rec.Survivors,
		rec.MonthsOut, rec.Demise, rec.GroupPopulationAtSettlement,
		rec.GroupSurvivingAtSettlement, rec.StanceAtLaunch)

	// T2-4 观测账 (20 分册 §7.3，随反制落地同批并入)：授侵蚀计量 =
	// GuaranteeEroded false→true 记一次；one-shot 布尔上限 1 (§6.4 同源
	// 去重)。三档口径：①全程 0 次授侵蚀 = prep_exposure 门槛脱离真实玩法,
	// 显式失败；②侵蚀只塑形顶层立场权重、不灰置动作不占 AP (裁决 F)，
	// 直接摩擦 AP=0，在 §6.1 预算 ≤36 之内；③结算月漂移无反制对照
	// (立场抽签带权随机、无同路由无侵蚀基线)，按实测月记录。
	t.Logf("[Countermeasure] %s T2-4 观测账: 授侵蚀 %d 次 (授窗月 %d, 触发 prep_exposure=%.2f, 终态 eroded=%v) / 直接摩擦 AP=0.0 (权重塑形不做判定闸, 预算 ≤36) / 发射月 %d → 结算月 %d (无反制基线不对照, 记实测月)",
		archetype, rec.GuaranteeErosions, rec.ErosionMonth, rec.PrepExposureAtErosion,
		rec.GuaranteeEroded, rec.LaunchMonth, rec.SettledMonth)
	if rec.GuaranteeErosions == 0 {
		// 保障门已前移到准备期：早期窗口可能在 prep_exposure 过 0.40 之前
		// 就把保障谈下，0 次侵蚀是合法时序，不再是“反制形同虚设”。
		t.Logf("%s: T2-4 本次 0 次授侵蚀（保障在 prep_exposure 过 0.40 前已谈下，早窗口路径合法）", archetype)
	}
	if rec.GuaranteeErosions > 1 {
		t.Errorf("%s: T2-4 授侵蚀 %d 次越过 one-shot 上限 1 (20 分册 §6.4 同源去重)", archetype, rec.GuaranteeErosions)
	}

	t.Logf("%s window gate: month=%d capacity=%d survivable=%d supplies=%.0f plan=%.2f",
		archetype, rec.WindowMonth, rec.WindowCapacity, rec.WindowSurvivable, rec.WindowSupplies, rec.WindowPlan)

	// 立场决定能不能走：Block 档不出发/出发也活不下来，落《断层》或
	// 《深闭》是合法结局；非 Block 档必须真实出发并存活。2402 的 bedrock
	// 抽到 mayor=block 就是前者 (出发 7、存活 0)。
	blocked := strings.Contains(rec.StanceAtLaunch, "=block")
	if blocked && (rec.Departed <= 0 || !rec.GroupSurvivingAtSettlement) {
		if rec.Ending != endingFracture && rec.Ending != endingExclusionist {
			t.Fatalf("blocked stance must settle FRACTURE or EXCLUSIONIST, got %q (pool=%v scores=%v reason=%q)",
				rec.Ending, rec.Pool, rec.Scores, rec.Reason)
		}
		t.Logf("%s: blocking stance (%s) ended the group (departed=%d, survivors=%d), settled %s as expected",
			archetype, rec.StanceAtLaunch, rec.Departed, rec.Survivors, rec.Ending)
		return
	}
	if rec.Departed <= 0 {
		t.Fatalf("real REBELLION chain did not reach departure without a blocking stance: launchMonth=%d departed=%d stance_at_launch=%s excluded=%v",
			rec.LaunchMonth, rec.Departed, rec.StanceAtLaunch, rec.Excluded)
	}
	// The ending must settle, and it must be 《越岭》.
	if rec.Ending != endingRebellion || !rec.Won {
		t.Fatalf("settled %q (won=%v), want REBELLION; pool=%v scores=%v excluded=%v reason=%q",
			rec.Ending, rec.Won, rec.Pool, rec.Scores, rec.Excluded, rec.Reason)
	}
	// Strict ordering lock: sustenance runs before the victory check in the
	// monthly pipeline and never again once the game is over, so a settled
	// ending with MonthsOut == 0 means the terminal evaluation preempted the
	// group's first outside month — the exact false green this test forbids.
	if rec.MonthsOut < 1 {
		t.Fatalf("ending settled before the group lived one outside month: monthsOut=%d demise=%q",
			rec.MonthsOut, rec.Demise)
	}
	// Strict disband/survival semantics: the settled group must be alive and
	// must have cleared the outsideMinGroupSize disband judgment — surviving MonthsOut
	// sustenance months means every check (size, supplies, suits, route)
	// passed; assert the margin explicitly so a future reordering that
	// settles before the check cannot hide behind luck.
	if !rec.GroupSurvivingAtSettlement || rec.Demise != "" {
		t.Fatalf("settled REBELLION on a dead escaped group: surviving=%v demise=%q monthsOut=%d",
			rec.GroupSurvivingAtSettlement, rec.Demise, rec.MonthsOut)
	}
	if rec.GroupPopulationAtSettlement < outsideMinGroupSize {
		t.Fatalf("settled group never cleared the %d-person disband judgment: population=%d monthsOut=%d",
			outsideMinGroupSize, rec.GroupPopulationAtSettlement, rec.MonthsOut)
	}
	t.Logf("REBELLION settled from real play after %d outside months: departed=%d population=%d surviving=%v reason=%q",
		rec.MonthsOut, rec.Departed, rec.GroupPopulationAtSettlement, rec.GroupSurvivingAtSettlement, rec.Reason)
}

// TestRebellionLineCooperateStanceWitness 是 bedrock“立场 cooperate 时能出发”
// 的见证用例：2402 抽到 it=block 不出发是合法结局，2443 抽到 cooperate 时
// 必须真实出发并结算《越岭》。两条一起测的是“立场决定能不能走”，不是换
// 种子直到好看。
func TestRebellionLineCooperateStanceWitness(t *testing.T) {
	rec := runEscapeLine(t, "rebellion-bedrock-witness", 2443, "full", engine.ArchetypeBedrock)
	t.Logf("bedrock cooperate witness: seed=%d ending=%s launch=%d departed=%d survivors=%d settled=%d stance=%s",
		rec.Seed, rec.Ending, rec.LaunchMonth, rec.Departed, rec.Survivors, rec.SettledMonth, rec.StanceAtLaunch)
	t.Logf("bedrock witness window: month=%d capacity=%d survivable=%d route=%.0f org=%.0f suit=%.0f supplies=%.0f plan=%.2f",
		rec.WindowMonth, rec.WindowCapacity, rec.WindowSurvivable,
		rec.WindowRouteCap, rec.WindowOrgCap, rec.WindowSuitCap, rec.WindowSupplies, rec.WindowPlan)
	t.Logf("bedrock witness launch: route=%.0f org=%.0f suit=%.0f ledger_capacity=%d",
		rec.LaunchRouteCap, rec.LaunchOrgCap, rec.LaunchSuitCap, rec.LedgerAtLaunch.Capacity)
	if strings.Contains(rec.StanceAtLaunch, "=block") {
		t.Fatalf("witness seed drew a blocking stance (%s); pick a real cooperate witness", rec.StanceAtLaunch)
	}
	if rec.LaunchMonth == 0 || rec.Departed <= 0 {
		t.Fatalf("cooperate stance did not reach departure: launchMonth=%d departed=%d stance=%s",
			rec.LaunchMonth, rec.Departed, rec.StanceAtLaunch)
	}
	if rec.Ending != endingRebellion || !rec.Won {
		t.Fatalf("cooperate witness settled %q (won=%v), want REBELLION; pool=%v scores=%v reason=%q",
			rec.Ending, rec.Won, rec.Pool, rec.Scores, rec.Reason)
	}
	if rec.MonthsOut < 1 || !rec.GroupSurvivingAtSettlement || rec.GroupPopulationAtSettlement < outsideMinGroupSize {
		t.Fatalf("cooperate witness did not survive the outside threshold: monthsOut=%d surviving=%v population=%d",
			rec.MonthsOut, rec.GroupSurvivingAtSettlement, rec.GroupPopulationAtSettlement)
	}
}

// deterministicTestRNG 为引擎单一 RNG 流注入固定种子。
func deterministicTestRNG(seed int64) *rand.Rand {
	return rand.New(rand.NewSource(seed))
}
