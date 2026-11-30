package service

import (
	"testing"

	"silo40/internal/engine"
)

// 20 分册 §4.5：反制 × 内容事件耦合的定点验证。
// 只读既有 CountermeasureState，不写新字段；这里用固定上下文直接评估
// 事件触发条件，证明"同一触发器在反制窗口内改走另一条分支"。

func couplingDefinition(t *testing.T, svc *GameService, eventID string) engine.ContentEventDefinition {
	t.Helper()
	for _, def := range svc.contentDefinitions {
		if def.EventID == eventID && def.SourceGroup == "special" {
			return def
		}
	}
	t.Fatalf("content definition %q not loaded", eventID)
	return engine.ContentEventDefinition{}
}

func couplingCanTrigger(svc *GameService, def engine.ContentEventDefinition, states map[string]engine.ContentEventRuntime) bool {
	return engine.CanTriggerContentEvent(def, engine.ContentEvaluationContext{
		Silo:   svc.silo,
		States: states,
		Agent:  svc.agent,
	})
}

func TestCountermeasureCouplingReceiverBacksOff(t *testing.T) {
	svc := counterTestService(t)
	svc.silo.CurrentYear = 130
	svc.silo.CurrentMonth = 1
	setBelief(svc, counterProfession(t, svc, "Judicial"), "Judicial_1", 0.55)
	states := map[string]engine.ContentEventRuntime{
		"player_action:action_share_info": {Triggered: true, TriggerCount: 1},
		"special:replication_progress":    {Triggered: true, TriggerCount: 10},
	}
	normal := couplingDefinition(t, svc, "first_receiver_verifies")
	variant := couplingDefinition(t, svc, "receiver_backs_off")

	if !couplingCanTrigger(svc, normal, states) {
		t.Fatal("normal receiver verification did not fire without countermeasure")
	}
	if couplingCanTrigger(svc, variant, states) {
		t.Fatal("variant fired without countermeasure")
	}

	// T3-2：接收部门联系人被调离过 → 正常核验不落地，改走缩手变体。
	svc.silo.Countermeasure.ContactWatch = map[string]int{"Judicial": 3}
	if couplingCanTrigger(svc, normal, states) {
		t.Fatal("normal receiver verification still fired after contact watch")
	}
	if !couplingCanTrigger(svc, variant, states) {
		t.Fatal("receiver_backs_off did not take over after contact watch")
	}

	// T1-3：关系冷却同样触发改写（与 T3-2 同源去重地读同一阈值）。
	svc.silo.Countermeasure.ContactWatch = nil
	svc.silo.Countermeasure.RelationCooldown = map[string]int{"Judicial": 6}
	if couplingCanTrigger(svc, normal, states) {
		t.Fatal("normal receiver verification still fired during relation cooldown")
	}
	if !couplingCanTrigger(svc, variant, states) {
		t.Fatal("receiver_backs_off did not take over during relation cooldown")
	}
}

func TestCountermeasureCouplingCharterNodesRewrite(t *testing.T) {
	svc := counterTestService(t)
	svc.silo.CurrentYear = 130
	svc.silo.CurrentMonth = 1
	states := map[string]engine.ContentEventRuntime{
		"special:charter_draft_step":      {Triggered: true, TriggerCount: 20},
		"player_action:action_share_info": {Triggered: true, TriggerCount: 40},
	}
	normalCopies := couplingDefinition(t, svc, "clause_copies_circulate")
	variantCopies := couplingDefinition(t, svc, "copies_stall_at_one_floor")

	if !couplingCanTrigger(svc, normalCopies, states) {
		t.Fatal("clause copies did not circulate without countermeasure")
	}
	svc.silo.Countermeasure.RelationCooldown = map[string]int{"IT": 4}
	if couplingCanTrigger(svc, normalCopies, states) {
		t.Fatal("clause copies still circulated during relation cooldown")
	}
	if !couplingCanTrigger(svc, variantCopies, states) {
		t.Fatal("copies_stall_at_one_floor did not take over during relation cooldown")
	}

	svc.silo.VerifiedEvidence = []string{"Judicial_1"}
	normalReceipt := couplingDefinition(t, svc, "verification_receipt")
	variantReceipt := couplingDefinition(t, svc, "receipt_comes_unsigned")
	if couplingCanTrigger(svc, normalReceipt, states) {
		t.Fatal("verification receipt still fired during relation cooldown")
	}
	if !couplingCanTrigger(svc, variantReceipt, states) {
		t.Fatal("receipt_comes_unsigned did not take over during relation cooldown")
	}
}

