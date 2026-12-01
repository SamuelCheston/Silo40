package service

// midgame_event_ledger_test.go —— G2 观测账：中期 12 事件 × 反制四档联跑。
//
// 只做观测，不改机制、不改数值、不动既有断言：
//   - 固定种子、真实建档、真实动作与月度结算，逐月记录。
//   - 覆盖信息线（两种投放节奏）/ 约章线（锁定前后）/ 叛乱线 / 身份线，
//     身份线只用于让 T3-1b 有真实触发源，不参与中期 12 事件的入口判定。
//   - 读的是引擎既有账本（contentStates、Countermeasure、PublicEvidence 等），
//     不写任何状态，不消耗额外 RNG。
//
// 默认不跑（避免拖长 go test 门槛），需显式开启：
//
//	SILO40_MIDGAME_LEDGER=1 go test ./internal/service -run '^TestMidgameEventLedger$' -v
//
// 可选把渲染好的 Markdown 账写到指定路径（用于 docs/research 观测账）：
//
//	SILO40_MIDGAME_LEDGER_OUT=/tmp/midgame-ledger.md ...
//
// 口径：
//   - “月”均指开局后的月序号（Y122M1 = 第 1 月）；中期窗口取 25–85。
//   - 事件点火以 contentStates 的 TriggerCount 增量为准；动作若带 duration，
//     事件可能落在动作结算后的月份，故月份为“观测到增量的边界月”。
//   - 反制四档读 silo.Countermeasure：T1-3 关系冷却、T2-4 保障侵蚀、
//     T3-1b 身份灰置、T3-2 联系人监视。T2-2/T2-3 不在本次四档口径内。

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"silo40/internal/engine"
	"silo40/internal/model"
)

const (
	midgameLedgerEnv    = "SILO40_MIDGAME_LEDGER"
	midgameLedgerOutEnv = "SILO40_MIDGAME_LEDGER_OUT"
	midgameWindowStart  = 25
	midgameWindowEnd    = 85
	midgameMaxMonths    = 90
	// midgameMonthlyAPBudget：观测账的月动作预算，避免开发期 AP=10000 把
	// 同一策略放大成每月数千次动作；60 ≈ 旧版开局 50 + 一个月恢复量。
	midgameMonthlyAPBudget = 60.0
)

var midgameEventIDs = []string{
	"archive_access_trail",
	"clause_copies_circulate",
	"fact_cited_absent",
	"first_receiver_verifies",
	"info_fact_fading",
	"judicial_crosscheck",
	"line_routine_checksum",
	"procedural_wall",
	"retelling_distortion",
	"verification_receipt",
	"charter_supporter_accused",
	"evidence_custody_delay",
}

// countermeasureCouplingEventIDs 是 20 分册 §4.5 第一批耦合事件。与 12 个
// 中期事件分开记账：前者是被反制状态改写/新增的"回手"节点，后者是原内容盘。
var countermeasureCouplingEventIDs = []string{
	// 第一批 (20 §4.5)：反制窗口直接改写/新增的中期节点。
	"intermediary_turns_away",
	"requisition_held_at_desk",
	"roster_checked_again",
	"shift_ledger_discrepancy",
	"share_meets_closed_door",
	"receiver_backs_off",
	"copies_stall_at_one_floor",
	"receipt_comes_unsigned",
	"desk_temporarily_handed_over",
	"home_checked_while_out",
	"terms_thin_out",
	"volunteers_stop_asking",
	// 第二批 (20 §4.5)：中期事件之后的后续链，按反制状态点火。
	"citation_goes_unattributed",
	"distortion_goes_unchecked",
	"crosscheck_under_inquiry",
	"checksum_goes_silent",
	"accusation_reaches_the_table",
	"wall_gets_a_second_review",
	"custody_window_closes",
	"review_lingers",
}

// countermeasureNeglectEventIDs 是 20 分册 §4.7 的“看见但不管”代价事件：
// 后续链点火 3 个月后，若对应回应动作仍未完成则点火。
var countermeasureNeglectEventIDs = []string{
	"citation_goes_unanswered",
	"distortion_sets_in",
	"crosscheck_goes_void",
	"checksum_silence_holds",
	"accusation_widens",
	"wall_locks_from_inside",
	"custody_trail_goes_cold",
	"review_becomes_standard",
}

type midgameLedgerSeed struct {
	strategy string
	seed     int64
}

type midgameSample struct {
	Month     int
	Rebellion float64
	W         float64
	Suspicion float64

	PublicEvidence   int
	VerifiedEvidence int
	PactLocked       bool

	ShareCount         int
	PublicFactCount    int
	ReplicationCount   int
	DraftStepCount     int
	DraftConvenedCount int
	ArchiveReviewCount int
	IdentityTraceCount int
	OrderBreachCount   int
	CharterAcceptCount int

	HasBelief045        bool
	HasMaturedNearFloor bool // matured 且 0<B<0.35：接近分享地板，info_fact_fading 的可读信号
	JudicialBothMatured bool

	// 淡忘轨迹诊断：成熟事实数、成熟事实里的最低正 B 及其来源。
	MaturedFacts  int
	MaturedMinB   float64
	MaturedMinRef string
}

type midgameCMEvent struct {
	Month int
	Dept  string
}

type midgameLedgerRun struct {
	Strategy   string
	Seed       int64
	Profession string
	svc        *GameService

	StartAbs int
	EndAbs   int
	MaxMonth int
	Ended    string

	Fires map[string][]int // 事件 id → 每次点火的月序号

	CouplingFires map[string][]int // 反制耦合事件 id → 每次点火的月序号

	// 后续链的玩家可见反馈：链 id → 该局首次看到对应动作卡的月序号。
	// 只有 8 条第二批后续链有玩家回应动作；第一批耦合节点没有动作卡。
	ChainVisible map[string][]int
	ChainEnabled map[string][]int

	// 未回应代价：事件 id → 点火月序号。
	NeglectFires map[string][]int

	Samples map[int]*midgameSample

	// 反制四档
	T13  []midgameCMEvent
	T24  []int
	T31b []string
	T32  []midgameCMEvent

	WatchActiveMonths   map[int]bool
	CoolingActiveMonths map[int]bool

	// 动作观测
	Actions             map[string]int
	ShareAttempts       int
	ShareOK             int
	ShareBlockedContact int
	ShareBlockedAP      int
	ShareCosts          map[float64]int
	BuildAttempts       int
	BuildOK             int
	OtherFailures       []string

	// 最后一次观测到的账本基线
	lastEventCount    map[string]int
	lastCouplingCount map[string]int
	lastNeglectCount  map[string]int
	lastRel           map[string]int
	lastWatch         map[string]int
	lastEroded        bool
	lastIDQuery       bool
	lastArchive       bool
}

func (r *midgameLedgerRun) monthOrdinal() int {
	return r.svc.silo.CurrentYear*12 + r.svc.silo.CurrentMonth - r.StartAbs + 1
}

type midgameRecorder struct {
	*midgameLedgerRun
	t *testing.T
}

func newMidgameRecorder(t *testing.T, strategy string, seed int64, profession string) *midgameRecorder {
	t.Helper()
	svc := newGatedService(t, filepath.Join(t.TempDir(), fmt.Sprintf("midgame-%s-%d.db", strategy, seed)))
	req := threeSiloRequest(seed)
	req.Profession = profession
	if _, err := svc.CreateGame(req); err != nil {
		t.Fatalf("create game (%s/%d): %v", strategy, seed, err)
	}
	run := &midgameLedgerRun{
		Strategy:            strategy,
		Seed:                seed,
		Profession:          profession,
		svc:                 svc,
		StartAbs:            svc.silo.CurrentYear*12 + svc.silo.CurrentMonth,
		Fires:               map[string][]int{},
		CouplingFires:       map[string][]int{},
		ChainVisible:        map[string][]int{},
		ChainEnabled:        map[string][]int{},
		NeglectFires:        map[string][]int{},
		lastNeglectCount:    map[string]int{},
		Samples:             map[int]*midgameSample{},
		WatchActiveMonths:   map[int]bool{},
		CoolingActiveMonths: map[int]bool{},
		Actions:             map[string]int{},
		ShareCosts:          map[float64]int{},
		lastEventCount:      map[string]int{},
		lastCouplingCount:   map[string]int{},
		lastRel:             map[string]int{},
		lastWatch:           map[string]int{},
	}
	return &midgameRecorder{midgameLedgerRun: run, t: t}
}

