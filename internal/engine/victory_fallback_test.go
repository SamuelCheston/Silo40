package engine

import (
	"fmt"
	"testing"

	"silo40/internal/model"
)

// TestVictoryCheckMechanicRequestsLockedPact 锁住 JS 主路径的约章评估请求。
func TestVictoryCheckMechanicRequestsLockedPact(t *testing.T) {
	e := NewGameEngine()
	silo := &model.Silo{TotalPopulation: 1000, Silo1Destroyed: true}
	silo.Authority.Judicial.PactLocked = true
	e.runEventMechanic(EVENT_VICTORY_CHECK, e.CreateVictoryCheckEvent(silo, &model.Agent{}), NewEventContext())
	if silo.VictoryStatus == nil || !silo.VictoryStatus.IsWon || silo.VictoryStatus.Type != "RULE_OF_LAW" {
		t.Fatalf("JS victory check must request RULE_OF_LAW from PactLocked, got %+v", silo.VictoryStatus)
	}
}

// TestVictoryCheckMechanicRequestsPersonalRule 锁住 PERSONAL_RULE 的自足入口：
// 具名 Mayor 实际接管秩序后，victory_check 自己就能发出终局请求，不依赖约章
// 锁定、叛乱或一号堡覆灭。口径须与 service.personalRuleEligible 同步。
func TestVictoryCheckMechanicRequestsPersonalRule(t *testing.T) {
	e := NewGameEngine()
	silo := &model.Silo{TotalPopulation: 1000, Legitimacy: 0.8}
	silo.Mayor.HolderResidentID = 7
	silo.Authority.W = 20
	silo.Authority.PoliceObedience = 0.7
	silo.Authority.Judicial.Regime = "SWING"
	e.runEventMechanic(EVENT_VICTORY_CHECK, e.CreateVictoryCheckEvent(silo, &model.Agent{}), NewEventContext())
	if silo.VictoryStatus == nil || !silo.VictoryStatus.IsWon || silo.VictoryStatus.Type != "PERSONAL_RULE" {
		t.Fatalf("JS victory check must request PERSONAL_RULE from a self-sufficient mayor order, got %+v", silo.VictoryStatus)
	}

	// W 未退时不得发出人治请求。
	blocked := &model.Silo{TotalPopulation: 1000, Legitimacy: 0.8}
	blocked.Mayor.HolderResidentID = 7
	blocked.Authority.W = 40
	blocked.Authority.PoliceObedience = 0.7
	blocked.Authority.Judicial.Regime = "SWING"
	e.runEventMechanic(EVENT_VICTORY_CHECK, e.CreateVictoryCheckEvent(blocked, &model.Agent{}), NewEventContext())
	if blocked.VictoryStatus != nil {
		t.Fatalf("高 W 的 Mayor 秩序不得请求 PERSONAL_RULE, got %+v", blocked.VictoryStatus)
	}
}

// TestVictoryCheckMechanicRequiresGateMaturedFacts 锁住 JS 主路径与仲裁共用
// 的《共证》结构门：每个部门只成熟 1 条事实、而 gate=2 时，victory_check
// 不得发出 INFORMATION 请求（否则会被仲裁提前落下非共证结局）；补到 gate
// 条成熟事实后才请求。
func TestVictoryCheckMechanicRequiresGateMaturedFacts(t *testing.T) {
	e := NewGameEngine()
	gate := DefaultInformationConfig().GateFactCount
	gatedSilo := func(matured int) *model.Silo {
		silo := &model.Silo{TotalPopulation: 1000}
		for _, name := range []string{"IT", "Mayor"} {
			dept := model.Profession{Name: name}
			for i := 0; i < matured; i++ {
				dept.Beliefs = append(dept.Beliefs, model.FactBelief{
					FactID:  name + "_" + string(rune('A'+i)),
					B:       0.9,
					Matured: true,
				})
			}
			silo.Professions = append(silo.Professions, dept)
		}
		return silo
	}

	below := gatedSilo(gate - 1)
	e.runEventMechanic(EVENT_VICTORY_CHECK, e.CreateVictoryCheckEvent(below, &model.Agent{}), NewEventContext())
	if below.VictoryStatus != nil {
		t.Fatalf("victory_check must not request below the gate (%d matured, gate=%d), got %+v",
			gate-1, gate, below.VictoryStatus)
	}

	atGate := gatedSilo(gate)
	e.runEventMechanic(EVENT_VICTORY_CHECK, e.CreateVictoryCheckEvent(atGate, &model.Agent{}), NewEventContext())
	if atGate.VictoryStatus == nil || !atGate.VictoryStatus.IsWon || atGate.VictoryStatus.Type != "INFORMATION" {
		t.Fatalf("victory_check must request INFORMATION at the gate (%d matured), got %+v",
			gate, atGate.VictoryStatus)
	}
}

