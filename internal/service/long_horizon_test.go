package service

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"silo40/internal/engine"
	"silo40/internal/model"
)

// 长时程验证 (opt-in)：远超常规 36–60 月的对局，检查 tick 耗时、同种子双跑、
// 状态发散/溢出与终局结算。默认 2400 月 (200 年)，可用环境变量覆盖。
//
//	SILO40_LONG_HORIZON=1
//	SILO40_LONG_HORIZON_MONTHS=2400
//	SILO40_LONG_HORIZON_SEED=2309
func longHorizonMonths(t *testing.T) int {
	t.Helper()
	if os.Getenv("SILO40_LONG_HORIZON") == "" {
		t.Skip("set SILO40_LONG_HORIZON=1 to run long-horizon validation")
	}
	months := 2400
	if raw := os.Getenv("SILO40_LONG_HORIZON_MONTHS"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			t.Fatalf("invalid SILO40_LONG_HORIZON_MONTHS=%q", raw)
		}
		months = n
	}
	return months
}

// longHorizonHoldTheta 每月是否把 1 号真值钉在定值。默认 0.60 (黑箱处于
// 有伪装区间)；设 SILO40_LONG_HORIZON_THETA=none 则不干预，让真值自然演化。
func longHorizonHoldTheta(t *testing.T) float64 {
	t.Helper()
	raw := os.Getenv("SILO40_LONG_HORIZON_THETA")
	if raw == "" {
		return 0.60
	}
	if raw == "none" {
		return math.NaN()
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		t.Fatalf("invalid SILO40_LONG_HORIZON_THETA=%q", raw)
	}
	return v
}

func longHorizonSeed(t *testing.T) int64 {
	t.Helper()
	seed := int64(2309)
	if raw := os.Getenv("SILO40_LONG_HORIZON_SEED"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			t.Fatalf("invalid SILO40_LONG_HORIZON_SEED=%q", raw)
		}
		seed = n
	}
	return seed
}

type floatRange struct {
	min, max float64
	n        int
}

type rangeSet struct {
	byName map[string]*floatRange
}

func newRangeSet() *rangeSet { return &rangeSet{byName: map[string]*floatRange{}} }

func (r *rangeSet) note(name string, v float64) {
	cur := r.byName[name]
	if cur == nil {
		r.byName[name] = &floatRange{min: v, max: v, n: 1}
		return
	}
	if v < cur.min {
		cur.min = v
	}
	if v > cur.max {
		cur.max = v
	}
	cur.n++
}

func (r *rangeSet) log(t *testing.T, prefix string) {
	names := make([]string, 0, len(r.byName))
	for name := range r.byName {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		v := r.byName[name]
		t.Logf("%s %s: min=%.4f max=%.4f n=%d", prefix, name, v.min, v.max, v.n)
	}
}

func (r *rangeSet) assertWithin(t *testing.T, name string, lo, hi float64) {
	t.Helper()
	v := r.byName[name]
	if v == nil {
		t.Logf("range %q not sampled in this scenario (skipped)", name)
		return
	}
	if v.min < lo-1e-9 || v.max > hi+1e-9 {
		t.Fatalf("%s out of [%v, %v]: min=%.6f max=%.6f", name, lo, hi, v.min, v.max)
	}
}

// sampleStates 抽取长时程关注的标量：合法性/信念/渗透/资源/黑箱。
func sampleStates(r *rangeSet, silo *model.Silo, agent *model.Agent) {
	r.note("silo.legitimacy", silo.MayorLegitimacy())
	r.note("silo.legacy_legitimacy", silo.Legitimacy)
	r.note("silo.cohesion", silo.Cohesion)
	r.note("silo.rebellion", silo.Rebellion)
	r.note("silo.dept_tension", silo.DeptTension)
	r.note("silo.history_burden", silo.HistoryBurden)
	r.note("silo.event_trigger", silo.EventTrigger)
	r.note("silo.safeguard_risk", silo.SafeguardRisk)
	r.note("silo.total_population", float64(silo.TotalPopulation))
	r.note("silo.blackbox_pending", float64(len(silo.BlackBox.PendingObservations)))
	r.note("silo.blackbox_log", float64(len(silo.BlackBox.Log)))
	if silo.BlackBox.Initialized {
		r.note("blackbox.theta", silo.BlackBox.Theta)
		r.note("blackbox.tempo", silo.BlackBox.DisguiseTempo)
		for _, v := range silo.BlackBox.DisguisePosture {
			r.note("blackbox.posture", v)
		}
		for _, v := range silo.BlackBox.ReportStyle {
			r.note("blackbox.style", v)
		}
		if n := len(silo.BlackBox.Log); n > 0 {
			r.note("blackbox.theta_hat", silo.BlackBox.Log[n-1].ThetaHat)
		}
	}
	for i := range silo.Professions {
		p := &silo.Professions[i]
		r.note("prof.suspicion", p.SuspicionLevel)
		r.note("prof.panic", p.PanicValue)
		r.note("prof.productivity", p.Productivity)
		r.note("prof.alertness", p.Alertness)
		r.note("prof.belief_count", float64(len(p.Beliefs)))
		for j := range p.Beliefs {
			b := &p.Beliefs[j]
			r.note("belief.b", b.B)
			r.note("belief.permeation", float64(b.PermeationCounter))
			r.note("belief.obs_count", float64(b.ObsCount))
			r.note("belief.observation_ids", float64(len(b.Observations)))
		}
	}
	for i := range silo.Resources {
		r.note("resource.amount", silo.Resources[i].Amount)
	}
	for i := range silo.Floors {
		r.note("floor.stability", silo.Floors[i].Stability)
	}
	if agent != nil {
		r.note("agent.suspicion", agent.SuspicionLevel)
		r.note("agent.belief_count", float64(len(agent.Beliefs)))
		for j := range agent.Beliefs {
			r.note("agent.belief_b", agent.Beliefs[j].B)
			r.note("agent.belief_observation_ids", float64(len(agent.Beliefs[j].Observations)))
		}
	}
}

// assertFiniteGraph 反射扫描整棵状态，任何 NaN/Inf 或数量级异常都视为发散/溢出。
func assertFiniteGraph(t *testing.T, label string, root interface{}) {
	t.Helper()
	seen := map[uintptr]bool{}
	var walk func(reflect.Value, string)
	walk = func(v reflect.Value, path string) {
		switch v.Kind() {
		case reflect.Ptr, reflect.Interface:
			if v.IsNil() {
				return
			}
			ptr := v.Pointer()
			if ptr != 0 {
				if seen[ptr] {
					return
				}
				seen[ptr] = true
			}
			walk(v.Elem(), path)
		case reflect.Slice, reflect.Array:
			if v.Kind() == reflect.Slice && v.IsNil() {
				return
			}
			for i := 0; i < v.Len(); i++ {
				walk(v.Index(i), fmt.Sprintf("%s[%d]", path, i))
			}
		case reflect.Struct:
			for i := 0; i < v.NumField(); i++ {
				f := v.Type().Field(i)
				if f.PkgPath != "" {
					continue // 未导出字段不参与
				}
				walk(v.Field(i), path+"."+f.Name)
			}
		case reflect.Map:
			for _, k := range v.MapKeys() {
				walk(v.MapIndex(k), fmt.Sprintf("%s[%v]", path, k.Interface()))
			}
		case reflect.Float32, reflect.Float64:
			fv := v.Float()
			if math.IsNaN(fv) || math.IsInf(fv, 0) {
				t.Fatalf("%s: non-finite %s=%v", label, path, fv)
			}
			if math.Abs(fv) > 1e7 {
				t.Fatalf("%s: overflow-like %s=%v", label, path, fv)
			}
		}
	}
	walk(reflect.ValueOf(root), reflect.TypeOf(root).String())
}

