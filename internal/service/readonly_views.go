package service

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"silo40/internal/engine"
	"silo40/internal/model"
)

// 只读投影：后果时间轴与议程策展。
//
// 本文件所有函数都不排期、不改写、不消费 RNG、不改变动作语义与结算顺序。
// 数据全部来自既有状态：驻地/1 号行动账本、延迟事件队列、当前操作、
// 资源净变化、部门戒备、信念层、内容事件定义。
//
// 展示分档阈值只用于把真实读数翻译成 ok/warn/bad，不是结算门槛。
const (
	agendaSupplyCriticalMonths = 12 // TODO(balance): 展示分档
	agendaResourceWatchMonths  = 24 // TODO(balance): 展示分档
	agendaSuspicionBad         = 0.60
	agendaSuspicionWarn        = 0.30
	agendaAlertBad             = 0.50
	agendaAlertWarn            = 0.15
	agendaRebellionWarn        = 0.25
)

var agendaDeptLabels = map[string]string{
	"Mayor":        "市长办公室",
	"IT":           "信息技术部",
	"Judicial":     "司法部",
	"Police":       "警察局",
	"Supply":       "补给部",
	"Mechanical":   "机械部",
	"Agricultural": "农业部",
	"Medical":      "医疗部",
	"Mines":        "矿业部",
}

func agendaDeptLabel(name string) string {
	if label, ok := agendaDeptLabels[name]; ok {
		return label
	}
	return name
}

// GetPendingConsequences 返回后果时间轴：默认只给未结算项，避免一次返回
// 上百条已结算历史。需要历史时用 GetPendingConsequencesFiltered。
func (s *GameService) GetPendingConsequences() (*model.PendingConsequences, error) {
	return s.GetPendingConsequencesFiltered(model.PendingConsequenceFilter{})
}

// GetPendingConsequencesFiltered 按只读过滤条件返回后果时间轴。
// IncludeResolved=true 才带已结算项；SinceYear/SinceMonth 只裁剪已结算项
// (按 applied 月)，未结算项始终返回。
func (s *GameService) GetPendingConsequencesFiltered(filter model.PendingConsequenceFilter) (*model.PendingConsequences, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.hasSession() {
		return nil, fmt.Errorf("no active game session")
	}
	return s.buildPendingConsequences(filter), nil
}

// GetAgendaView 返回由引擎策展的本月局势议程。
func (s *GameService) GetAgendaView() (*model.AgendaView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.hasSession() {
		return nil, fmt.Errorf("no active game session")
	}
	return s.buildAgendaView(), nil
}

// ---------- 后果时间轴 ----------

func (s *GameService) buildPendingConsequences(filter model.PendingConsequenceFilter) *model.PendingConsequences {
	out := &model.PendingConsequences{
		Year:            s.silo.CurrentYear,
		Month:           s.silo.CurrentMonth,
		Items:           []model.PendingConsequence{},
		IncludeResolved: filter.IncludeResolved,
		SinceYear:       filter.SinceYear,
		SinceMonth:      filter.SinceMonth,
	}
	if s.world != nil {
		for _, op := range s.world.Silo1.Operations {
			out.Items = append(out.Items, s.silo1Consequence("silo1_operation", op))
		}
		for _, op := range s.world.StationOps.Operations {
			out.Items = append(out.Items, s.silo1Consequence("station_operation", op))
		}
	}

	ids := make([]string, 0, len(s.delayTasks))
	for id := range s.delayTasks {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		si, sj := delayTaskSeq(ids[i]), delayTaskSeq(ids[j])
		if si != sj {
			return si < sj
		}
		return ids[i] < ids[j]
	})
	for _, id := range ids {
		if task := s.delayTasks[id]; task != nil {
			out.Items = append(out.Items, s.delayConsequence(task))
		}
	}

	if s.pendingOperation != nil {
		out.Items = append(out.Items, s.operationConsequence(s.pendingOperation))
	}

	// 先统计再过滤：ActiveCount/ResolvedCount 反映过滤前总量，便于前端
	// 显示"还有 N 条历史"而不用请求全量。
	active, resolved := 0, 0
	kept := make([]model.PendingConsequence, 0, len(out.Items))
	for _, item := range out.Items {
		if isActiveConsequence(item.Status) {
			active++
			kept = append(kept, item)
			continue
		}
		resolved++
		if !filter.IncludeResolved {
			continue
		}
		if filter.SinceYear > 0 && !consequenceOnOrAfter(item, filter.SinceYear, filter.SinceMonth) {
			continue
		}
		kept = append(kept, item)
	}
	out.ActiveCount = active
	out.ResolvedCount = resolved
	out.Items = kept

	sort.SliceStable(out.Items, func(i, j int) bool {
		ri, rj := pendingStatusRank(out.Items[i].Status), pendingStatusRank(out.Items[j].Status)
		if ri != rj {
			return ri < rj
		}
		if out.Items[i].DueYear != out.Items[j].DueYear {
			return out.Items[i].DueYear < out.Items[j].DueYear
		}
		if out.Items[i].DueMonth != out.Items[j].DueMonth {
			return out.Items[i].DueMonth < out.Items[j].DueMonth
		}
		return out.Items[i].ID < out.Items[j].ID
	})
	return out
}

func isActiveConsequence(status string) bool {
	switch status {
	case "pending", "scheduled", "in_progress":
		return true
	default:
		return false
	}
}

