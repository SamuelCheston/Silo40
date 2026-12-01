package service

import (
	"path/filepath"
	"testing"

	"silo40/internal/engine"
	"silo40/internal/model"
)

// 内容厚度补点的真实动作见证：新增的两条分歧链与听证分歧必须能从可见卡
// 走通，并由不同选择触发不同的后续事件。只读内容状态与关卡，不碰平衡常数。
func TestAddedContentBranchesPlayable(t *testing.T) {
	svc := newGatedService(t, filepath.Join(t.TempDir(), "content-thickness.db"))
	req := threeSiloArchetypeRequest(2420, engine.ArchetypeBedrock)
	req.Profession = "Mines"
	req.StartYear = 120
	if _, err := svc.CreateGame(req); err != nil {
		t.Fatal(err)
	}
	advanceTo := func(year, month int) {
		for guard := 0; guard < 120; guard++ {
			if svc.silo.CurrentYear == year && svc.silo.CurrentMonth == month {
				return
			}
			if _, err := svc.PassTime(1); err != nil {
				t.Fatal(err)
			}
			if svc.gameOver() {
				t.Fatalf("game ended before %d-%02d", year, month)
			}
		}
		t.Fatalf("did not reach %d-%02d", year, month)
	}
	card := func(id string) *model.PlayerActionMeta {
		for _, a := range svc.availablePlayerActions() {
			if a.ID == id {
				cp := a
				return &cp
			}
		}
		return nil
	}
	do := func(id string) {
		c := card(id)
		if c == nil || !c.Enabled {
			t.Fatalf("card %s not enabled at %d-%02d", id, svc.silo.CurrentYear, svc.silo.CurrentMonth)
		}
		out, err := svc.ExecuteAction(model.AgentAction{Type: model.ActionPlayerEvent, ActionID: id})
		if err != nil || out == nil || !out.Result.Executed {
			t.Fatalf("execute %s: %v", id, err)
		}
	}
	state := func(key string) bool { return contentTriggered(svc, key) }

	// 第一链：配给账 → 公开对账 → 余波。
	advanceTo(122, 8)
	if !state("special:supply_ledger_dispute") {
		t.Fatal("supply_ledger_dispute did not fire by 122-08")
	}
	do("SUPPLY_DISPUTE_AUDIT")
	if !state("player_actions:supply_dispute_audit") {
		t.Fatal("audit choice did not register")
	}
	if card("SUPPLY_DISPUTE_BURY") != nil {
		t.Fatal("bury card should hide after audit")
	}
	advanceTo(122, 9)
	if !state("special:supply_ledger_echo") {
		t.Fatal("supply_ledger_echo did not fire at 122-09")
	}

	// 第二链：调阅窗口 → 递单 → 回执余波。
	advanceTo(123, 8)
	if !state("special:records_window_narrows") {
		t.Fatal("records_window_narrows did not fire by 123-08")
	}
	do("RECORDS_REQUEST_COPY")
	advanceTo(123, 11)
	if !state("special:records_window_echo") {
		t.Fatal("records_window_echo did not fire at 123-11")
	}

	// 第三链：听证排期 → 公开排期 → 公开听证结果（闭门结果不得触发）。
	advanceTo(125, 9)
	if !state("special:public_hearing_scheduling") {
		t.Fatal("public_hearing_scheduling did not fire by 125-09")
	}
	do("HEARING_OPEN_SCHEDULE")
	if card("HEARING_CLOSED_SCHEDULE") != nil {
		t.Fatal("closed hearing card should hide after open schedule")
	}
	advanceTo(126, 6)
	if !state("special:hearing_open_held") {
		t.Fatal("hearing_open_held did not fire at 126-06")
	}
	if state("special:hearing_closed_held") {
		t.Fatal("hearing_closed_held must not fire after open schedule")
	}
}

// 长期停留的一次性卡到期：回查窗口在 124-01 关闭后不再出现。
func TestReceiverVerifyExpires(t *testing.T) {
	svc := newGatedService(t, filepath.Join(t.TempDir(), "receiver-expiry.db"))
	req := threeSiloArchetypeRequest(2420, engine.ArchetypeBedrock)
	req.Profession = "Mines"
	req.StartYear = 120
	if _, err := svc.CreateGame(req); err != nil {
		t.Fatal(err)
	}
	for guard := 0; guard < 80; guard++ {
		if svc.silo.CurrentYear == 124 && svc.silo.CurrentMonth == 1 {
			break
		}
		if _, err := svc.PassTime(1); err != nil {
			t.Fatal(err)
		}
	}
	if !contentTriggered(svc, "special:receiver_window_closes") {
		t.Fatal("receiver_window_closes did not fire at 124-01")
	}
	for _, a := range svc.availablePlayerActions() {
		if a.ID == "RECEIVER_VERIFY_ACCOMPANY" {
			t.Fatal("receiver verify card should be hidden after window closes")
		}
	}
}