type tickPerf struct {
	label string
	durs  []time.Duration
}

func (p tickPerf) report(t *testing.T, total time.Duration) {
	t.Helper()
	if len(p.durs) == 0 {
		t.Fatalf("%s: no ticks recorded", p.label)
	}
	sorted := append([]time.Duration(nil), p.durs...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	pick := func(q float64) time.Duration {
		idx := int(float64(len(sorted)-1) * q)
		return sorted[idx]
	}
	var sum time.Duration
	for _, d := range sorted {
		sum += d
	}
	dec := len(sorted) / 10
	if dec < 1 {
		dec = 1
	}
	var first, last time.Duration
	for _, d := range sorted[:dec] {
		first += d
	}
	for _, d := range sorted[len(sorted)-dec:] {
		last += d
	}
	first /= time.Duration(dec)
	last /= time.Duration(dec)
	t.Logf("%s: ticks=%d total=%v mean=%v p50=%v p99=%v max=%v first10%%=%v last10%%=%v",
		p.label, len(sorted), total, sum/time.Duration(len(sorted)), pick(0.50), pick(0.99),
		pick(1.0), first, last)
	if last > 5*first && last > 2*time.Millisecond {
		t.Fatalf("%s: tick 耗时随时长恶化 (first10%%=%v last10%%=%v)", p.label, first, last)
	}
}

// zeroTimes 把整棵状态里的 time.Time 置零，供跨跑 JSON 逐字节比较
// (时间戳由 time.Now 写入，不属于游戏状态)。
func zeroTimes(v reflect.Value) {
	switch v.Kind() {
	case reflect.Ptr, reflect.Interface:
		if !v.IsNil() {
			zeroTimes(v.Elem())
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			zeroTimes(v.Index(i))
		}
	case reflect.Struct:
		if v.Type() == reflect.TypeOf(time.Time{}) {
			v.SetZero()
			return
		}
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).PkgPath != "" {
				continue
			}
			zeroTimes(v.Field(i))
		}
	}
}

// longHorizonSnapshot 归一化后的全量状态快照，用于同种子双跑逐字节比较。
func longHorizonSnapshot(t *testing.T, svc *GameService) string {
	t.Helper()
	if svc.world != nil {
		zeroTimes(reflect.ValueOf(svc.world))
	}
	for _, silo := range svc.silos {
		zeroTimes(reflect.ValueOf(silo))
	}
	if svc.agent != nil {
		zeroTimes(reflect.ValueOf(svc.agent))
	}
	zeroTimes(reflect.ValueOf(svc.eventLogs))
	raw, err := json.Marshal(struct {
		World     *model.World          `json:"world,omitempty"`
		Silos     []*model.Silo         `json:"silos"`
		Agent     *model.Agent          `json:"agent,omitempty"`
		EventLogs []model.StoryEventLog `json:"event_logs"`
	}{svc.world, svc.silos, svc.agent, svc.eventLogs})
	if err != nil {
		t.Fatalf("marshal long-horizon snapshot: %v", err)
	}
	return string(raw)
}

// TestLongHorizonEngineStability 绕过终局仲裁，直接按月推进玩家堡本地流水线，
// 用 200 年检验数值状态是否发散/溢出、每 tick 耗时是否随时长恶化。
func TestLongHorizonEngineStability(t *testing.T) {
	months := longHorizonMonths(t)
	svc := newAcceptanceGame(t, longHorizonSeed(t))
	silo, agent := svc.silo, svc.agent
	ranges := newRangeSet()
	durs := make([]time.Duration, 0, months)
	var sizesStart map[string]int
	start := time.Now()
	for m := 1; m <= months; m++ {
		silo.BlackBox.Theta = 0.60
		t0 := time.Now()
		svc.engine.UpdateSiloState(silo, 1.0/12.0, agent, "long-horizon")
		// 直接驱动引擎时，黑箱回合由服务层负责；不补这一步 PendingObservations
		// 会按月线性堆积 (这不是游戏缺陷，而是绕过服务层导致的测试假象)。
		if silo.BlackBox.Initialized {
			svc.runSilo1BlackBoxSiloMonth(silo, silo.CurrentYear, silo.CurrentMonth)
		}
		durs = append(durs, time.Since(t0))
		sampleStates(ranges, silo, agent)
		if m == 1 {
			sizesStart = collectSizes(silo)
		}
		if m%12 == 0 {
			assertFiniteGraph(t, fmt.Sprintf("engine month %d", m), silo)
		}
	}
	elapsed := time.Since(start)
	tickPerf{"engine", durs}.report(t, elapsed)
	ranges.log(t, "engine")
	if want := months; silo.CurrentYear < 0 || silo.CurrentMonth < 1 || silo.CurrentMonth > 12 {
		t.Fatalf("clock invalid after %d months: %d-%d", want, silo.CurrentYear, silo.CurrentMonth)
	}
	ranges.assertWithin(t, "belief.b", 0, 1)
	ranges.assertWithin(t, "belief.permeation", 0, float64(months)+1)
	ranges.assertWithin(t, "prof.suspicion", 0, 1)
	ranges.assertWithin(t, "silo.legitimacy", 0, 1.5)
	ranges.assertWithin(t, "silo.cohesion", -0.01, 1.5)
	ranges.assertWithin(t, "silo.rebellion", -0.01, 1.5)
	ranges.assertWithin(t, "silo.blackbox_log", 0, 24)
	ranges.assertWithin(t, "silo.blackbox_pending", 0, 12)
	logSizeGrowth(t, sizesStart, collectSizes(silo))
	logLargestObservationLedger(t, silo)
}

// collectSizes 反射采集所有切片/映射的长度，用于对照长局首尾找出线性增长的容器。
func collectSizes(root interface{}) map[string]int {
	out := map[string]int{}
	seen := map[uintptr]bool{}
	var walk func(reflect.Value, string, int)
	walk = func(v reflect.Value, path string, depth int) {
		if depth > 12 {
			return
		}
		switch v.Kind() {
		case reflect.Ptr, reflect.Interface:
			if v.IsNil() {
				return
			}
			ptr := v.Pointer()
			if ptr != 0 {
				if seen[ptr] {
					return
				}
				seen[ptr] = true
			}
			walk(v.Elem(), path, depth+1)
		case reflect.Slice:
			out[path] = v.Len()
			if v.Len() > 0 {
				walk(v.Index(0), path+"[]", depth+1)
			}
		case reflect.Map:
			out[path] = v.Len()
			for _, k := range v.MapKeys() {
				walk(v.MapIndex(k), path+"{}", depth+1)
				break
			}
		case reflect.Array:
			if v.Len() > 0 {
				walk(v.Index(0), path+"[]", depth+1)
			}
		case reflect.Struct:
			if v.Type() == reflect.TypeOf(time.Time{}) {
				return
			}
			for i := 0; i < v.NumField(); i++ {
				f := v.Type().Field(i)
				if f.PkgPath != "" {
					continue
				}
				walk(v.Field(i), path+"."+f.Name, depth+1)
			}
		}
	}
	walk(reflect.ValueOf(root), "$", 0)
	return out
}

func logSizeGrowth(t *testing.T, start, end map[string]int) {
	t.Helper()
	type growth struct {
		path     string
		from, to int
	}
	var list []growth
	for path, to := range end {
		from := start[path]
		if to > from && (to-from > 32 || float64(to) > 1.2*float64(from)) {
			list = append(list, growth{path, from, to})
		}
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].to-list[i].from > list[j].to-list[j].from
	})
	if len(list) == 0 {
		t.Log("size growth: none")
		return
	}
	if len(list) > 15 {
		list = list[:15]
	}
	for _, g := range list {
		t.Logf("size growth: %s %d -> %d", g.path, g.from, g.to)
	}
}