// consequenceOnOrAfter 用 applied 月判断已结算项是否落在 since 之后；
// 没有 applied 的老条目回退到 due 月。
func consequenceOnOrAfter(item model.PendingConsequence, sinceYear, sinceMonth int) bool {
	year, month := item.AppliedYear, item.AppliedMonth
	if year <= 0 {
		year, month = item.DueYear, item.DueMonth
	}
	if year <= 0 {
		return false
	}
	if sinceMonth <= 0 {
		sinceMonth = 1
	}
	return year*12+(month-1) >= sinceYear*12+(sinceMonth-1)
}

// pendingStatusRank 把未结算的排在最前，已结算的靠后，保证时间轴稳定。
func pendingStatusRank(status string) int {
	switch status {
	case "pending", "scheduled", "in_progress":
		return 0
	default:
		return 1
	}
}

func (s *GameService) silo1Consequence(kind string, op model.Silo1Operation) model.PendingConsequence {
	status := strings.ToLower(strings.TrimSpace(op.Status))
	rewritten := status == "superseded"
	effects := []string{}
	if strings.TrimSpace(op.Effect) != "" {
		effects = append(effects, op.Effect)
	}
	return model.PendingConsequence{
		ID:              fmt.Sprintf("%s#%d", kind, op.ID),
		Kind:            kind,
		Title:           op.Label,
		SourceAction:    op.ActionID,
		Status:          status,
		DueYear:         op.DueYear,
		DueMonth:        op.DueMonth,
		RemainingMonths: s.monthsUntil(op.DueYear, op.DueMonth),
		Rewritten:       rewritten,
		RewrittenBy:     rewrittenByReason(rewritten),
		AppliedYear:     op.AppliedYear,
		AppliedMonth:    op.AppliedMonth,
		Description:     op.Effect,
		Resolution:      op.Resolution,
		EffectsKnown:    len(effects) > 0,
		ExpectedEffects: effects,
		TargetSiloID:    op.TargetSiloID,
	}
}

func rewrittenByReason(rewritten bool) string {
	if rewritten {
		return "target_ended"
	}
	return ""
}

func (s *GameService) delayConsequence(task *delayTask) model.PendingConsequence {
	target := task.TargetSiloID
	if target == 0 {
		target = ActiveSiloID
	}
	eventID := task.EndEventID
	if eventID == "" && task.Event != nil {
		eventID = task.Event.ID
	}
	title, description, effects, effectsKnown := s.contentEventPresentation(eventID)

	dueYear, dueMonth := task.AppliedYear, task.AppliedMonth
	remaining := 0
	if task.Status == "scheduled" {
		remaining = task.DelayMonths
		if remaining < 0 {
			remaining = 0
		}
		year, month := s.siloClock(target)
		if year > 0 {
			due := engine.AdvanceTime(engine.GameTime{Year: year, Month: month}, remaining)
			dueYear, dueMonth = due.Year, due.Month
		}
	}
	return model.PendingConsequence{
		ID:              task.ID,
		Kind:            "scheduled_event",
		Title:           title,
		SourceAction:    task.SourceAction,
		SourceEventID:   task.StartEventID,
		Status:          task.Status,
		DueYear:         dueYear,
		DueMonth:        dueMonth,
		RemainingMonths: remaining,
		Rewritten:       false, // 延迟事件当前没有取消/改写通路；不臆造
		AppliedYear:     task.AppliedYear,
		AppliedMonth:    task.AppliedMonth,
		Description:     description,
		EffectsKnown:    effectsKnown,
		ExpectedEffects: effects,
		TargetSiloID:    target,
	}
}

func (s *GameService) operationConsequence(op *pendingOperation) model.PendingConsequence {
	title := "进行中的操作"
	sourceAction := ""
	if op.Action != nil {
		sourceAction = string(op.Action.Type)
		if op.Action.ActionID != "" {
			sourceAction = op.Action.ActionID
		}
		if label := s.actionLabel(*op.Action); label != "" {
			title = label
		}
	}
	remaining := op.RemainingMonths
	if remaining < 0 {
		remaining = 0
	}
	due := engine.AdvanceTime(engine.GameTime{Year: s.silo.CurrentYear, Month: s.silo.CurrentMonth}, remaining)
	return model.PendingConsequence{
		ID:              "operation#current",
		Kind:            "operation",
		Title:           title,
		SourceAction:    sourceAction,
		Status:          "in_progress",
		DueYear:         due.Year,
		DueMonth:        due.Month,
		RemainingMonths: remaining,
		Rewritten:       false,
		TargetSiloID:    s.silo.ID,
	}
}

func (s *GameService) actionLabel(action model.AgentAction) string {
	if action.ActionID != "" {
		if def, ok := s.playerActionDefinition(action.ActionID); ok && def.PlayerAction != nil {
			if def.PlayerAction.Label != "" {
				return def.PlayerAction.Label
			}
			if def.Title != "" {
				return def.Title
			}
		}
	}
	return string(action.Type)
}

// monthsUntil 返回当前玩家日历距到期还有几个月；已过期或未知返回 0。
func (s *GameService) monthsUntil(year, month int) int {
	if s.silo == nil || year <= 0 || month <= 0 {
		return 0
	}
	now := s.silo.CurrentYear*12 + (s.silo.CurrentMonth - 1)
	due := year*12 + (month - 1)
	if due <= now {
		return 0
	}
	return due - now
}

