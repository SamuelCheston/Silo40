package service

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"silo40/internal/engine"
	"silo40/internal/model"
)

// TestDirectiveBudgetServerSide 锁住「每自然月 3 条、同部门不重复」由服务端
// 强制执行，且默认关闭时既有行为逐位不变。
func TestDirectiveBudgetServerSide(t *testing.T) {
	t.Setenv("SILO40_DIRECTIVE_BUDGET", "")

	svc := newGatedService(t, filepath.Join(t.TempDir(), "directive.db"))
	if _, err := svc.CreateGame(model.CreateGameRequest{
		SiloName: "Silo 40", AgentName: "Player", Profession: "IT", Seed: 41,
		EnforceDirectiveBudget: true,
	}); err != nil {
		t.Fatalf("create game: %v", err)
	}

	// 第 1 条：司法部。
	if _, err := svc.ExecuteAction(model.AgentAction{Type: model.ActionGatherInfo, TargetDept: "Judicial"}); err != nil {
		t.Fatalf("first gather should be accepted: %v", err)
	}
	// 同部门重复：即使本月还有剩余指令，也必须拒绝。
	if _, err := svc.ExecuteAction(model.AgentAction{Type: model.ActionGatherInfo, TargetDept: "Judicial"}); err == nil || !strings.Contains(err.Error(), "同一部门") {
		t.Fatalf("expected duplicate department rejection, got %v", err)
	}
	// 第 2、3 条：警察局、补给部。
	for _, dept := range []string{"Police", "Supply"} {
		if _, err := svc.ExecuteAction(model.AgentAction{Type: model.ActionGatherInfo, TargetDept: dept}); err != nil {
			t.Fatalf("gather %s should be accepted: %v", dept, err)
		}
	}
	// 第 4 条指令：不同部门也必须拒绝。
	if _, err := svc.ExecuteAction(model.AgentAction{Type: model.ActionGatherInfo, TargetDept: "IT"}); err == nil || !strings.Contains(err.Error(), "本月指令已用尽") {
		t.Fatalf("expected monthly limit rejection, got %v", err)
	}

	budget := svc.directiveBudgetView()
	if budget == nil || budget.Used != 3 || !budget.Enforced {
		t.Fatalf("expected enforced 3/3 budget, got %+v", budget)
	}

	// 跨月后重置：新的一月可以再次向 Judicial 写入指令。
	if _, err := svc.PassTime(1); err != nil {
		t.Fatalf("pass time: %v", err)
	}
	if _, err := svc.ExecuteAction(model.AgentAction{Type: model.ActionGatherInfo, TargetDept: "Judicial"}); err != nil {
		t.Fatalf("expected budget reset in new month, got %v", err)
	}
}

func TestDirectiveBudgetOffPreservesLegacy(t *testing.T) {
	t.Setenv("SILO40_DIRECTIVE_BUDGET", "")

	svc := newGatedService(t, filepath.Join(t.TempDir(), "legacy.db"))
	if _, err := svc.CreateGame(model.CreateGameRequest{
		SiloName: "Silo 40", AgentName: "Player", Profession: "IT", Seed: 41,
	}); err != nil {
		t.Fatalf("create game: %v", err)
	}
	for i := 0; i < 5; i++ {
		if _, err := svc.ExecuteAction(model.AgentAction{Type: model.ActionGatherInfo, TargetDept: "Judicial"}); err != nil {
			t.Fatalf("legacy mode action %d should stay accepted: %v", i, err)
		}
	}
	if budget := svc.directiveBudgetView(); budget == nil || budget.Enforced {
		t.Fatalf("expected budget readout with Enforced=false, got %+v", budget)
	}
}