// logLargestObservationLedger 诊断用：长局后哪条信念的观察记录最大、前缀是什么。
func logLargestObservationLedger(t *testing.T, silo *model.Silo) {
	t.Helper()
	maxLen := 0
	factID := ""
	var sample []string
	consider := func(b *model.FactBelief) {
		if len(b.Observations) > maxLen {
			maxLen = len(b.Observations)
			factID = b.FactID
			start := len(b.Observations) - 3
			if start < 0 {
				start = 0
			}
			sample = append([]string(nil), b.Observations[start:]...)
		}
	}
	for i := range silo.Professions {
		for j := range silo.Professions[i].Beliefs {
			consider(&silo.Professions[i].Beliefs[j])
		}
	}
	for i := range silo.Residents {
		for j := range silo.Residents[i].Beliefs {
			consider(&silo.Residents[i].Beliefs[j])
		}
	}
	t.Logf("largest observation ledger: fact=%q len=%d tail=%v", factID, maxLen, sample)
}

type longRunResult struct {
	endingMonth   int
	endingType    string
	narrative     string
	endingScored  bool
	endingDestroy bool
	preFallTaken  bool
	snapshot      string
	preDurs       []time.Duration
	postDurs      []time.Duration
	months        int
	ranges        *rangeSet
}

// TestLongHorizonServiceDoubleRunAndEnding 走完整世界 tick：检查长局终局结算
// 是否正常触发，并验证同种子双跑在长局下仍逐字节一致。
func TestLongHorizonServiceDoubleRunAndEnding(t *testing.T) {
	months := longHorizonMonths(t)
	seed := longHorizonSeed(t)
	run := func() longRunResult {
		svc := newAcceptanceGame(t, seed)
		target := svc.silo
		res := longRunResult{
			preDurs:  make([]time.Duration, 0, months),
			postDurs: make([]time.Duration, 0, months),
			months:   months,
			ranges:   newRangeSet(),
		}
		// 本场景的内容锚点在 37 月触发终局；之后继续推进以检验长程稳定性
		// (终局后世界 tick 仍可运行)，不提前 break。
		hold := longHorizonHoldTheta(t)
		for m := 1; m <= months; m++ {
			if !math.IsNaN(hold) && target.BlackBox.Initialized {
				target.BlackBox.Theta = hold
			}
			t0 := time.Now()
			tick := acceptancePassMonth(t, svc)
			if res.endingMonth == 0 {
				res.preDurs = append(res.preDurs, time.Since(t0))
			} else {
				res.postDurs = append(res.postDurs, time.Since(t0))
			}
			if res.endingMonth == 0 && tick != nil && tick.GameOver {
				res.endingMonth = m
				if target.VictoryStatus != nil {
					res.endingType = target.VictoryStatus.Type
					res.endingScored = target.VictoryStatus.Score != nil
				}
				res.endingDestroy = target.Silo1Destroyed
				res.preFallTaken = target.PreFallSnapshot.Taken
				res.narrative = tick.EndingNarrative
			}
			sampleStates(res.ranges, svc.silo, svc.agent)
			res.ranges.note("service.event_logs", float64(len(svc.eventLogs)))
		}
		res.snapshot = longHorizonSnapshot(t, svc)
		return res
	}
	a := run()
	b := run()
	t.Logf("service: seed=%d months=%d ending_month=%d ending_type=%q narrative_len=%d "+
		"scored=%v destroyed=%v prefall=%v snapshot_bytes=%d",
		seed, a.months, a.endingMonth, a.endingType, len(a.narrative),
		a.endingScored, a.endingDestroy, a.preFallTaken, len(a.snapshot))
	// 只有终局前的 tick 代表「长局月推进」的耗时；终局后继续推进会每月
	// persist 一次 (正常玩法不会发生)，单独报告、不纳入性能判据。
	tickPerf{"service.pre-ending", a.preDurs}.report(t, durationSum(a.preDurs))
	if len(a.postDurs) > 0 {
		t.Logf("service.post-ending: ticks=%d mean=%v total=%v (每月 persist，正常玩法不触发)",
			len(a.postDurs), durationSum(a.postDurs)/time.Duration(len(a.postDurs)), durationSum(a.postDurs))
	}
	if a.snapshot != b.snapshot {
		diffs := jsonDiff(a.snapshot, b.snapshot, 20)
		t.Fatalf("同种子长局双跑不一致 (seed=%d, ending A=%d/B=%d) diff=%v",
			seed, a.endingMonth, b.endingMonth, diffs)
	}
	a.ranges.log(t, "service")
	a.ranges.assertWithin(t, "belief.b", 0, 1)
	a.ranges.assertWithin(t, "belief.permeation", 0, 30)
	a.ranges.assertWithin(t, "prof.suspicion", 0, 1)
	a.ranges.assertWithin(t, "silo.legitimacy", 0, 1.5)
	a.ranges.assertWithin(t, "silo.cohesion", -0.01, 1.5)
	a.ranges.assertWithin(t, "silo.rebellion", -0.01, 1.5)
	a.ranges.assertWithin(t, "silo.blackbox_log", 0, 24)
	a.ranges.assertWithin(t, "silo.blackbox_pending", 0, 12)
	if a.endingMonth > 0 {
		if a.endingType == "" {
			t.Fatal("终局已触发但 VictoryStatus.Type 为空")
		}
		if strings.TrimSpace(a.narrative) == "" {
			t.Fatal("终局已触发但 EndingNarrative 为空")
		}
		if !a.endingScored {
			t.Fatal("终局已触发但 VictoryStatus.Score 为空")
		}
		if b.endingMonth != a.endingMonth || b.endingType != a.endingType {
			t.Fatalf("同种子终局不一致: A=%d/%q B=%d/%q",
				a.endingMonth, a.endingType, b.endingMonth, b.endingType)
		}
	} else {
		t.Logf("注意：%d 月内未触发终局，仅完成长局稳定性与双跑校验", months)
	}
}

// censusRow 是自然终局普查的单局记录。
type censusRow struct {
	route      string
	seed       int64
	month      int
	typ        string
	nar        int
	selected   string
	pool       []string
	exclInPool bool
	exclScore  float64
	resetScore float64
	normalcy   bool
	// 重置链各节点与反制动作是否点火
	nodeCensus      bool
	nodeRequisition bool
	nodeExecution   bool
	nodeCompleted   bool
	offerTaken      bool
	doneTaken       bool
	// v10 仲裁可观测性：池大小、各候选门距、玩家/结构分占比、动作类型分布。
	poolSize    int
	gateGaps    map[string]string
	scoreShares map[string]model.EndingScoreShare
	actionTypes map[string]int
}

// captureCensusEnding 从终局状态回填月份/类型/选择池；tick 为 nil 表示由
// 玩家动作触发，没有当月的 TickResult 叙事。
func captureCensusEnding(target *model.Silo, tick *model.TickResult, month int, rec *censusRow) {
	rec.month = month
	if tick != nil {
		rec.nar = len(tick.EndingNarrative)
	}
	if target.VictoryStatus == nil {
		return
	}
	rec.typ = target.VictoryStatus.Type
	d := target.VictoryStatus.Decision
	if d == nil {
		return
	}
	rec.selected = d.Selected
	rec.pool = append([]string(nil), d.Pool...)
	rec.poolSize = d.PoolSize
	if rec.poolSize == 0 {
		rec.poolSize = len(d.Pool)
	}
	rec.gateGaps = d.GateGaps
	rec.scoreShares = d.ScoreShare
	rec.actionTypes = d.ActionTypes
	for _, outcome := range d.Pool {
		if outcome == endingExclusionist {
			rec.exclInPool = true
		}
	}
	rec.exclScore = d.Scores[endingExclusionist]
	rec.resetScore = d.Scores[endingReset]
}

