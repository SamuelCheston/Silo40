package engine

import (
	"math"
	"testing"

	"silo40/internal/model"
)

func TestBuildAgentStatsMatchesEngineFormula(t *testing.T) {
	eng := NewGameEngine()
	silo := &model.Silo{
		Professions: []model.Profession{
			{ID: 1, Name: "Mayor", ClassType: "ELITE", PowerLevel: 10},
			{ID: 2, Name: "Mechanical", ClassType: "COMMONER", PowerLevel: 6},
		},
	}
	agent := &model.Agent{
		Profession:      "Mayor",
		Traits:          []string{"一号地堡密使", "守旧派"},
		PropagandaLevel: 2,
		Ambition:        0.8,
		Influence:       0.6,
		Connections: []model.Connection{
			{ProfessionID: 1, Value: 0.8},
			{ProfessionID: 2, Value: 0.4},
		},
	}

	stats := eng.BuildAgentStats(agent, silo)

	assertClose(t, "avg connection", stats.AvgConnection, 0.6)
	assertClose(t, "ambition", stats.Ambition, 0.8)
	assertClose(t, "influence", stats.Influence, 0.6)
	// 威望全层派生：50×(0.8+0.6) = 70。
	assertClose(t, "political prestige", stats.PoliticalPrestige, 70)
	assertClose(t, "ap prestige bonus", stats.APPrestigeBonus, 3.5)
	// ADR-0023 开发期放开：玩家展示口径同用开发值 (年 120000、上限 10000)。
	assertClose(t, "ap base recovery", stats.APBaseRecovery, DevPlayerAPPerYear)
	assertClose(t, "ap total recovery", stats.APTotalRecovery, DevPlayerAPPerYear+3.5)
	assertClose(t, "propaganda multiplier", stats.PropagandaMultiplier, 1.4)
	assertClose(t, "rebellion base effect", stats.RebellionBaseEffect, 0.19)
}

// TestDisplayedAPRecoveryMatchesActualRecovery locks 修复2 against drift: the
// recovery the UI explains (agent_stats formula) must equal, to the digit,
// what agent_update actually grants. ADR-0023 放开后年恢复高于上限，按
// 月恢复 (年/12) 与实际月度增量对齐。
func TestDisplayedAPRecoveryMatchesActualRecovery(t *testing.T) {
	eng := NewGameEngine()
	if eng.MechanicEngine == nil {
		t.Fatal("mechanic engine unavailable")
	}
	if _, ok := eng.MechanicEngine.EventDefinition(EVENT_AGENT_UPDATE); !ok {
		t.Fatal("agent_update mechanic not loaded from events/mechanics")
	}
	silo := &model.Silo{
		ID: 1, // 玩家堡 (ActiveSiloID)
		Professions: []model.Profession{
			{ID: 1, Name: "Mayor", ClassType: "ELITE", PowerLevel: 10},
		},
	}
	agent := &model.Agent{
		Profession:   "Mayor",
		ActionPoints: 0,
		Connections:  []model.Connection{{ProfessionID: 1, Value: 0.5}},
	}
	stats := eng.BuildAgentStats(agent, silo)

	eng.UpdateAgentState(agent, 1.0/12.0, silo, nil)
	actual := agent.ActionPoints
	assertClose(t, "displayed monthly recovery vs actual agent_update recovery", stats.APTotalRecovery/12, actual)
	assertClose(t, "displayed AP max", stats.APMax, DevPlayerAPMax)
}

func assertClose(t *testing.T, label string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-6 {
		t.Fatalf("%s mismatch: got %.6f want %.6f", label, got, want)
	}
}
