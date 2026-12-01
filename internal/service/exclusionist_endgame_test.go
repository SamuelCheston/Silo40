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

// TestExclusionistReachableViaMayorBypass 验证《深闭》在无日历锚点的前提下
// 仍有一条真实来路：玩家主动执行 MAYOR_ALLY_BYPASS（先完成 legitimacy_survey
// 门槛），6 个月后 mayor_bypass_drift 在真实内容链点火；服务端读取这条内容
// 事实请求一次统一加权评估。资格不足则模拟继续，资格成立才可能结算。
//
// 这里不直接写 VictoryStatus、不依赖 Y130，也不使用 fixture 伪造封闭秩序。
func TestExclusionistReachableViaMayorBypass(t *testing.T) {
	svc := newGatedService(t, filepath.Join(t.TempDir(), "exclusionist-bypass.db"))
	if _, err := svc.CreateGame(threeSiloRequest(4611)); err != nil {
		t.Fatalf("create game: %v", err)
	}
	if _, err := svc.PassTime(1); err != nil {
		t.Fatalf("settle opening month: %v", err)
	}
	// 走真实动作链：首次 Gather 推进到 first_signal，再与 Mayor 圈层建联到
	// 0.15 门槛，再做合法性调查，最后做 MAYOR_ALLY_BYPASS；
	// 不手动完成门槛事件、不写结局状态。
	if _, err := svc.ExecuteAction(model.AgentAction{Type: model.ActionGatherInfo, TargetDept: "Mayor"}); err != nil {
		t.Fatalf("first gather: %v", err)
	}
	for i := 0; i < 3; i++ {
		if _, err := svc.ExecuteAction(model.AgentAction{Type: model.ActionBuildConnection, TargetDept: "Mayor"}); err != nil {
			t.Fatalf("build Mayor connection %d: %v", i+1, err)
		}
	}
	executePlayerEventAction(t, svc, "LEGITIMACY_SURVEY")
	executePlayerEventAction(t, svc, "MAYOR_ALLY_BYPASS")

	for month := 1; month <= 24 && !svc.gameOver(); month++ {
		if _, err := svc.PassTime(1); err != nil {
			t.Fatalf("advance bypass line at month %d: %v", month, err)
		}
	}

	if !contentTriggered(svc, "special:mayor_bypass_drift") {
		t.Fatalf("mayor_bypass_drift never fired through real play at %d-%02d",
			svc.silo.CurrentYear, svc.silo.CurrentMonth)
	}
	if !svc.gameOver() || svc.silo.VictoryStatus == nil {
		t.Fatalf("bypass line did not settle within 24 months (at %d-%02d)",
			svc.silo.CurrentYear, svc.silo.CurrentMonth)
	}
	decision := svc.silo.VictoryStatus.Decision
	if decision == nil {
		t.Fatalf("bypass line settled without arbitration decision: %+v", svc.silo.VictoryStatus)
	}
	if decision.Selected != endingExclusionist {
		t.Fatalf("bypass inertia should select EXCLUSIONIST, got %s (pool=%v scores=%v)",
			decision.Selected, decision.Pool, decision.Scores)
	}
	inPool := false
	for _, outcome := range decision.Pool {
		if outcome == endingExclusionist {
			inPool = true
		}
	}
	if !inPool {
		t.Fatalf("selected EXCLUSIONIST absent from its own pool: %+v", decision)
	}
	t.Logf("EXCLUSIONIST reachable via real bypass play: date=%d-%02d pool=%v scores=%v",
		svc.silo.CurrentYear, svc.silo.CurrentMonth, decision.Pool, decision.Scores)
}
