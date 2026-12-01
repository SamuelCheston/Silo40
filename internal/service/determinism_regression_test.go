package service

// 确定性契约回归：同种子双跑，比对完整状态（不是只比结局）。
// 默认跳过；CI/本地需要时 SILO40_DETERMINISM=1 打开，避免拖慢常规全量。
//
// 覆盖本轮新增的三条月度分支：
//   A. 出逃结算 (EvaluationRequested + 堡外月度维持)；
//   B. 宪章锁定 (公议窗口冻结 + 决定性冲击)；
//   C. 居民层月度渗透 (居民 B 越过 0.75)。
//
// 比对范围：Silo (含 EscapedGroup / Authority / 居民与部门信念)、World、
// Agent、contentStates、delayTasks。持久层墙钟 created_at/updated_at 不是
// 游戏状态，比对前剔除；LastTriggeredTimestamp 这类仿真时间戳照常参与。

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"silo40/internal/model"
)

func TestDeterminismNewMonthlyBranches(t *testing.T) {
	if os.Getenv("SILO40_DETERMINISM") != "1" {
		t.Skip("set SILO40_DETERMINISM=1 to run the full-state determinism contract")
	}

	// A. 出逃结算路径。
	runEscape := func() (*GameService, string) {
		r := newFamineEscapeRunner(t, "det-escape", 2402, "full")
		r.playLine("full")
		return r.svc, r.rec.Ending
	}
	svcA1, endA1 := runEscape()
	stateA1 := fullStateBytes(svcA1)
	svcA2, endA2 := runEscape()
	stateA2 := fullStateBytes(svcA2)
	if endA1 != "REBELLION" || endA2 != "REBELLION" {
		t.Fatalf("escape route did not settle REBELLION: %s / %s", endA1, endA2)
	}
	if !svcA1.silo.EscapedGroup.EvaluationRequested || !svcA2.silo.EscapedGroup.EvaluationRequested {
		t.Fatalf("escape evaluation request not recorded: %v / %v",
			svcA1.silo.EscapedGroup.EvaluationRequested, svcA2.silo.EscapedGroup.EvaluationRequested)
	}
	assertSameState(t, "escape/REBELLION seed=2402", stateA1, stateA2)

	// B. 宪章锁定路径。
	runCovenant := func() *GameService {
		return runRuleOfLawLine(t, "rift")
	}
	svcB1 := runCovenant()
	stateB1 := fullStateBytes(svcB1)
	svcB2 := runCovenant()
	stateB2 := fullStateBytes(svcB2)
	if !svcB1.silo.Authority.Judicial.PactLocked || !svcB2.silo.Authority.Judicial.PactLocked {
		t.Fatalf("covenant route did not lock the pact: %v / %v",
			svcB1.silo.Authority.Judicial.PactLocked, svcB2.silo.Authority.Judicial.PactLocked)
	}
	assertSameState(t, "covenant/PACT seed=2420", stateB1, stateB2)

	// C. 居民层月度渗透。
	runPermeation := func() (*GameService, float64) {
		svc := bootstrapRealContent(t)
		if _, err := svc.CreateGame(threeSiloRequest(2402)); err != nil {
			t.Fatalf("create game: %v", err)
		}
		for month := 0; month < 48 && !svc.gameOver(); month++ {
			if _, err := svc.PassTime(1); err != nil {
				t.Fatalf("pass time: %v", err)
			}
		}
		maxB := 0.0
		for i := range svc.silo.Residents {
			for _, belief := range svc.silo.Residents[i].Beliefs {
				if belief.B > maxB {
					maxB = belief.B
				}
			}
		}
		return svc, maxB
	}
	svcC1, maxB1 := runPermeation()
	stateC1 := fullStateBytes(svcC1)
	svcC2, maxB2 := runPermeation()
	stateC2 := fullStateBytes(svcC2)
	if maxB1 < 0.75 || maxB2 < 0.75 {
		t.Fatalf("resident permeation did not cross 0.75: %.3f / %.3f", maxB1, maxB2)
	}
	assertSameState(t, "permeation/residents seed=2402", stateC1, stateC2)
	t.Logf("permeation max resident B: %.3f / %.3f", maxB1, maxB2)
}

func fullStateBytes(svc *GameService) []byte {
	payload := struct {
		Silo          *model.Silo
		World         *model.World
		Agent         *model.Agent
		ContentStates map[uint]map[string]model.ContentEventState
		DelayTasks    map[string]*delayTask
	}{svc.silo, svc.world, svc.agent, svc.contentStates, svc.delayTasks}
	raw, err := json.Marshal(payload)
	if err != nil {
		panic(err)
	}
	var generic interface{}
	if err := json.Unmarshal(raw, &generic); err != nil {
		panic(err)
	}
	stripWallClock(generic)
	canonical, err := json.Marshal(generic)
	if err != nil {
		panic(err)
	}
	return canonical
}

// stripWallClock 去掉持久层写入的墙钟时间；其余字段一律参与比对。
func stripWallClock(v interface{}) {
	switch node := v.(type) {
	case map[string]interface{}:
		delete(node, "created_at")
		delete(node, "updated_at")
		for _, child := range node {
			stripWallClock(child)
		}
	case []interface{}:
		for _, child := range node {
			stripWallClock(child)
		}
	}
}

func assertSameState(t *testing.T, label string, a, b []byte) {
	t.Helper()
	if bytes.Equal(a, b) {
		t.Logf("%s: identical (%d bytes)", label, len(a))
		return
	}
	at := 0
	for at < len(a) && at < len(b) && a[at] == b[at] {
		at++
	}
	lo := at - 120
	if lo < 0 {
		lo = 0
	}
	hiA, hiB := at+160, at+160
	if hiA > len(a) {
		hiA = len(a)
	}
	if hiB > len(b) {
		hiB = len(b)
	}
	t.Fatalf("%s: state diverged at byte %d\nA: %s\nB: %s", label, at, a[lo:hiA], b[lo:hiB])
}
