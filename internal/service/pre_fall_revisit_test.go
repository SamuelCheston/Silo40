package service

import (
	"testing"

	"silo40/internal/model"
)

// 覆灭前夜批次现状（2026-12-02）：Y130 终局锚点移除后，pre_fall_choice /
// pre_fall_echo 已标为 dead content。定义仍加载以便将来 TIME 恢复合法
// 来路时重新接线，但任何真实/夹具完成键都不应再让它们点火。

func TestPreFallEchoDefinitionLoads(t *testing.T) {
	svc := bootstrapRealContent(t)
	found := false
	for _, def := range svc.contentDefinitions {
		if def.Key == "special:pre_fall_echo" {
			found = true
		}
	}
	if !found {
		t.Fatal("special:pre_fall_echo not loaded")
	}
}

func TestPreFallEchoIsDeadContent(t *testing.T) {
	boot := bootstrapRealContent(t)
	defs := pickCharterRevisitDefs(t, boot, "special:pre_fall_echo")

	for _, actionID := range []string{
		"PRE_FALL_LOYALTY_MOBILIZATION",
		"PRE_FALL_OPEN_INQUIRY",
		"PRE_FALL_TOTAL_RIOT",
	} {
		svc := chainTestService(defs...)
		svc.silo.CurrentYear, svc.silo.CurrentMonth = 122, 2
		svc.silo.Rebellion = 0.1
		svc.silo.HistoryBurden = 0.1
		svc.silo.Cohorts = []model.PopulationCohort{
			{ID: 1, SiloID: svc.silo.ID, Ideologies: map[string]float64{"loyalty": 0.2}},
		}
		svc.silo.Floors = []model.Floor{
			{ID: 1, SiloID: svc.silo.ID, Level: 70, Zone: "Mid", Stability: 0.9},
		}
		seedChoiceCompletion(svc, actionID, 122, 2)
		advanceSweepMonths(svc, 6)

		if contentTriggered(svc, "special:pre_fall_echo") {
			t.Fatalf("dead pre_fall_echo fired for %s", actionID)
		}
		// 分支效果也不得落地：dead content 必须完全惰性。
		if got := svc.silo.Cohorts[0].Ideologies["loyalty"]; !charterRevisitAlmostEqual(got, 0.2) {
			t.Fatalf("%s mutated loyalty to %v, want 0.2", actionID, got)
		}
		if !charterRevisitAlmostEqual(svc.silo.HistoryBurden, 0.1) {
			t.Fatalf("%s mutated history_burden to %v, want 0.1", actionID, svc.silo.HistoryBurden)
		}
		if got := svc.silo.Floors[0].Stability; !charterRevisitAlmostEqual(got, 0.9) {
			t.Fatalf("%s mutated floor stability to %v, want 0.9", actionID, got)
		}
	}
}