// TestLongHorizonEndingCensus 常规对局自然终局普查 (opt-in，不判定通过/失败，
// 只输出分布)：多组种子 × 多条路线，统计终局月份与结局类型，用来判断「37 月
// 终局」是个例还是普遍现象。路线用玩家侧真值 Θ 的月度策略近似：
//
//	SILO40_ENDING_SEEDS=6       每组路线使用的种子数 (2300..2300+N-1)
//	SILO40_ENDING_CAP_MONTHS=1200 单局上限；仅作防死循环护栏，不是游戏地平线
//	                            (ADR-0022：不设时长窗口，终局事件发生即结算)
//	SILO40_ENDING_PLAY=zero     zero=零输入；active=每月可点动作卡点到 AP 用尽
func TestLongHorizonEndingCensus(t *testing.T) {
	if os.Getenv("SILO40_LONG_HORIZON") == "" {
		t.Skip("set SILO40_LONG_HORIZON=1 to run the ending census")
	}
	seeds := longHorizonEnvInt(t, "SILO40_ENDING_SEEDS", 5)
	capMonths := longHorizonEnvInt(t, "SILO40_ENDING_CAP_MONTHS", 1200)
	playMode := strings.TrimSpace(os.Getenv("SILO40_ENDING_PLAY"))
	if playMode == "" {
		playMode = "zero"
	}
	if playMode != "zero" && playMode != "active" {
		t.Fatalf("invalid SILO40_ENDING_PLAY=%q (want zero|active)", playMode)
	}
	t.Logf("census mode: seeds=%d cap_months=%d play=%s", seeds, capMonths, playMode)
	routes := []struct {
		name      string
		hold      float64
		archetype string
	}{
		{"compliant-0.30", 0.30, ""},
		{"status-quo-0.60", 0.60, ""},
		{"defiant-0.85", 0.85, ""},
		{"natural", math.NaN(), ""},
		{"bedrock", math.NaN(), engine.ArchetypeBedrock},
		{"rift", math.NaN(), engine.ArchetypeRift},
		{"famine", math.NaN(), engine.ArchetypeFamine},
	}
	var rows []censusRow
	for _, r := range routes {
		for i := 0; i < seeds; i++ {
			seed := int64(2300 + i)
			var svc *GameService
			if r.archetype == "" {
				svc = newAcceptanceGame(t, seed)
			} else {
				svc = newGatedService(t, filepath.Join(t.TempDir(),
					fmt.Sprintf("census-%s-%d.db", r.archetype, seed)))
				req := threeSiloArchetypeRequest(seed, r.archetype)
				req.Silo1BlackBox = true
				if _, err := svc.CreateGame(req); err != nil {
					t.Fatalf("create %s game seed=%d: %v", r.archetype, seed, err)
				}
			}
			target := svc.silo
			rec := censusRow{route: r.name, seed: seed}
			for m := 1; m <= capMonths; m++ {
				if !math.IsNaN(r.hold) && target.BlackBox.Initialized {
					target.BlackBox.Theta = r.hold
				}
				tick := acceptancePassMonth(t, svc)
				if tick.GameOver {
					captureCensusEnding(target, tick, m, &rec)
					break
				}
				if playMode == "active" {
					playCensusMonth(t, svc, m)
					if svc.gameOver() {
						captureCensusEnding(target, nil, m, &rec)
						break
					}
				}
			}
			rec.normalcy = contentTriggered(svc, normalcyFactKey)
			rec.nodeCensus = contentTriggered(svc, "special:reset_omen_census")
			rec.nodeRequisition = contentTriggered(svc, "crisis:reset_omen_requisition")
			rec.nodeExecution = contentTriggered(svc, "crisis:reset_execution")
			rec.nodeCompleted = contentTriggered(svc, resetFactKey)
			rec.offerTaken = contentTriggered(svc, "player_action:RESET_COUNTERMEASURE_OFFER")
			rec.doneTaken = contentTriggered(svc, "player_action:reset_countermeasure_done")
			rows = append(rows, rec)
			t.Logf("census: route=%-16s seed=%d ending_month=%d type=%q narrative_len=%d "+
				"selected=%q pool=%v pool_size=%d excl_in_pool=%v scores{EXCLUSIONIST:%.2f RESET:%.2f} normalcy_fired=%v "+
				"reset_chain{census:%v requisition:%v execution:%v completed:%v offer:%v done:%v}",
				rec.route, rec.seed, rec.month, rec.typ, rec.nar,
				rec.selected, rec.pool, rec.poolSize, rec.exclInPool, rec.exclScore, rec.resetScore, rec.normalcy,
				rec.nodeCensus, rec.nodeRequisition, rec.nodeExecution, rec.nodeCompleted, rec.offerTaken, rec.doneTaken)
			t.Logf("census arb: route=%-16s seed=%d pool_size=%d score_share=%v gate_gaps=%v actions=%v",
				rec.route, rec.seed, rec.poolSize, rec.scoreShares, rec.gateGaps, rec.actionTypes)
		}
	}
	// 汇总：整体月份分布 + 类型分布 + 各路线中位数。
	var months []int
	typeCount := map[string]int{}
	censored := 0
	byRoute := map[string][]int{}
	for _, rec := range rows {
		if rec.month == 0 {
			censored++
			continue
		}
		months = append(months, rec.month)
		typeCount[rec.typ]++
		byRoute[rec.route] = append(byRoute[rec.route], rec.month)
	}
	sort.Ints(months)
	median := func(xs []int) int {
		if len(xs) == 0 {
			return 0
		}
		sort.Ints(xs)
		return xs[(len(xs)-1)/2]
	}
	if len(months) > 0 {
		t.Logf("census overall: games=%d ended=%d censored=%d min=%d median=%d max=%d",
			len(rows), len(months), censored, months[0], median(months), months[len(months)-1])
	} else {
		t.Logf("census overall: games=%d ended=0 censored=%d", len(rows), censored)
	}
	for _, r := range routes {
		ms := byRoute[r.name]
		t.Logf("census route %-16s ended=%d/%d median_month=%d",
			r.name, len(ms), seeds, median(ms))
	}
	types := make([]string, 0, len(typeCount))
	for typ := range typeCount {
		types = append(types, typ)
	}
	sort.Strings(types)
	for _, typ := range types {
		t.Logf("census type %-16s count=%d", typ, typeCount[typ])
	}
	// 重置链各节点点火率 (分母=全部对局，含 censored)。
	count := func(f func(censusRow) bool) int {
		n := 0
		for _, rec := range rows {
			if f(rec) {
				n++
			}
		}
		return n
	}
	t.Logf("census reset_chain ignition over %d games: census=%d requisition=%d execution=%d completed=%d offer=%d done=%d",
		len(rows),
		count(func(r censusRow) bool { return r.nodeCensus }),
		count(func(r censusRow) bool { return r.nodeRequisition }),
		count(func(r censusRow) bool { return r.nodeExecution }),
		count(func(r censusRow) bool { return r.nodeCompleted }),
		count(func(r censusRow) bool { return r.offerTaken }),
		count(func(r censusRow) bool { return r.doneTaken }))
	logCensusArbitration(t, rows)
}

// censusArbitrationSummary 汇总仲裁可观测性：池大小直方图、单候选局数、
// 选中结局的玩家/结构分占比，以及动作类型总量。它把"加权没真正竞争过"
// 从单局日志提升为一行可扫读的总体信号。
type censusArbitrationSummary struct {
	poolSizeHist   map[int]int
	singlePool     int
	playerShares   []float64
	structuralOnly int
	actionTotals   map[string]int
}