func TestCountermeasureCouplingContactWatchLowersArchiveGate(t *testing.T) {
	svc := counterTestService(t)
	svc.silo.CurrentYear = 130
	svc.silo.CurrentMonth = 1
	svc.agent.SuspicionLevel = 0.08
	states := map[string]engine.ContentEventRuntime{
		"special:archive_review_opened": {
			Triggered:              true,
			TriggerCount:           1,
			LastTriggeredTimestamp: engine.ContentGameTimestamp(126, 1),
		},
	}
	def := couplingDefinition(t, svc, "archive_access_trail")
	if couplingCanTrigger(svc, def, states) {
		t.Fatal("archive trail fired below the normal suspicion gate")
	}
	svc.silo.Countermeasure.ContactWatch = map[string]int{"IT": 3}
	if !couplingCanTrigger(svc, def, states) {
		t.Fatal("archive trail did not become reachable during contact watch")
	}
}

// TestCountermeasureCouplingZeroWindowDoesNotBlock 锁定“窗口归零（键保留）
// ≠ 仍在生效”的口径：正常核验恢复，改写变体不再接管。键归零只表示“曾被
// 监视过”，供第二批后续链读取历史痕迹，不表示当前仍在监视。
func TestCountermeasureCouplingZeroWindowDoesNotBlock(t *testing.T) {
	svc := counterTestService(t)
	svc.silo.CurrentYear = 130
	svc.silo.CurrentMonth = 1
	setBelief(svc, counterProfession(t, svc, "Judicial"), "Judicial_1", 0.55)
	states := map[string]engine.ContentEventRuntime{
		"player_action:action_share_info": {Triggered: true, TriggerCount: 1},
		"special:replication_progress":    {Triggered: true, TriggerCount: 10},
	}
	normal := couplingDefinition(t, svc, "first_receiver_verifies")
	variant := couplingDefinition(t, svc, "receiver_backs_off")

	svc.silo.Countermeasure.ContactWatch = map[string]int{"Judicial": 0}
	if !couplingCanTrigger(svc, normal, states) {
		t.Fatal("normal receiver verification stayed blocked after watch window reached zero")
	}
	if couplingCanTrigger(svc, variant, states) {
		t.Fatal("receiver_backs_off still took over after watch window reached zero")
	}
}

