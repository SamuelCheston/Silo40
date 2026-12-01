package service

// DEPRECATED (2026-12-02)：Y130 终局锚点已移除，本 spike 依赖的 130/1
// 结算时刻不复存在。保留为只读研究档案，不再代表当前机制；默认不运行。
//
// 只读 spike：130/1 锚点时刻的"走到门口"统计 + 越锚点结算可行性 + 线承诺误判/漏判。
//
// 不改任何生产机制，仅以环境变量门控：
//
//	SILO40_ANCHOR_SPIKE=1 go test ./internal/service -run TestAnchorGateSpike -v
//
// 思路（对应 docs/research/29-silo1-destruction-anchor-review.md §9 的 D 定义）：
//   Game A：按策略正常玩到 130/1（信号已写、victory_check 尚未在 130/1 跑），
//           记录各线的 endingGateGaps 与四条可承诺线的谓词，再推进一月记录锚点
//           实际结算线。
//   Game B：同 seed/策略重跑，到 130/1 后把玩家堡 Silo1Destroyed 每月压回 false
//           （近似 D 的"承诺豁免 + TIME/深闭兜底不适用"），继续到 1200 月或结算，
//           记录是否真正结算到某条非锚点线。
//
// 承诺谓词（§9.2，只认不可逆事实）：
//   INFORMATION    allDepartmentsHoldFragments
//   REBELLION      EscapedGroup.SurvivingEscapeGroup
//   RULE_OF_LAW    Authority.Judicial.PactLocked
//   PERSONAL_RULE  personalRuleEligible
// 硬事实线（RESET/FRACTURE/DEATH/AGENT_COMPROMISED）不经承诺，故不纳入 FP/FN。

import (
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"

	"silo40/internal/model"
)

const anchorSpikeMaxMonths = 1200

var anchorSpikeRotationGroups = [][]string{
	{"ROUTE_SURVEY_ACCEPT", "ROUTE_SURVEY_DECLINE", "ROUTE_SURVEY_DEFER"},
	{"CHARTER_CONTACT_ACCEPT", "CHARTER_CONTACT_DECLINE", "CHARTER_CONTACT_DEFER"},
	{"CHARTER_SECOND_ACCEPT", "CHARTER_SECOND_DECLINE"},
	{"MAYOR_ALLY_ACCEPT", "MAYOR_ALLY_BYPASS"},
	{"SUCCESSION_PURE_RULE", "SUCCESSION_SEED_PROCEDURE"},
	{"PRE_FALL_LOYALTY_MOBILIZATION", "PRE_FALL_OPEN_INQUIRY", "PRE_FALL_TOTAL_RIOT"},
	{"ESCAPE_WINDOW_ORDERLY", "ESCAPE_WINDOW_RIOT"},
	{"NEGOTIATION_TAKEOVER", "NEGOTIATION_HANDS_OFF"},
}

var anchorSpikeCommitLines = []string{
	endingInformation, endingRebellion, endingRuleOfLaw, endingPersonalRule,
}

type anchorSpikeStrategy struct {
	name       string
	click      bool
	variant    int
	partial    float64 // 点击概率；<=0 或 >=1 视为点满
	maxClicks  int     // 每月最多成功执行的动作数；<=0 表示不限制
	skipEvents bool    // 跳过 ActionPlayerEvent 卡，避免事件链提前硬结算
}

func anchorSpikeElapsed(startY, startM, y, m int) int {
	return (y-startY)*12 + (m - startM) + 1
}

func anchorSpikeRotate(cands []*model.PlayerActionMeta, variant int) *model.PlayerActionMeta {
	pick := cands[0]
	for _, grp := range anchorSpikeRotationGroups {
		in := func(id string) bool {
			for _, g := range grp {
				if g == id {
					return true
				}
			}
			return false
		}
		if !in(pick.ID) {
			continue
		}
		var members []*model.PlayerActionMeta
		for _, c := range cands {
			if in(c.ID) {
				members = append(members, c)
			}
		}
		if len(members) < 2 {
			return pick
		}
		sort.SliceStable(members, func(i, j int) bool { return members[i].ID < members[j].ID })
		return members[variant%len(members)]
	}
	return pick
}