func summarizeCensusArbitration(rows []censusRow) censusArbitrationSummary {
	sum := censusArbitrationSummary{
		poolSizeHist: map[int]int{},
		actionTotals: map[string]int{},
	}
	for _, rec := range rows {
		sum.poolSizeHist[rec.poolSize]++
		if rec.poolSize == 1 {
			sum.singlePool++
		}
		if share, ok := rec.scoreShares[rec.selected]; ok {
			sum.playerShares = append(sum.playerShares, share.PlayerShare)
			if share.Structural > 0 && share.Player == 0 {
				sum.structuralOnly++
			}
		}
		for typ, n := range rec.actionTypes {
			sum.actionTotals[typ] += n
		}
	}
	return sum
}

// logCensusArbitration 输出仲裁可观测性汇总 (零输入局动作类型为空)。
func logCensusArbitration(t *testing.T, rows []censusRow) {
	t.Helper()
	sum := summarizeCensusArbitration(rows)
	sizes := make([]int, 0, len(sum.poolSizeHist))
	for size := range sum.poolSizeHist {
		sizes = append(sizes, size)
	}
	sort.Ints(sizes)
	hist := map[string]int{}
	for _, size := range sizes {
		hist[fmt.Sprintf("pool=%d", size)] = sum.poolSizeHist[size]
	}
	t.Logf("census arbitration: games=%d single_pool=%d pool_size_hist=%v structural_only_selected=%d player_share=%v",
		len(rows), sum.singlePool, hist, sum.structuralOnly, ratioStats(sum.playerShares))
	t.Logf("census action types: %v", sum.actionTotals)
}

// ratioStats 给出占比序列的 min/median/max (空序列返回 nil)。
func ratioStats(xs []float64) map[string]float64 {
	if len(xs) == 0 {
		return nil
	}
	sorted := append([]float64(nil), xs...)
	sort.Float64s(sorted)
	return map[string]float64{
		"min":    sorted[0],
		"median": sorted[(len(sorted)-1)/2],
		"max":    sorted[len(sorted)-1],
	}
}

// playCensusMonth 按「可点动作卡点到 AP 用尽」的脚本推进当月：只执行
// 无时长动作 (gather/share/PLAYER_EVENT)，避免内部月推进打乱普查的月份计数。
// 优先级：先接动作卡 (PLAYER_EVENT)，再分享可分享事实，最后才探查补料——
// 纯按 AP 从低到高点击会让玩家一路探查、永远攒不够分享所需 AP。
func playCensusMonth(t *testing.T, svc *GameService, month int) {
	t.Helper()
	for i := 0; i < 200; i++ {
		if svc.gameOver() {
			return
		}
		ap := svc.agent.ActionPoints
		var best model.AgentAction
		bestPri, bestCost := 99, 0
		found := false
		for _, meta := range svc.availablePlayerActions() {
			if !meta.Enabled || meta.DurationMonths > 0 || float64(meta.APCost) > ap {
				continue
			}
			action, ok := censusActionFor(svc, meta, month)
			if !ok {
				continue
			}
			pri := censusActionPriority(meta.ActionType)
			if !found || pri < bestPri || (pri == bestPri && meta.APCost < bestCost) {
				best, bestPri, bestCost, found = action, pri, meta.APCost, true
			}
		}
		if !found {
			return
		}
		outcome, err := svc.ExecuteAction(best)
		if err != nil || outcome == nil || !outcome.Result.Executed {
			return
		}
		if svc.agent.ActionPoints >= ap {
			return
		}
	}
}

// censusActionPriority 越小越先做：动作卡 > 分享 > 探查。
func censusActionPriority(t model.AgentActionType) int {
	switch t {
	case model.ActionPlayerEvent:
		return 0
	case model.ActionShareInfo:
		return 1
	case model.ActionGatherInfo, model.ActionSilentProbe:
		return 2
	}
	return 99
}

// censusActionFor 把动作卡映射成可执行动作；无法解析目标/碎片的返回 false。
func censusActionFor(svc *GameService, meta model.PlayerActionMeta, month int) (model.AgentAction, bool) {
	switch meta.ActionType {
	case model.ActionPlayerEvent:
		return model.AgentAction{Type: model.ActionPlayerEvent, ActionID: meta.ID}, true
	case model.ActionGatherInfo, model.ActionSilentProbe:
		dept := censusRotatingDept(svc, month)
		if dept == "" {
			return model.AgentAction{}, false
		}
		return model.AgentAction{Type: meta.ActionType, TargetDept: dept}, true
	case model.ActionShareInfo:
		for offset := 0; offset < len(svc.silo.Professions); offset++ {
			dept := censusRotatingDept(svc, month+offset)
			prof := departmentByAddress(svc.silo, dept)
			fragment, ok := strongestShareableFactFor(svc.agent, prof)
			if !ok {
				continue
			}
			return model.AgentAction{
				Type:        model.ActionShareInfo,
				TargetDept:  dept,
				FragmentIds: []string{fragment},
			}, true
		}
	}
	return model.AgentAction{}, false
}

// censusRotatingDept 按月轮换部门，避免脚本玩家把所有探索压在单一部门上。
func censusRotatingDept(svc *GameService, month int) string {
	if len(svc.silo.Professions) == 0 {
		return ""
	}
	idx := (month - 1) % len(svc.silo.Professions)
	if idx < 0 {
		idx = 0
	}
	return svc.silo.Professions[idx].Name
}