// contentEventPresentation 按内容事件定义取标题/描述/结构化效果。
// 脚本事件的效果在 apply 时才决定，静态无法列出，此时 effectsKnown=false，
// 不编造效果清单。
func (s *GameService) contentEventPresentation(eventID string) (title, description string, effects []string, effectsKnown bool) {
	lookup := strings.TrimPrefix(eventID, "scheduled#")
	for _, def := range s.contentDefinitions {
		if def.EventID != lookup && def.Key != lookup {
			continue
		}
		title = def.Title
		if title == "" {
			title = def.EventID
		}
		description = def.Description
		if len(def.Effects) > 0 {
			effects = describeContentEffects(def.Effects)
			effectsKnown = len(effects) > 0
		}
		return title, description, effects, effectsKnown
	}
	return lookup, "", nil, false
}

func describeContentEffects(effects []engine.ContentEffect) []string {
	out := make([]string, 0, len(effects))
	for _, effect := range effects {
		switch effect.Type {
		case "silo_metric_delta":
			out = append(out, fmt.Sprintf("城市指标 %s %+.3g", effect.Metric, effect.Value))
		case "profession_metric_delta", "profession_metric_delta_all":
			out = append(out, fmt.Sprintf("部门指标 %s %+.3g", effect.Metric, effect.Value))
		case "profession_belief_absorb":
			out = append(out, fmt.Sprintf("部门确信吸收 %s", effect.Profession))
		case "silo_flag_set":
			out = append(out, fmt.Sprintf("城市标记 %s", effect.Flag))
		case "world_flag_set":
			out = append(out, fmt.Sprintf("世界标记 %s", effect.Flag))
		default:
			out = append(out, effect.Type)
		}
	}
	return out
}

// ---------- 议程策展 ----------

func (s *GameService) buildAgendaView() *model.AgendaView {
	view := &model.AgendaView{
		Year:                 s.silo.CurrentYear,
		Month:                s.silo.CurrentMonth,
		Cards:                []model.AgendaCard{},
		SuccessRateAvailable: false,
		SuccessRateNote:      "引擎不建模动作成功率，不下发百分比；界面只能显示真实门槛与已知风险。",
		EndingHorizon:        s.endingHorizon(),
	}
	if budget := s.directiveBudgetView(); budget != nil {
		view.DirectiveBudget = *budget
	}
	for _, fact := range s.playerFactDetails() {
		if !fact.Shareable {
			continue
		}
		view.ShareableFactCount++
		view.ShareableFacts = append(view.ShareableFacts, fact)
	}
	if s.engine == nil || s.engine.MechanicEngine == nil {
		return s.finalizeAgenda(view)
	}

	actions := s.availablePlayerActions()
	if len(actions) == 0 {
		return s.finalizeAgenda(view)
	}
	byID := make(map[string]model.PlayerActionMeta, len(actions))
	byType := make(map[string][]model.PlayerActionMeta)
	for _, action := range actions {
		byID[action.ID] = action
		byType[string(action.ActionType)] = append(byType[string(action.ActionType)], action)
	}

	if card := s.buildGroundCard(actions, byID, byType); card != nil {
		view.Cards = append(view.Cards, *card)
	}
	if card := s.buildPeopleCard(byID, byType); card != nil {
		view.Cards = append(view.Cards, *card)
	}
	if card := s.buildWallCard(actions, byID, byType); card != nil {
		view.Cards = append(view.Cards, *card)
	}
	if card := s.buildOfficeCard(actions); card != nil {
		view.Cards = append(view.Cards, *card)
	}
	return s.finalizeAgenda(view)
}

// resetAgendaBaseline 在新局/读档时清空 UI 变化基线，避免跨局误报。
func (s *GameService) resetAgendaBaseline() {
	s.agendaRevision = ""
	s.agendaCardRevisions = nil
	s.agendaMonthKey = ""
	s.agendaMonthBaseline = ""
}

// finalizeAgenda 计算确定性 revision，并与上一次服务端读取比较，给出权威
// 的"有没有变化"标记。只维护进程内 UI 基线，不影响任何模拟状态。
func (s *GameService) finalizeAgenda(view *model.AgendaView) *model.AgendaView {
	prev := s.agendaCardRevisions
	current := make(map[string]string, len(view.Cards))
	changed := make([]string, 0)
	for i := range view.Cards {
		revision := agendaCardRevision(view.Cards[i])
		view.Cards[i].Revision = revision
		current[view.Cards[i].ID] = revision
		if prev == nil {
			continue
		}
		if old, ok := prev[view.Cards[i].ID]; !ok || old != revision {
			view.Cards[i].Changed = true
			changed = append(changed, view.Cards[i].ID)
		}
	}
	if prev != nil {
		for id := range prev {
			if _, ok := current[id]; !ok {
				changed = append(changed, id)
			}
		}
	}
	sort.Strings(changed)
	view.ChangedCardIDs = changed
	view.ChangedSinceLastView = prev != nil && len(changed) > 0
	view.Revision = agendaViewRevision(view)
	view.MonthKey = fmt.Sprintf("%d-%d", view.Year, view.Month)
	if s.agendaMonthKey != view.MonthKey {
		s.agendaMonthKey = view.MonthKey
		s.agendaMonthBaseline = view.Revision
	}
	view.ChangedThisMonth = prev != nil && view.Revision != s.agendaMonthBaseline
	s.agendaCardRevisions = current
	s.agendaRevision = view.Revision
	return view
}