// anchorSpikeClickMonth 与可达性普查的 playMonthLogged 同口径：每张卡每月只点
// 一次，按 clickCardPriority 顺序点到 AP 用尽，互斥组按 variant 轮换。
// partial∈(0,1) 时按确定性本地 RNG 以该概率跳过候选卡，用于制造"到锚点时
// 走到一半"的对局；RNG 不进入游戏随机流。
func anchorSpikeClickMonth(t *testing.T, svc *GameService, strat anchorSpikeStrategy, rng *rand.Rand) {
	t.Helper()
	prob := strat.partial
	if !strat.click {
		return
	}
	if prob <= 0 || prob >= 1 {
		prob = 1
	}
	deptIdx, fragIdx := 0, 0
	failed := map[string]bool{}
	executed := 0
	for guard := 0; guard < 32; guard++ {
		if strat.maxClicks > 0 && executed >= strat.maxClicks {
			return
		}
		state, err := svc.GetState()
		if err != nil || state.GameOver {
			return
		}
		var cands []*model.PlayerActionMeta
		for i := range state.AvailableActions {
			m := &state.AvailableActions[i]
			if !m.Enabled || float64(m.APCost) > svc.agent.ActionPoints || failed[m.ID] {
				continue
			}
			if strat.skipEvents && m.ActionType == model.ActionPlayerEvent {
				continue
			}
			if m.ActionType == model.ActionShareInfo && len(state.Agent.KnownFragments) == 0 {
				continue
			}
			cands = append(cands, m)
		}
		if len(cands) == 0 {
			return
		}
		sort.SliceStable(cands, func(i, j int) bool {
			pi, pj := clickCardPriority(cands[i].ActionType), clickCardPriority(cands[j].ActionType)
			if pi != pj {
				return pi < pj
			}
			return cands[i].APCost < cands[j].APCost
		})
		pick := anchorSpikeRotate(cands, strat.variant)
		if prob < 1 {
			pick = nil
			for _, c := range cands {
				if rng.Float64() <= prob {
					pick = c
					break
				}
			}
			if pick == nil {
				return
			}
		}
		act := actionForCard(svc, *pick, state, deptIdx, fragIdx)
		outcome, err := svc.ExecuteAction(act)
		failed[pick.ID] = true
		if err != nil || outcome == nil || !outcome.Result.Executed {
			continue
		}
		executed++
		if pick.ActionType == model.ActionShareInfo {
			deptIdx++
			fragIdx++
		} else if pick.TargetType == "DEPT" || pick.TargetType == "DEPARTMENT" || pick.TargetType == "PROFESSION" {
			deptIdx++
		}
	}
}

// anchorSpikeDrive 按策略推进到 130/1（信号已触发、当月 victory_check 尚未跑）。
// 若中途结算则返回 reached=false、结算线与结算月。
func anchorSpikeDrive(t *testing.T, svc *GameService, strat anchorSpikeStrategy, rng *rand.Rand, startY, startM int) (bool, string, int) {
	t.Helper()
	for guard := 0; guard < 400; guard++ {
		if svc.gameOver() {
			return false, svc.silo.VictoryStatus.Type, anchorSpikeElapsed(startY, startM, svc.silo.CurrentYear, svc.silo.CurrentMonth)
		}
		y, m := svc.silo.CurrentYear, svc.silo.CurrentMonth
		if y > 130 || (y == 130 && m >= 1) {
			return true, "", anchorSpikeElapsed(startY, startM, y, m)
		}
		anchorSpikeClickMonth(t, svc, strat, rng)
		if svc.gameOver() {
			return false, svc.silo.VictoryStatus.Type, anchorSpikeElapsed(startY, startM, svc.silo.CurrentYear, svc.silo.CurrentMonth)
		}
		acceptancePassMonth(t, svc)
	}
	return false, "GUARD", anchorSpikeElapsed(startY, startM, svc.silo.CurrentYear, svc.silo.CurrentMonth)
}