// TestLongHorizonEndingCensusClickAll 用“正常玩家”策略做结局可达性普查：
// 每月先把所有可点动作卡按确定性顺序点到 AP 用尽，再推进一月。5 种子 ×
// 7 路线，上限 240 月；另跑同批种子的零输入对照，确认零输入仍稳定落在
// RESET。输出各结局类型次数、月份分布与各路线分布。
//
//	SILO40_LONG_HORIZON=1
//	SILO40_ENDING_SEEDS=5
//	SILO40_ENDING_CAP_MONTHS=1200  仅作防死循环护栏，不是游戏地平线 (ADR-0022)
func TestLongHorizonEndingCensusClickAll(t *testing.T) {
	if os.Getenv("SILO40_LONG_HORIZON") == "" {
		t.Skip("set SILO40_LONG_HORIZON=1 to run the ending census")
	}
	seeds := longHorizonEnvInt(t, "SILO40_ENDING_SEEDS", 5)
	capMonths := longHorizonEnvInt(t, "SILO40_ENDING_CAP_MONTHS", 1200)
	routes := []struct {
		name      string
		hold      float64
		archetype string
	}{
		{"compliant-0.30", 0.30, ""},
		{"status-quo-0.60", 0.60, ""},
		{"defiant-0.85", 0.85, ""},
		{"natural", math.NaN(), ""},
		{"bedrock", math.NaN(), engine.ArchetypeBedrock},
		{"rift", math.NaN(), engine.ArchetypeRift},
		{"famine", math.NaN(), engine.ArchetypeFamine},
	}
	type rec struct {
		route, typ string
		seed       int64
		month      int
		actions    int
		// v10 仲裁可观测性。
		selected    string
		poolSize    int
		gateGaps    map[string]string
		scoreShares map[string]model.EndingScoreShare
		actionTypes map[string]int
	}
	var rows []rec
	for _, r := range routes {
		for i := 0; i < seeds; i++ {
			seed := int64(2300 + i)
			var svc *GameService
			if r.archetype == "" {
				svc = newAcceptanceGame(t, seed)
			} else {
				svc = newGatedService(t, filepath.Join(t.TempDir(),
					fmt.Sprintf("census-click-%s-%d.db", r.archetype, seed)))
				req := threeSiloArchetypeRequest(seed, r.archetype)
				req.Silo1BlackBox = true
				if _, err := svc.CreateGame(req); err != nil {
					t.Fatalf("create %s game seed=%d: %v", r.archetype, seed, err)
				}
			}
			target := svc.silo
			one := rec{route: r.name, seed: seed}
			for m := 1; m <= capMonths; m++ {
				if !math.IsNaN(r.hold) && target.BlackBox.Initialized {
					target.BlackBox.Theta = r.hold
				}
				one.actions += clickAllActionCards(t, svc)
				if svc.gameOver() {
					one.month = m
					break
				}
				tick := acceptancePassMonth(t, svc)
				if tick.GameOver {
					one.month = m
					break
				}
			}
			if target.VictoryStatus != nil {
				one.typ = target.VictoryStatus.Type
				if d := target.VictoryStatus.Decision; d != nil {
					one.selected = d.Selected
					one.poolSize = d.PoolSize
					if one.poolSize == 0 {
						one.poolSize = len(d.Pool)
					}
					one.gateGaps = d.GateGaps
					one.scoreShares = d.ScoreShare
					one.actionTypes = d.ActionTypes
				}
			}
			rows = append(rows, one)
			t.Logf("census-click: route=%-16s seed=%d ending_month=%d type=%q actions=%d pool_size=%d reset_countermeasure=%v",
				one.route, one.seed, one.month, one.typ, one.actions, one.poolSize,
				contentTriggered(svc, "player_action:reset_countermeasure_done"))
			t.Logf("census-click arb: route=%-16s seed=%d score_share=%v gate_gaps=%v actions_by_type=%v",
				one.route, one.seed, one.scoreShares, one.gateGaps, one.actionTypes)
		}
	}

	// 零输入对照：同批种子，不点任何动作。
	zeroTypes := map[string]int{}
	zeroMonths := map[string][]int{}
	for i := 0; i < seeds; i++ {
		seed := int64(2300 + i)
		svc := newAcceptanceGame(t, seed)
		target := svc.silo
		month := 0
		for m := 1; m <= capMonths; m++ {
			tick := acceptancePassMonth(t, svc)
			if tick.GameOver {
				month = m
				break
			}
		}
		typ := ""
		poolSize := 0
		var gaps map[string]string
		if target.VictoryStatus != nil {
			typ = target.VictoryStatus.Type
			if d := target.VictoryStatus.Decision; d != nil {
				poolSize = d.PoolSize
				if poolSize == 0 {
					poolSize = len(d.Pool)
				}
				gaps = d.GateGaps
			}
		}
		zeroTypes[typ]++
		zeroMonths[typ] = append(zeroMonths[typ], month)
		t.Logf("census-click zero-input: seed=%d ending_month=%d type=%q pool_size=%d gate_gaps=%v", seed, month, typ, poolSize, gaps)
	}

	summarize := func(label string, rs []rec) {
		typeCount := map[string]int{}
		typeMonths := map[string][]int{}
		ended, censored := 0, 0
		var all []int
		for _, x := range rs {
			if x.month == 0 {
				censored++
				continue
			}
			ended++
			all = append(all, x.month)
			typeCount[x.typ]++
			typeMonths[x.typ] = append(typeMonths[x.typ], x.month)
		}
		sort.Ints(all)
		median := func(xs []int) int {
			if len(xs) == 0 {
				return 0
			}
			sort.Ints(xs)
			return xs[(len(xs)-1)/2]
		}
		t.Logf("census-click overall: games=%d ended=%d censored=%d min=%d median=%d max=%d",
			len(rs), ended, censored, firstInt(all), median(all), lastInt(all))
		types := make([]string, 0, len(typeCount))
		for typ := range typeCount {
			types = append(types, typ)
		}
		sort.Strings(types)
		for _, typ := range types {
			ms := typeMonths[typ]
			sort.Ints(ms)
			t.Logf("census-click type %-16s count=%d months_min=%d months_median=%d months_max=%d",
				typ, typeCount[typ], ms[0], median(ms), ms[len(ms)-1])
		}
	}
	summarize("routes", rows)
	arbRows := make([]censusRow, 0, len(rows))
	for _, x := range rows {
		arbRows = append(arbRows, censusRow{
			route: x.route, seed: x.seed, typ: x.typ, selected: x.selected,
			poolSize: x.poolSize, gateGaps: x.gateGaps,
			scoreShares: x.scoreShares, actionTypes: x.actionTypes,
		})
	}
	logCensusArbitration(t, arbRows)

	types := make([]string, 0, len(zeroTypes))
	for typ := range zeroTypes {
		types = append(types, typ)
	}
	sort.Strings(types)
	for _, typ := range types {
		ms := zeroMonths[typ]
		sort.Ints(ms)
		t.Logf("census-click zero-input type %-16s count=%d months=%v", typ, zeroTypes[typ], ms)
	}
}

func firstInt(xs []int) int {
	if len(xs) == 0 {
		return 0
	}
	return xs[0]
}

func lastInt(xs []int) int {
	if len(xs) == 0 {
		return 0
	}
	return xs[len(xs)-1]
}

// clickAllActionCards 是“正常玩家”的确定性策略：按 state.available_actions
// 的顺序，反复点第一张 Enabled 且 AP 足够的卡，直到没有可点的卡。需要目标的
// 内置动作取第一个部门/资源；SHARE_INFO 取第一份已知碎片。没有真正执行
// （Executed=false）的卡本回合不再重试，避免原地打转。
func clickAllActionCards(t *testing.T, svc *GameService) int {
	t.Helper()
	executed := 0
	deptIdx, fragIdx := 0, 0
	failed := map[string]bool{}
	for guard := 0; guard < 32; guard++ {
		state, err := svc.GetState()
		if err != nil || state.GameOver {
			return executed
		}
		var candidates []*model.PlayerActionMeta
		for i := range state.AvailableActions {
			a := &state.AvailableActions[i]
			if !a.Enabled || float64(a.APCost) > svc.agent.ActionPoints || failed[a.ID] {
				continue
			}
			if a.ActionType == model.ActionShareInfo && len(state.Agent.KnownFragments) == 0 {
				continue
			}
			candidates = append(candidates, a)
		}
		if len(candidates) == 0 {
			return executed
		}
		// 玩家先点事件卡与分享，再点建联/职业等付费卡，最后才是探查：
		// 否则每月恢复的 AP 会被第一张探查卡吃光，反制所需的分享永远轮不到。
		sort.SliceStable(candidates, func(i, j int) bool {
			pi, pj := clickCardPriority(candidates[i].ActionType), clickCardPriority(candidates[j].ActionType)
			if pi != pj {
				return pi < pj
			}
			return candidates[i].APCost < candidates[j].APCost
		})
		pick := candidates[0]
		act := actionForCard(svc, *pick, state, deptIdx, fragIdx)
		outcome, err := svc.ExecuteAction(act)
		if err != nil || outcome == nil || !outcome.Result.Executed {
			// 执行失败（含目标无效、卡已消耗等）：本回合不再重试。
			failed[pick.ID] = true
			continue
		}
		executed++
		// 每张卡本回合只点一次，按优先级走完整轮；否则第一张付费卡会把
		// AP 全部吃掉，后面的分享/接单永远轮不到。
		failed[pick.ID] = true
		// 正常玩家会把副本轮流交给不同部门/不同碎片，而不是反复塞给同一个人；
		// 这决定 RESET 反制能否真正完成。
		if pick.ActionType == model.ActionShareInfo {
			deptIdx++
			fragIdx++
		} else if pick.TargetType == "DEPT" || pick.TargetType == "DEPARTMENT" || pick.TargetType == "PROFESSION" {
			deptIdx++
		}
	}
	return executed
}