func agendaCardRevision(card model.AgendaCard) string {
	card.Revision = ""
	card.Changed = false
	payload, _ := json.Marshal(card)
	sum := sha256.Sum256(payload)
	return fmt.Sprintf("%x", sum[:8])
}

func agendaViewRevision(view *model.AgendaView) string {
	type viewFingerprint struct {
		Year           int                       `json:"year"`
		Month          int                       `json:"month"`
		Cards          []string                  `json:"cards"`
		Budget         model.DirectiveBudgetView `json:"budget"`
		ShareableCount int                       `json:"shareable_count"`
		EndingSource   string                    `json:"ending_source"`
		EndingMonths   int                       `json:"ending_months"`
	}
	fingerprint := viewFingerprint{
		Year:           view.Year,
		Month:          view.Month,
		Budget:         view.DirectiveBudget,
		ShareableCount: view.ShareableFactCount,
	}
	if view.EndingHorizon != nil {
		fingerprint.EndingSource = view.EndingHorizon.Source
		fingerprint.EndingMonths = view.EndingHorizon.MonthsToHorizon
	}
	for _, card := range view.Cards {
		fingerprint.Cards = append(fingerprint.Cards, card.ID+":"+card.Revision)
	}
	payload, _ := json.Marshal(fingerprint)
	sum := sha256.Sum256(payload)
	return fmt.Sprintf("%x", sum[:8])
}

func (s *GameService) buildGroundCard(actions []model.PlayerActionMeta, byID map[string]model.PlayerActionMeta, byType map[string][]model.PlayerActionMeta) *model.AgendaCard {
	supply := s.resourceView("Supplies")
	energy := s.resourceView("Energy")
	materials := s.resourceView("Materials")
	supplyMonths := resourceMonthsLeft(supply.Amount, supply.NetBalance)
	energyMonths := resourceMonthsLeft(energy.Amount, energy.NetBalance)

	title := "底盘暂时稳住"
	deadlineYear, deadlineMonth := 0, 0
	deadlineNote := ""
	switch {
	case supplyMonths != nil && *supplyMonths <= agendaResourceWatchMonths:
		title = fmt.Sprintf("补给按当前速度还能撑 %d 个月", *supplyMonths)
		deadlineYear, deadlineMonth = s.deadlineIn(*supplyMonths)
		deadlineNote = "按当前补给净变化外推"
	case energyMonths != nil && *energyMonths <= agendaResourceWatchMonths:
		title = fmt.Sprintf("能源按当前速度还能撑 %d 个月", *energyMonths)
		deadlineYear, deadlineMonth = s.deadlineIn(*energyMonths)
		deadlineNote = "按当前能源净变化外推"
	case s.silo.Rebellion >= agendaRebellionWarn:
		title = fmt.Sprintf("叛乱 %.0f%%，秩序在松动", s.silo.Rebellion*100)
	}

	severity := "ok"
	switch {
	case (supplyMonths != nil && *supplyMonths <= agendaSupplyCriticalMonths) ||
		(energyMonths != nil && *energyMonths <= agendaSupplyCriticalMonths):
		severity = "bad"
	case supply.NetBalance < 0 || energy.NetBalance < 0 || s.silo.Rebellion >= agendaRebellionWarn:
		severity = "warn"
	}

	card := &model.AgendaCard{
		ID:           "ground",
		Kicker:       "底盘",
		Title:        title,
		Note:         fmt.Sprintf("补给 %.0f（%+.1f/月）· 能源 %.0f（%+.1f/月）· 材料 %.0f。没有指派的维护不会自己发生。", supply.Amount, supply.NetBalance, energy.Amount, energy.NetBalance, materials.Amount),
		Severity:     severity,
		DeadlineYear: deadlineYear, DeadlineMonth: deadlineMonth,
		DeadlineNote: deadlineNote,
		Options:      []model.AgendaOption{},
	}

	if basic, ok := byID["BASIC_ENERGY_MAINTENANCE"]; ok {
		card.Options = append(card.Options, s.makeAgendaOption(basic, "先组织基础维护，稳住能源与设备", "", nil))
	}
	if resourceAction, ok := firstActionByTargetType(actions, "RESOURCE"); ok {
		worst := s.worstResource()
		card.Options = append(card.Options, s.makeAgendaOption(resourceAction, "调拨"+resourceLabel(worst), worst, nil))
	} else if gather, ok := firstActionByType(byType, string(model.ActionGatherInfo)); ok {
		if dept := s.pickDepartment([]string{"Supply", "Agricultural", "Mechanical"}, false); dept != "" {
			card.Options = append(card.Options, s.makeAgendaOption(gather, "去"+agendaDeptLabel(dept)+"查库存去向", dept, nil))
		}
	}
	if build, ok := firstActionByType(byType, string(model.ActionBuildConnection)); ok {
		if dept := s.pickDepartment([]string{"Supply", "Mechanical", "Agricultural"}, false); dept != "" {
			card.Options = append(card.Options, s.makeAgendaOption(build, "把"+agendaDeptLabel(dept)+"变成你的渠道", dept, nil))
		}
	}
	if len(card.Options) == 0 {
		return nil
	}
	card.Options = limitAgendaOptions(card.Options, 3)
	return card
}

