package service

import (
	"path/filepath"
	"testing"

	"silo40/internal/model"
)

// 本文件原先锁定「零输入路线以 EXCLUSIONIST 收束」。常态硬化撤掉结算短路后
// (normalcyConvergence 不再直接进入结算)，零输入默认改由内容链收束：常态硬化
// 仍然照常触发并施加压力，但在当前临时数值下《遗忘》重置链先于加权仲裁完成，
// 所以默认结局是 RESET。EXCLUSIONIST 仍然具备资格、仍会进入真正发生加权仲裁
// 的候选池 (见 TestTimeLinePlayableFromNewGame 的 pool=[TIME EXCLUSIONIST])，
// 只是不再由常态硬化自动结算。
func TestZeroInputRouteConvergesWithoutNormalcyGate(t *testing.T) {
	runPlayableArchetypeMatrix(t, testZeroInputRouteConvergesWithoutNormalcyGate)
}

func testZeroInputRouteConvergesWithoutNormalcyGate(t *testing.T, archetype string) {
	svc := newGatedService(t, filepath.Join(t.TempDir(), "zero-input-playable.db"))
	if _, err := svc.CreateGame(threeSiloArchetypeRequest(2801, archetype)); err != nil {
		t.Fatalf("create game: %v", err)
	}
	for month := 1; month <= 120 && !svc.gameOver(); month++ {
		if _, err := svc.PassTime(1); err != nil {
			t.Fatalf("advance zero-input line at month %d: %v", month, err)
		}
	}

	t.Logf("settled at %d-%02d: status=%+v rebellion=%.3f population=%d",
		svc.silo.CurrentYear, svc.silo.CurrentMonth, svc.silo.VictoryStatus,
		svc.silo.Rebellion, svc.silo.TotalPopulation)
	if !contentTriggered(svc, "special:normalcy_hardens") {
		t.Fatalf("normalcy omen never fired through real play at %d-%02d",
			svc.silo.CurrentYear, svc.silo.CurrentMonth)
	}
	if !svc.gameOver() {
		t.Fatalf("zero-input route did not settle within 120 months (at %d-%02d)",
			svc.silo.CurrentYear, svc.silo.CurrentMonth)
	}
	if svc.silo.Silo1Destroyed {
		t.Fatal("zero-input settlement must not come from the post-fall destruction signal")
	}
	decision := svc.silo.VictoryStatus.Decision
	if decision == nil || decision.Selected != endingReset {
		t.Fatalf("zero-input route must settle through the content RESET path at %d-%02d: status=%+v",
			svc.silo.CurrentYear, svc.silo.CurrentMonth, svc.silo.VictoryStatus)
	}
	if outcome, err := svc.ExecuteAction(model.AgentAction{Type: model.ActionGatherInfo, TargetDept: "Mayor"}); err == nil {
		t.Fatalf("terminal state accepted another action: %+v", outcome.Result)
	}
}
