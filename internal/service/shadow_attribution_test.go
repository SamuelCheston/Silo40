package service

import (
	"math"
	"reflect"
	"strings"
	"testing"

	"silo40/internal/model"
)

// TestPlayerShadowAttributionKeepsOutcome locks the P0 ending change
// (28-player-as-shadow §8): when departments carry a PlayerImprint, the
// standalone player contribution disappears and its per-outcome support is
// carried by department entries in proportion to the imprint. Totals, the
// selected ending and decision.Scores must stay identical; with zero imprint
// the legacy player entry is untouched.
func TestPlayerShadowAttributionKeepsOutcome(t *testing.T) {
	svc, station, agent := weightedEndingFixture("INFORMATION")
	for _, prof := range []model.Profession{{ID: 1, Name: "IT"}, {ID: 2, Name: "Judicial"}} {
		prof.Beliefs = []model.FactBelief{
			{FactID: "a", B: permeationSeedB}, {FactID: "b", B: permeationSeedB}, {FactID: "c", B: permeationSeedB},
		}
		station.Professions = append(station.Professions, prof)
	}
	matureStationBeliefsThroughRealMonths(station)
	qualifyInformationResidents(station)

	control := svc.resolveWeightedEnding(station, agent)
	if control == nil || control.Selected != endingInformation {
		t.Fatalf("fixture did not qualify INFORMATION: %+v", control)
	}
	if !hasContributionKind(control, "player") {
		t.Fatalf("control run must keep the legacy player contribution: %+v", control.Contributions)
	}

	station.Professions[0].PlayerImprint = 0.6
	station.Professions[1].PlayerImprint = 0.4
	attributed := svc.resolveWeightedEnding(station, agent)
	if attributed == nil {
		t.Fatal("expected an attributed decision")
	}
	if attributed.Selected != control.Selected {
		t.Fatalf("attribution changed the selected ending: %s → %s", control.Selected, attributed.Selected)
	}
	if !reflect.DeepEqual(attributed.Scores, control.Scores) {
		t.Fatalf("attribution changed outcome scores: %+v → %+v", control.Scores, attributed.Scores)
	}
	if hasContributionKind(attributed, "player") {
		t.Fatalf("player must not stay a standalone contributor once imprint exists: %+v", attributed.Contributions)
	}
	if got := countContributionKind(attributed, playerShadowAttributionKind); got != 2 {
		t.Fatalf("expected 2 department contributions, got %d: %+v", got, attributed.Contributions)
	}
	// Per-outcome totals must equal the tallied scores (exact remainder).
	for _, outcome := range endingOutcomeOrder {
		sum := 0.0
		for _, contribution := range attributed.Contributions {
			sum += contribution.Scores[outcome]
		}
		if math.Abs(sum-attributed.Scores[outcome]) > 1e-9 {
			t.Fatalf("attribution total mismatch for %s: contributions=%v scores=%v", outcome, sum, attributed.Scores[outcome])
		}
	}
	if !strings.Contains(attributed.Reason, "影子印记") {
		t.Fatalf("settlement narrative missing the shadow line: %q", attributed.Reason)
	}
}

// TestShadowAttributionDeterministic guards the determinism contract: the same
// state produces a byte-identical attributed decision on repeat runs.
func TestShadowAttributionDeterministic(t *testing.T) {
	svc, station, agent := weightedEndingFixture("INFORMATION")
	for _, prof := range []model.Profession{{ID: 1, Name: "IT"}, {ID: 2, Name: "Judicial"}} {
		prof.Beliefs = []model.FactBelief{
			{FactID: "a", B: permeationSeedB}, {FactID: "b", B: permeationSeedB}, {FactID: "c", B: permeationSeedB},
		}
		prof.PlayerImprint = 0.5
		station.Professions = append(station.Professions, prof)
	}
	matureStationBeliefsThroughRealMonths(station)

	first := svc.resolveWeightedEnding(station, agent)
	second := svc.resolveWeightedEnding(station, agent)
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("attribution is not deterministic:\n%+v\n%+v", first, second)
	}
}

func hasContributionKind(decision *model.EndingDecision, kind string) bool {
	return countContributionKind(decision, kind) > 0
}

func countContributionKind(decision *model.EndingDecision, kind string) int {
	count := 0
	for _, contribution := range decision.Contributions {
		if contribution.Kind == kind {
			count++
		}
	}
	return count
}
