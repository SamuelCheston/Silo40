package service

import (
	"testing"

	"silo40/internal/model"
)

// TestShareSchedulesDelayedEcho 锁住“分享之后世界怎么反应”的真实排期链：
// 分享完成键 -> share_echo_rule 在两个月窗口内排期 -> share_echo_settles
// 作为 scheduled-only 节点在延迟后结算。用的是真实动作与真实月度通道，
// 不靠测试夹具直接塞状态。
func TestShareSchedulesDelayedEcho(t *testing.T) {
	svc := counterTestService(t)
	// 一次真实探查打开 first_signal，拿到可分享的碎片。
	if outcome, err := svc.ExecuteAction(model.AgentAction{
		Type: model.ActionGatherInfo, TargetDept: "Judicial",
	}); err != nil || outcome == nil || !outcome.Result.Executed {
		t.Fatalf("opening gather failed: %+v (%v)", outcome, err)
	}
	if len(svc.agent.KnownFragments) == 0 {
		t.Fatal("no fragment available to share")
	}
	svc.agent.ActionPoints = 50

	outcome, err := svc.ExecuteAction(model.AgentAction{
		Type: model.ActionShareInfo, TargetDept: "Supply",
		FragmentIds: []string{svc.agent.KnownFragments[0]},
	})
	if err != nil {
		t.Fatalf("share action: %v", err)
	}
	if outcome == nil || !outcome.Result.Executed {
		t.Fatalf("share not executed: %+v", outcome)
	}

	// 第 1 月：分享完成键已写入，规则应排期；第 2–3 月：延迟结算节点到期。
	for i := 0; i < 4; i++ {
		if _, err := svc.PassTime(1); err != nil {
			t.Fatalf("pass time %d: %v", i+1, err)
		}
	}

	states := svc.contentStates[svc.silo.ID]
	rule, ok := states["special:share_echo_rule"]
	if !ok || !rule.Triggered {
		t.Fatalf("share_echo_rule did not fire after a real share: %+v", states)
	}
	settle, ok := states["special:share_echo_settles"]
	if !ok || !settle.Triggered {
		t.Fatalf("scheduled-only share_echo_settles never settled: %+v", states)
	}
}
