package service

// Opt-in behavior comparison harness for P1 (28-player-as-shadow §4.1).
// It drives a deterministic high-activity player strategy: every month it
// shares a fact to every department that lacks one, gathers to refresh the
// fact base, and builds one connection. This spends far more AP than the
// legacy budget allows, so it must be run on the AP-opened baseline (ADR-0023,
// 10000 AP/month) for the P1 comparison to be meaningful.
//
// Run with SILO40_SHADOW_P1_DUMP=<file>. The record's DeptFragmentsAtEnd is the
// direct measure of P1's re-propagation bridge (player-shared facts entering a
// department's KnownFragments); DeptBeliefsAtEnd measures onward spread.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"silo40/internal/model"
)

func runShadowFloodGame(t *testing.T, seed int64) econRecord {
	t.Helper()
	svc := newParityService(t, filepath.Join(t.TempDir(), "shadow-flood.db"))

	req := threeSiloRequest(seed)
	req.AgentName = "ShadowFlood"
	req.Profession = "Supply"
	if _, err := svc.CreateGame(req); err != nil {
		t.Fatalf("create game seed %d: %v", seed, err)
	}

	rec := econRecord{
		Strategy:           "shadow-flood",
		Seed:               seed,
		Fires:              map[string]int{},
		DeptFragmentsAtEnd: map[string]int{},
		DeptBeliefsAtEnd:   map[string]int{},
		ActionFailures:     map[string]int{},
	}
	initialAP := svc.agent.ActionPoints

	try := func(label string, action model.AgentAction) {
		res, err := svc.ExecuteAction(action)
		if err != nil {
			rec.ActionFailures[label+":err"]++
			return
		}
		if res.Result.Executed {
			rec.ActionsExecuted++
		} else {
			rec.ActionFailures[label+":"+res.Result.Message]++
		}
	}

	rotation := []string{"IT", "Supply", "Mechanical", "Medical", "Judicial", "Mayor", "Police", "Mines", "Agricultural"}
	const maxMonths = 24
	for m := 1; m <= maxMonths; m++ {
		if _, err := svc.PassTime(1); err != nil {
			t.Fatalf("seed %d month %d: %v", seed, m, err)
		}
		if rec.MonthsToBeliefGate == 0 && beliefGateReached(svc.silo, 3) {
			rec.MonthsToBeliefGate = m
		}
		if svc.silo.Rebellion < 0.7 {
			for _, name := range rotation {
				dept := departmentByAddress(svc.silo, name)
				if dept == nil {
					continue
				}
				fragment, ok := strongestShareableFactFor(svc.agent, dept)
				if !ok {
					try("gather", model.AgentAction{
						Type: model.ActionGatherInfo, TargetDept: name, Cost: 0,
					})
					continue
				}
				try("share", model.AgentAction{
					Type: model.ActionShareInfo, TargetDept: name,
					FragmentIds: []string{fragment}, Cost: 0,
				})
			}
			try("build", model.AgentAction{
				Type: model.ActionBuildConnection, TargetDept: rotation[m%len(rotation)], Cost: 0,
			})
		}
		if rec.MonthsToBeliefGate == 0 && beliefGateReached(svc.silo, 3) {
			rec.MonthsToBeliefGate = m
		}
		for _, prof := range svc.silo.Professions {
			if prof.PanicValue > rec.PanicMax {
				rec.PanicMax = prof.PanicValue
			}
		}
		if svc.gameOver() {
			rec.MonthsToEnding = m
			break
		}
	}

	rec.APSpent = initialAP - svc.agent.ActionPoints
	if silo := svc.silo; silo != nil {
		rec.RebellionAtEnd = silo.Rebellion
		if silo.VictoryStatus != nil {
			rec.Ending = silo.VictoryStatus.Type
			rec.Won = silo.VictoryStatus.IsWon
			if silo.VictoryStatus.Decision != nil {
				rec.DecisionReason = silo.VictoryStatus.Decision.Reason
				rec.DecisionPool = silo.VictoryStatus.Decision.Pool
			}
		} else {
			rec.Ending = "NO_ENDING(max_months)"
		}
		for _, prof := range silo.Professions {
			rec.DeptFragmentsAtEnd[prof.Name] = len(prof.KnownFragments)
			count := 0
			for _, belief := range prof.Beliefs {
				if belief.B >= 0.30 {
					count++
				}
			}
			rec.DeptBeliefsAtEnd[prof.Name] = count
		}
	}
	for _, entry := range svc.eventLogs {
		key := entry.EventID
		if entry.Category != "" {
			key = entry.Category + ":" + entry.EventID
		}
		rec.Fires[key]++
	}
	return rec
}

func TestShadowP1FloodDump(t *testing.T) {
	outPath := os.Getenv("SILO40_SHADOW_P1_DUMP")
	if outPath == "" {
		t.Skip("set SILO40_SHADOW_P1_DUMP=<file> to dump the P1 flood records")
	}
	var records []econRecord
	for _, seed := range []int64{7, 8} {
		records = append(records, runShadowFloodGame(t, seed))
	}
	sort.Slice(records, func(i, j int) bool { return records[i].Seed < records[j].Seed })
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		t.Fatalf("marshal records: %v", err)
	}
	if err := os.WriteFile(outPath, data, 0o644); err != nil {
		t.Fatalf("write dump: %v", err)
	}
	for _, rec := range records {
		t.Logf("seed=%d ending=%s belief_gate=%d fragments=%v beliefs=%v actions=%d failures=%v",
			rec.Seed, rec.Ending, rec.MonthsToBeliefGate, rec.DeptFragmentsAtEnd, rec.DeptBeliefsAtEnd,
			rec.ActionsExecuted, rec.ActionFailures)
	}
}
