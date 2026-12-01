package service

import (
	"fmt"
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
			Silo1: model.Silo1State{Operations: []model.Silo1Operation{{
				ID: 7, ActionID: "SILO1_OP", Label: "投送", Status: "PENDING", DueYear: 122, DueMonth: 4,
			}}},
			StationOps: model.OperationTrack{Operations: []model.Silo1Operation{{
				ID: 3, ActionID: "STATION_INTEL", Label: "驻地情报", Status: "SUPERSEDED",
				DueYear: 122, DueMonth: 2, AppliedYear: 122, AppliedMonth: 2,
			}}},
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

	// 默认只返回未结算项：一次 8 年局不应再甩回上百条已结算历史。
	active := svc.buildPendingConsequences(model.PendingConsequenceFilter{})
	if active.ActiveCount != 2 || active.ResolvedCount != 2 {
		t.Fatalf("unexpected pre-filter counts: %+v", active)
	}
	if len(active.Items) != 2 {
		t.Fatalf("default view must hide resolved consequences, got %+v", active.Items)
	}
	for _, item := range active.Items {
		if !isActiveConsequence(item.Status) {
			t.Fatalf("default view leaked resolved item: %+v", item)
		}
	}

	first := svc.buildPendingConsequences(model.PendingConsequenceFilter{IncludeResolved: true})
	second := svc.buildPendingConsequences(model.PendingConsequenceFilter{IncludeResolved: true})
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
	if station.AppliedYear != 122 || station.AppliedMonth != 2 {
		t.Fatalf("expected operation applied month, got %+v", station)
	}

	// since 只裁剪已结算项，未结算项仍然返回。
	since := svc.buildPendingConsequences(model.PendingConsequenceFilter{
		IncludeResolved: true, SinceYear: 122, SinceMonth: 3,
	})
	for _, item := range since.Items {
		if item.ID == "delay#1" || item.ID == "station_operation#3" {
			t.Fatalf("since filter should drop old resolved item: %+v", item)
		}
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
	if view.Revision == "" {
		t.Fatalf("expected deterministic agenda revision")
	}
	if view.ChangedSinceLastView || view.ChangedThisMonth {
		t.Fatalf("first agenda read is the baseline and must not claim changes")
	}
	if view.MonthKey == "" {
		t.Fatalf("expected month_key on agenda")
	}
	if view.EndingHorizon == nil {
		t.Fatalf("expected an ending horizon projection")
	}
	if view.EndingHorizon.Source == "none" && view.EndingHorizon.MonthsToHorizon != -1 {
		t.Fatalf("no-horizon state must use months=-1, got %+v", view.EndingHorizon)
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

	// 改一个真实输入后，服务端必须权威地报"变了"，前端不需要比标题。
	svc.silo.Rebellion = 0.60
	changedView, err := svc.GetAgendaView()
	if err != nil {
		t.Fatalf("get changed agenda: %v", err)
	}
	if !changedView.ChangedSinceLastView || !changedView.ChangedThisMonth {
		t.Fatalf("expected changed_since_last_view/changed_this_month after real state change")
	}
	foundChanged := false
	for _, id := range changedView.ChangedCardIDs {
		if id == "ground" {
			foundChanged = true
		}
	}
	if !foundChanged {
		t.Fatalf("expected ground card to be reported changed, got %+v", changedView.ChangedCardIDs)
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
		{FactID: "leak:Judicial_1", B: 0.50},
	}
	svc.agent.Beliefs = []model.FactBelief{
		{FactID: "Judicial_1", B: 0.62},
		{FactID: "Judicial_2", B: 0.20},
	}

	state, err := svc.GetState()
	if err != nil {
		t.Fatalf("get state: %v", err)
	}
	if state.InformationProgress == nil {
		t.Fatalf("expected information progress")
	}
	// 原始公开快照也必须保留信念明细，不能只有计数。
	if len(state.Silo.Professions[0].Beliefs) != 3 {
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
	if len(coverage.Facts) != 3 {
		t.Fatalf("expected three belief details, got %+v", coverage.Facts)
	}
	if coverage.Facts[0].FactID != "Judicial_2" || !coverage.Facts[0].Matured || coverage.Facts[0].MonthsLeft != 0 {
		t.Fatalf("expected matured fact sorted first, got %+v", coverage.Facts)
	}
	if coverage.Facts[0].Title == "" || coverage.Facts[0].Kind != "normal" || coverage.Facts[0].DisplayTitle == "" {
		t.Fatalf("expected normal fact with title/kind, got %+v", coverage.Facts[0])
	}
	var leak *model.DepartmentFactDetail
	for i := range coverage.Facts {
		if coverage.Facts[i].FactID == "leak:Judicial_1" {
			leak = &coverage.Facts[i]
			break
		}
	}
	if leak == nil || leak.Kind != "leak" || leak.Permeating || leak.MonthsLeft != 0 || strings.Contains(leak.DisplayTitle, "leak:") {
		t.Fatalf("expected labeled leak fact without internal sentinel, got %+v", leak)
	}
	if state.InformationProgress.ShareableFactCount != 1 || len(state.InformationProgress.PlayerFacts) != 2 {
		t.Fatalf("unexpected player fact ledger: %+v", state.InformationProgress)
	}
	agenda, err := svc.GetAgendaView()
	if err != nil {
		t.Fatalf("get agenda view: %v", err)
	}
	if agenda.ShareableFactCount != state.InformationProgress.ShareableFactCount {
		t.Fatalf("agenda and information progress must share the same shareable count: %d vs %d",
			agenda.ShareableFactCount, state.InformationProgress.ShareableFactCount)
	}
	if coverage.Facts[1].FactID != "Judicial_1" || coverage.Facts[1].MonthsLeft < 1 || !coverage.Facts[1].Shareable {
		t.Fatalf("expected permeating fact detail, got %+v", coverage.Facts[1])
	}
}

func TestEventHistoryCursor(t *testing.T) {
	svc := &GameService{
		silo: &model.Silo{ID: 1, CurrentYear: 122, CurrentMonth: 1},
		eventLogs: []model.StoryEventLog{
			{ID: 1, Year: 122, Month: 1, EventID: "e1", Title: "一"},
			{ID: 2, Year: 122, Month: 2, EventID: "e2", Title: "二"},
			{ID: 3, Year: 122, Month: 3, EventID: "e3", Title: "三"},
			{ID: 4, Year: 122, Month: 4, EventID: "e4", Title: "四"},
			{ID: 5, Year: 122, Month: 5, EventID: "e5", Title: "五"},
		},
	}
	page := svc.eventHistoryPage(2, 0)
	if len(page.Events) != 2 || page.Events[0].ID != 5 || page.Events[1].ID != 4 {
		t.Fatalf("unexpected first page: %+v", page.Events)
	}
	if !page.HasMore || page.NextBeforeEventID != 4 {
		t.Fatalf("expected cursor at 4 with more pages, got %+v", page)
	}
	next := svc.eventHistoryPage(2, page.NextBeforeEventID)
	if len(next.Events) != 2 || next.Events[0].ID != 3 || next.Events[1].ID != 2 {
		t.Fatalf("unexpected second page: %+v", next.Events)
	}
	last := svc.eventHistoryPage(2, next.NextBeforeEventID)
	if len(last.Events) != 1 || last.Events[0].ID != 1 || last.HasMore {
		t.Fatalf("unexpected last page: %+v", last)
	}
	all := svc.eventHistoryPage(10, 0)
	if len(all.Events) != 5 || all.HasMore || all.NextBeforeEventID != 0 {
		t.Fatalf("unexpected full page: %+v", all)
	}
}

func TestExcludedDetailsAreLocalizedAndStructured(t *testing.T) {
	decision := &model.EndingDecision{}
	reason := localizeEndingReason("无现任具名 Mayor，秩序无人承载")
	excludeEnding(decision, endingPersonalRule, "personal_rule_not_eligible", reason,
		map[string]interface{}{"authority": "mayor_holder"})

	detail, ok := decision.ExcludedDetails[endingPersonalRule]
	if !ok {
		t.Fatalf("expected structured exclusion detail")
	}
	if detail.Code != "personal_rule_not_eligible" {
		t.Fatalf("unexpected reason code: %+v", detail)
	}
	if strings.Contains(detail.Text, "Mayor") || !strings.Contains(detail.Text, "市长") {
		t.Fatalf("expected localized reason text, got %q", detail.Text)
	}
	if detail.Params["authority"] != "mayor_holder" {
		t.Fatalf("expected params preserved, got %+v", detail.Params)
	}
	if decision.Excluded[endingPersonalRule] != detail.Text {
		t.Fatalf("legacy excluded string must match structured text")
	}
}

func TestSpawnedConsequenceIDsAndSourceActionPropagation(t *testing.T) {
	svc := &GameService{delayTasks: map[string]*delayTask{}}
	before := svc.delayTaskIDSet()
	svc.delayTasks["delay#2"] = &delayTask{ID: "delay#2"}
	svc.delayTasks["delay#1"] = &delayTask{ID: "delay#1"}
	ids := svc.newDelayTaskIDs(before)
	if len(ids) != 2 || ids[0] != "delay#1" || ids[1] != "delay#2" {
		t.Fatalf("expected stable spawned ids, got %+v", ids)
	}

	actionEvent := engine.CreateEvent("ACTION:SHARE_INFO:CONTENT", "ACTION", map[string]interface{}{
		"action": &model.AgentAction{Type: model.ActionShareInfo, ActionID: "action_share_info"},
	})
	if got := sourceActionFromEvent(actionEvent); got != "action_share_info" {
		t.Fatalf("expected action id from pointer, got %q", got)
	}
	completionEvent := engine.CreateEvent("completion#player_action:action_share_info#1", "completion:player_action:action_share_info", map[string]interface{}{
		"source_action": "action_share_info",
	})
	if got := sourceActionFromEvent(completionEvent); got != "action_share_info" {
		t.Fatalf("expected source_action propagated through completion, got %q", got)
	}
}

func TestScheduleCarriesSourceActionIntoDelayTask(t *testing.T) {
	silo := &model.Silo{ID: 1, CurrentYear: 122, CurrentMonth: 1}
	svc := &GameService{
		engine:             engine.NewGameEngine(),
		silo:               silo,
		silos:              []*model.Silo{silo},
		agent:              &model.Agent{},
		delayTasks:         map[string]*delayTask{},
		contentStates:      map[uint]map[string]model.ContentEventState{},
		contentDefinitions: []engine.ContentEventDefinition{{EventID: "aftermath", Key: "special:aftermath", Title: "余波"}},
	}
	source := engine.CreateEvent("completion#player_action:action_share_info#1",
		"completion:player_action:action_share_info",
		map[string]interface{}{"source_action": "action_share_info"})
	svc.scheduleContentEvents([]engine.ContentScheduledEvent{{EventID: "aftermath", DelayMonths: 2}}, source, engine.NewEventContext())

	task := svc.delayTasks["delay#1"]
	if task == nil || task.SourceAction != "action_share_info" {
		t.Fatalf("expected delay task to carry source_action, got %+v", task)
	}
	if ids := svc.newDelayTaskIDs(map[string]bool{}); len(ids) != 1 || ids[0] != "delay#1" {
		t.Fatalf("expected spawned consequence id, got %+v", ids)
	}
}

func TestEndingHorizonUsesRealCountdownsNotFixedAnchor(t *testing.T) {
	svc := &GameService{
		engine: engine.NewGameEngine(),
		silo: &model.Silo{
			ID: 1, CurrentYear: 122, CurrentMonth: 1,
			Resources: []model.Resource{
				{Type: "Supplies", Amount: 10, NetBalance: -2},
				{Type: "Energy", Amount: 100, NetBalance: 0},
			},
		},
		agent:         &model.Agent{},
		contentStates: map[uint]map[string]model.ContentEventState{},
	}
	horizon := svc.endingHorizon()
	if horizon == nil || horizon.Source != "resource_depletion" || horizon.MonthsToHorizon != 5 {
		t.Fatalf("expected real depletion projection, got %+v", horizon)
	}
	if horizon.Year != 122 || horizon.Month != 6 || !horizon.Estimated {
		t.Fatalf("expected 122/6 estimated horizon, got %+v", horizon)
	}
	if horizon.Confidence != "estimated" || horizon.Overdue {
		t.Fatalf("a positive projection is estimated, not overdue: %+v", horizon)
	}

	// 已见底：months 归零时不能再报"还有 0 个月"的倒计时，必须改成
	// "已越过阈值、等待结算"，否则顶栏会连续多年重复同一条提示。
	svc.silo.Resources[0].Amount = 0
	overdue := svc.endingHorizon()
	if overdue == nil || overdue.Source != "resource_depletion" || overdue.MonthsToHorizon != -1 || !overdue.Overdue {
		t.Fatalf("expected overdue depletion state instead of a 0-month countdown, got %+v", overdue)
	}
	if overdue.Confidence != "estimated" {
		t.Fatalf("resource depletion is an estimate, got %+v", overdue)
	}
	if strings.Contains(overdue.Label, "0 个月") {
		t.Fatalf("overdue label must not read as a 0-month countdown: %q", overdue.Label)
	}

	// 净变化归零：引擎没有已知收束约束，不是倒计时。
	svc.silo.Resources[0].NetBalance = 0
	none := svc.endingHorizon()
	if none == nil || none.Source != "none" || none.MonthsToHorizon != -1 || none.Overdue {
		t.Fatalf("expected explicit no-known-horizon state, got %+v", none)
	}
	if none.Confidence != "none" {
		t.Fatalf("expected confidence none, got %+v", none)
	}
}

// TestEventHistoryNewGamePagination 锁住新局分页回归：append 时必须分配稳定
// 递增 ID，否则内存日志全是 0，before_event_id 游标会直接失效 (limit=8 只回
// 7 条、has_more=false、next_before_event_id=0)。
func TestEventHistoryNewGamePagination(t *testing.T) {
	svc := newGatedService(t, filepath.Join(t.TempDir(), "history.db"))
	if _, err := svc.CreateGame(model.CreateGameRequest{
		SiloName: "Silo 40", AgentName: "Player", Profession: "IT", Seed: 41,
	}); err != nil {
		t.Fatalf("create game: %v", err)
	}
	before := len(svc.eventLogs)
	for i := 0; i < 43; i++ {
		svc.recordStories([]*model.StoryEvent{{
			ID: fmt.Sprintf("story-%d", i), Category: "test", Title: "记录", Type: "SOCIAL",
		}}, "TEST:NEW_GAME")
	}
	if len(svc.eventLogs) != before+43 {
		t.Fatalf("expected 43 appended logs, got %d -> %d", before, len(svc.eventLogs))
	}
	for i, entry := range svc.eventLogs {
		if entry.ID == 0 {
			t.Fatalf("new game log %d has zero id; cursor would fail", i)
		}
		if i > 0 && entry.ID <= svc.eventLogs[i-1].ID {
			t.Fatalf("log ids must strictly increase: %d then %d", svc.eventLogs[i-1].ID, entry.ID)
		}
	}

	page := svc.eventHistoryPage(8, 0)
	if len(page.Events) != 8 {
		t.Fatalf("expected 8 events, got %d (%+v)", len(page.Events), page.Events)
	}
	if !page.HasMore || page.NextBeforeEventID == 0 {
		t.Fatalf("expected a valid cursor for a new game, got %+v", page)
	}

	// 继续翻页：不重复、不丢条，最后一部 has_more=false。
	seen := map[uint]bool{}
	total := 0
	cursor := uint(0)
	for {
		batch := svc.eventHistoryPage(8, cursor)
		for _, entry := range batch.Events {
			if seen[entry.ID] {
				t.Fatalf("duplicate event id %d across pages", entry.ID)
			}
			seen[entry.ID] = true
			total++
		}
		if !batch.HasMore {
			break
		}
		if batch.NextBeforeEventID == 0 {
			t.Fatalf("has_more=true but cursor is 0")
		}
		if cursor != 0 && batch.NextBeforeEventID >= cursor {
			t.Fatalf("cursor did not move backwards: %d -> %d", cursor, batch.NextBeforeEventID)
		}
		cursor = batch.NextBeforeEventID
	}
	if total != len(svc.eventLogs) {
		t.Fatalf("pagination lost events: saw %d of %d", total, len(svc.eventLogs))
	}
}

// TestPlayerActionScheduleKeepsSourceAction 用真实内容定义验证：玩家动作触发
// 的排期后果 (PURGE_PLOT_LEAK → silo1_purge_exposed) 的 source_action 没有在
// 内容事件路径上丢失。分享动作本身没有 schedule_event，空 spawned_consequence
// 是内容缺口而不是传播 bug (见回复中的夹具说明)。
func TestPlayerActionScheduleKeepsSourceAction(t *testing.T) {
	svc := newGatedService(t, filepath.Join(t.TempDir(), "schedule-source.db"))
	if _, err := svc.CreateGame(model.CreateGameRequest{
		SiloName: "Silo 40", AgentName: "Player", Profession: "IT", Seed: 41,
	}); err != nil {
		t.Fatalf("create game: %v", err)
	}

	def := findContentDefinitionByKey(t, svc, "player_actions:silo1_purge_plot_leak")
	action := model.AgentAction{Type: model.ActionPlayerEvent, ActionID: "PURGE_PLOT_LEAK"}
	stories := []model.StoryEvent{}
	logs := []string{}
	if !svc.emitContentEvent(def, "TEST:ACTION", engine.NewEventContext(), &action, actionSourceID(&action), &stories, &logs) {
		t.Fatal("player action content event did not emit")
	}
	// emitContentEvent 只入队；真实路径随后会排空队列，这里照做。
	svc.drainQueuedEvents()

	var task *delayTask
	for _, candidate := range svc.delayTasks {
		if strings.Contains(candidate.EndEventID, "silo1_purge_exposed") {
			task = candidate
		}
	}
	if task == nil {
		t.Fatalf("expected PURGE_PLOT_LEAK to schedule silo1_purge_exposed, got %+v", svc.delayTasks)
	}
	if task.SourceAction != "PURGE_PLOT_LEAK" {
		t.Fatalf("expected scheduled consequence to carry source_action, got %+v", task)
	}
}