func midgameNormalizeGroup(group string) string {
	switch strings.ToLower(strings.TrimSpace(group)) {
	case "player_actions", "player_action":
		return "player_action"
	case "histories", "history":
		return "history"
	case "special":
		return "special"
	case "crisis":
		return "crisis"
	default:
		return strings.ToLower(strings.TrimSpace(group))
	}
}

// triggerCount 读既有内容账本中某一类/某一 id 的累计点火次数。类别按引擎
// normalizeContentCategory 同口径归一，避免 player_actions / player_action
// 两种目录写法影响观测。
func (r *midgameRecorder) triggerCount(category, id string) int {
	total := 0
	for key, st := range r.svc.contentStates[r.svc.silo.ID] {
		parts := strings.SplitN(key, ":", 2)
		if len(parts) != 2 || !st.Triggered {
			continue
		}
		if midgameNormalizeGroup(parts[0]) != category || parts[1] != id {
			continue
		}
		total += st.TriggerCount
	}
	return total
}

func (r *midgameRecorder) takeSample(month int) *midgameSample {
	s := r.svc.silo
	snap := &midgameSample{
		Month:              month,
		Rebellion:          s.Rebellion,
		W:                  s.Authority.W,
		Suspicion:          r.svc.agent.SuspicionLevel,
		PublicEvidence:     len(s.PublicEvidence),
		VerifiedEvidence:   len(s.VerifiedEvidence),
		PactLocked:         s.Authority.Judicial.PactLocked,
		ShareCount:         r.triggerCount("player_action", "action_share_info"),
		PublicFactCount:    r.triggerCount("special", "public_fact_cross_dept"),
		ReplicationCount:   r.triggerCount("special", "replication_progress"),
		DraftStepCount:     r.triggerCount("special", "charter_draft_step"),
		DraftConvenedCount: r.triggerCount("special", "charter_draft_convened"),
		ArchiveReviewCount: r.triggerCount("special", "archive_review_opened"),
		IdentityTraceCount: r.triggerCount("special", "identity_trace_accumulates"),
		OrderBreachCount:   r.triggerCount("special", "order_chain_breach"),
		CharterAcceptCount: r.triggerCount("player_action", "charter_contact_accept"),
	}
	j1, j2 := false, false
	for i := range s.Professions {
		prof := &s.Professions[i]
		for j := range prof.Beliefs {
			b := &prof.Beliefs[j]
			if b.B >= 0.45 {
				snap.HasBelief045 = true
			}
			if b.Matured && b.B > 0 && b.B < 0.35 {
				snap.HasMaturedNearFloor = true
			}
			if b.Matured {
				snap.MaturedFacts++
				if b.B > 0 && (snap.MaturedMinRef == "" || b.B < snap.MaturedMinB) {
					snap.MaturedMinB = b.B
					snap.MaturedMinRef = prof.Name + "/" + b.FactID
				}
			}
			if prof.Name == "Judicial" && b.Matured {
				if b.FactID == "Judicial_1" {
					j1 = true
				}
				if b.FactID == "Judicial_2" {
					j2 = true
				}
			}
		}
	}
	snap.JudicialBothMatured = j1 && j2
	return snap
}

// observe 在每个动作/月度边界采样：记录 12 事件增量、反制账本跳变、当月
// 样本与反制活跃月。
func (r *midgameRecorder) observe() {
	month := r.monthOrdinal()
	snap := r.takeSample(month)
	r.Samples[month] = snap

	for _, id := range midgameEventIDs {
		c := r.triggerCount("special", id)
		prev := r.lastEventCount[id]
		for k := 0; k < c-prev; k++ {
			r.Fires[id] = append(r.Fires[id], month)
		}
		r.lastEventCount[id] = c
	}

	firedThisObserve := map[string]bool{}
	for _, id := range countermeasureCouplingEventIDs {
		c := r.triggerCount("special", id)
		prev := r.lastCouplingCount[id]
		for k := 0; k < c-prev; k++ {
			r.CouplingFires[id] = append(r.CouplingFires[id], month)
			firedThisObserve[id] = true
		}
		r.lastCouplingCount[id] = c
	}

	for _, id := range countermeasureNeglectEventIDs {
		c := r.triggerCount("special", id)
		prev := r.lastNeglectCount[id]
		for k := 0; k < c-prev; k++ {
			r.NeglectFires[id] = append(r.NeglectFires[id], month)
		}
		r.lastNeglectCount[id] = c
	}
	// 后续链点火当刻记录玩家侧是否出现可选动作卡：这是“玩家看得见”的直接
	// 证据，区别于只有内容账本计数增加。每条链每局只记首次可见月。
	for _, pair := range countermeasureChainActionPairs {
		if !firedThisObserve[pair.Chain] || len(r.ChainVisible[pair.Chain]) > 0 {
			continue
		}
		meta := r.meta(pair.Action)
		if meta == nil {
			continue
		}
		r.ChainVisible[pair.Chain] = append(r.ChainVisible[pair.Chain], month)
		if meta.Enabled {
			r.ChainEnabled[pair.Chain] = append(r.ChainEnabled[pair.Chain], month)
		}
	}

	cm := r.svc.silo.Countermeasure
	for dept, left := range cm.RelationCooldown {
		if left > r.lastRel[dept] {
			r.T13 = append(r.T13, midgameCMEvent{Month: month, Dept: dept})
		}
	}
	r.lastRel = copyIntMap(cm.RelationCooldown)

	for dept, left := range cm.ContactWatch {
		if _, seen := r.lastWatch[dept]; !seen && left > 0 {
			r.T32 = append(r.T32, midgameCMEvent{Month: month, Dept: dept})
		}
	}
	r.lastWatch = copyIntMap(cm.ContactWatch)

	if cm.GuaranteeEroded && !r.lastEroded {
		r.T24 = append(r.T24, month)
	}
	r.lastEroded = cm.GuaranteeEroded
	if cm.IdentityQueryBound && !r.lastIDQuery {
		r.T31b = append(r.T31b, fmt.Sprintf("地点灰置@%d", month))
	}
	r.lastIDQuery = cm.IdentityQueryBound
	if cm.ArchiveReviewBound && !r.lastArchive {
		r.T31b = append(r.T31b, fmt.Sprintf("职务灰置@%d", month))
	}
	r.lastArchive = cm.ArchiveReviewBound

	for _, left := range cm.RelationCooldown {
		if left > 0 {
			r.CoolingActiveMonths[month] = true
			break
		}
	}
	for _, left := range cm.ContactWatch {
		if left > 0 {
			r.WatchActiveMonths[month] = true
			break
		}
	}
}

