package service

// 只读时钟解剖 harness（SPEC L4 完成判据 5；31 号卷 §12 的复跑入口）。
//
// 默认不跑，门控：
//
//	SILO40_CLOCK_ANATOMY=1 GOGC=50 GOMEMLIMIT=4GiB go test ./internal/service \
//	  -run TestClockAnatomy -count=1 -p 1 -timeout 120m -v
//
// 可选落盘：SILO40_CLOCK_ANATOMY_OUT=<abs.jsonl>。JSONL，每行一局，逐局
// 追加；开跑时清空该文件，因此文件行数恒等于本次已完成的局数——即使被
// -timeout 杀掉，已完成局仍可用于统计部分矩阵。
//
// 矩阵 29 种子 × 4 策略 = 116 局（≥58）。种子集与 TestEscapeAcceptanceDump
// 一致：2401–2430 除 2410（越岭线验收扫种子，便于跨卷对齐）：
//   - idle：零输入；
//   - click-v{0,1,2}：每月按 clickCardPriority 点满可用动作，互斥组按 variant
//     轮换（复用 anchorSpikeClickMonth 的确定性策略，不引入新随机源）。
//
// 输出四类读数：
//   - 结算月 P10/P50/P90；censored 如实计数（撞 acceptanceMaxMonths 护栏的局
//     不计入分位数，单独列出种子）；
//   - 内容利用率 = 已触发定义 / 已加载定义，按 source group 分解，并给出
//     「结算月 − 最后一条内容点火月」的空转月数；
//   - AP 闭合度 = 当月已花 AP / 当月起始 AP（只统计点击策略）。注意 ADR-0023
//     开发期玩家 AP=10000，这是结构读数，不是平衡结论；
//   - 终局诱因占比 = 资格达成 / 硬事实 / 时限（TIME）三类。
//
// 只读：真实三堡新局、真实内容与门控，只 PassTime(1) 和可用动作；不白盒注入
// 状态、不改常数、不新增随机源。

import (
	"encoding/json"
	"math"
	"math/rand"
	"os"
	"sort"
	"testing"
)

// clockAnatomySeeds 与 TestEscapeAcceptanceDump 的扫种子清单保持一致
// （2401–2430 除 2410），避免两套矩阵各养一套种子。
var clockAnatomySeeds = []int64{
	2401,
	2402, 2403, 2404, 2405, 2406, 2407, 2408, 2409,
	2411, 2412, 2413, 2414, 2415, 2416, 2417, 2418,
	2419, 2420, 2421, 2422, 2423, 2424, 2425, 2426,
	2427, 2428, 2429, 2430,
}

const clockAnatomyMinRuns = 58

const (
	clockCauseQualification = "qualification"
	clockCauseHardFact      = "hard_fact"
	clockCauseTime          = "time"
)

type clockAnatomyPolicy struct {
	name    string
	click   bool
	variant int
}

var clockAnatomyPolicies = []clockAnatomyPolicy{
	{name: "idle"},
	{name: "click-v0", click: true, variant: 0},
	{name: "click-v1", click: true, variant: 1},
	{name: "click-v2", click: true, variant: 2},
}

type clockAnatomyGroupStat struct {
	Fired int `json:"fired"`
	Total int `json:"total"`
}

type clockAnatomyRecord struct {
	Seed             int64                            `json:"seed"`
	Strategy         string                           `json:"strategy"`
	Archetype        string                           `json:"archetype"`
	Censored         bool                             `json:"censored"`
	SettlementMonth  int                              `json:"settlement_month"`
	Ending           string                           `json:"ending,omitempty"`
	Cause            string                           `json:"cause,omitempty"`
	ContentFired     int                              `json:"content_fired"`
	ContentTotal     int                              `json:"content_total"`
	ContentByGroup   map[string]clockAnatomyGroupStat `json:"content_by_group"`
	LastContentMonth int                              `json:"last_content_month"`
	IdleTailMonths   int                              `json:"idle_tail_months"`
	APBudget         float64                          `json:"ap_budget,omitempty"`
	APSpent          float64                          `json:"ap_spent,omitempty"`
	APClosure        float64                          `json:"ap_closure,omitempty"`
}