// anchorSpikeAnchorState 读取锚点时刻的四条可承诺线状态。
func anchorSpikeAnchorState(station *model.Silo) map[string]bool {
	committed := map[string]bool{
		endingInformation:  allDepartmentsHoldFragments(station),
		endingRebellion:    station.EscapedGroup.SurvivingEscapeGroup(),
		endingRuleOfLaw:    station.Authority.Judicial.PactLocked,
		endingPersonalRule: func() bool { ok, _ := personalRuleEligible(station); return ok }(),
	}
	return committed
}

func anchorSpikeLines(m map[string]bool) []string {
	var out []string
	for _, line := range anchorSpikeCommitLines {
		if m[line] {
			out = append(out, line)
		}
	}
	return out
}

func anchorSpikeSettleLine(svc *GameService) string {
	if svc.silo.VictoryStatus == nil {
		return ""
	}
	return svc.silo.VictoryStatus.Type
}

// anchorSpikeRunB 在锚点后压制锚点兜底（玩家堡 Silo1Destroyed 每月清零），
// 继续按同一策略推进到结算或 1200 月。返回结算线、结算月（相对开局）、是否僵尸。
func anchorSpikeRunB(t *testing.T, svc *GameService, strat anchorSpikeStrategy, rng *rand.Rand, startY, startM int) (string, int, bool) {
	t.Helper()
	for {
		cur := anchorSpikeElapsed(startY, startM, svc.silo.CurrentYear, svc.silo.CurrentMonth)
		if cur > anchorSpikeMaxMonths {
			return "", cur, true
		}
		if line := anchorSpikeSettleLine(svc); line != "" {
			// 只应出现在压制前的残留（如锚点当月的 TIME）；清掉继续。
			if strings.EqualFold(line, endingTime) {
				svc.silo.VictoryStatus = nil
			} else {
				return line, cur, false
			}
		}
		// D 的近似：承诺豁免后，TIME 与"覆灭即深闭"不再适用。
		svc.silo.Silo1Destroyed = false
		anchorSpikeClickMonth(t, svc, strat, rng)
		if line := anchorSpikeSettleLine(svc); line != "" {
			if strings.EqualFold(line, endingTime) {
				svc.silo.VictoryStatus = nil
			} else {
				return line, anchorSpikeElapsed(startY, startM, svc.silo.CurrentYear, svc.silo.CurrentMonth), false
			}
		}
		acceptancePassMonth(t, svc)
		if line := anchorSpikeSettleLine(svc); line != "" {
			if strings.EqualFold(line, endingTime) {
				svc.silo.VictoryStatus = nil
				continue
			}
			return line, anchorSpikeElapsed(startY, startM, svc.silo.CurrentYear, svc.silo.CurrentMonth), false
		}
	}
}

// anchorSpikeRunA 从锚点继续到真正终局（最多 1200 月）。第一个月不点击：
// 那一月的 local phase 就是锚点自己的终局评估时点，先看锚点是否真的终结本局；
// 若未终结，之后按同一策略继续玩。
func anchorSpikeRunA(t *testing.T, svc *GameService, strat anchorSpikeStrategy, rng *rand.Rand, startY, startM int) (string, int, bool) {
	t.Helper()
	acceptancePassMonth(t, svc)
	if line := anchorSpikeSettleLine(svc); line != "" {
		return line, anchorSpikeElapsed(startY, startM, svc.silo.CurrentYear, svc.silo.CurrentMonth), false
	}
	for {
		cur := anchorSpikeElapsed(startY, startM, svc.silo.CurrentYear, svc.silo.CurrentMonth)
		if cur > anchorSpikeMaxMonths {
			return "", cur, true
		}
		anchorSpikeClickMonth(t, svc, strat, rng)
		if line := anchorSpikeSettleLine(svc); line != "" {
			return line, anchorSpikeElapsed(startY, startM, svc.silo.CurrentYear, svc.silo.CurrentMonth), false
		}
		acceptancePassMonth(t, svc)
		if line := anchorSpikeSettleLine(svc); line != "" {
			return line, anchorSpikeElapsed(startY, startM, svc.silo.CurrentYear, svc.silo.CurrentMonth), false
		}
	}
}