func copyIntMap(src map[string]int) map[string]int {
	dst := make(map[string]int, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func (r *midgameRecorder) noteFailure(kind, msg string) {
	switch {
	case strings.Contains(msg, "没有回应你的接触"):
		r.ShareBlockedContact++
	case strings.Contains(msg, "Action Points") || strings.Contains(msg, "AP"):
		r.ShareBlockedAP++
	default:
		r.OtherFailures = append(r.OtherFailures,
			fmt.Sprintf("%d月 %s: %s", r.monthOrdinal(), kind, msg))
	}
}

func (r *midgameRecorder) exec(action model.AgentAction, kind string) bool {
	r.observe()
	outcome, err := r.svc.ExecuteAction(action)
	if err != nil {
		r.noteFailure(kind, err.Error())
		r.observe()
		return false
	}
	if outcome == nil || !outcome.Result.Executed {
		msg := ""
		if outcome != nil {
			msg = outcome.Result.Message
		}
		r.noteFailure(kind+"(拒绝)", msg)
		r.observe()
		return false
	}
	r.Actions[kind]++
	if kind == "share" {
		r.ShareOK++
	}
	if kind == "build" {
		r.BuildOK++
	}
	r.observe()
	return true
}

func (r *midgameRecorder) passMonth() {
	r.observe()
	_, _ = r.svc.PassTime(1)
	r.observe()
}

func (r *midgameRecorder) canResolve(action model.AgentAction) (float64, bool) {
	if err := r.svc.resolveActionCost(&action); err != nil {
		return 0, false
	}
	return action.Cost, r.svc.agent.ActionPoints >= action.Cost
}

func (r *midgameRecorder) meta(id string) *model.PlayerActionMeta {
	return actionByID(r.svc.availablePlayerActions(), id)
}

func (r *midgameRecorder) cardReady(id string) bool {
	m := r.meta(id)
	return m != nil && m.Enabled
}

func (r *midgameRecorder) bestBelief(min float64) (string, bool) {
	best := ""
	bestB := min - 1e-9
	for i := range r.svc.agent.Beliefs {
		b := &r.svc.agent.Beliefs[i]
		if b.B >= min && b.B > bestB {
			best, bestB = b.FactID, b.B
		}
	}
	return best, best != ""
}

// bestUnmaturedBelief 选取目标部门尚未成熟的最强事实；全部成熟时返回 false，
// 让策略停止重复灌输，旧事实才有机会按月度淡忘自然跌破分享地板。
func (r *midgameRecorder) bestUnmaturedBelief(target string, min float64) (string, bool) {
	matured := map[string]bool{}
	for i := range r.svc.silo.Professions {
		if r.svc.silo.Professions[i].Name != target {
			continue
		}
		for _, b := range r.svc.silo.Professions[i].Beliefs {
			if b.Matured {
				matured[b.FactID] = true
			}
		}
	}
	best := ""
	bestB := min - 1e-9
	for i := range r.svc.agent.Beliefs {
		b := &r.svc.agent.Beliefs[i]
		if b.B < min || b.B <= bestB || matured[b.FactID] {
			continue
		}
		best, bestB = b.FactID, b.B
	}
	return best, best != ""
}

func (r *midgameRecorder) pickTarget(preferred []string) (string, bool) {
	for _, name := range preferred {
		for i := range r.svc.silo.Professions {
			if r.svc.silo.Professions[i].Name != name {
				continue
			}
			if !engine.ContactUnderWatch(r.svc.silo, name) {
				return name, true
			}
		}
	}
	for i := range r.svc.silo.Professions {
		name := r.svc.silo.Professions[i].Name
		if engine.ContactUnderWatch(r.svc.silo, name) {
			continue
		}
		return name, true
	}
	return "", false
}

func (r *midgameRecorder) tryShare(target string, minB float64) bool {
	// 只分享目标部门尚未成熟的事实：反复把同一条已成熟的旧事实塞回去，
	// 等于人为阻止淡忘，会让 info_fact_fading 在真实策略里永远不出现。
	fact, ok := r.bestUnmaturedBelief(target, minB)
	if !ok || target == "" {
		return false
	}
	action := model.AgentAction{Type: model.ActionShareInfo, TargetDept: target, FragmentIds: []string{fact}}
	if err := r.svc.resolveActionCost(&action); err != nil {
		r.ShareAttempts++
		if strings.Contains(err.Error(), "没有回应你的接触") {
			r.ShareBlockedContact++
		}
		return false
	}
	r.ShareCosts[action.Cost]++
	if r.svc.agent.ActionPoints < action.Cost {
		r.ShareBlockedAP++
		r.ShareAttempts++
		return false
	}
	r.ShareAttempts++
	return r.exec(action, "share")
}

func (r *midgameRecorder) tryBuild(target string) bool {
	if target == "" {
		return false
	}
	action := model.AgentAction{Type: model.ActionBuildConnection, TargetDept: target}
	_, afford := r.canResolve(action)
	if !afford {
		r.BuildAttempts++
		return false
	}
	r.BuildAttempts++
	return r.exec(action, "build")
}

// milestoneReserve 在“只差一笔核验/发布”时阻止把 AP 花在便宜动作上，避免
// 策略自己把关键里程碑饿死。这是观测策略的限制，不是机制。
func (r *midgameRecorder) milestoneReserve(verifyCap, publishCap int) float64 {
	publishPending := false
	verifyPending := false
	published := map[string]bool{}
	for _, rec := range r.svc.silo.PublicEvidence {
		published[rec.FactID] = true
	}
	verified := map[string]bool{}
	for _, f := range r.svc.silo.VerifiedEvidence {
		verified[f] = true
	}
	for i := range r.svc.agent.Beliefs {
		b := &r.svc.agent.Beliefs[i]
		if b.FactID != "Judicial_1" && b.FactID != "Judicial_2" {
			continue
		}
		if b.B >= 0.90 && verified[b.FactID] && !published[b.FactID] && len(published) < publishCap {
			publishPending = true
		}
		if b.B >= 0.85 && !verified[b.FactID] && len(verified) < verifyCap {
			verifyPending = true
		}
	}
	if publishPending && r.svc.agent.ActionPoints < 20 {
		return 20
	}
	if verifyPending && r.svc.agent.ActionPoints < 15 {
		return 15
	}
	return 0
}

func (r *midgameRecorder) coreBest() float64 {
	best := 0.0
	for i := range r.svc.agent.Beliefs {
		b := &r.svc.agent.Beliefs[i]
		if b.FactID == "Judicial_1" || b.FactID == "Judicial_2" {
			if b.B > best {
				best = b.B
			}
		}
	}
	return best
}

func (r *midgameRecorder) coreVerifiedCount() int {
	n := 0
	for _, f := range r.svc.silo.VerifiedEvidence {
		if f == "Judicial_1" || f == "Judicial_2" {
			n++
		}
	}
	return n
}

func (r *midgameRecorder) publishedCount() int {
	n := 0
	for _, rec := range r.svc.silo.PublicEvidence {
		if rec.FactID == "Judicial_1" || rec.FactID == "Judicial_2" {
			n++
		}
	}
	return n
}

// shareChainStep 是信息/约章两线共用的“先里程碑、再流通”的最小循环。
// 返回 true 表示本月已执行一个动作。
func (r *midgameRecorder) shareChainStep(publishCap int) bool {
	ap := r.svc.agent.ActionPoints

	// 1) 发布（已核验且 B≥0.90）。
	if r.cardReady("publish_evidence") && r.publishedCount() < publishCap && ap >= 20 {
		if r.exec(model.AgentAction{Type: model.ActionPlayerEvent, ActionID: "publish_evidence"}, "publish") {
			return true
		}
	}
	// 2) 核验（B≥0.85）。
	if r.cardReady("verify_evidence") && ap >= 15 && r.coreVerifiedCount() < 2 {
		if r.exec(model.AgentAction{Type: model.ActionPlayerEvent, ActionID: "verify_evidence"}, "verify") {
			return true
		}
	}
	// 3) 定向调查（核心链 B≥0.60，用现有动作把较弱链抬到可核验的地板）。
	if r.cardReady("investigate_dispatch") && ap >= 15 && r.coreBest() < 0.90 &&
		r.coreBest() >= 0.60 && r.Actions["investigate"] < 2 &&
		r.milestoneReserve(2, publishCap) == 0 {
		if r.exec(model.AgentAction{Type: model.ActionPlayerEvent, ActionID: "investigate_dispatch"}, "investigate") {
			return true
		}
	}
	// 4) 保留额：只差核验/发布时不再花钱。
	if r.milestoneReserve(2, publishCap) > 0 {
		return false
	}
	// 5) 流通：优先 IT/Judicial（既是证据源也是泄漏观察者），其次 Mayor。
	// 分享付不起时整月存蓄，不再把零散 AP 花在探查/建联上——否则在反制
	// 把分享成本抬到 6 之后，策略会永远差 1–2 AP 付不起分享，人为削弱
	// 观测到的流通量，污染“反制是否压住事件”的判断。
	if _, ok := r.bestBelief(0.30); ok {
		if r.Strategy == "info-pinned" {
			// 钉死 Judicial：故意不绕开监视，用来观测 T3-2 的真实拒绝。
			if r.tryShare("Judicial", 0.30) {
				return true
			}
			return false
		}
		if target, ok := r.pickTarget([]string{"IT", "Judicial", "Mayor"}); ok {
			if r.tryShare(target, 0.30) {
				return true
			}
			return false
		}
	}
	// 6) 手里没有任何可分享碎片时才探查补弹药（本部门 mismatch 0）。
	dept := r.svc.agent.Profession
	if dept == "" {
		dept = "Mayor"
	}
	if ap >= 2 {
		if r.exec(model.AgentAction{Type: model.ActionGatherInfo, TargetDept: dept}, "gather") {
			return true
		}
	}
	return false
}

// pactStep 在流通循环之前补上约章入口：接触卡出现即见、再接受。
func (r *midgameRecorder) pactStep(publishCap int) bool {
	if r.cardReady("CHARTER_CONTACT_OFFER") {
		if r.exec(model.AgentAction{Type: model.ActionPlayerEvent, ActionID: "CHARTER_CONTACT_OFFER"}, "charter_offer") {
			return true
		}
	}
	if r.cardReady("CHARTER_CONTACT_ACCEPT") {
		if r.exec(model.AgentAction{Type: model.ActionPlayerEvent, ActionID: "CHARTER_CONTACT_ACCEPT"}, "charter_accept") {
			return true
		}
	}
	return r.shareChainStep(publishCap)
}

var midgameEscapePrepOrder = []string{
	"ESCAPE_DRILL",
	"ESCAPE_PREP_SUIT_REPAIR",
	"ESCAPE_PREP_TRANSFER_SUPPLIES",
	"ESCAPE_PLAN_MECHANICAL",
	"ESCAPE_PLAN_SUPPLY",
	"ESCAPE_PREP_CARE",
}

// rebellionStep 走《越岭》筹备与煽动：组织行为喂 T2-4 / 组织怀疑度，
// 顺便保持少量流通让身份线入口与信息节点有真实来源。
func (r *midgameRecorder) rebellionStep() bool {
	ap := r.svc.agent.ActionPoints
	// 煽动（需威望≥60、Mayor 关系≥0.25）。
	if r.cardReady("action_incite_rebellion") && ap >= 30 {
		if r.exec(model.AgentAction{Type: model.ActionInciteRebellion}, "incite") {
			return true
		}
	}
	// 筹备动作：优先演练（单次可见性最高），其余按序补位。
	for _, id := range midgameEscapePrepOrder {
		m := r.meta(id)
		if m == nil || !m.Enabled {
			continue
		}
		if ap < float64(m.APCost) {
			continue
		}
		if r.exec(model.AgentAction{Type: model.ActionPlayerEvent, ActionID: id}, strings.ToLower(id)) {
			return true
		}
	}
	// 建 Mayor 关系（煽动门槛）与 Mechanical 关系（若后续转身份动作）。
	if r.tryBuild("Mayor") {
		return true
	}
	// 少量流通：保留 info 线入口真实存在。
	if target, ok := r.pickTarget([]string{"Mayor"}); ok && r.tryShare(target, 0.30) {
		return true
	}
	dept := r.svc.agent.Profession
	if dept == "" {
		dept = "Mayor"
	}
	if ap >= 2 {
		if r.exec(model.AgentAction{Type: model.ActionGatherInfo, TargetDept: dept}, "gather") {
			return true
		}
	}
	return false
}

// covertStep 走驻地秘密行动，给 T3-1b 一个真实触发源（身份痕迹 3/5 次）。
func (r *midgameRecorder) covertStep() bool {
	ap := r.svc.agent.ActionPoints
	// 身份动作需要 Mechanical 关系 ≥0.20；先补关系。
	mech := 0.0
	for i := range r.svc.agent.Connections {
		if r.svc.agent.Connections[i].ProfessionID == 0 {
			continue
		}
		for j := range r.svc.silo.Professions {
			if r.svc.silo.Professions[j].ID == r.svc.agent.Connections[i].ProfessionID &&
				r.svc.silo.Professions[j].Name == "Mechanical" {
				mech = r.svc.agent.Connections[i].Value
			}
		}
	}
	if mech < 0.20 && r.tryBuild("Mechanical") {
		return true
	}
	// 身份痕迹事件 cd2：至少隔 2 个月下一次秘密行动，避免空烧 AP。
	next := 1
	for _, m := range r.Fires["identity_trace_accumulates"] {
		if m >= next {
			next = m + 2
		}
	}
	cur := r.monthOrdinal()
	if cur >= next && r.cardReady("STATION_INFILTRATE") && ap >= 25 {
		if r.exec(model.AgentAction{Type: model.ActionStationOperation, ActionID: "STATION_INFILTRATE"}, "infiltrate") {
			return true
		}
	}
	// 其余月份做低成本流通/探查，保持真实链路。
	if target, ok := r.pickTarget([]string{"Mayor", "IT"}); ok && r.tryShare(target, 0.30) {
		return true
	}
	dept := r.svc.agent.Profession
	if dept == "" {
		dept = "Mayor"
	}
	if ap >= 2 {
		if r.exec(model.AgentAction{Type: model.ActionGatherInfo, TargetDept: dept}, "gather") {
			return true
		}
	}
	return false
}

func (r *midgameRecorder) opening() {
	// 首观察 + 首次分享：打开 stage ladder（真实动作，不白盒写键）。
	_ = r.exec(model.AgentAction{Type: model.ActionGatherInfo, TargetDept: "Mayor"}, "gather")
	if fact, ok := r.bestBelief(0.30); ok {
		_ = r.exec(model.AgentAction{Type: model.ActionShareInfo, TargetDept: "Mayor", FragmentIds: []string{fact}}, "share")
	}
}

// progressReset 让所有路线都按真实动作响应 RESET 链，避免在 25 月左右被
// 整体重置截断中期窗口。它只复用既有玩家动作，不写完成键。
func (r *midgameRecorder) progressReset() {
	progressResetCountermeasureForRoute(r.t, r.svc, func(action model.AgentAction) {
		r.exec(action, "reset_cm")
	})
}

func (r *midgameRecorder) run() {
	r.openObserve()
	r.opening()

	publishCap := 2
	switch r.Strategy {
	case "pact-open":
		publishCap = 1
	case "pact-lock":
		publishCap = 2
	}

	for r.monthOrdinal() <= midgameMaxMonths {
		if r.svc.gameOver() {
			r.Ended = fmt.Sprintf("game over @ %d月 (%s)", r.monthOrdinal(), r.gameOverReason())
			break
		}
		r.progressReset()
		if r.svc.gameOver() {
			r.Ended = fmt.Sprintf("game over @ %d月 (%s)", r.monthOrdinal(), r.gameOverReason())
			break
		}
		startAbs := r.svc.silo.CurrentYear*12 + r.svc.silo.CurrentMonth
		r.observe()
		// 开发期 AP=10000 (ADR-0023) 下前端可无限刷动作；观测账必须按一个
		// 现实月度预算截断，否则同一策略会在一个月里把数千点 AP 全灌进同一个
		// 部门，既失真又跑不完。60 点 ≈ 旧版开局 50 + 一个月恢复量。
		spentAP := 0.0
		for spentAP < midgameMonthlyAPBudget {
			apBefore := r.svc.agent.ActionPoints
			var acted bool
			switch r.Strategy {
			case "info", "info-pinned":
				acted = r.shareChainStep(publishCap)
			case "pact-open":
				acted = r.pactStep(publishCap)
			case "pact-lock":
				acted = r.pactStep(publishCap)
			case "rebellion":
				acted = r.rebellionStep()
			case "covert":
				acted = r.covertStep()
			}
			if !acted {
				break
			}
			if delta := apBefore - r.svc.agent.ActionPoints; delta > 0 {
				spentAP += delta
			}
			if r.svc.gameOver() {
				break
			}
			// 动作消耗了月份就进入下一轮月度循环。
			if r.svc.silo.CurrentYear*12+r.svc.silo.CurrentMonth != startAbs {
				break
			}
		}
		if r.svc.gameOver() {
			r.Ended = fmt.Sprintf("game over @ %d月 (%s)", r.monthOrdinal(), r.gameOverReason())
			break
		}
		if r.svc.silo.CurrentYear*12+r.svc.silo.CurrentMonth == startAbs {
			r.passMonth()
		}
	}
	r.finalObserve()
}

func (r *midgameRecorder) openObserve() {
	r.MaxMonth = 1
	r.observe()
}

func (r *midgameRecorder) finalObserve() {
	r.observe()
	// 反制账本来自 map 遍历，按月/部门排序后再渲染，保证同种子报告逐字节可复现。
	sortCM := func(events []midgameCMEvent) {
		sort.SliceStable(events, func(i, j int) bool {
			if events[i].Month != events[j].Month {
				return events[i].Month < events[j].Month
			}
			return events[i].Dept < events[j].Dept
		})
	}
	sortCM(r.T13)
	sortCM(r.T32)
	r.EndAbs = r.svc.silo.CurrentYear*12 + r.svc.silo.CurrentMonth
	r.MaxMonth = r.EndAbs - r.StartAbs + 1
	if r.Ended == "" {
		r.Ended = fmt.Sprintf("观测至 %d月", r.MaxMonth)
	}
	if r.svc.gameOver() && !strings.Contains(r.Ended, "game over") {
		r.Ended = fmt.Sprintf("game over @ %d月 (%s)", r.monthOrdinal(), r.gameOverReason())
	}
}

func (r *midgameRecorder) gameOverReason() string {
	if st := r.svc.silo.VictoryStatus; st != nil {
		if st.Decision != nil && st.Decision.Selected != "" {
			return st.Decision.Selected
		}
		return st.Type
	}
	return "unknown"
}

func (r *midgameRecorder) anySample(from, to int, fn func(*midgameSample) bool) bool {
	for m := from; m <= to; m++ {
		if s, ok := r.Samples[m]; ok && fn(s) {
			return true
		}
	}
	return false
}

func (r *midgameRecorder) maxOf(fn func(*midgameSample) int) int {
	max := 0
	for _, s := range r.Samples {
		if v := fn(s); v > max {
			max = v
		}
	}
	return max
}

func (r *midgameRecorder) firstMonth(fn func(*midgameSample) bool) int {
	best := 0
	for m, s := range r.Samples {
		if fn(s) && (best == 0 || m < best) {
			best = m
		}
	}
	return best
}

// eventReady 与事件定义逐条同口径；m 为月序号，s 为当月样本。
func (r *midgameRecorder) eventReady(id string, m int, s *midgameSample) bool {
	switch id {
	case "archive_access_trail":
		need := 4
		if r.WatchActiveMonths[m] {
			need = 0
		}
		return s.ArchiveReviewCount > 0 && (r.WatchActiveMonths[m] || s.Suspicion >= 0.30) &&
			m >= r.firstMonth(func(x *midgameSample) bool { return x.ArchiveReviewCount > 0 })+need
	case "clause_copies_circulate":
		return m >= 37 && s.Rebellion <= 0.5 && s.DraftStepCount >= 3
	case "fact_cited_absent":
		return m >= 37 && s.PublicFactCount > 0 &&
			m >= r.firstMonth(func(x *midgameSample) bool { return x.PublicFactCount > 0 })+3
	case "first_receiver_verifies":
		return m >= 30 && s.ShareCount > 0 && s.HasBelief045
	case "info_fact_fading":
		return m >= 37 && s.ShareCount > 0 && s.HasMaturedNearFloor
	case "judicial_crosscheck":
		return m >= 37 && s.JudicialBothMatured
	case "line_routine_checksum":
		return m >= 42 && s.ShareCount > 0 && s.Rebellion <= 0.4
	case "procedural_wall":
		return m >= 30 && s.CharterAcceptCount > 0 && s.W > 18
	case "retelling_distortion":
		return m >= 37 && s.ReplicationCount >= 4 && s.Rebellion <= 0.5
	case "verification_receipt":
		return m >= 30 && s.VerifiedEvidence >= 1 && !s.PactLocked
	case "charter_supporter_accused":
		return m >= 49 && s.DraftConvenedCount > 0 && !s.PactLocked
	case "evidence_custody_delay":
		return m >= 37 && s.PublicEvidence >= 1 && s.Rebellion <= 0.5 && !s.PactLocked
	}
	return false
}

// blockers 报告“窗口内从未成立”的条件；若为空，则说明各项条件曾分别成立
// 但未在同月齐备（或已过观测窗），按观测事实如实呈现。
func (r *midgameRecorder) blockers(id string) []string {
	out := []string{}
	add := func(cond bool, msg string) {
		if !cond {
			out = append(out, msg)
		}
	}
	switch id {
	case "archive_access_trail":
		// 20 分册 §4.5：T3-2 监视窗口内取消了怀疑度门与 4 月间隔，
		// 因此该节点可能在 25 月前点火一次；窗口内不再重复。
		if months := r.Fires[id]; len(months) > 0 && months[0] < midgameWindowStart {
			out = append(out, fmt.Sprintf("已在中期窗口前点火：%v（监视窗口内提前暴露，窗口内不再重复）", months))
			return out
		}
		add(r.maxOf(func(s *midgameSample) int { return s.ArchiveReviewCount }) > 0,
			"archive_review_opened 未点火（需 identity_trace_accumulates≥5，即 5 次秘密行动）")
		add(r.anySample(1, r.MaxMonth, func(s *midgameSample) bool { return s.Suspicion >= 0.30 || r.WatchActiveMonths[s.Month] }),
			"怀疑度全程未到 0.30，且没有 T3-2 监视窗口")
		add(r.MaxMonth >= 25, "观测未进入中期窗口")
	case "clause_copies_circulate":
		add(r.maxOf(func(s *midgameSample) int { return s.DraftStepCount }) >= 3,
			"charter_draft_step<3（需接受约章接触后持续分享）")
		add(r.anySample(1, r.MaxMonth, func(s *midgameSample) bool { return s.Rebellion <= 0.5 }),
			"rebellion 全程>0.5（低叛乱窗口关闭）")
		add(r.MaxMonth >= 37, "时间门（125-01）未到")
	case "fact_cited_absent":
		add(r.maxOf(func(s *midgameSample) int { return s.PublicFactCount }) > 0,
			"public_fact_cross_dept 未点火（需≥3 条公开证据且 Q>0）")
		add(r.MaxMonth >= 37, "时间门（125-01）未到")
	case "first_receiver_verifies":
		add(r.maxOf(func(s *midgameSample) int { return s.ShareCount }) > 0,
			"action_share_info 未点火")
		add(r.anySample(1, r.MaxMonth, func(s *midgameSample) bool { return s.HasBelief045 }),
			"没有任何部门信念 B≥0.45")
		add(r.MaxMonth >= 30, "时间门（124-06）未到")
	case "info_fact_fading":
		add(r.maxOf(func(s *midgameSample) int { return s.ShareCount }) > 0,
			"action_share_info 未点火（事实需先经分享进入部门信念层）")
		add(r.anySample(1, r.MaxMonth, func(s *midgameSample) bool { return s.HasMaturedNearFloor }),
			"观测期内未同时出现 matured 且 B 跌破 0.35 (接近分享地板) 的部门信念")
		add(r.MaxMonth >= 37, "时间门（125-01）未到")
	case "judicial_crosscheck":
		add(r.anySample(1, r.MaxMonth, func(s *midgameSample) bool { return s.JudicialBothMatured }),
			"Judicial_1/2 未同时成熟（需各自 30 月连续渗透）")
		add(r.MaxMonth >= 37, "时间门（125-01）未到")
	case "line_routine_checksum":
		add(r.maxOf(func(s *midgameSample) int { return s.ShareCount }) > 0,
			"action_share_info 未点火")
		add(r.anySample(1, r.MaxMonth, func(s *midgameSample) bool { return s.Rebellion <= 0.4 }),
			"rebellion 全程>0.4（低叛乱窗口关闭）")
		add(r.MaxMonth >= 42, "时间门（125-06）未到")
	case "procedural_wall":
		add(r.maxOf(func(s *midgameSample) int { return s.CharterAcceptCount }) > 0,
			"未接受约章接触（CHARTER_CONTACT_ACCEPT 未完成）")
		add(r.anySample(1, r.MaxMonth, func(s *midgameSample) bool { return s.W > 18 }),
			"W 全程≤18（程序派窗口已关）")
		add(r.MaxMonth >= 30, "时间门（124-06）未到")
	case "retelling_distortion":
		add(r.maxOf(func(s *midgameSample) int { return s.ReplicationCount }) >= 4,
			"replication_progress<4（分享心跳不足）")
		add(r.anySample(1, r.MaxMonth, func(s *midgameSample) bool { return s.Rebellion <= 0.5 }),
			"rebellion 全程>0.5（低叛乱窗口关闭）")
		add(r.MaxMonth >= 37, "时间门（125-01）未到")
	case "verification_receipt":
		add(r.maxOf(func(s *midgameSample) int { return s.VerifiedEvidence }) >= 1,
			"无已核验证据（需核心事实 B≥0.85 并执行核验）")
		add(r.anySample(1, r.MaxMonth, func(s *midgameSample) bool { return !s.PactLocked }),
			"约章从首月即锁定")
		add(r.MaxMonth >= 30, "时间门（124-06）未到")
	case "charter_supporter_accused":
		add(r.maxOf(func(s *midgameSample) int { return s.DraftConvenedCount }) > 0,
			"charter_draft_convened 未点火（起草心跳不足）")
		add(r.anySample(1, r.MaxMonth, func(s *midgameSample) bool { return !s.PactLocked }),
			"约章已锁定（反扑失去对象）")
		add(r.MaxMonth >= 49, "时间门（126-01）未到")
	case "evidence_custody_delay":
		add(r.maxOf(func(s *midgameSample) int { return s.PublicEvidence }) >= 1,
			"没有任何公开证据登记")
		add(r.anySample(1, r.MaxMonth, func(s *midgameSample) bool { return s.Rebellion <= 0.5 }),
			"rebellion 全程>0.5（低叛乱窗口关闭）")
		add(r.anySample(1, r.MaxMonth, func(s *midgameSample) bool { return !s.PactLocked }),
			"约章已锁定")
		add(r.MaxMonth >= 37, "时间门（125-01）未到")
	}
	return out
}

func (r *midgameRecorder) firedInWindow(id string) []int {
	out := []int{}
	for _, m := range r.Fires[id] {
		if m >= midgameWindowStart && m <= midgameWindowEnd {
			out = append(out, m)
		}
	}
	return out
}

func (r *midgameRecorder) distinctWindowEvents() []string {
	out := []string{}
	for _, id := range midgameEventIDs {
		if len(r.firedInWindow(id)) > 0 {
			out = append(out, id)
		}
	}
	return out
}

func (r *midgameRecorder) monthRange(fn func(*midgameSample) float64) (float64, float64) {
	min, max := math.Inf(1), math.Inf(-1)
	for _, s := range r.Samples {
		v := fn(s)
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	if math.IsInf(min, 1) {
		return 0, 0
	}
	return min, max
}

func midgameEventLine(id string) string {
	switch id {
	case "clause_copies_circulate", "procedural_wall", "charter_supporter_accused", "evidence_custody_delay":
		return "约章"
	case "archive_access_trail":
		// 属共证 8 件，但入口前置在身份线；单列以免把“没做秘密行动”误读成
		// “共证线本身点不着”。
		return "共证·身份入口"
	default:
		return "共证"
	}
}

// midgameRelevant 给出“该事件所在的线”对应的策略集合，用来区分“线内全中”
// 与“跨线对比局未点火”这两种完全不同的结果。
func midgameRelevant(id, strategy string) bool {
	switch midgameEventLine(id) {
	case "约章":
		return strings.HasPrefix(strategy, "pact")
	case "身份":
		return strategy == "covert"
	default:
		return strings.HasPrefix(strategy, "info") || strings.HasPrefix(strategy, "pact")
	}
}

func midgameCosts(m map[float64]int) string {
	keys := make([]float64, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Float64s(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%.0f×%d", k, m[k]))
	}
	return strings.Join(parts, " / ")
}

func TestMidgameEventLedger(t *testing.T) {
	if os.Getenv(midgameLedgerEnv) != "1" {
		t.Skip("set " + midgameLedgerEnv + "=1 to run the mid-game event observation ledger")
	}
	runs := []*midgameRecorder{}
	cases := []midgameLedgerSeed{
		{"info", 2401},
		{"info", 2402},
		{"info-pinned", 2401},
		{"info-pinned", 2402},
		{"pact-open", 2401},
		{"pact-open", 2402},
		{"pact-lock", 2401},
		{"pact-lock", 2402},
		{"rebellion", 2401},
		{"rebellion", 2402},
		{"covert", 2401},
		{"covert", 2402},
	}
	// 诊断用可选过滤：SILO40_MIDGAME_LEDGER_CASES="pact-open/2401,covert"。
	// 只影响本次观测的运行集合，不改变任何机制或断言口径。
	filteredRun := strings.TrimSpace(os.Getenv("SILO40_MIDGAME_LEDGER_CASES")) != ""
	if raw := strings.TrimSpace(os.Getenv("SILO40_MIDGAME_LEDGER_CASES")); raw != "" {
		wanted := map[string]bool{}
		for _, part := range strings.Split(raw, ",") {
			wanted[strings.TrimSpace(part)] = true
		}
		filtered := cases[:0]
		for _, tc := range cases {
			if wanted[tc.strategy] || wanted[fmt.Sprintf("%s/%d", tc.strategy, tc.seed)] ||
				wanted[fmt.Sprintf("%s:%d", tc.strategy, tc.seed)] {
				filtered = append(filtered, tc)
			}
		}
		if len(filtered) == 0 {
			t.Fatalf("%s=%q matched no ledger case", "SILO40_MIDGAME_LEDGER_CASES", raw)
		}
		cases = filtered
	}
	for _, tc := range cases {
		profession := "Judicial"
		switch tc.strategy {
		case "rebellion":
			profession = "Mechanical"
		case "covert":
			profession = "IT"
		}
		t.Logf("[midgame] running strategy=%s seed=%d profession=%s", tc.strategy, tc.seed, profession)
		r := newMidgameRecorder(t, tc.strategy, tc.seed, profession)
		r.run()
		runs = append(runs, r)
	}
	report := renderMidgameLedger(runs)
	t.Logf("\n%s", report)
	if out := strings.TrimSpace(os.Getenv(midgameLedgerOutEnv)); out != "" {
		if err := os.WriteFile(out, []byte(report), 0o644); err != nil {
			t.Fatalf("write ledger report: %v", err)
		}
	}

	// G2 常驻断言：只有跑满 12 局时才检查覆盖率 (诊断用的子集过滤不承担
	// 全量口径)。12 个中期事件每个都必须至少一次由真实动作在 25–85 月点火；
	// 不允许静默跳过，缺哪个就直接列出来。
	if !filteredRun {
		missing := []string{}
		for _, id := range midgameEventIDs {
			covered := false
			for _, r := range runs {
				if len(r.firedInWindow(id)) > 0 {
					covered = true
					break
				}
			}
			if !covered {
				missing = append(missing, id)
			}
		}
		if len(missing) > 0 {
			t.Errorf("G2: %d 个中期事件未在 25–85 月由真实动作点火: %v", len(missing), missing)
		}
	}
}

func renderMidgameLedger(runs []*midgameRecorder) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 中期 12 事件 × 反制四档联跑观测账\n\n")
	fmt.Fprintf(&b, "> 生成：`SILO40_MIDGAME_LEDGER=1 go test ./internal/service -run '^TestMidgameEventLedger$' -v`。\n")
	fmt.Fprintf(&b, "> 只读观测：固定种子、真实建档/动作/月度结算；不写机制状态、不新增 RNG。\n")
	fmt.Fprintf(&b, "> 月序号以开局 Y122M1 = 第 1 月计；中期窗口 25–85。\n")
	fmt.Fprintf(&b, "> 动作预算 %.0f AP/月：开发期 AP=10000 (ADR-0023) 下按月截断，否则同一策略会在一个月内把数千 AP 灌进同一部门，读数失真且跑不完。与历史账本对比前先确认预算口径。\n\n", midgameMonthlyAPBudget)

	fmt.Fprintf(&b, "## 一、逐局总览\n\n")
	fmt.Fprintf(&b, "| 策略 | 种子 | 观测月 | 结束 | 中期事件(去重) | 事件数 |\n")
	fmt.Fprintf(&b, "| --- | --- | --- | --- | --- | --- |\n")
	for _, r := range runs {
		ev := r.distinctWindowEvents()
		fmt.Fprintf(&b, "| %s | %d | %d | %s | %d/12 | %s |\n",
			r.Strategy, r.Seed, r.MaxMonth, r.Ended, len(ev), strings.Join(ev, "、"))
	}
	avg := 0.0
	for _, r := range runs {
		avg += float64(len(r.distinctWindowEvents()))
	}
	if len(runs) > 0 {
		avg /= float64(len(runs))
	}
	fmt.Fprintf(&b, "\n**一局平均可见中期事件（25–85 内去重）：%.2f 个。**\n\n", avg)
	strategySum := map[string]float64{}
	strategyN := map[string]int{}
	for _, r := range runs {
		strategySum[r.Strategy] += float64(len(r.distinctWindowEvents()))
		strategyN[r.Strategy]++
	}
	names := make([]string, 0, len(strategySum))
	for name := range strategySum {
		names = append(names, name)
	}
	sort.Strings(names)
	fmt.Fprintf(&b, "| 策略 | 平均可见事件 |\n| --- | --- |\n")
	for _, name := range names {
		fmt.Fprintf(&b, "| %s | %.2f |\n", name, strategySum[name]/float64(strategyN[name]))
	}
	fmt.Fprintf(&b, "\n")

	fmt.Fprintf(&b, "## 二、逐事件点火率（25–85）\n\n")
	fmt.Fprintf(&b, "> “线内”分母：约章事件取 pact-open+pact-lock（4 局），共证取 info+pact（6 局），身份取 covert（2 局）；跨线对比局不计入线内率。\n\n")
	fmt.Fprintf(&b, "| 事件 | 线 | 点火（全部/线内） | 触发月（局：月） | 未点火局的首道/主要挡住条件 |\n")
	fmt.Fprintf(&b, "| --- | --- | --- | --- | --- |\n")
	for _, id := range midgameEventIDs {
		fired := []string{}
		blockedGroups := map[string][]string{}
		relTotal, relFired := 0, 0
		for _, r := range runs {
			rel := midgameRelevant(id, r.Strategy)
			if rel {
				relTotal++
			}
			months := r.firedInWindow(id)
			if len(months) > 0 {
				if rel {
					relFired++
				}
				fired = append(fired, fmt.Sprintf("%s/%d:%v", r.Strategy, r.Seed, months))
				continue
			}
			bs := r.blockers(id)
			if len(bs) == 0 {
				bs = []string{"条件曾分别满足但未在同月齐备/未点火"}
			}
			msg := strings.Join(bs, "；")
			blockedGroups[msg] = append(blockedGroups[msg], fmt.Sprintf("%s/%d", r.Strategy, r.Seed))
		}
		blocked := []string{}
		msgs := make([]string, 0, len(blockedGroups))
		for msg := range blockedGroups {
			msgs = append(msgs, msg)
		}
		sort.Strings(msgs)
		for _, msg := range msgs {
			blocked = append(blocked, fmt.Sprintf("%s→%s", strings.Join(blockedGroups[msg], "、"), msg))
		}
		fmt.Fprintf(&b, "| `%s` | %s | %d/%d（线内 %d/%d） | %s | %s |\n",
			id, midgameEventLine(id), len(fired), len(runs), relFired, relTotal,
			midgameOrDash(strings.Join(fired, "；")), midgameOrDash(strings.Join(blocked, "；")))
	}

	fmt.Fprintf(&b, "\n## 二之二、反制耦合事件点火（20 分册 §4.5 第一批）\n\n")
	fmt.Fprintf(&b, "> 这批节点只在对应反制状态窗口内点火；与 12 个中期事件分开统计。表格含窗口前点火（<25 月，标 `*`）以便看完整时机；平均值仍只计 25–85。\n\n")
	fmt.Fprintf(&b, "| 事件 | 触发月（局：月） | 线内策略点火 |\n")
	fmt.Fprintf(&b, "| --- | --- | --- |\n")
	for _, id := range countermeasureCouplingEventIDs {
		fired := []string{}
		stratSet := map[string]bool{}
		for _, r := range runs {
			months := []int{}
			for _, m := range r.CouplingFires[id] {
				months = append(months, m)
			}
			if len(months) == 0 {
				continue
			}
			parts := make([]string, 0, len(months))
			for _, m := range months {
				if m < midgameWindowStart {
					parts = append(parts, fmt.Sprintf("%d*", m))
				} else {
					parts = append(parts, fmt.Sprintf("%d", m))
				}
			}
			fired = append(fired, fmt.Sprintf("%s/%d:[%s]", r.Strategy, r.Seed, strings.Join(parts, " ")))
			stratSet[r.Strategy] = true
		}
		strats := make([]string, 0, len(stratSet))
		for s := range stratSet {
			strats = append(strats, s)
		}
		sort.Strings(strats)
		fmt.Fprintf(&b, "| `%s` | %s | %s |\n", id,
			midgameOrDash(strings.Join(fired, "；")),
			midgameOrDash(strings.Join(strats, "、")))
	}

	fmt.Fprintf(&b, "\n## 二之三、后续链的玩家可见形式（12 局）\n\n")
	fmt.Fprintf(&b, "> 只记链点火当刻动作面板里是否出现对应的回应动作卡（观测不代打）。可见＝卡片出现；可执行＝AP 足够且未被门禁挡住。\n\n")
	fmt.Fprintf(&b, "| 后续链 | 玩家动作 | 首次可见（局：月） | 可见局数 | 可执行局数 |\n")
	fmt.Fprintf(&b, "| --- | --- | --- | --- | --- |\n")
	for _, pair := range countermeasureChainActionPairs {
		seens := []string{}
		enabledRuns := 0
		for _, r := range runs {
			if months := r.ChainVisible[pair.Chain]; len(months) > 0 {
				seens = append(seens, fmt.Sprintf("%s/%d:%d", r.Strategy, r.Seed, months[0]))
			}
			if len(r.ChainEnabled[pair.Chain]) > 0 {
				enabledRuns++
			}
		}
		fmt.Fprintf(&b, "| `%s` | %s | %s | %d/%d | %d/%d |\n", pair.Chain, pair.Label,
			midgameOrDash(strings.Join(seens, "；")), len(seens), len(runs), enabledRuns, len(runs))
	}

	fmt.Fprintf(&b, "\n## 二之三之二、淡忘与身份线观测（逐局）\n\n")
	fmt.Fprintf(&b, "> 只读诊断：成熟事实的最低正 B (含首次跌破 0.35 的月，0.35 是 info_fact_fading 的预警线)、演员怀疑峰值、`archive_review_opened` 首次点火月。月号带 `*` 表示早于中期窗口 (25–85)。\n\n")
	fmt.Fprintf(&b, "| 策略 | 种子 | 成熟事实峰值 | 成熟最低正 B | 首次 matured&0<B<0.35 | 怀疑峰值 | archive_review 首次 |\n")
	fmt.Fprintf(&b, "| --- | --- | --- | --- | --- | --- | --- |\n")
	monthLabel := func(m int) string {
		if m <= 0 {
			return "—"
		}
		if m < midgameWindowStart {
			return fmt.Sprintf("%d*", m)
		}
		return fmt.Sprintf("%d", m)
	}
	for _, r := range runs {
		maturedMax, minB, minRef := 0, 0.0, ""
		suspMax := 0.0
		for _, s := range r.Samples {
			if s.MaturedFacts > maturedMax {
				maturedMax = s.MaturedFacts
			}
			if s.MaturedMinRef != "" && (minRef == "" || s.MaturedMinB < minB) {
				minB, minRef = s.MaturedMinB, s.MaturedMinRef
			}
			if s.Suspicion > suspMax {
				suspMax = s.Suspicion
			}
		}
		fading := r.firstMonth(func(s *midgameSample) bool { return s.HasMaturedNearFloor })
		archive := 0
		if months := r.Fires["archive_review_opened"]; len(months) > 0 {
			archive = months[0]
		}
		minText := "—"
		if minRef != "" {
			minText = fmt.Sprintf("%.3f (%s)", minB, minRef)
		}
		fmt.Fprintf(&b, "| %s | %d | %d | %s | %s | %.3f | %s |\n",
			r.Strategy, r.Seed, maturedMax, minText, monthLabel(fading), suspMax, monthLabel(archive))
	}

	fmt.Fprintf(&b, "\n## 二之四、未回应代价点火（12 局）\n\n")
	fmt.Fprintf(&b, "> 12 局策略均不主动使用回应动作卡，用来观测“看见但不管”是否真有代价：事件在对应后续链点火 3 个月后、且回应动作未完成时点火。\n\n")
	fmt.Fprintf(&b, "| 后续链 | 未回应代价 | 点火（局：月） | 点火局数 |\n")
	fmt.Fprintf(&b, "| --- | --- | --- | --- |\n")
	for _, pair := range countermeasureChainActionPairs {
		fired := []string{}
		runsFired := 0
		for _, r := range runs {
			if months := r.NeglectFires[pair.Neglect]; len(months) > 0 {
				fired = append(fired, fmt.Sprintf("%s/%d:%v", r.Strategy, r.Seed, months))
				runsFired++
			}
		}
		fmt.Fprintf(&b, "| `%s` | `%s` | %s | %d/%d |\n", pair.Chain, pair.Neglect,
			midgameOrDash(strings.Join(fired, "；")), runsFired, len(runs))
	}

	fmt.Fprintf(&b, "\n## 三、反制四档触发账\n\n")
	fmt.Fprintf(&b, "| 策略 | 种子 | T1-3 关系冷却 | T2-4 保障侵蚀 | T3-1b 身份灰置 | T3-2 联系人监视 |\n")
	fmt.Fprintf(&b, "| --- | --- | --- | --- | --- | --- |\n")
	for _, r := range runs {
		t13 := []string{}
		for _, e := range r.T13 {
			t13 = append(t13, fmt.Sprintf("%s@%d", e.Dept, e.Month))
		}
		t32 := []string{}
		for _, e := range r.T32 {
			t32 = append(t32, fmt.Sprintf("%s@%d", e.Dept, e.Month))
		}
		fmt.Fprintf(&b, "| %s | %d | %s | %s | %s | %s |\n",
			r.Strategy, r.Seed,
			midgameOrDash(strings.Join(t13, "、")),
			midgameOrDash(midgameInts(r.T24)),
			midgameOrDash(strings.Join(r.T31b, "、")),
			midgameOrDash(strings.Join(t32, "、")))
	}

	fmt.Fprintf(&b, "\n## 四、反制是否压住中期事件（观测事实）\n\n")
	fmt.Fprintf(&b, "| 策略 | 种子 | 分享成功/尝试 | 被 T3-2 拒 | AP 不足 | 分享成本分布 | 关系冷却活跃月 | 监视活跃月 | replication 峰值 | 起草步骤峰值 | 已核验/公开证据 | 约章锁定 | rebellion 范围 | W 范围 | 怀疑度峰值 |\n")
	fmt.Fprintf(&b, "| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |\n")
	for _, r := range runs {
		rebMin, rebMax := r.monthRange(func(s *midgameSample) float64 { return s.Rebellion })
		wMin, wMax := r.monthRange(func(s *midgameSample) float64 { return s.W })
		susMax := 0.0
		for _, s := range r.Samples {
			if s.Suspicion > susMax {
				susMax = s.Suspicion
			}
		}
		last := r.Samples[r.MaxMonth]
		if last == nil {
			last = &midgameSample{}
		}
		fmt.Fprintf(&b, "| %s | %d | %d/%d | %d | %d | %s | %d | %d | %d | %d | %d/%d | %v | %.2f–%.2f | %.1f–%.1f | %.2f |\n",
			r.Strategy, r.Seed, r.ShareOK, r.ShareAttempts, r.ShareBlockedContact, r.ShareBlockedAP,
			midgameOrDash(midgameCosts(r.ShareCosts)),
			len(r.CoolingActiveMonths), len(r.WatchActiveMonths),
			r.maxOf(func(s *midgameSample) int { return s.ReplicationCount }),
			r.maxOf(func(s *midgameSample) int { return s.DraftStepCount }),
			last.VerifiedEvidence, last.PublicEvidence, last.PactLocked, rebMin, rebMax, wMin, wMax, susMax)
	}

	fmt.Fprintf(&b, "\n## 五、观测结论（自动汇总，人工解释见正文）\n\n")
	fmt.Fprintf(&b, "- 一局平均可见中期事件（25–85 去重）：**%.2f / 12**。\n", avg)
	couplingAvg := 0.0
	for _, r := range runs {
		seen := 0
		for _, id := range countermeasureCouplingEventIDs {
			for _, m := range r.CouplingFires[id] {
				if m >= midgameWindowStart && m <= midgameWindowEnd {
					seen++
					break
				}
			}
		}
		couplingAvg += float64(seen)
	}
	if len(runs) > 0 {
		couplingAvg /= float64(len(runs))
	}
	fmt.Fprintf(&b, "- 一局平均可见反制耦合事件（25–85 去重）：**%.2f / %d**。\n", couplingAvg, len(countermeasureCouplingEventIDs))
	// 8 条后续链的玩家可见形式：逐局检查动作卡是否在链点火当刻出现。
	visibleChains := 0
	missingVisible := []string{}
	for _, pair := range countermeasureChainActionPairs {
		seen := false
		for _, r := range runs {
			if len(r.ChainVisible[pair.Chain]) > 0 {
				seen = true
				break
			}
		}
		if seen {
			visibleChains++
		} else {
			missingVisible = append(missingVisible, pair.Chain)
		}
	}
	fmt.Fprintf(&b, "- 8 条后续链中，**%d 条**在 12 局里出现了玩家可选动作卡。\n", visibleChains)
	if len(missingVisible) > 0 {
		fmt.Fprintf(&b, "- 未出现可见动作卡的链：%s（该批策略可能未覆盖其点火条件）。\n", strings.Join(missingVisible, "、"))
	}
	neglectChains := 0
	neglectFires := 0
	for _, pair := range countermeasureChainActionPairs {
		seen := false
		for _, r := range runs {
			n := len(r.NeglectFires[pair.Neglect])
			neglectFires += n
			if n > 0 {
				seen = true
			}
		}
		if seen {
			neglectChains++
		}
	}
	fmt.Fprintf(&b, "- 8 条后续链中，**%d 条**在策略未回应时点出了未回应代价，共 %d 次。\n", neglectChains, neglectFires)
	// 按事件给一句“几个策略能看到”。
	for _, id := range midgameEventIDs {
		seen := []string{}
		for _, r := range runs {
			if len(r.firedInWindow(id)) > 0 {
				seen = append(seen, r.Strategy)
			}
		}
		if len(seen) == 0 {
			// 反制耦合可能把节点提前到 25 月前（如 archive_access_trail 在
			// T3-2 监视窗口内于 19 月暴露）。窗口外点火要显式报告，避免
			// 读成"没点火"。
			pre := []string{}
			for _, r := range runs {
				if months := r.Fires[id]; len(months) > 0 {
					pre = append(pre, fmt.Sprintf("%s/%d:%v", r.Strategy, r.Seed, months))
				}
			}
			if len(pre) > 0 {
				fmt.Fprintf(&b, "- `%s`：25–85 窗口内未点火；已在窗口前点火：%s。\n", id, strings.Join(pre, "；"))
			} else {
				fmt.Fprintf(&b, "- `%s`：本次所有策略均未点火。\n", id)
			}
		} else {
			fmt.Fprintf(&b, "- `%s`：在 %s 中点火。\n", id, strings.Join(midgameUnique(seen), "、"))
		}
	}
	return b.String()
}

func midgameOrDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}

func midgameInts(v []int) string {
	parts := make([]string, 0, len(v))
	for _, n := range v {
		parts = append(parts, fmt.Sprintf("%d", n))
	}
	return strings.Join(parts, "、")
}

func midgameUnique(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, s := range in {
		if seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}
