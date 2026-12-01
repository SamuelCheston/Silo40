package engine

import (
	"math"
	"testing"

	"silo40/internal/model"
)

func containsFragment(list []string, fragment string) bool {
	for _, item := range list {
		if item == fragment {
			return true
		}
	}
	return false
}

// TestPlayerShareEntersRepropagationLayer locks the P1 bridge (28 §4.1):
// a player share that lands the department's own belief at or above the
// propagation floor becomes a re-propagatable fragment. Weak shares and NPC
// shares must not enter the layer.
func TestPlayerShareEntersRepropagationLayer(t *testing.T) {
	silo := &model.Silo{
		ID: 1, CurrentYear: 122, CurrentMonth: 1,
		Professions: []model.Profession{{ID: 3, Name: "Supply"}, {ID: 4, Name: "IT"}},
	}
	agent := &model.Agent{ID: 1, Name: "Operative", Profession: "Mayor"}
	e := NewGameEngine()
	player := ActorRef{Kind: ActorPlayer, AgentID: 1}
	cfg := DefaultInformationConfig()

	// Strong player share: belief crosses the floor, fact becomes shareable.
	e.ApplyMutation(silo, agent, player, MechanicMutation{
		Type: "profession_belief_absorb", Profession: "Supply", Fragment: "Mechanical_1", Source: "player", Value: 0.9,
	})
	belief := BeliefIn(&silo.Professions[0].Beliefs, "Mechanical_1")
	if belief == nil || belief.B < cfg.QualRumor {
		t.Fatalf("strong share did not cross the belief floor: %+v", belief)
	}
	if !containsFragment(silo.Professions[0].KnownFragments, "Mechanical_1") {
		t.Fatalf("strong player share did not enter the re-propagation layer: %v", silo.Professions[0].KnownFragments)
	}

	// Weak player share: below the floor, must not become shareable.
	e.ApplyMutation(silo, agent, player, MechanicMutation{
		Type: "profession_belief_absorb", Profession: "Supply", Fragment: "Mines_1", Source: "player", Value: 0.01,
	})
	if containsFragment(silo.Professions[0].KnownFragments, "Mines_1") {
		t.Fatalf("weak share entered the re-propagation layer: %v", silo.Professions[0].KnownFragments)
	}

	// NPC share: not a player action, must not enter the layer.
	e.ApplyMutation(silo, agent, ActorRef{Kind: ActorNPC, ProfessionID: 3}, MechanicMutation{
		Type: "profession_belief_absorb", Profession: "Supply", Fragment: "Agricultural_1", Source: "player", Value: 0.9,
	})
	if containsFragment(silo.Professions[0].KnownFragments, "Agricultural_1") {
		t.Fatalf("NPC share entered the re-propagation layer: %v", silo.Professions[0].KnownFragments)
	}
}

// TestPlayerImprintBoostsSocialCandidates locks the P1 decision hook: a
// department's share/build candidate weights scale by
// (1 + playerImprintDecisionGain*PlayerImprint). ChannelImprint 不参与权重
// 倍率——它只抬高月度尝试率（见 Decide），两者不能混用。
func TestPlayerImprintBoostsSocialCandidates(t *testing.T) {
	silo := &model.Silo{
		ID: 1, CurrentYear: 122, CurrentMonth: 1,
		Professions: []model.Profession{
			{ID: 3, Name: "Supply", ActionPoints: 50, KnownFragments: []string{"Supply_1"},
				Relations: map[string]float64{"IT": 1.0, "Medical": 0.1}},
			{ID: 4, Name: "IT", ActionPoints: 50},
			{ID: 5, Name: "Medical", ActionPoints: 50},
		},
	}
	view, err := CreateActorView(CreateActorRefForProfession(&silo.Professions[0]), silo, nil)
	if err != nil {
		t.Fatalf("create actor view: %v", err)
	}

	weights := func() (share, build float64) {
		for _, candidate := range (NpcBrain{}).scoreCandidates(view, silo, func(n int) int { return 0 }) {
			switch candidate.decision.Action.Type {
			case model.ActionShareInfo:
				share = candidate.weight
			case model.ActionBuildConnection:
				build = candidate.weight
			}
		}
		return share, build
	}

	share0, build0 := weights()
	if share0 == 0 || build0 == 0 {
		t.Fatalf("fixture missing social candidates: share=%v build=%v", share0, build0)
	}

	silo.Professions[0].PlayerImprint = 1.0
	share1, build1 := weights()
	if math.Abs(share1/share0-(1.0+playerImprintDecisionGain)) > 1e-9 {
		t.Fatalf("share weight did not scale by player imprint: %v → %v (want ×%v)", share0, share1, 1.0+playerImprintDecisionGain)
	}
	if math.Abs(build1/build0-(1.0+playerImprintDecisionGain)) > 1e-9 {
		t.Fatalf("build weight did not scale by player imprint: %v → %v (want ×%v)", build0, build1, 1.0+playerImprintDecisionGain)
	}
}