func (s *GameService) buildPeopleCard(byID map[string]model.PlayerActionMeta, byType map[string][]model.PlayerActionMeta) *model.AgendaCard {
	strongest, shareableCount := s.strongestShareableFact()
	topAlert := s.topAlertDepartment()
	safe := s.pickDepartment(nil, false)
	suspicion := s.agent.SuspicionLevel

	title := "还没人认真盯你"
	switch {
	case shareableCount > 0:
		title = fmt.Sprintf("手里有 %d 份够格材料", shareableCount)
	case topAlert != nil && topAlert.Alertness >= agendaAlertWarn:
		title = agendaDeptLabel(topAlert.Name) + "开始留意你"
	}

	topAlertName := "无"
	topAlertValue := 0.0
	if topAlert != nil {
		topAlertName = agendaDeptLabel(topAlert.Name)
		topAlertValue = topAlert.Alertness
	}
	note := fmt.Sprintf("最高戒备 %s %.2f · 你的怀疑 %.2f · 可离手材料 %d 份", topAlertName, topAlertValue, suspicion, shareableCount)
	if strongest != nil {
		note += fmt.Sprintf("（最强「%s」确信 %.2f）", s.factTitle(strongest.FactID), strongest.Belief)
	}
	note += "。"

	severity := "ok"
	switch {
	case suspicion >= agendaSuspicionBad || (topAlert != nil && topAlert.Alertness >= agendaAlertBad):
		severity = "bad"
	case shareableCount > 0 || (topAlert != nil && topAlert.Alertness >= agendaAlertWarn):
		severity = "warn"
	}

	card := &model.AgendaCard{
		ID:       "people",
		Kicker:   "人",
		Title:    title,
		Note:     note,
		Severity: severity,
		Options:  []model.AgendaOption{},
	}
	if months, ok := s.nearestPermeationMonths(); ok {
		card.DeadlineYear, card.DeadlineMonth = s.deadlineIn(months)
		card.DeadlineNote = fmt.Sprintf("最近一条部门事实还需 %d 个月成熟（渗透）", months)
	}

	share, hasShare := firstActionByType(byType, string(model.ActionShareInfo))
	if strongest != nil && hasShare {
		if safe != "" {
			card.Options = append(card.Options, s.makeAgendaOption(share, fmt.Sprintf("把「%s」交给%s", s.factTitle(strongest.FactID), agendaDeptLabel(safe)), safe, []string{strongest.FactID}))
		}
	}
	if gather, ok := firstActionByType(byType, string(model.ActionGatherInfo)); ok {
		if topAlert != nil {
			card.Options = append(card.Options, s.makeAgendaOption(gather, "去"+agendaDeptLabel(topAlert.Name)+"把传闻问实", topAlert.Name, nil))
		} else if safe != "" {
			card.Options = append(card.Options, s.makeAgendaOption(gather, "去"+agendaDeptLabel(safe)+"找新的线索", safe, nil))
		}
	}
	if build, ok := firstActionByType(byType, string(model.ActionBuildConnection)); ok && safe != "" {
		card.Options = append(card.Options, s.makeAgendaOption(build, "先和"+agendaDeptLabel(safe)+"建立人脉", safe, nil))
	}
	if len(card.Options) == 0 {
		return nil
	}
	card.Options = limitAgendaOptions(card.Options, 3)
	return card
}

func (s *GameService) buildWallCard(actions []model.PlayerActionMeta, byID map[string]model.PlayerActionMeta, byType map[string][]model.PlayerActionMeta) *model.AgendaCard {
	neighbors := s.buildRumorViews()
	worstName := ""
	worstRank := 0
	for _, neighbor := range neighbors {
		rank := bandRank(neighbor.RebellionBand)
		if rank > worstRank {
			worstRank = rank
			worstName = neighbor.Name
		}
	}
	title := "墙外只有低档风声"
	if worstRank >= 2 && worstName != "" {
		title = fmt.Sprintf("%s的叛乱在%s", worstName, bandLabel(worstName, neighbors))
	}
	note := fmt.Sprintf("邻堡 %d 个 · 1 号曝光 %.2f · 驻地曝光 %.2f。邻堡只给档位，不给你精确值。", len(neighbors), s.silo1Exposure(), s.stationExposure())
	severity := "ok"
	if worstRank >= 3 {
		severity = "bad"
	} else if worstRank >= 2 {
		severity = "warn"
	}
	card := &model.AgendaCard{
		ID:       "wall",
		Kicker:   "墙外",
		Title:    title,
		Note:     note,
		Severity: severity,
		Options:  []model.AgendaOption{},
	}

	for _, action := range actions {
		if !strings.HasPrefix(action.ID, "ESCAPE_SPILLOVER") {
			continue
		}
		card.Options = append(card.Options, s.makeAgendaOption(action, action.Label, "", nil))
		if len(card.Options) >= 3 {
			break
		}
	}
	if len(card.Options) < 3 {
		if station, ok := byID["STATION_INTEL"]; ok {
			card.Options = append(card.Options, s.makeAgendaOption(station, "先从驻地情报网打听墙外", "", nil))
		}
	}
	if len(card.Options) < 3 {
		if gather, ok := firstActionByType(byType, string(model.ActionGatherInfo)); ok {
			if dept := s.pickDepartment([]string{"IT", "Mayor"}, false); dept != "" {
				card.Options = append(card.Options, s.makeAgendaOption(gather, "去"+agendaDeptLabel(dept)+"侧面打听墙外", dept, nil))
			}
		}
	}
	if len(card.Options) == 0 {
		return nil
	}
	return card
}

