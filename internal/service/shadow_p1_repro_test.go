package service

import (
	"reflect"
	"testing"
)

// TestShadowP1SameSeedDoubleRun locks P1's determinism contract: the whole
// player-share → department re-propagation loop (imprint write, share/build
// weight read, known-fragment bridge) must produce an identical record on two
// same-seed runs. Uses the deterministic rhythmic strategy from the info
// economy harness, which actually shares into departments.
func TestShadowP1SameSeedDoubleRun(t *testing.T) {
	first := runEconGame(t, 7, strategyRhythmic)
	second := runEconGame(t, 7, strategyRhythmic)
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("P1 loop diverged on same seed:\nA=%+v\nB=%+v", first, second)
	}
}