// TestVictoryCheckPathsShareGateSemantics locks the JS main path and the Go
// fallback to ONE criterion: every department must hold at least
// InformationConfig.GateFactCount MATURED facts. Both paths are driven with the
// same silo state and must make the same request. In particular, a department
// that knows 5+ fragments but has fewer than gate matured facts must NOT
// request INFORMATION on either path — that divergence previously let 裂境's
// charter line be settled early by the old "≥5 unique fragments" fallback.
func TestVictoryCheckPathsShareGateSemantics(t *testing.T) {
	gate := DefaultInformationConfig().GateFactCount

	state := func(maturedFacts, knownFragments int) *model.Silo {
		silo := &model.Silo{TotalPopulation: 1000}
		for _, name := range []string{"IT", "Mayor"} {
			dept := model.Profession{Name: name}
			for i := 0; i < knownFragments; i++ {
				dept.KnownFragments = append(dept.KnownFragments, fmt.Sprintf("%s_known_%d", name, i))
			}
			for i := 0; i < maturedFacts; i++ {
				dept.Beliefs = append(dept.Beliefs, model.FactBelief{
					FactID:  fmt.Sprintf("%s_matured_%d", name, i),
					B:       0.9,
					Matured: true,
				})
			}
			silo.Professions = append(silo.Professions, dept)
		}
		return silo
	}

	type outcome struct {
		requested bool
		kind      string
	}
	observe := func(jsPath bool, silo *model.Silo) outcome {
		if jsPath {
			e := NewGameEngine()
			e.runEventMechanic(EVENT_VICTORY_CHECK, e.CreateVictoryCheckEvent(silo, &model.Agent{}), NewEventContext())
		} else {
			(&GameEngine{}).checkVictoryConditions(silo, &model.Agent{})
		}
		if silo.VictoryStatus == nil {
			return outcome{}
		}
		return outcome{requested: true, kind: silo.VictoryStatus.Type}
	}

	cases := []struct {
		name           string
		matured        int
		knownFragments int
		wantRequest    bool
	}{
		{"zero matured", 0, 6, false},
		{"5+ known fragments but below the gate", gate - 1, 6, false},
		{"at the gate", gate, 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			js := observe(true, state(tc.matured, tc.knownFragments))
			goFallback := observe(false, state(tc.matured, tc.knownFragments))
			if js != goFallback {
				t.Fatalf("JS and Go fallback disagree (gate=%d, matured=%d, known=%d): js=%+v go=%+v",
					gate, tc.matured, tc.knownFragments, js, goFallback)
			}
			if js.requested != tc.wantRequest {
				t.Fatalf("requested=%v, want %v (gate=%d, matured=%d, known=%d): %+v",
					js.requested, tc.wantRequest, gate, tc.matured, tc.knownFragments, js)
			}
			if tc.wantRequest && js.kind != "INFORMATION" {
				t.Fatalf("expected INFORMATION request at the gate, got %q", js.kind)
			}
		})
	}
}