func (s *GameService) buildOfficeCard(actions []model.PlayerActionMeta) *model.AgendaCard {
	card := &model.AgendaCard{
		ID:       "office",
		Kicker:   "职务",
		Title:    agendaDeptLabel(s.agent.Profession) + "的职务窗口",
		Note:     "本月可用的职务与事件动作；代价、门槛与后果以动作自身描述为准。",
		Severity: "ok",
		Options:  []model.AgendaOption{},
	}
	for _, action := range actions {
		if action.ActionType == model.ActionProfession {
			card.Options = append(card.Options, s.makeAgendaOption(action, action.Label, "", nil))
		}
		if len(card.Options) >= 3 {
			break
		}
	}
	if len(card.Options) < 3 {
		for _, action := range actions {
			if action.ActionType != model.ActionPlayerEvent {
				continue
			}
			if strings.HasPrefix(action.ID, "ESCAPE_SPILLOVER") || action.ID == "BASIC_ENERGY_MAINTENANCE" {
				continue
			}
			card.Options = append(card.Options, s.makeAgendaOption(action, action.Label, "", nil))
			if len(card.Options) >= 3 {
				break
			}
		}
	}
	if len(card.Options) == 0 {
		return nil
	}

	// 到期压力：优先报重置执行令倒计时（真实状态），否则报最早的玩家排期后果。
	if progress := s.informationProgress(); progress != nil && progress.ResetExecutionPending {
		card.DeadlineYear, card.DeadlineMonth = s.deadlineIn(progress.ResetExecutionMonthsLeft)
		card.DeadlineNote = fmt.Sprintf("重置执行令倒计时：约 %d 个月后执行", progress.ResetExecutionMonthsLeft)
	} else if item, ok := s.earliestPlayerScheduledConsequence(); ok {
		card.DeadlineYear, card.DeadlineMonth = item.DueYear, item.DueMonth
		card.DeadlineNote = "最早一条排期后果的到期月"
	}
	return card
}

func (s *GameService) earliestPlayerScheduledConsequence() (model.PendingConsequence, bool) {
	snapshot := s.buildPendingConsequences(model.PendingConsequenceFilter{})
	var best model.PendingConsequence
	found := false
	for _, item := range snapshot.Items {
		if item.Status != "scheduled" || item.SourceAction == "" {
			continue
		}
		if !found || item.DueYear < best.DueYear || (item.DueYear == best.DueYear && item.DueMonth < best.DueMonth) {
			best = item
			found = true
		}
	}
	return best, found
}

// makeAgendaOption 只把真实字段整理成选项；成功率为 nil（引擎不建模）。
func (s *GameService) makeAgendaOption(action model.PlayerActionMeta, label, presetTarget string, presetFragments []string) model.AgendaOption {
	if strings.TrimSpace(label) == "" {
		label = action.Label
	}
	option := model.AgendaOption{
		ActionID:        action.ID,
		ActionType:      string(action.ActionType),
		Label:           label,
		PresetTarget:    presetTarget,
		PresetFragments: presetFragments,
		ExpectedEffect:  fmt.Sprintf("消耗 %d 行动点，耗时 %d 月", action.APCost, action.DurationMonths),
		Enabled:         action.Enabled,
		DisabledReason:  action.DisabledReason,
		APCost:          action.APCost,
		DurationMonths:  action.DurationMonths,
		SuccessRate:     nil,
	}
	if presetTarget != "" {
		if profession := s.findProfession(presetTarget); profession != nil {
			alert := profession.Alertness
			switch action.ActionType {
			case model.ActionShareInfo:
				if alert >= agendaAlertBad {
					option.KnownRisk = fmt.Sprintf("目标戒备 %.2f：交接成本翻倍", alert)
				}
			case model.ActionGatherInfo:
				option.ExpectedEffect += fmt.Sprintf("；目标 %s 当前戒备 %.2f", agendaDeptLabel(presetTarget), alert)
				option.KnownRisk = fmt.Sprintf("目标戒备 %.2f：探查失败会继续抬高戒备", alert)
			case model.ActionBuildConnection:
				option.ExpectedEffect += fmt.Sprintf("；目标 %s 当前戒备 %.2f", agendaDeptLabel(presetTarget), alert)
			}
		}
	}
	if len(presetFragments) > 0 && action.ActionType == model.ActionShareInfo {
		if belief := playerBelief(s.agent, presetFragments[0]); belief != nil {
			option.ExpectedEffect += fmt.Sprintf("；把「%s」（确信 %.2f）交给%s，接收方按确信吸收", s.factTitle(belief.FactID), belief.B, agendaDeptLabel(presetTarget))
		}
	}
	return option
}

func limitAgendaOptions(options []model.AgendaOption, limit int) []model.AgendaOption {
	if len(options) <= limit {
		return options
	}
	return options[:limit]
}

// ---------- 只读读数辅助 ----------

