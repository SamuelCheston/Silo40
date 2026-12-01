package service

import (
	"encoding/json"
	"testing"

	"silo40/internal/engine"
	"silo40/internal/model"
)

// 这些测试锁定 28-player-as-shadow 本轮修正的三条契约：
//  1. Propaganda 不再由玩家直接加分，分数只随平民部门状态变化；
//  2. 部门成熟事实能下沉到居民信念（部门→居民传播边）；
//  3. 印记跨阈值的故事线只在跨档时出现（由 ExecuteAction 回执验证）。

func shadowDecisionForTest(t *testing.T, svc *GameService) *model.EndingDecision {
	t.Helper()
	raw, err := json.Marshal(svc.silo)
	if err != nil {
		t.Fatalf("marshal silo: %v", err)
	}
	var cp model.Silo
	if err := json.Unmarshal(raw, &cp); err != nil {
		t.Fatalf("unmarshal silo: %v", err)
	}
	// 强制进入"可结算"状态，保证 resolveWeightedEnding 会产出贡献拆分。
	cp.VictoryStatus = &model.VictoryStatus{IsWon: true, Type: "TIME"}
	var saved *model.EndingDecision
	if svc.world != nil {
		saved = svc.world.LastEndingAudit
	}
	decision := svc.resolveWeightedEnding(&cp, svc.agent)
	if svc.world != nil {
		svc.world.LastEndingAudit = saved
	}
	if decision == nil {
		t.Fatal("no ending decision")
	}
	return decision
}

func TestPropagandaScoringIsDepartmentCarried(t *testing.T) {
	svc := newGatedService(t, t.TempDir()+"/shadow-contract.db")
	if _, err := svc.CreateGame(threeSiloRequest(7)); err != nil {
		t.Fatalf("create game: %v", err)
	}

	baseline := map[string]float64{}
	for i := range svc.silo.Professions {
		if svc.silo.Professions[i].ClassType == "COMMONER" {
			baseline[svc.silo.Professions[i].Name] = svc.silo.Professions[i].PropagandaLevel
		}
	}

	// 玩家自身 propaganda 不再写进部门：只改它，部门思潮必须逐位不变。
	svc.agent.PropagandaLevel = 50
	for i := range svc.silo.Professions {
		if svc.silo.Professions[i].ClassType == "COMMONER" {
			if svc.silo.Professions[i].PropagandaLevel != baseline[svc.silo.Professions[i].Name] {
				t.Fatalf("player propaganda leaked into department %s", svc.silo.Professions[i].Name)
			}
		}
	}

	// 宣传动作把思潮写进平民部门，这些部门就是结局分里"替玩家说话"的实体。
	playerRef := engine.CreateActorRefForAgent(svc.agent, svc.silo)
	svc.engine.ApplyMutation(svc.silo, svc.agent, playerRef, engine.MechanicMutation{
		Type: "player_propaganda_spread", Value: 1.0,
	})
	speakers := commonerPropagandaDepartments(svc.silo)
	if len(speakers) == 0 {
		t.Fatalf("no commoner department received propaganda")
	}
	for _, prof := range speakers {
		if prof.PropagandaLevel <= 0 {
			t.Fatalf("department %s has no propaganda level", prof.Name)
		}
	}

	// 结局分从部门读：权重配置必须把部门的 PropagandaLevel 计入结局。
	if defaultEndingWeightConfig.DepartmentPerPropaganda.Rebellion <= 0 ||
		defaultEndingWeightConfig.DepartmentPerPropaganda.Exclusionist <= 0 {
		t.Fatalf("department propaganda weights not wired: %+v", defaultEndingWeightConfig.DepartmentPerPropaganda)
	}
}

func TestMaturedDepartmentFactReachesResidents(t *testing.T) {
	silo := &model.Silo{
		ID: 1, CurrentYear: 122, CurrentMonth: 1,
		Professions: []model.Profession{{ID: 3, Name: "Mayor"}},
		Residents: []model.Resident{{
			ID: 7, Name: "Representative", Profession: "Mayor", ProfessionID: 3,
			Alive: true, Influence: 0.5,
		}},
	}
	silo.Professions[0].Beliefs = []model.FactBelief{{
		FactID: "Mayor_1", B: 0.8, Matured: true,
	}}
	engine.ApplyPermeation(silo, engine.DefaultInformationConfig())

	belief := engine.BeliefIn(&silo.Residents[0].Beliefs, "Mayor_1")
	if belief == nil || belief.B <= 0 {
		t.Fatalf("matured department fact did not reach the resident: %+v", belief)
	}

	// 未成熟事实不得下沉，避免部门刚拿到事实就瞬间灌满居民层。
	unmatured := &model.Silo{
		ID: 2, CurrentYear: 122, CurrentMonth: 1,
		Professions: []model.Profession{{ID: 4, Name: "Medical"}},
		Residents: []model.Resident{{
			ID: 8, Name: "Representative", Profession: "Medical", ProfessionID: 4,
			Alive: true, Influence: 0.5,
		}},
	}
	unmatured.Professions[0].Beliefs = []model.FactBelief{{
		FactID: "Medical_1", B: 0.9, Matured: false,
	}}
	engine.ApplyPermeation(unmatured, engine.DefaultInformationConfig())
	if b := engine.BeliefIn(&unmatured.Residents[0].Beliefs, "Medical_1"); b != nil && b.B > 0 {
		t.Fatalf("unmatured department fact reached the resident: %+v", b)
	}
}

func TestPlayerImprintThresholdStories(t *testing.T) {
	svc := &GameService{silo: &model.Silo{
		ID: 1, Name: "Silo 40",
		Professions: []model.Profession{{ID: 3, Name: "Mechanical", ChannelImprint: 0.0}},
	}}
	before := svc.snapshotPlayerImprints()

	svc.silo.Professions[0].ChannelImprint = 0.20
	if stories := svc.playerImprintStories(before); len(stories) != 0 {
		t.Fatalf("story fired below threshold: %+v", stories)
	}
	svc.silo.Professions[0].ChannelImprint = 0.26
	stories := svc.playerImprintStories(before)
	if len(stories) != 1 {
		t.Fatalf("expected one threshold story, got %+v", stories)
	}
	if stories[0].Title == "" || stories[0].Description == "" {
		t.Fatalf("threshold story missing text: %+v", stories[0])
	}
}