// TestPendingConsequencesProjection 锁住后果时间轴的到期/来源/状态/改写与
// 确定性排序，且不消耗随机源。
func TestPendingConsequencesProjection(t *testing.T) {
	silo := &model.Silo{ID: 1, CurrentYear: 122, CurrentMonth: 1}
	svc := &GameService{
		engine:             engine.NewGameEngine(),
		silo:               silo,
		silos:              []*model.Silo{silo},
		agent:              &model.Agent{},
		delayTasks:         map[string]*delayTask{},
		contentStates:      map[uint]map[string]model.ContentEventState{},
		contentDefinitions: []engine.ContentEventDefinition{{EventID: "aftermath", Key: "special:aftermath", Title: "余波", Description: "一次真实的余波", Effects: []engine.ContentEffect{{Type: "silo_metric_delta", Metric: "rebellion", Value: 0.05}}}},
		world: &model.World{
			Silo1:      model.Silo1State{Operations: []model.Silo1Operation{{ID: 7, ActionID: "SILO1_OP", Label: "投送", Status: "PENDING", DueYear: 122, DueMonth: 4}}},
			StationOps: model.OperationTrack{Operations: []model.Silo1Operation{{ID: 3, ActionID: "STATION_INTEL", Label: "驻地情报", Status: "SUPERSEDED", DueYear: 122, DueMonth: 2}}},
		},
	}
	svc.delayTasks["delay#2"] = &delayTask{
		ID: "delay#2", DelayMonths: 3, Status: "scheduled", TargetSiloID: 1,
		Event: engine.CreateEvent("scheduled#aftermath", "CONTENT", nil), SourceAction: "ACTION_X",
	}
	svc.delayTasks["delay#1"] = &delayTask{
		ID: "delay#1", DelayMonths: 0, Status: "triggered", TargetSiloID: 1,
		AppliedYear: 122, AppliedMonth: 2,
		Event: engine.CreateEvent("scheduled#unknown", "CONTENT", nil), SourceAction: "ACTION_Y",
	}

	first := svc.buildPendingConsequences()
	second := svc.buildPendingConsequences()
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("pending consequences projection must be deterministic")
	}
	if first.Year != 122 || first.Month != 1 {
		t.Fatalf("unexpected snapshot clock: %+v", first)
	}

	byID := map[string]model.PendingConsequence{}
	for _, item := range first.Items {
		byID[item.ID] = item
	}

	delay := byID["delay#2"]
	if delay.DueYear != 122 || delay.DueMonth != 4 || delay.RemainingMonths != 3 {
		t.Fatalf("expected delay due 122/4 after 3 months, got %+v", delay)
	}
	if delay.Title != "余波" || !delay.EffectsKnown || len(delay.ExpectedEffects) == 0 {
		t.Fatalf("expected known content title/effects, got %+v", delay)
	}
	if delay.Rewritten {
		t.Fatalf("scheduled delay task must not claim rewritten without a mechanism")
	}

	fired := byID["delay#1"]
	if fired.Status != "triggered" || fired.AppliedYear != 122 || fired.AppliedMonth != 2 {
		t.Fatalf("expected triggered consequence with applied month, got %+v", fired)
	}

	silo1 := byID["silo1_operation#7"]
	if silo1.Status != "pending" || silo1.DueYear != 122 || silo1.DueMonth != 4 {
		t.Fatalf("unexpected silo1 operation projection: %+v", silo1)
	}

	station := byID["station_operation#3"]
	if !station.Rewritten || station.RewrittenBy != "target_ended" || station.Status != "superseded" {
		t.Fatalf("expected superseded operation to be marked rewritten, got %+v", station)
	}

	// 未结算项排在已结算项之前。
	if pendingStatusRank(first.Items[0].Status) > pendingStatusRank(first.Items[len(first.Items)-1].Status) {
		t.Fatalf("expected pending consequences ahead of resolved ones: %+v", first.Items)
	}
}