func (s *GameService) resourceView(resourceType string) model.Resource {
	for _, resource := range s.silo.Resources {
		if resource.Type == resourceType {
			return resource
		}
	}
	return model.Resource{Type: resourceType}
}

func (s *GameService) worstResource() string {
	types := []string{"Supplies", "Energy", "Materials"}
	worst := types[0]
	worstAmount := 0.0
	for i, resourceType := range types {
		amount := s.resourceView(resourceType).Amount
		if i == 0 || amount < worstAmount {
			worst = resourceType
			worstAmount = amount
		}
	}
	return worst
}

func resourceLabel(resourceType string) string {
	switch resourceType {
	case "Supplies":
		return "补给"
	case "Energy":
		return "能源"
	case "Materials":
		return "材料"
	default:
		return resourceType
	}
}

// resourceMonthsLeft 只在净变化为负时给出可撑月数；否则 nil。
func resourceMonthsLeft(amount, net float64) *int {
	if net >= 0 {
		return nil
	}
	months := int(amount / -net)
	if months < 0 {
		months = 0
	}
	return &months
}

func (s *GameService) deadlineIn(months int) (int, int) {
	if months < 0 {
		months = 0
	}
	due := engine.AdvanceTime(engine.GameTime{Year: s.silo.CurrentYear, Month: s.silo.CurrentMonth}, months)
	return due.Year, due.Month
}

func (s *GameService) findProfession(name string) *model.Profession {
	for i := range s.silo.Professions {
		if s.silo.Professions[i].Name == name {
			return &s.silo.Professions[i]
		}
	}
	return nil
}

// pickDepartment 返回按戒备升序的候选部门名；names 为空时看全部部门。
// 只读，确定性：戒备相同按名字升序。
func (s *GameService) pickDepartment(names []string, highest bool) string {
	candidates := make([]model.Profession, 0, len(s.silo.Professions))
	if len(names) == 0 {
		candidates = append(candidates, s.silo.Professions...)
	} else {
		for _, name := range names {
			if profession := s.findProfession(name); profession != nil {
				candidates = append(candidates, *profession)
			}
		}
	}
	if len(candidates) == 0 {
		return ""
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].Alertness != candidates[j].Alertness {
			if highest {
				return candidates[i].Alertness > candidates[j].Alertness
			}
			return candidates[i].Alertness < candidates[j].Alertness
		}
		return candidates[i].Name < candidates[j].Name
	})
	return candidates[0].Name
}

func (s *GameService) topAlertDepartment() *model.Profession {
	name := s.pickDepartment(nil, true)
	if name == "" {
		return nil
	}
	return s.findProfession(name)
}

// strongestShareableFact 与 InformationProgress.player_facts 同源：
// 直接读 playerFactDetails，避免议程与座位各算一套口径。
func (s *GameService) strongestShareableFact() (*model.PlayerFactDetail, int) {
	facts := s.playerFactDetails()
	count := 0
	var strongest *model.PlayerFactDetail
	for i := range facts {
		if !facts[i].Shareable {
			continue
		}
		count++
		if strongest == nil {
			strongest = &facts[i]
		}
	}
	return strongest, count
}

func playerBelief(agent *model.Agent, factID string) *model.FactBelief {
	if agent == nil {
		return nil
	}
	for i := range agent.Beliefs {
		if agent.Beliefs[i].FactID == factID {
			return &agent.Beliefs[i]
		}
	}
	return nil
}

func (s *GameService) factTitle(factID string) string {
	return factDisplayTitle(factID)
}

// factDisplayTitle 剥掉 leak:/faction: 内部前缀后再取标题；内容库未加载时
// 回退到可读的基础 ID，保证界面不会看到内部键名。
func factDisplayTitle(factID string) string {
	if title := engine.FragmentTitle(factID); title != "" && title != factID {
		return title
	}
	base := strings.TrimPrefix(factID, engine.LeakFactPrefix)
	base = strings.TrimPrefix(base, engine.FactionFactPrefix)
	if base == "" {
		base = factID
	}
	if title := engine.FragmentTitle(base); title != "" && title != base {
		return title
	}
	return base
}

// playerFactDetails 是玩家自己持有的材料账本，按 B 降序、FactID 升序。
// Shareable 与 Share Info 的 B≥QualRumor 资格严格同源。
func (s *GameService) playerFactDetails() []model.PlayerFactDetail {
	if s.agent == nil {
		return nil
	}
	floor := engine.DefaultInformationConfig().QualRumor
	facts := make([]model.PlayerFactDetail, 0, len(s.agent.Beliefs))
	for i := range s.agent.Beliefs {
		belief := &s.agent.Beliefs[i]
		if belief.B <= 0 {
			continue
		}
		facts = append(facts, model.PlayerFactDetail{
			FactID:       belief.FactID,
			DisplayTitle: factDisplayTitle(belief.FactID),
			Belief:       belief.B,
			Shareable:    belief.B >= floor,
		})
	}
	sort.SliceStable(facts, func(i, j int) bool {
		if facts[i].Belief != facts[j].Belief {
			return facts[i].Belief > facts[j].Belief
		}
		return facts[i].FactID < facts[j].FactID
	})
	return facts
}

