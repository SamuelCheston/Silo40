package service

// Opt-in distribution harness for the decoupled personal-rule line
// (28-player-as-shadow / ADR-0023). It runs real new games (no state injection)
// across the three archetypes × five seeds on the AP-opened baseline, and also
// double-runs one seed to prove byte-identical determinism.
//
// Run with SILO40_PERSONAL_RULE_DUMP=<file>.

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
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
			rec := playPersonalRuleAcceptance(t, seed, archetype).rec
			results = append(results, personalRuleSeedResult{
				Archetype:    archetype,
				Seed:         seed,
				Ending:       rec.Ending,
				Won:          rec.Won,
				SettledMonth: rec.SettledMonth,
				WMin:         rec.WMin,
				W30Month:     rec.W30Month,
				Exposes:      rec.Actions["expose_execution_failure"],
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
		t.Logf("%s seed=%d ending=%s settled=%d w_min=%.1f w<=30_at=%d exposes=%d",
			r.Archetype, r.Seed, r.Ending, r.SettledMonth, r.WMin, r.W30Month, r.Exposes)
	}
	if !deterministic {
		t.Fatalf("same-seed double run diverged")
	}
}