// clockAnatomyCause 把结算线归入三类诱因：资格达成 / 硬事实 / 时限。
// 《深闭》属于封闭秩序达成的资格线；RESET/FRACTURE/DEATH/AGENT_COMPROMISED
// 是硬失败事实；TIME 是旧锚点遗留的时限线（锚点移除后应接近 0）。
func clockAnatomyCause(ending string) string {
	switch ending {
	case "":
		return ""
	case endingTime:
		return clockCauseTime
	case endingReset, endingFracture, endingDeath, endingCompromised:
		return clockCauseHardFact
	default:
		return clockCauseQualification
	}
}

// clockAnatomyContentStats 统计跨堡内容状态：一条定义只要在任一堡点亮即算
// 已触发；lastMonth 是最后一条内容点火相对开局月的偏移（-1 = 从未点火）。
func clockAnatomyContentStats(svc *GameService, startIndex int) (fired, total int, byGroup map[string]clockAnatomyGroupStat, lastMonth int) {
	total = len(svc.contentDefinitions)
	byGroup = map[string]clockAnatomyGroupStat{}
	lastIndex := -1
	for _, def := range svc.contentDefinitions {
		stat := byGroup[def.SourceGroup]
		stat.Total++
		hit := false
		for _, states := range svc.contentStates {
			state, ok := states[def.Key]
			if !ok || !state.Triggered {
				continue
			}
			hit = true
			if index := state.LastTriggeredTimestamp / daysPerMonth; index > lastIndex {
				lastIndex = index
			}
		}
		if hit {
			fired++
			stat.Fired++
		}
		byGroup[def.SourceGroup] = stat
	}
	if lastIndex < 0 {
		return fired, total, byGroup, -1
	}
	return fired, total, byGroup, lastIndex - startIndex
}

func clockAnatomyRunOne(t *testing.T, seed int64, policy clockAnatomyPolicy) clockAnatomyRecord {
	t.Helper()
	svc := newAcceptanceGame(t, seed)
	rec := clockAnatomyRecord{
		Seed:           seed,
		Strategy:       policy.name,
		Archetype:      svc.silo.Archetype,
		ContentByGroup: map[string]clockAnatomyGroupStat{},
	}
	startYear, startMonth := svc.silo.CurrentYear, svc.silo.CurrentMonth
	startIndex := (startYear-timestampBaseYear)*12 + (startMonth - 1)
	strategy := anchorSpikeStrategy{name: policy.name, click: policy.click, variant: policy.variant}
	rng := rand.New(rand.NewSource(seed*1000 + int64(policy.variant) + 7))

	for month := 1; month <= acceptanceMaxMonths && !svc.gameOver(); month++ {
		if policy.click {
			apStart := svc.agent.ActionPoints
			anchorSpikeClickMonth(t, svc, strategy, rng)
			spent := apStart - svc.agent.ActionPoints
			if spent < 0 {
				spent = 0
			}
			rec.APBudget += apStart
			rec.APSpent += spent
		}
		if svc.gameOver() {
			break
		}
		if _, err := svc.PassTime(1); err != nil {
			t.Fatalf("clock anatomy seed %d strategy %s month %d: %v", seed, policy.name, month, err)
		}
	}

	rec.Censored = !svc.gameOver()
	rec.SettlementMonth = (svc.silo.CurrentYear-startYear)*12 + (svc.silo.CurrentMonth - startMonth)
	if svc.silo.VictoryStatus != nil {
		rec.Ending = svc.silo.VictoryStatus.Type
		rec.Cause = clockAnatomyCause(rec.Ending)
	}
	if rec.APBudget > 0 {
		rec.APClosure = rec.APSpent / rec.APBudget
	}
	rec.ContentFired, rec.ContentTotal, rec.ContentByGroup, rec.LastContentMonth = clockAnatomyContentStats(svc, startIndex)
	if rec.LastContentMonth >= 0 {
		rec.IdleTailMonths = rec.SettlementMonth - rec.LastContentMonth
	}
	return rec
}