func (s *GameService) nearestPermeationMonths() (int, bool) {
	if s.silo == nil {
		return 0, false
	}
	cfg := engine.DefaultInformationConfig()
	best := 0
	found := false
	for i := range s.silo.Professions {
		for _, belief := range s.silo.Professions[i].Beliefs {
			if belief.Matured || belief.B < cfg.QualRumor {
				continue
			}
			if engine.IsLeakFact(belief.FactID) || engine.IsFactionFact(belief.FactID) {
				continue
			}
			left := engine.PermeationMonthsLeft(belief, cfg)
			if !found || left < best {
				best = left
				found = true
			}
		}
	}
	return best, found
}

func (s *GameService) silo1Exposure() float64 {
	if s.world == nil {
		return 0
	}
	return s.world.Silo1.Exposure
}

func (s *GameService) stationExposure() float64 {
	if s.world == nil {
		return 0
	}
	return s.world.StationOps.Exposure
}

func firstActionByType(byType map[string][]model.PlayerActionMeta, actionType string) (model.PlayerActionMeta, bool) {
	actions := byType[actionType]
	if len(actions) == 0 {
		return model.PlayerActionMeta{}, false
	}
	return actions[0], true
}

func firstActionByTargetType(actions []model.PlayerActionMeta, targetType string) (model.PlayerActionMeta, bool) {
	for _, action := range actions {
		if action.TargetType == targetType {
			return action, true
		}
	}
	return model.PlayerActionMeta{}, false
}

// endingHorizon 只按真实状态里已知的收束约束计算最早可预告时点；没有就
// 明确返回 source=none / months=-1。不读取也不写死任何日历锚点 (如 Y130)。
func (s *GameService) endingHorizon() *model.EndingHorizon {
	if s.silo == nil {
		return nil
	}
	if s.silo.VictoryStatus != nil {
		return &model.EndingHorizon{
			Year:            s.silo.CurrentYear,
			Month:           s.silo.CurrentMonth,
			MonthsToHorizon: 0,
			Source:          "resolved",
			Label:           "结局已结算",
			Confidence:      "hard",
		}
	}

	type horizonCandidate struct {
		months    int
		source    string
		label     string
		estimated bool
	}
	var best *horizonCandidate
	var overdue *horizonCandidate
	consider := func(months int, source, label, overdueLabel string, estimated bool) {
		if months <= 0 {
			// 阈值已越过但引擎没有结算：不是"还有 0 个月"，不能再当倒计时。
			if overdue == nil {
				overdue = &horizonCandidate{
					months:    -1,
					source:    source,
					label:     overdueLabel,
					estimated: estimated,
				}
			}
			return
		}
		if best == nil || months < best.months {
			best = &horizonCandidate{months: months, source: source, label: label, estimated: estimated}
		}
	}

	if progress := s.informationProgress(); progress != nil && progress.ResetExecutionPending {
		months := progress.ResetExecutionMonthsLeft
		consider(months, "reset_execution",
			fmt.Sprintf("重置执行令约 %d 个月后执行", months),
			"重置执行令已到执行月，已越过阈值；等待月度结算",
			false)
	}
	for _, resource := range []struct {
		name string
		view model.Resource
	}{
		{"补给", s.resourceView("Supplies")},
		{"能源", s.resourceView("Energy")},
	} {
		if months := resourceMonthsLeft(resource.view.Amount, resource.view.NetBalance); months != nil {
			consider(*months, "resource_depletion",
				fmt.Sprintf("按当前净变化，%s约 %d 个月后见底", resource.name, *months),
				fmt.Sprintf("%s已见底，已越过阈值；引擎不承诺收束倒计时", resource.name),
				true)
		}
	}
	if months, ok := s.nearestPermeationMonths(); ok {
		consider(months, "permeation_maturity",
			fmt.Sprintf("最近一条部门事实约 %d 个月后成熟（共证资格）", months),
			"部门事实已到成熟门槛，已越过阈值；等待引擎结算",
			true)
	}
	if best != nil {
		year, month := s.deadlineIn(best.months)
		return &model.EndingHorizon{
			Year:            year,
			Month:           month,
			MonthsToHorizon: best.months,
			Source:          best.source,
			Label:           best.label,
			Estimated:       best.estimated,
			Confidence:      horizonConfidence(best.source),
		}
	}
	if overdue != nil {
		return &model.EndingHorizon{
			MonthsToHorizon: -1,
			Source:          overdue.source,
			Label:           overdue.label,
			Estimated:       overdue.estimated,
			Confidence:      horizonConfidence(overdue.source),
			Overdue:         true,
		}
	}
	return &model.EndingHorizon{
		MonthsToHorizon: -1,
		Source:          "none",
		Label:           "引擎没有固定的结局月份；满足收束条件后的下一个月度评估即结算。",
		Confidence:      "none",
	}
}

func horizonConfidence(source string) string {
	switch source {
	case "resolved", "reset_execution":
		return "hard"
	case "none":
		return "none"
	default:
		return "estimated"
	}
}

func bandRank(band string) int {
	switch band {
	case "high":
		return 3
	case "mid", "medium":
		return 2
	case "low":
		return 1
	default:
		return 0
	}
}

func bandLabel(name string, neighbors []model.RumorView) string {
	for _, neighbor := range neighbors {
		if neighbor.Name != name {
			continue
		}
		switch neighbor.RebellionBand {
		case "high":
			return "高"
		case "mid", "medium":
			return "中"
		case "low":
			return "低"
		}
	}
	return "未知"
}