// TestCountermeasureCouplingSecondStage 验证 20 §4.5 第二批：中期事件之后的
// 后续链只在对应反制状态留下痕迹时点火；无该状态时不点火。全部只读既有
// 账本，不新增字段、不抽 RNG。
func TestCountermeasureCouplingSecondStage(t *testing.T) {
	svc := counterTestService(t)
	svc.silo.CurrentYear = 126
	svc.silo.CurrentMonth = 6
	statesOf := func(id string) map[string]engine.ContentEventRuntime {
		return map[string]engine.ContentEventRuntime{
			"special:" + id: {
				Triggered:              true,
				TriggerCount:           1,
				LastTriggeredTimestamp: engine.ContentGameTimestamp(126, 1),
			},
		}
	}
	resetCM := func() {
		svc.silo.Countermeasure.RelationCooldown = nil
		svc.silo.Countermeasure.ContactWatch = nil
		svc.silo.Countermeasure.GuaranteeEroded = false
		svc.silo.Countermeasure.LocationLockMonths = 0
		svc.silo.Countermeasure.ProfessionLockMonths = 0
	}

	t.Run("citation_goes_unattributed", func(t *testing.T) {
		states := statesOf("fact_cited_absent")
		def := couplingDefinition(t, svc, "citation_goes_unattributed")
		resetCM()
		if couplingCanTrigger(svc, def, states) {
			t.Fatal("second-stage citation fired without relation cooldown")
		}
		svc.silo.Countermeasure.RelationCooldown = map[string]int{"IT": 6}
		if !couplingCanTrigger(svc, def, states) {
			t.Fatal("second-stage citation did not fire during relation cooldown")
		}
	})

	t.Run("distortion_goes_unchecked", func(t *testing.T) {
		states := statesOf("retelling_distortion")
		def := couplingDefinition(t, svc, "distortion_goes_unchecked")
		resetCM()
		if couplingCanTrigger(svc, def, states) {
			t.Fatal("second-stage distortion fired without relation cooldown")
		}
		svc.silo.Countermeasure.RelationCooldown = map[string]int{"Judicial": 4}
		if !couplingCanTrigger(svc, def, states) {
			t.Fatal("second-stage distortion did not fire during relation cooldown")
		}
	})

	t.Run("crosscheck_under_inquiry", func(t *testing.T) {
		states := statesOf("judicial_crosscheck")
		def := couplingDefinition(t, svc, "crosscheck_under_inquiry")
		resetCM()
		if couplingCanTrigger(svc, def, states) {
			t.Fatal("second-stage crosscheck fired without a prior contact watch")
		}
		// 窗口已归零（0），但键保留：表示“曾被问话”，是历史余波而非当前监视。
		svc.silo.Countermeasure.ContactWatch = map[string]int{"Judicial": 0}
		if !couplingCanTrigger(svc, def, states) {
			t.Fatal("second-stage crosscheck did not fire after a prior contact watch")
		}
	})

	t.Run("checksum_goes_silent", func(t *testing.T) {
		states := statesOf("line_routine_checksum")
		def := couplingDefinition(t, svc, "checksum_goes_silent")
		resetCM()
		if couplingCanTrigger(svc, def, states) {
			t.Fatal("second-stage checksum fired without a prior IT watch")
		}
		svc.silo.Countermeasure.ContactWatch = map[string]int{"IT": 0}
		if !couplingCanTrigger(svc, def, states) {
			t.Fatal("second-stage checksum did not fire after a prior IT watch")
		}
	})

	t.Run("accusation_reaches_the_table", func(t *testing.T) {
		states := statesOf("charter_supporter_accused")
		def := couplingDefinition(t, svc, "accusation_reaches_the_table")
		resetCM()
		if couplingCanTrigger(svc, def, states) {
			t.Fatal("second-stage accusation fired without a prior contact watch")
		}
		svc.silo.Countermeasure.ContactWatch = map[string]int{"IT": 0, "Judicial": 0}
		if !couplingCanTrigger(svc, def, states) {
			t.Fatal("second-stage accusation did not fire after a prior contact watch")
		}
	})

	t.Run("wall_gets_a_second_review", func(t *testing.T) {
		states := statesOf("procedural_wall")
		def := couplingDefinition(t, svc, "wall_gets_a_second_review")
		resetCM()
		if couplingCanTrigger(svc, def, states) {
			t.Fatal("second-stage wall fired without relation cooldown")
		}
		svc.silo.Countermeasure.RelationCooldown = map[string]int{"Judicial": 6}
		if !couplingCanTrigger(svc, def, states) {
			t.Fatal("second-stage wall did not fire during relation cooldown")
		}
	})

	t.Run("custody_window_closes", func(t *testing.T) {
		states := statesOf("evidence_custody_delay")
		def := couplingDefinition(t, svc, "custody_window_closes")
		resetCM()
		if couplingCanTrigger(svc, def, states) {
			t.Fatal("second-stage custody fired without guarantee erosion")
		}
		svc.silo.Countermeasure.GuaranteeEroded = true
		if !couplingCanTrigger(svc, def, states) {
			t.Fatal("second-stage custody did not fire after guarantee erosion")
		}
	})

	t.Run("review_lingers", func(t *testing.T) {
		states := statesOf("desk_temporarily_handed_over")
		def := couplingDefinition(t, svc, "review_lingers")
		resetCM()
		if !couplingCanTrigger(svc, def, states) {
			t.Fatal("review aftermath did not fire after the lock window closed")
		}
		svc.silo.Countermeasure.ProfessionLockMonths = 1
		if couplingCanTrigger(svc, def, states) {
			t.Fatal("review aftermath fired while the desk lock was still active")
		}
	})
}

func TestCountermeasureCouplingSharedCopyStopsDuringWatch(t *testing.T) {
	svc := counterTestService(t)
	svc.silo.CurrentYear = 130
	svc.silo.CurrentMonth = 1
	states := map[string]engine.ContentEventRuntime{
		"player_action:action_share_info": {Triggered: true, TriggerCount: 1},
	}
	def := couplingDefinition(t, svc, "replication_progress")
	if !couplingCanTrigger(svc, def, states) {
		t.Fatal("replication heartbeat did not fire without contact watch")
	}
	svc.silo.Countermeasure.ContactWatch = map[string]int{"Judicial": 2}
	if couplingCanTrigger(svc, def, states) {
		t.Fatal("replication heartbeat did not stop during contact watch")
	}
	// 窗口归零（键保留）后恢复——不是永久锁死。
	svc.silo.Countermeasure.ContactWatch = map[string]int{"Judicial": 0}
	if !couplingCanTrigger(svc, def, states) {
		t.Fatal("replication heartbeat did not recover after watch window")
	}
}