func clockAnatomyPercentileInt(sorted []int, p float64) int {
	if len(sorted) == 0 {
		return 0
	}
	rank := int(math.Ceil(p/100*float64(len(sorted)))) - 1
	if rank < 0 {
		rank = 0
	}
	if rank >= len(sorted) {
		rank = len(sorted) - 1
	}
	return sorted[rank]
}

func clockAnatomyPercentileFloat(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	rank := int(math.Ceil(p/100*float64(len(sorted)))) - 1
	if rank < 0 {
		rank = 0
	}
	if rank >= len(sorted) {
		rank = len(sorted) - 1
	}
	return sorted[rank]
}

func clockAnatomyOpenDump(t *testing.T) *os.File {
	out := os.Getenv("SILO40_CLOCK_ANATOMY_OUT")
	if out == "" {
		return nil
	}
	f, err := os.Create(out)
	if err != nil {
		t.Fatalf("create clock anatomy dump %s: %v", out, err)
	}
	return f
}

// clockAnatomyAppendDump 每局跑完立即落一行 JSON 并 Sync：无缓冲直写，
// 测试被 -timeout 杀掉时已写入的行不会丢。
func clockAnatomyAppendDump(t *testing.T, f *os.File, rec clockAnatomyRecord) {
	if f == nil {
		return
	}
	line, err := json.Marshal(rec)
	if err != nil {
		t.Fatalf("marshal clock anatomy record seed=%d strategy=%s: %v", rec.Seed, rec.Strategy, err)
	}
	if _, err := f.Write(append(line, '\n')); err != nil {
		t.Fatalf("write clock anatomy record seed=%d strategy=%s: %v", rec.Seed, rec.Strategy, err)
	}
	if err := f.Sync(); err != nil {
		t.Fatalf("sync clock anatomy record seed=%d strategy=%s: %v", rec.Seed, rec.Strategy, err)
	}
}

