package service

import (
	"path/filepath"
	"testing"

	"silo40/internal/model"
)

// 本文件原先锁定「零输入路线以 EXCLUSIONIST 收束」。常态硬化撤掉结算短路后
// (normalcyConvergence 不再直接进入结算)，零输入默认由内容链与长程地平线
// (Y130M1) 的加权仲裁共同决定。重置链的普查/请领/执行照常点火并施加压力，
// 但 reset_execution 现在只在「玩家实际接下反制却未完成」时才 emit
// special:reset_completed；零输入没有失手事实，因此不再自动收束为 RESET。
func TestZeroInputRouteKeepsResetChainUnresolved(t *testing.T) {
	runPlayableArchetypeMatrix(t, testZeroInputRouteKeepsResetChainUnresolved)
}

func testZeroInputRouteKeepsResetChainUnresolved(t *testing.T, archetype string) {
	svc := newGatedService(t, filepath.Join(t.TempDir(), "zero-input-playable.db"))
	if _, err := svc.CreateGame(threeSiloArchetypeRequest(2801, archetype)); err != nil {
		t.Fatalf("create game: %v", err)
	}
	for month := 1; month <= 240 && !svc.gameOver(); month++ {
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
	for _, key := range []string{
		"special:reset_omen_census",
		"crisis:reset_omen_requisition",
		"crisis:reset_execution",
	} {
		if !contentTriggered(svc, key) {
			t.Fatalf("%s did not fire through zero-input play at %d-%02d",
				key, svc.silo.CurrentYear, svc.silo.CurrentMonth)
		}
	}
	if contentTriggered(svc, resetFactKey) {
		t.Fatal("zero-input play must not emit special:reset_completed without a real failure fact")
	}
	if !svc.gameOver() {
		t.Fatalf("zero-input route did not settle within 240 months (at %d-%02d)",
			svc.silo.CurrentYear, svc.silo.CurrentMonth)
	}
	decision := svc.silo.VictoryStatus.Decision
	if decision == nil || decision.Selected == endingReset {
		t.Fatalf("zero-input route settled as RESET without a failure fact at %d-%02d: status=%+v",
			svc.silo.CurrentYear, svc.silo.CurrentMonth, svc.silo.VictoryStatus)
	}
	if outcome, err := svc.ExecuteAction(model.AgentAction{Type: model.ActionGatherInfo, TargetDept: "Mayor"}); err == nil {
		t.Fatalf("terminal state accepted another action: %+v", outcome.Result)
	}
}
