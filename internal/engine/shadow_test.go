package engine

import (
	"testing"

	"silo40/internal/model"
)

func shadowTestSilo() *model.Silo {
	return &model.Silo{
		ID: 1, CurrentYear: 122, CurrentMonth: 1,
		Professions: []model.Profession{{ID: 3, Name: "Supply"}, {ID: 4, Name: "IT"}},
	}
}

// TestPlayerActionsWritePlayerImprint locks the P0 shadow write path (28 §3):
// only the player's own actions raise a department's PlayerImprint. NPC actions,
// leak observations and non-player actors must leave it untouched.
func TestPlayerActionsWritePlayerImprint(t *testing.T) {
	silo := shadowTestSilo()
	agent := &model.Agent{ID: 1, Name: "Operative", Profession: "IT"}
	e := NewGameEngine()
	player := ActorRef{Kind: ActorPlayer, AgentID: 1}

	// A player share writes the receiving department's imprint.
	e.ApplyMutation(silo, agent, player, MechanicMutation{
		Type: "profession_belief_absorb", Profession: "Supply", Fragment: "Supply_1", Source: "player", Value: 0.3,
	})
	afterShare := silo.Professions[0].PlayerImprint
	if afterShare <= 0 {
		t.Fatalf("player share did not write imprint: %+v", silo.Professions[0])
	}

	// The same mutation submitted by an NPC actor must not write.
	e.ApplyMutation(silo, agent, ActorRef{Kind: ActorNPC, ProfessionID: 3}, MechanicMutation{
		Type: "profession_belief_absorb", Profession: "Supply", Fragment: "Supply_1", Source: "player", Value: 0.3,
	})
	if silo.Professions[0].PlayerImprint != afterShare {
		t.Fatalf("NPC action wrote player imprint: %v → %v", afterShare, silo.Professions[0].PlayerImprint)
	}

	// Leak facts are exposure, not shaping: they must not write.
	e.ApplyMutation(silo, agent, player, MechanicMutation{
		Type: "profession_belief_absorb", Profession: "Supply", Fragment: LeakFactPrefix + "Supply_1", Source: "player", Value: 0.3,
	})
	if silo.Professions[0].PlayerImprint != afterShare {
		t.Fatalf("leak observation wrote player imprint: %v → %v", afterShare, silo.Professions[0].PlayerImprint)
	}

	// A player connection build writes.
	e.ApplyMutation(silo, agent, player, MechanicMutation{
		Type: "actor_connection_delta", ConnectionDept: "Supply", Value: 0.1,
	})
	afterConnection := silo.Professions[0].PlayerImprint
	if afterConnection <= afterShare {
		t.Fatalf("player connection did not write imprint: %v → %v", afterShare, afterConnection)
	}

	// A player incite (panic) writes.
	e.ApplyMutation(silo, agent, player, MechanicMutation{
		Type: "profession_metric_delta", Profession: "Supply", Field: "panic_value", Value: 0.2,
	})
	if silo.Professions[0].PlayerImprint <= afterConnection {
		t.Fatalf("player incite did not write imprint: %v → %v", afterConnection, silo.Professions[0].PlayerImprint)
	}

	// Another player's department is untouched by actions aimed at Supply.
	if silo.Professions[1].PlayerImprint != 0 {
		t.Fatalf("unrelated department gained imprint: %+v", silo.Professions[1])
	}
}