// TestClockAnatomy 只读矩阵：结算月分布、内容利用率、AP 闭合度、终局诱因。
// 默认跳过；设置 SILO40_CLOCK_ANATOMY=1 运行。
func TestClockAnatomy(t *testing.T) {
	if os.Getenv("SILO40_CLOCK_ANATOMY") == "" {
		t.Skip("set SILO40_CLOCK_ANATOMY=1 to run the clock anatomy matrix")
	}

	outFile := clockAnatomyOpenDump(t)
	defer func() {
		if outFile != nil {
			outFile.Close()
		}
	}()

	var records []clockAnatomyRecord
	for _, seed := range clockAnatomySeeds {
		for _, policy := range clockAnatomyPolicies {
			rec := clockAnatomyRunOne(t, seed, policy)
			records = append(records, rec)
			clockAnatomyAppendDump(t, outFile, rec)
		}
	}
	if len(records) < clockAnatomyMinRuns {
		t.Fatalf("clock anatomy matrix must contain >=%d runs, got %d", clockAnatomyMinRuns, len(records))
	}

	var (
		settledMonths []int
		censoredSeeds []int64
		utilizations  []float64
		idleTails     []int
		apClosures    []float64
		endingCounts  = map[string]int{}
		causeCounts   = map[string]int{}
		groupFired    = map[string]int{}
		groupTotal    = map[string]int{}
		contentFired  int
		contentTotal  int
		apBudget      float64
		apSpent       float64
		clickRuns     int
	)
	for _, rec := range records {
		if rec.Censored {
			censoredSeeds = append(censoredSeeds, rec.Seed)
		} else {
			settledMonths = append(settledMonths, rec.SettlementMonth)
		}
		if rec.Ending != "" {
			endingCounts[rec.Ending]++
		}
		if rec.Cause != "" {
			causeCounts[rec.Cause]++
		}
		if rec.ContentTotal > 0 {
			utilizations = append(utilizations, float64(rec.ContentFired)/float64(rec.ContentTotal))
		}
		if rec.SettlementMonth > 0 && rec.LastContentMonth >= 0 {
			idleTails = append(idleTails, rec.IdleTailMonths)
		}
		for group, stat := range rec.ContentByGroup {
			groupFired[group] += stat.Fired
			groupTotal[group] += stat.Total
		}
		if rec.APBudget > 0 {
			clickRuns++
			apBudget += rec.APBudget
			apSpent += rec.APSpent
			apClosures = append(apClosures, rec.APClosure)
		}
		contentFired += rec.ContentFired
		contentTotal += rec.ContentTotal
		t.Logf("CLOCK RUN seed=%d strategy=%s archetype=%q censored=%v settlement_month=%d ending=%q cause=%s content=%d/%d last_content_month=%d idle_tail=%d ap_spent=%.1f ap_budget=%.1f",
			rec.Seed, rec.Strategy, rec.Archetype, rec.Censored, rec.SettlementMonth, rec.Ending, rec.Cause,
			rec.ContentFired, rec.ContentTotal, rec.LastContentMonth, rec.IdleTailMonths,
			rec.APSpent, rec.APBudget)
		if rec.Censored && rec.Ending != "" {
			t.Fatalf("inconsistent record seed=%d strategy=%s: censored run carries ending %q",
				rec.Seed, rec.Strategy, rec.Ending)
		}
	}

	sort.Ints(settledMonths)
	sort.Float64s(utilizations)
	sort.Ints(idleTails)
	sort.Float64s(apClosures)

	utilMean := 0.0
	if contentTotal > 0 {
		utilMean = float64(contentFired) / float64(contentTotal)
	}
	t.Logf("CLOCK SETTLE runs=%d settled=%d censored=%d p10=%d p50=%d p90=%d min=%d max=%d",
		len(records), len(settledMonths), len(censoredSeeds),
		clockAnatomyPercentileInt(settledMonths, 10), clockAnatomyPercentileInt(settledMonths, 50),
		clockAnatomyPercentileInt(settledMonths, 90),
		clockAnatomyPercentileInt(settledMonths, 0), clockAnatomyPercentileInt(settledMonths, 100))
	t.Logf("CLOCK CENSORED count=%d seeds=%v", len(censoredSeeds), censoredSeeds)

	endingNames := make([]string, 0, len(endingCounts))
	for name := range endingCounts {
		endingNames = append(endingNames, name)
	}
	sort.Strings(endingNames)
	for _, name := range endingNames {
		t.Logf("CLOCK ENDING %s=%d share=%.1f%%", name, endingCounts[name],
			100*float64(endingCounts[name])/float64(len(records)))
	}
	for _, cause := range []string{clockCauseQualification, clockCauseHardFact, clockCauseTime} {
		t.Logf("CLOCK CAUSE %s=%d share=%.1f%%", cause, causeCounts[cause],
			100*float64(causeCounts[cause])/float64(len(records)))
	}

	groups := make([]string, 0, len(groupTotal))
	for group := range groupTotal {
		groups = append(groups, group)
	}
	sort.Strings(groups)
	for _, group := range groups {
		t.Logf("CLOCK CONTENT GROUP %s=%d/%d", group, groupFired[group], groupTotal[group])
	}
	t.Logf("CLOCK CONTENT runs=%d utilization_p50=%.1f%% utilization_mean=%.1f%% idle_tail_p50=%d",
		len(records),
		100*clockAnatomyPercentileFloat(utilizations, 50), 100*utilMean,
		clockAnatomyPercentileInt(idleTails, 50))
	t.Logf("CLOCK AP click_runs=%d spent=%.1f budget=%.1f closure=%.2f%% median_run_closure=%.2f%% (dev AP=10000, ADR-0023: 结构读数，非平衡结论)",
		clickRuns, apSpent, apBudget,
		100*apSpent/math.Max(apBudget, 1), 100*clockAnatomyPercentileFloat(apClosures, 50))

	if outFile != nil {
		t.Logf("CLOCK DUMP %s (%d runs, jsonl)", outFile.Name(), len(records))
	}
}
