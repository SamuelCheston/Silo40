package service

import (
	"path/filepath"
	"testing"

	"silo40/internal/model"
)

// 本文件原先锁定「零输入路线以 EXCLUSIONIST 收束」。常态硬化撤掉结算短路后
// (normalcyConvergence 不再直接进入结算)，零输入默认由内容链与加权仲裁决定；
// 2026-12-02 移除 Y130 终局锚点后，零输入不再有固定收局时钟，而是由既有维生/
// 叛乱压力自然走向《断层》（seed 2801 实测 bedrock 249 月、rift 479 月、
// famine 497 月）。重置链的普查/请领/执行照常点火并施加压力，但 reset_execution
// 现在只在「玩家实际接下反制却未完成」时才 emit special:reset_completed；
// 零输入没有失手事实，因此不会自动收束为 RESET。
func TestZeroInputRouteKeepsResetChainUnresolved(t *testing.T) {
	runPlayableArchetypeMatrix(t, testZeroInputRouteKeepsResetChainUnresolved)
}

func testZeroInputRouteKeepsResetChainUnresolved(t *testing.T, archetype string) {
	svc := newGatedService(t, filepath.Join(t.TempDir(), "zero-input-playable.db"))
	if _, err := svc.CreateGame(threeSiloArchetypeRequest(2801, archetype)); err != nil {
		t.Fatalf("create game: %v", err)
	}
	// 无锚点后自然收束最晚实测 497 月（seed 2801/famine）；600 月是防死循环护栏。
	for month := 1; month <= 600 && !svc.gameOver(); month++ {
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
		t.Fatalf("zero-input route did not settle within 600 months (at %d-%02d)",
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