// clickCardPriority 是“点满 AP”策略的确定性排序：事件卡 > 分享 > 其他付费
// 动作 > 探查。探查放最后，避免它每月独吞恢复的 AP。
func clickCardPriority(t model.AgentActionType) int {
	switch t {
	case model.ActionPlayerEvent:
		return 0
	case model.ActionShareInfo:
		return 1
	case model.ActionGatherInfo, model.ActionSilentProbe:
		return 3
	}
	return 2
}

func actionForCard(svc *GameService, meta model.PlayerActionMeta, state *model.GameState, deptIdx, fragIdx int) model.AgentAction {
	act := model.AgentAction{Type: meta.ActionType, Cost: float64(meta.APCost)}
	switch meta.ActionType {
	case model.ActionPlayerEvent, model.ActionSilo1Operation, model.ActionStationOperation:
		act.ActionID = meta.ID
	case model.ActionProfession:
		act.ProfessionAction = meta.ID
	case model.ActionShareInfo:
		// 正常玩家会挑一个确实还能接收的部门与碎片，而不是把同一条信息
		// 反复塞给已经知道的人（那会 Executed=false，分享永远不计入）。
		n := len(svc.silo.Professions)
		for offset := 0; offset < n; offset++ {
			prof := &svc.silo.Professions[(deptIdx+offset)%n]
			if fragment, ok := strongestShareableFactFor(svc.agent, prof); ok {
				act.TargetDept = prof.Name
				act.FragmentIds = []string{fragment}
				return act
			}
		}
	}
	if meta.TargetType == "DEPT" || meta.TargetType == "DEPARTMENT" || meta.TargetType == "PROFESSION" {
		if n := len(state.Silo.Professions); n > 0 {
			act.TargetDept = state.Silo.Professions[deptIdx%n].Name
		}
	}
	if meta.TargetType == "RESOURCE" {
		for _, res := range state.Silo.Resources {
			if res.Amount > 0 {
				act.ResourceTarget = res.Type
				break
			}
		}
	}
	return act
}

// TestLongHorizonEndingCensusClickAll 用“正常玩家”策略做结局可达性普查：
// 每月先把所有可点动作卡按确定性顺序点到 AP 用尽，再推进一月。5 种子 ×
// 7 路线，上限 240 月；另跑同批种子的零输入对照，确认零输入仍稳定落在
// RESET。输出各结局类型次数、月份分布与各路线分布。
//
//	SILO40_LONG_HORIZON=1
//	SILO40_ENDING_SEEDS=5
//	SILO40_ENDING_CAP_MONTHS=240
func TestLongHorizonEndingCensusClickAll(t *testing.T) {
	if os.Getenv("SILO40_LONG_HORIZON") == "" {
		t.Skip("set SILO40_LONG_HORIZON=1 to run the ending census")
	}
	seeds := longHorizonEnvInt(t, "SILO40_ENDING_SEEDS", 5)
	capMonths := longHorizonEnvInt(t, "SILO40_ENDING_CAP_MONTHS", 240)
	routes := []struct {
		name      string
		hold      float64
		archetype string
	}{
		{"compliant-0.30", 0.30, ""},
		{"status-quo-0.60", 0.60, ""},
		{"defiant-0.85", 0.85, ""},
		{"natural", math.NaN(), ""},
		{"bedrock", math.NaN(), engine.ArchetypeBedrock},
		{"rift", math.NaN(), engine.ArchetypeRift},
		{"famine", math.NaN(), engine.ArchetypeFamine},
	}
	type rec struct {
		route, typ string
		seed       int64
		month      int
		actions    int
	}
	var rows []rec
	for _, r := range routes {
		for i := 0; i < seeds; i++ {
			seed := int64(2300 + i)
			var svc *GameService
			if r.archetype == "" {
				svc = newAcceptanceGame(t, seed)
			} else {
				svc = newGatedService(t, filepath.Join(t.TempDir(),
					fmt.Sprintf("census-click-%s-%d.db", r.archetype, seed)))
				req := threeSiloArchetypeRequest(seed, r.archetype)
				req.Silo1BlackBox = true
				if _, err := svc.CreateGame(req); err != nil {
					t.Fatalf("create %s game seed=%d: %v", r.archetype, seed, err)
				}
			}
			target := svc.silo
			one := rec{route: r.name, seed: seed}
			for m := 1; m <= capMonths; m++ {
				if !math.IsNaN(r.hold) && target.BlackBox.Initialized {
					target.BlackBox.Theta = r.hold
				}
				one.actions += clickAllActionCards(t, svc)
				if svc.gameOver() {
					one.month = m
					break
				}
				tick := acceptancePassMonth(t, svc)
				if tick.GameOver {
					one.month = m
					break
				}
			}
			if target.VictoryStatus != nil {
				one.typ = target.VictoryStatus.Type
			}
			rows = append(rows, one)
			t.Logf("census-click: route=%-16s seed=%d ending_month=%d type=%q actions=%d reset_countermeasure=%v",
				one.route, one.seed, one.month, one.typ, one.actions,
				contentTriggered(svc, "player_action:reset_countermeasure_done"))
		}
	}

	// 零输入对照：同批种子，不点任何动作。
	zeroTypes := map[string]int{}
	zeroMonths := map[string][]int{}
	for i := 0; i < seeds; i++ {
		seed := int64(2300 + i)
		svc := newAcceptanceGame(t, seed)
		target := svc.silo
		month := 0
		for m := 1; m <= capMonths; m++ {
			tick := acceptancePassMonth(t, svc)
			if tick.GameOver {
				month = m
				break
			}
		}
		typ := ""
		if target.VictoryStatus != nil {
			typ = target.VictoryStatus.Type
		}
		zeroTypes[typ]++
		zeroMonths[typ] = append(zeroMonths[typ], month)
		t.Logf("census-click zero-input: seed=%d ending_month=%d type=%q", seed, month, typ)
	}

	summarize := func(label string, rs []rec) {
		typeCount := map[string]int{}
		typeMonths := map[string][]int{}
		ended, censored := 0, 0
		var all []int
		for _, x := range rs {
			if x.month == 0 {
				censored++
				continue
			}
			ended++
			all = append(all, x.month)
			typeCount[x.typ]++
			typeMonths[x.typ] = append(typeMonths[x.typ], x.month)
		}
		sort.Ints(all)
		median := func(xs []int) int {
			if len(xs) == 0 {
				return 0
			}
			sort.Ints(xs)
			return xs[(len(xs)-1)/2]
		}
		t.Logf("census-click overall: games=%d ended=%d censored=%d min=%d median=%d max=%d",
			len(rs), ended, censored, firstInt(all), median(all), lastInt(all))
		types := make([]string, 0, len(typeCount))
		for typ := range typeCount {
			types = append(types, typ)
		}
		sort.Strings(types)
		for _, typ := range types {
			ms := typeMonths[typ]
			sort.Ints(ms)
			t.Logf("census-click type %-16s count=%d months_min=%d months_median=%d months_max=%d",
				typ, typeCount[typ], ms[0], median(ms), ms[len(ms)-1])
		}
	}
	summarize("routes", rows)

	types := make([]string, 0, len(zeroTypes))
	for typ := range zeroTypes {
		types = append(types, typ)
	}
	sort.Strings(types)
	for _, typ := range types {
		ms := zeroMonths[typ]
		sort.Ints(ms)
		t.Logf("census-click zero-input type %-16s count=%d months=%v", typ, zeroTypes[typ], ms)
	}
}

func firstInt(xs []int) int {
	if len(xs) == 0 {
		return 0
	}
	return xs[0]
}