// TestCheckVictoryConditionsFallbackSemantics 锁住 Go 兜底结局镜像的语义。
// 该镜像是 events/mechanics/core_systems.js VICTORY_CHECK mechanic 的降级
// 副本（JS 缺失/报错时生效）；修改任一侧结局规则必须同步另一侧并更新本测试。
func TestCheckVictoryConditionsFallbackSemantics(t *testing.T) {
	e := &GameEngine{}
	gate := DefaultInformationConfig().GateFactCount

	matured := func(name string, count int) model.Profession {
		dept := model.Profession{Name: name}
		for i := 0; i < count; i++ {
			dept.Beliefs = append(dept.Beliefs, model.FactBelief{
				FactID:  name + "_" + string(rune('A'+i)),
				B:       0.9,
				Matured: true,
			})
		}
		return dept
	}
	baseSilo := func() *model.Silo {
		return &model.Silo{
			TotalPopulation: 1000,
			Professions:     []model.Profession{matured("IT", gate-1)},
		}
	}
	agent := &model.Agent{}

	t.Run("safeguard risk triggers DEATH loss first", func(t *testing.T) {
		silo := baseSilo()
		silo.SafeguardRisk = 1.0
		silo.Silo1Destroyed = true // 优先级低于 safeguard 的判定必须被压在后面
		e.checkVictoryConditions(silo, agent)
		if silo.VictoryStatus == nil || silo.VictoryStatus.IsWon || silo.VictoryStatus.Type != "DEATH" {
			t.Fatalf("expected DEATH loss, got %+v", silo.VictoryStatus)
		}
	})

	t.Run("all departments holding the gate's matured facts wins INFORMATION", func(t *testing.T) {
		silo := baseSilo()
		silo.Professions = []model.Profession{matured("IT", gate), matured("Mayor", gate)}
		e.checkVictoryConditions(silo, agent)
		if silo.VictoryStatus == nil || !silo.VictoryStatus.IsWon || silo.VictoryStatus.Type != "INFORMATION" {
			t.Fatalf("expected INFORMATION win, got %+v", silo.VictoryStatus)
		}
	})

	t.Run("one matured fact per department does not request below the gate", func(t *testing.T) {
		silo := baseSilo()
		silo.Professions = []model.Profession{matured("IT", gate-1), matured("Mayor", gate-1)}
		e.checkVictoryConditions(silo, agent)
		if silo.VictoryStatus != nil {
			t.Fatalf("expected no premature request below the gate, got %+v", silo.VictoryStatus)
		}
	})

	t.Run("locked pact requests RULE_OF_LAW before TIME", func(t *testing.T) {
		silo := baseSilo()
		silo.Authority.Judicial.PactLocked = true
		silo.Silo1Destroyed = true
		e.checkVictoryConditions(silo, agent)
		if silo.VictoryStatus == nil || !silo.VictoryStatus.IsWon || silo.VictoryStatus.Type != "RULE_OF_LAW" {
			t.Fatalf("expected RULE_OF_LAW evaluation request, got %+v", silo.VictoryStatus)
		}
	})

	t.Run("silo1 destroyed wins TIME", func(t *testing.T) {
		silo := baseSilo()
		silo.Silo1Destroyed = true
		e.checkVictoryConditions(silo, agent)
		if silo.VictoryStatus == nil || !silo.VictoryStatus.IsWon || silo.VictoryStatus.Type != "TIME" {
			t.Fatalf("expected TIME win, got %+v", silo.VictoryStatus)
		}
	})

	t.Run("agent suspicion at cap loses AGENT_COMPROMISED before rebellion", func(t *testing.T) {
		silo := baseSilo()
		silo.Rebellion = 1.0 // 怀疑度优先于叛乱判定
		compromised := &model.Agent{SuspicionLevel: 1.0}
		e.checkVictoryConditions(silo, compromised)
		if silo.VictoryStatus == nil || silo.VictoryStatus.IsWon || silo.VictoryStatus.Type != "AGENT_COMPROMISED" {
			t.Fatalf("expected AGENT_COMPROMISED loss, got %+v", silo.VictoryStatus)
		}
	})

	t.Run("rebellion at cap wins REBELLION", func(t *testing.T) {
		silo := baseSilo()
		silo.Rebellion = 1.0
		e.checkVictoryConditions(silo, agent)
		if silo.VictoryStatus == nil || !silo.VictoryStatus.IsWon || silo.VictoryStatus.Type != "REBELLION" {
			t.Fatalf("expected REBELLION win, got %+v", silo.VictoryStatus)
		}
	})

	t.Run("public order vacuum with closed order requests EXCLUSIONIST", func(t *testing.T) {
		silo := baseSilo()
		silo.PublicOrderVacuum = true
		silo.Cohorts = []model.PopulationCohort{{
			ID: 1, SiloID: silo.ID, Count: 1000,
			Ideologies: map[string]float64{model.IdeologyLoyalty: 0.7, model.IdeologyProForeign: 0.2},
		}}
		e.checkVictoryConditions(silo, agent)
		if silo.VictoryStatus == nil || !silo.VictoryStatus.IsWon || silo.VictoryStatus.Type != "EXCLUSIONIST" {
			t.Fatalf("expected EXCLUSIONIST evaluation request, got %+v", silo.VictoryStatus)
		}
	})

	t.Run("public order vacuum without closed dominance does not request", func(t *testing.T) {
		silo := baseSilo()
		silo.PublicOrderVacuum = true
		silo.Cohorts = []model.PopulationCohort{{
			ID: 1, SiloID: silo.ID, Count: 1000,
			Ideologies: map[string]float64{model.IdeologyLoyalty: 0.2, model.IdeologyProForeign: 0.6},
		}}
		e.checkVictoryConditions(silo, agent)
		if silo.VictoryStatus != nil {
			t.Fatalf("open order must not request EXCLUSIONIST, got %+v", silo.VictoryStatus)
		}
	})

	t.Run("extinction loses DEATH", func(t *testing.T) {
		silo := baseSilo()
		silo.TotalPopulation = 0
		e.checkVictoryConditions(silo, agent)
		if silo.VictoryStatus == nil || silo.VictoryStatus.IsWon || silo.VictoryStatus.Type != "DEATH" {
			t.Fatalf("expected DEATH loss, got %+v", silo.VictoryStatus)
		}
	})

	t.Run("no ending leaves status nil", func(t *testing.T) {
		silo := baseSilo()
		e.checkVictoryConditions(silo, agent)
		if silo.VictoryStatus != nil {
			t.Fatalf("expected nil victory status, got %+v", silo.VictoryStatus)
		}
	})

	t.Run("already-won status is never overwritten", func(t *testing.T) {
		silo := baseSilo()
		silo.VictoryStatus = &model.VictoryStatus{IsWon: true, Type: "INFORMATION"}
		silo.TotalPopulation = 0 // 若被覆盖会变成 DEATH
		e.checkVictoryConditions(silo, agent)
		if silo.VictoryStatus.Type != "INFORMATION" || !silo.VictoryStatus.IsWon {
			t.Fatalf("won status must be preserved, got %+v", silo.VictoryStatus)
		}
	})
}
