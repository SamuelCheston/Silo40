package engine

import (
	"math"
	"testing"

	"silo40/internal/model"
)

func TestThreatAttentionFactorAges(t *testing.T) {
	base := 122*12 + 1
	cases := []struct {
		name  string
		month int
		want  float64
	}{
		{"same month", 1, 1.0},
		{"full window edge", 13, 1.0},
		{"half decay", 19, 0.725},
		{"stale edge", 25, threatAttentionStaleFactor},
		{"stale long", 37, threatAttentionStaleFactor},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			silo := &model.Silo{
				CurrentYear: 122, CurrentMonth: tc.month,
				ItAuthority: model.ItAuthorityState{LastThreatActivityMonth: base},
			}
			if got := threatAttentionFactor(silo); math.Abs(got-tc.want) > 1e-9 {
				t.Fatalf("factor at month %d = %.4f, want %.4f", tc.month, got, tc.want)
			}
		})
	}
}

func TestThreatAttentionLegacyMarker(t *testing.T) {
	silo := &model.Silo{CurrentYear: 122, CurrentMonth: 30}
	if got := threatAttentionFactor(silo); got != 1 {
		t.Fatalf("legacy marker should keep full attention, got %.3f", got)
	}
}

func TestMarkThreatActivityRefreshes(t *testing.T) {
	silo := &model.Silo{CurrentYear: 122, CurrentMonth: 5}
	MarkThreatActivity(silo)
	want := 122*12 + 5
	if silo.ItAuthority.LastThreatActivityMonth != want {
		t.Fatalf("activity month = %d, want %d", silo.ItAuthority.LastThreatActivityMonth, want)
	}
}

func TestRegisterPublicEvidenceDoesNotMaskAmbientActivity(t *testing.T) {
	// 环境事件 (如 independent_receivers_met) 也会注册公开证据；它不能
	// 代表玩家最近活动，否则注意力永远不会过期。
	silo := &model.Silo{CurrentYear: 122, CurrentMonth: 5}
	RegisterPublicEvidence(silo, model.PublicEvidenceRecord{FactID: "fact:test", Provenance: 0.5, Coverage: 0.5})
	if silo.ItAuthority.LastThreatActivityMonth != 0 {
		t.Fatalf("ambient evidence must not refresh activity, got %d", silo.ItAuthority.LastThreatActivityMonth)
	}
}

func TestCounterInvestigateGainDecaysWithStaleAttention(t *testing.T) {
	e := &GameEngine{}
	base := 122*12 + 1

	fresh := &model.Silo{
		CurrentYear: 122, CurrentMonth: 1,
		ItAuthority: model.ItAuthorityState{LastThreatActivityMonth: base},
	}
	freshAgent := &model.Agent{}
	e.executeItAction(fresh, freshAgent, ItAction{ID: "counter_investigate_player"})
	if math.Abs(freshAgent.SuspicionLevel-0.08) > 1e-9 {
		t.Fatalf("fresh gain = %.4f, want 0.08", freshAgent.SuspicionLevel)
	}

	stale := &model.Silo{
		CurrentYear: 122, CurrentMonth: 25,
		ItAuthority: model.ItAuthorityState{LastThreatActivityMonth: base},
	}
	staleAgent := &model.Agent{}
	e.executeItAction(stale, staleAgent, ItAction{ID: "counter_investigate_player"})
	want := 0.08 * threatAttentionStaleFactor
	if math.Abs(staleAgent.SuspicionLevel-want) > 1e-9 {
		t.Fatalf("stale gain = %.4f, want %.4f", staleAgent.SuspicionLevel, want)
	}
}

func TestCounterInvestigateGainDecaysWithRepeat(t *testing.T) {
	e := &GameEngine{}
	silo := &model.Silo{
		CurrentYear: 122, CurrentMonth: 1,
		ItAuthority: model.ItAuthorityState{LastThreatActivityMonth: 122*12 + 1},
	}
	agent := &model.Agent{}
	var gains []float64
	prev := agent.SuspicionLevel
	for i := 0; i < 3; i++ {
		e.executeItAction(silo, agent, ItAction{ID: "counter_investigate_player"})
		gains = append(gains, agent.SuspicionLevel-prev)
		prev = agent.SuspicionLevel
	}
	if math.Abs(gains[0]-0.08) > 1e-9 {
		t.Fatalf("first gain = %.4f, want full 0.08", gains[0])
	}
	if !(gains[1] < gains[0] && gains[2] < gains[1]) {
		t.Fatalf("gains must strictly decay: %v", gains)
	}
	if agent.PlayerInvestigationCount != 3 {
		t.Fatalf("investigation count = %d, want 3", agent.PlayerInvestigationCount)
	}
	// 三次合计必须明显低于固定 +0.08 的线性累积。
	if agent.SuspicionLevel >= 0.24-1e-9 {
		t.Fatalf("repeated total = %.4f, want below 3*0.08", agent.SuspicionLevel)
	}
}