type anchorSpikeRow struct {
	seed        int64
	strategy    string
	reached     bool
	earlyEnding string
	earlyMonth  int
	anchorMonth int
	committed   []string
	aEnding     string
	aMonth      int
	aZombie     bool
	bEnding     string
	bMonth      int
	bZombie     bool
	fp          []string
	fn          []string
}

func anchorSpikeNewRNG(seed int64, strat anchorSpikeStrategy) *rand.Rand {
	return rand.New(rand.NewSource(seed*1000 + int64(strat.variant) + 7))
}

func anchorSpikeRunOne(t *testing.T, seed int64, strat anchorSpikeStrategy) anchorSpikeRow {
	t.Helper()
	row := anchorSpikeRow{seed: seed, strategy: strat.name}

	// Game A：正常到锚点并记录锚点实际结算。
	svcA := newAcceptanceGame(t, seed)
	startY, startM := svcA.silo.CurrentYear, svcA.silo.CurrentMonth
	reached, early, earlyMonth := anchorSpikeDrive(t, svcA, strat, anchorSpikeNewRNG(seed, strat), startY, startM)
	row.reached = reached
	row.earlyMonth = earlyMonth
	if !reached {
		row.earlyEnding = early
		return row
	}
	row.anchorMonth = anchorSpikeElapsed(startY, startM, svcA.silo.CurrentYear, svcA.silo.CurrentMonth)
	row.committed = anchorSpikeLines(anchorSpikeAnchorState(svcA.silo))
	gaps := endingGateGaps(svcA.silo)
	t.Logf("SPIKE ANCHORSTATE seed=%d strategy=%s destroyed=%v snapshot=%v/%v status=%v",
		seed, strat.name, svcA.silo.Silo1Destroyed,
		svcA.silo.PreFallSnapshot.Taken, svcA.silo.PreFallSnapshot.OpenQualified, svcA.silo.VictoryStatus)
	t.Logf("SPIKE GAP seed=%d strategy=%s info=%q rebellion=%q rule=%q personal=%q",
		seed, strat.name, gaps[endingInformation], gaps[endingRebellion], gaps[endingRuleOfLaw], gaps[endingPersonalRule])
	row.aEnding, row.aMonth, row.aZombie = anchorSpikeRunA(t, svcA, strat, anchorSpikeNewRNG(seed, strat), startY, startM)
	// Game B：同 seed/策略重跑，锚点后压制兜底继续推进。
	svcB := newAcceptanceGame(t, seed)
	startY, startM = svcB.silo.CurrentYear, svcB.silo.CurrentMonth
	if reachedB, _, _ := anchorSpikeDrive(t, svcB, strat, anchorSpikeNewRNG(seed, strat), startY, startM); !reachedB {
		row.bEnding = "UNREACHED"
		return row
	}
	row.bEnding, row.bMonth, row.bZombie = anchorSpikeRunB(t, svcB, strat, anchorSpikeNewRNG(seed, strat), startY, startM)

	// FP/FN：以 Game B 的实际结算为准。
	committed := map[string]bool{}
	for _, line := range row.committed {
		committed[line] = true
	}
	for _, line := range anchorSpikeCommitLines {
		if committed[line] && !strings.EqualFold(row.bEnding, line) {
			row.fp = append(row.fp, line)
		}
		if !committed[line] && strings.EqualFold(row.bEnding, line) {
			row.fn = append(row.fn, line)
		}
	}
	return row
}

func anchorSpikeSeedBase(t *testing.T) int64 {
	t.Helper()
	base := int64(2300)
	if raw := os.Getenv("SILO40_ANCHOR_SPIKE_SEED_BASE"); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v <= 0 {
			t.Fatalf("invalid SILO40_ANCHOR_SPIKE_SEED_BASE=%q", raw)
		}
		base = v
	}
	return base
}

func anchorSpikeSeeds(t *testing.T) int {
	t.Helper()
	n := 5
	if raw := os.Getenv("SILO40_ANCHOR_SPIKE_SEEDS"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v <= 0 {
			t.Fatalf("invalid SILO40_ANCHOR_SPIKE_SEEDS=%q", raw)
		}
		n = v
	}
	return n
}

