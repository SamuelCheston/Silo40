package service

// Opt-in distribution harness for the decoupled personal-rule line
// (28-player-as-shadow / ADR-0023). It runs real new games (no state injection)
// across the three archetypes × five seeds on the AP-opened baseline, and also
// double-runs one seed to prove byte-identical determinism.
//
// Run with SILO40_PERSONAL_RULE_DUMP=<file>.

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"

	"silo40/internal/engine"
	"silo40/internal/model"
)

type personalRuleSeedResult struct {
	Archetype    string  `json:"archetype"`
	Seed         int64   `json:"seed"`
	Ending       string  `json:"ending"`
	Won          bool    `json:"won"`
	SettledMonth int     `json:"settled_month"`
	WMin         float64 `json:"w_min"`
	W30Month     int     `json:"w_le_30_month"`
	Exposes      int     `json:"exposes"`
	InfoGap      string  `json:"info_gap"`
}

// informationGapReport 在结算点拆《共证》缺口：部门层最短成熟数 vs gate，
// 以及居民接受最好的那条事实的居民比例 / 最高 B。
func informationGapReport(station *model.Silo) string {
	if station == nil {
		return "no-station"
	}
	minMatured := -1
	for i := range station.Professions {
		mc := engine.MaturedFactCount(&station.Professions[i])
		if minMatured < 0 || mc < minMatured {
			minMatured = mc
		}
	}
	total := 0
	for i := range station.Residents {
		r := &station.Residents[i]
		if r.Alive && r.Influence > 0 {
			total++
		}
	}
	bestFact := "-"
	bestShare := -1.0
	bestMaxB := 0.0
	bestDept := 0
	for _, factID := range model.ALL_FRAGMENTS {
		if engine.IsLeakFact(factID) || engine.IsFactionFact(factID) {
			continue
		}
		dept := 0
		for i := range station.Professions {
			p := &station.Professions[i]
			for j := range p.Beliefs {
				b := &p.Beliefs[j]
				if b.FactID == factID && b.Matured {
					dept++
					break
				}
			}
		}
		n := 0
		maxB := 0.0
		for i := range station.Residents {
			r := &station.Residents[i]
			if !r.Alive || r.Influence <= 0 {
				continue
			}
			if b := engine.BeliefIn(&r.Beliefs, factID); b != nil {
				if b.B > maxB {
					maxB = b.B
				}
				if b.B >= informationResidentAcceptB {
					n++
				}
			}
		}
		share := 0.0
		if total > 0 {
			share = float64(n) / float64(total)
		}
		if share > bestShare {
			bestFact, bestShare, bestMaxB, bestDept = factID, share, maxB, dept
		}
	}
	return fmt.Sprintf("deptMinMatured=%d/%d bestFact=%s factDept=%d/%d residentShare=%.0f%%/%.0f%% maxB=%.2f/%.2f",
		minMatured, informationGateFactCount, bestFact, bestDept, len(station.Professions),
		bestShare*100, informationResidentAcceptShare*100, bestMaxB, informationResidentAcceptB)
}

func TestPersonalRuleDistributionDump(t *testing.T) {
	outPath := os.Getenv("SILO40_PERSONAL_RULE_DUMP")
	if outPath == "" {
		t.Skip("set SILO40_PERSONAL_RULE_DUMP=<file> to dump the 3×5 personal-rule distribution")
	}
	archetypes := []string{"bedrock", "rift", "famine"}
	seeds := []int64{2401, 2402, 2403, 2404, 2405}
	results := make([]personalRuleSeedResult, 0, len(archetypes)*len(seeds))
	for _, archetype := range archetypes {
		for _, seed := range seeds {
			run := playPersonalRuleAcceptance(t, seed, archetype)
			rec := run.rec
			results = append(results, personalRuleSeedResult{
				Archetype:    archetype,
				Seed:         seed,
				Ending:       rec.Ending,
				Won:          rec.Won,
				SettledMonth: rec.SettledMonth,
				WMin:         rec.WMin,
				W30Month:     rec.W30Month,
				Exposes:      rec.Actions["expose_execution_failure"],
				InfoGap:      informationGapReport(run.svc.silo),
			})
		}
	}

	first := playPersonalRuleAcceptance(t, 2401, "bedrock").rec
	second := playPersonalRuleAcceptance(t, 2401, "bedrock").rec
	deterministic := reflect.DeepEqual(first, second)

	payload := map[string]any{"results": results, "deterministic": deterministic}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		t.Fatalf("marshal distribution: %v", err)
	}
	if err := os.WriteFile(outPath, data, 0o644); err != nil {
		t.Fatalf("write distribution: %v", err)
	}
	for _, r := range results {
		t.Logf("%s seed=%d ending=%s settled=%d w_min=%.1f w<=30_at=%d exposes=%d info_gap[%s]",
			r.Archetype, r.Seed, r.Ending, r.SettledMonth, r.WMin, r.W30Month, r.Exposes, r.InfoGap)
	}
	if !deterministic {
		t.Fatalf("same-seed double run diverged")
	}
}