func TestAgendaViewCuratedAndExplicitlyNoSuccessRate(t *testing.T) {
	t.Setenv("SILO40_DIRECTIVE_BUDGET", "")

	svc := newGatedService(t, filepath.Join(t.TempDir(), "agenda.db"))
	if _, err := svc.CreateGame(model.CreateGameRequest{
		SiloName: "Silo 40", AgentName: "Player", Profession: "IT", Seed: 41,
	}); err != nil {
		t.Fatalf("create game: %v", err)
	}

	view, err := svc.GetAgendaView()
	if err != nil {
		t.Fatalf("get agenda view: %v", err)
	}
	if view.Year != svc.silo.CurrentYear || view.Month != svc.silo.CurrentMonth {
		t.Fatalf("agenda clock mismatch: %+v", view)
	}
	if len(view.Cards) == 0 {
		t.Fatalf("expected curated agenda cards")
	}
	if view.SuccessRateAvailable {
		t.Fatalf("engine must not claim a success rate model")
	}
	if strings.TrimSpace(view.SuccessRateNote) == "" {
		t.Fatalf("expected explicit no-success-rate note")
	}
	if view.DirectiveBudget.Limit != monthlyDirectiveLimit {
		t.Fatalf("unexpected directive budget: %+v", view.DirectiveBudget)
	}
	for _, card := range view.Cards {
		if strings.TrimSpace(card.Title) == "" || strings.TrimSpace(card.Kicker) == "" {
			t.Fatalf("agenda card must carry engine-curated title/kicker: %+v", card)
		}
		for _, option := range card.Options {
			if option.SuccessRate != nil {
				t.Fatalf("option %s must not ship a fabricated success rate", option.ActionID)
			}
		}
	}

	again, err := svc.GetAgendaView()
	if err != nil {
		t.Fatalf("get agenda view again: %v", err)
	}
	if !reflect.DeepEqual(view, again) {
		t.Fatalf("agenda projection must be deterministic across reads")
	}
}

func TestDepartmentFactDetailsInPublicSnapshot(t *testing.T) {
	t.Setenv("SILO40_DIRECTIVE_BUDGET", "")

	svc := newGatedService(t, filepath.Join(t.TempDir(), "facts.db"))
	if _, err := svc.CreateGame(model.CreateGameRequest{
		SiloName: "Silo 40", AgentName: "Player", Profession: "IT", Seed: 41,
	}); err != nil {
		t.Fatalf("create game: %v", err)
	}
	dirs, err := resolveContentDirectories()
	if err != nil {
		t.Fatalf("resolve content dirs: %v", err)
	}
	if err := svc.loadFragmentLibrary(dirs); err != nil {
		t.Fatalf("load fragment library: %v", err)
	}

	target := svc.silo.Professions[0].Name
	svc.silo.Professions[0].Beliefs = []model.FactBelief{
		{FactID: "Judicial_1", B: 0.62},
		{FactID: "Judicial_2", B: 0.80, Matured: true, PermeationCounter: 18},
	}

	state, err := svc.GetState()
	if err != nil {
		t.Fatalf("get state: %v", err)
	}
	if state.InformationProgress == nil {
		t.Fatalf("expected information progress")
	}
	// 原始公开快照也必须保留信念明细，不能只有计数。
	if len(state.Silo.Professions[0].Beliefs) != 2 {
		t.Fatalf("public silo snapshot dropped belief details: %+v", state.Silo.Professions[0].Beliefs)
	}
	var coverage *model.DepartmentFactCoverage
	for i := range state.InformationProgress.Departments {
		if state.InformationProgress.Departments[i].Name == target {
			coverage = &state.InformationProgress.Departments[i]
			break
		}
	}
	if coverage == nil {
		t.Fatalf("missing department coverage for %s", target)
	}
	if len(coverage.Facts) != 2 {
		t.Fatalf("expected two belief details, got %+v", coverage.Facts)
	}
	if coverage.Facts[0].FactID != "Judicial_2" || !coverage.Facts[0].Matured || coverage.Facts[0].MonthsLeft != 0 {
		t.Fatalf("expected matured fact sorted first, got %+v", coverage.Facts)
	}
	if coverage.Facts[0].Title == "" {
		t.Fatalf("expected fragment title from library")
	}
	if coverage.Facts[1].FactID != "Judicial_1" || coverage.Facts[1].MonthsLeft < 1 || !coverage.Facts[1].Shareable {
		t.Fatalf("expected permeating fact detail, got %+v", coverage.Facts[1])
	}
}