// TestAnchorGateSpike 只读普查：锚点时刻"走到门口"的线、越锚点能否结算、
// 线承诺判定的误判/漏判。默认 5 种子 × (零输入 + 点满 AP，variant 随种子轮换)。
func TestAnchorGateSpike(t *testing.T) {
	if os.Getenv("SILO40_ANCHOR_SPIKE") == "" {
		t.Skip("set SILO40_ANCHOR_SPIKE=1 to run the anchor gate spike")
	}
	seeds := anchorSpikeSeeds(t)
	base := anchorSpikeSeedBase(t)
	only := os.Getenv("SILO40_ANCHOR_SPIKE_ONLY")
	var rows []anchorSpikeRow
	for i := 0; i < seeds; i++ {
		seed := base + int64(i)
		for _, strat := range []anchorSpikeStrategy{
			{name: "idle"},
			{name: fmt.Sprintf("sparse1-v%d", i%3), click: true, variant: i % 3, maxClicks: 1},
			{name: fmt.Sprintf("infoslow-v%d", i%3), click: true, variant: i % 3, maxClicks: 1, skipEvents: true},
			{name: fmt.Sprintf("partial65-v%d", i%3), click: true, variant: i % 3, partial: 0.65},
			{name: fmt.Sprintf("click-v%d", i%3), click: true, variant: i % 3},
		} {
			if only != "" && !strings.Contains(strat.name, only) {
				continue
			}
			rows = append(rows, anchorSpikeRunOne(t, seed, strat))
		}
	}

	// 明细行。
	for _, r := range rows {
		if !r.reached {
			t.Logf("SPIKE seed=%d strategy=%s reached=false early=%q early_month=%d", r.seed, r.strategy, r.earlyEnding, r.earlyMonth)
			continue
		}
		t.Logf("SPIKE seed=%d strategy=%s anchor_month=%d committed=%v A_ending=%q A_month=%d A_zombie=%v B_ending=%q B_month=%d B_zombie=%v FP=%v FN=%v",
			r.seed, r.strategy, r.anchorMonth, r.committed, r.aEnding, r.aMonth, r.aZombie, r.bEnding, r.bMonth, r.bZombie, r.fp, r.fn)
	}

	// 汇总。
	reached, committedRuns, robbed, fpRuns, fnRuns, zombies := 0, 0, 0, 0, 0, 0
	anchorTerminated := 0
	fpByLine := map[string]int{}
	fnByLine := map[string]int{}
	roomByLine := map[string]int{}
	bSettledToCommitted := 0
	for _, r := range rows {
		if !r.reached {
			continue
		}
		reached++
		if r.aMonth == r.anchorMonth+1 && r.aEnding != "" {
			anchorTerminated++
		}
		if len(r.committed) > 0 {
			committedRuns++
			for _, line := range r.committed {
				roomByLine[line]++
			}
			if strings.EqualFold(r.aEnding, endingTime) || strings.EqualFold(r.aEnding, endingExclusionist) {
				robbed++
			}
			for _, line := range r.committed {
				if strings.EqualFold(r.bEnding, line) {
					bSettledToCommitted++
					break
				}
			}
		}
		if len(r.fp) > 0 {
			fpRuns++
		}
		if len(r.fn) > 0 {
			fnRuns++
		}
		if r.bZombie {
			zombies++
		}
		for _, line := range r.fp {
			fpByLine[line]++
		}
		for _, line := range r.fn {
			fnByLine[line]++
		}
	}
	t.Logf("SPIKE SUMMARY runs=%d reached_anchor=%d anchor_terminated_immediately=%d with_commitment=%d anchor_robbed(TIME/EXCLUSIONIST)=%d B_settled_to_committed_line=%d B_zombie=%d FP_runs=%d FN_runs=%d",
		len(rows), reached, anchorTerminated, committedRuns, robbed, bSettledToCommitted, zombies, fpRuns, fnRuns)
	for _, line := range anchorSpikeCommitLines {
		t.Logf("SPIKE LINE %s at_door_runs=%d FP(committed_but_not_settled)=%d FN(uncommitted_but_settled)=%d",
			line, roomByLine[line], fpByLine[line], fnByLine[line])
	}
}
