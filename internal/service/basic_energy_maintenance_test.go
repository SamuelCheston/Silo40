package service

// 通用基础维护的回归测试：任意职业都能执行，且确实补充能源。
// 这是“非补给职业没有可行能源回路”这一机制缺口的守卫测试。

import (
	"path/filepath"
	"testing"

	"silo40/internal/model"
)

func TestBasicEnergyMaintenanceAvailableToAnyProfession(t *testing.T) {
	for _, profession := range []string{"Mechanical", "Supply", "Agricultural", "Mines", "Medical", "Mayor"} {
		profession := profession
		t.Run(profession, func(t *testing.T) {
			svc := newGatedService(t, filepath.Join(t.TempDir(), "basic-upkeep-"+profession+".db"))
			req := threeSiloArchetypeRequest(2401, "")
			req.Profession = profession
			if _, err := svc.CreateGame(req); err != nil {
				t.Fatalf("create game: %v", err)
			}
			// 用真实的探查 + 分享打开 first_signal（动作的开放条件），
			// 不白盒写 stage，确保“任意职业”走的是同一条门控链路。
			if _, err := svc.ExecuteAction(model.AgentAction{Type: model.ActionGatherInfo, TargetDept: "Mayor"}); err != nil {
				t.Fatalf("gather: %v", err)
			}
			if len(svc.agent.KnownFragments) == 0 {
				t.Fatalf("no known fragment after gather")
			}
			if _, err := svc.ExecuteAction(model.AgentAction{
				Type: model.ActionShareInfo, TargetDept: "Mayor",
				FragmentIds: []string{svc.agent.KnownFragments[0]},
			}); err != nil {
				t.Fatalf("share: %v", err)
			}
			if maintenance := actionByID(svc.availablePlayerActions(), "BASIC_ENERGY_MAINTENANCE"); maintenance == nil || !maintenance.Enabled {
				t.Fatalf("basic maintenance not available after first_signal: %+v", maintenance)
			}
			// 让玩家拿到下一个月的行动点。
			if _, err := svc.PassTime(1); err != nil {
				t.Fatalf("pass time: %v", err)
			}
			before := resourceAmount(svc.silo, "Energy")
			outcome, err := svc.ExecuteAction(model.AgentAction{
				Type:     model.ActionPlayerEvent,
				ActionID: "BASIC_ENERGY_MAINTENANCE",
			})
			if err != nil {
				t.Fatalf("execute: %v", err)
			}
			if outcome == nil || !outcome.Result.Executed {
				t.Fatalf("action not executed for profession %s: %+v", profession, outcome)
			}
			after := resourceAmount(svc.silo, "Energy")
			if got := after - before; got < 799 || got > 801 {
				t.Fatalf("energy delta = %.1f, want 800", got)
			}
		})
	}
}