func lastInt(xs []int) int {
	if len(xs) == 0 {
		return 0
	}
	return xs[len(xs)-1]
}

// clickAllActionCards 是“正常玩家”的确定性策略：按 state.available_actions
// 的顺序，反复点第一张 Enabled 且 AP 足够的卡，直到没有可点的卡。需要目标的
// 内置动作取第一个部门/资源；SHARE_INFO 取第一份已知碎片。失败或 0 AP 的卡
// 本回合不再重试，避免原地打转。
func clickAllActionCards(t *testing.T, svc *GameService) int {
	t.Helper()
	executed := 0
	deptIdx, fragIdx := 0, 0
	failed := map[string]bool{}
	for guard := 0; guard < 32; guard++ {
		state, err := svc.GetState()
		if err != nil || state.GameOver {
			return executed
		}
		var pick *model.PlayerActionMeta
		for i := range state.AvailableActions {
			a := &state.AvailableActions[i]
			if !a.Enabled || float64(a.APCost) > svc.agent.ActionPoints || failed[a.ID] {
				continue
			}
			if a.ActionType == model.ActionShareInfo && len(state.Agent.KnownFragments) == 0 {
				continue
			}
			pick = a
			break
		}
		if pick == nil {
			return executed
		}
		act := actionForCard(*pick, state, deptIdx, fragIdx)
		if _, err := svc.ExecuteAction(act); err != nil {
			failed[pick.ID] = true
			continue
		}
		executed++
		// 正常玩家会把副本轮流交给不同部门/不同碎片，而不是反复塞给同一个人；
		// 这决定 RESET 反制能否真正完成。
		if pick.ActionType == model.ActionShareInfo {
			deptIdx++
			fragIdx++
		} else if pick.TargetType == "DEPARTMENT" || pick.TargetType == "PROFESSION" {
			deptIdx++
		}
		if act.Cost <= 0 {
			failed[pick.ID] = true
		}
	}
	return executed
}

func actionForCard(meta model.PlayerActionMeta, state *model.GameState, deptIdx, fragIdx int) model.AgentAction {
	act := model.AgentAction{Type: meta.ActionType, Cost: float64(meta.APCost)}
	switch meta.ActionType {
	case model.ActionPlayerEvent, model.ActionSilo1Operation, model.ActionStationOperation:
		act.ActionID = meta.ID
	case model.ActionProfession:
		act.ProfessionAction = meta.ID
	case model.ActionShareInfo:
		frags := state.Agent.KnownFragments
		act.FragmentIds = []string{frags[fragIdx%len(frags)]}
	}
	if meta.TargetType == "DEPARTMENT" || meta.TargetType == "PROFESSION" {
		if n := len(state.Silo.Professions); n > 0 {
			act.TargetDept = state.Silo.Professions[deptIdx%n].Name
		}
	}
	if meta.TargetType == "RESOURCE" {
		for _, res := range state.Silo.Resources {
			if res.Amount > 0 {
				act.ResourceTarget = res.Type
				break
			}
		}
	}
	return act
}

func longHorizonEnvInt(t *testing.T, key string, def int) int {
	t.Helper()
	raw := os.Getenv(key)
	if raw == "" {
		return def
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		t.Fatalf("invalid %s=%q", key, raw)
	}
	return n
}

// TestLongHorizonDestructionAnchorSettlement 长局推进到几十年后把 1 号堡推到
// 覆灭锚点 (Alive=false + Silo1Destroyed + 开放遗产快照)，确认终局结算仍会在
// 锚点当月触发。终局类型由加权结算决定 (本场景为 RESET，也可能是 DEATH)，
// 这里只断言「结算确实发生且完整」，不锁定具体结局。
// 正常玩法不会逐月清 VictoryStatus；这里为了把长局维持到指定月份再触发覆灭，
// 属于沙箱式压力测试。
func TestLongHorizonDestructionAnchorSettlement(t *testing.T) {
	months := longHorizonMonths(t)
	if months > 600 {
		months = 600 // 该场景逐月压住常规结局，50 年足以代表长程
	}
	svc := newAcceptanceGame(t, longHorizonSeed(t))
	target := svc.silo
	hold := longHorizonHoldTheta(t)
	for m := 1; m <= months; m++ {
		if !math.IsNaN(hold) && target.BlackBox.Initialized {
			target.BlackBox.Theta = hold
		}
		acceptancePassMonth(t, svc)
		target.VictoryStatus = nil // 沙箱：压住常规结局，维持长局
	}
	svc.world.Silo1.Alive = false
	target.Silo1Destroyed = true
	target.PreFallSnapshot = model.PreFallIdeologySnapshot{
		Taken:         true,
		OpenQualified: true,
		DominantAxis:  model.IdeologyProForeign,
	}
	tick := acceptancePassMonth(t, svc)
	if !svc.gameOver() || target.VictoryStatus == nil || target.VictoryStatus.Type == "" {
		t.Fatalf("覆灭锚点未结算: gameOver=%v status=%+v", svc.gameOver(), target.VictoryStatus)
	}
	if strings.TrimSpace(tick.EndingNarrative) == "" {
		t.Fatal("覆灭结算已触发但 EndingNarrative 为空")
	}
	if !svc.world.Flags[model.WorldFlagSilo1Destroyed] {
		t.Fatal("覆灭结算未写入 WorldFlagSilo1Destroyed")
	}
	t.Logf("destruction anchor: months=%d type=%q narrative_len=%d world_flag=%v",
		months, target.VictoryStatus.Type, len(tick.EndingNarrative),
		svc.world.Flags[model.WorldFlagSilo1Destroyed])
}

// jsonDiff 递归比较两份 JSON，返回前 limit 条差异的路径与取值。
func jsonDiff(a, b string, limit int) []string {
	var va, vb interface{}
	if err := json.Unmarshal([]byte(a), &va); err != nil {
		return []string{"unmarshal A: " + err.Error()}
	}
	if err := json.Unmarshal([]byte(b), &vb); err != nil {
		return []string{"unmarshal B: " + err.Error()}
	}
	var out []string
	var walk func(path string, x, y interface{})
	walk = func(path string, x, y interface{}) {
		if len(out) >= limit {
			return
		}
		switch xv := x.(type) {
		case map[string]interface{}:
			yv, ok := y.(map[string]interface{})
			if !ok {
				out = append(out, fmt.Sprintf("%s: type %T vs %T", path, x, y))
				return
			}
			keys := map[string]bool{}
			for k := range xv {
				keys[k] = true
			}
			for k := range yv {
				keys[k] = true
			}
			sorted := make([]string, 0, len(keys))
			for k := range keys {
				sorted = append(sorted, k)
			}
			sort.Strings(sorted)
			for _, k := range sorted {
				if len(out) >= limit {
					return
				}
				walk(path+"."+k, xv[k], yv[k])
			}
		case []interface{}:
			yv, ok := y.([]interface{})
			if !ok || len(xv) != len(yv) {
				out = append(out, fmt.Sprintf("%s: len %d vs %v", path, len(xv), y))
				return
			}
			for i := range xv {
				if len(out) >= limit {
					return
				}
				walk(fmt.Sprintf("%s[%d]", path, i), xv[i], yv[i])
			}
		default:
			if fmt.Sprint(x) != fmt.Sprint(y) {
				out = append(out, fmt.Sprintf("%s: %v vs %v", path, x, y))
			}
		}
	}
	walk("$", va, vb)
	if len(out) == 0 {
		out = append(out, "no structural diff (whitespace/ordering only)")
	}
	return out
}

func durationSum(d []time.Duration) time.Duration {
	var sum time.Duration
	for _, v := range d {
		sum += v
	}
	return sum
}
