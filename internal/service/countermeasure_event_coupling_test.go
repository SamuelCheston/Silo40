package service

import (
	"strings"
	"testing"

	"silo40/internal/engine"
	"silo40/internal/model"
)

// countermeasureChainActionPairs 是 20 分册 §4.5 第二批 8 条后续链与玩家
// 可见回应动作的对照表。后续链本身只写故事与指标，玩家侧的可见形式由这里
// 的动作卡承担：链点火后出现、用一次即隐藏。顺序固定，供观测账稳定渲染。
var countermeasureChainActionPairs = []struct {
	Chain       string
	Action      string
	ActionEvent string
	Label       string
	Title       string
	Neglect     string
}{
	{"citation_goes_unattributed", "CITATION_TRACE_SOURCE", "citation_trace_source", "追查引用出处", "翻到那一页", "citation_goes_unanswered"},
	{"distortion_goes_unchecked", "DISTORTION_RESTORE_ORIGINAL", "distortion_restore_original", "重贴原件", "重贴原件", "distortion_sets_in"},
	{"crosscheck_under_inquiry", "CROSSCHECK_REQUEST_COPY", "crosscheck_request_copy", "申请调阅副本", "调阅副本", "crosscheck_goes_void"},
	{"checksum_goes_silent", "CHECKSUM_REOPEN_LINE", "checksum_reopen_line", "重开例行校验", "重开例行校验", "checksum_silence_holds"},
	{"accusation_reaches_the_table", "ACCUSATION_STAND_WITH_DRAFTERS", "accusation_stand_with_drafters", "为起草人作证", "留在起草桌旁", "accusation_widens"},
	{"wall_gets_a_second_review", "WALL_RESUBMIT_WITH_NOTE", "wall_resubmit_with_note", "附说明重递", "附说明重递", "wall_locks_from_inside"},
	{"custody_window_closes", "CUSTODY_REQUEST_RECEIPT", "custody_request_receipt", "索要转出回执", "索要转出回执", "custody_trail_goes_cold"},
	{"review_lingers", "REVIEW_ACCEPT_EXTRA_STEP", "review_accept_extra_step", "补办复核手续", "把复核手续走完", "review_becomes_standard"},
}

// TestCountermeasureChainPlayerFeedback 验证每条后续链在玩家侧都有可见、
// 可执行的处境反馈，而不只是账本计数 + 一条平淡日志：
//   - 链未点火时动作卡不出现（hide）；
//   - 链点火后动作卡出现且可执行；
//   - 执行回执复述本次回应的事件标题与叙事；
//   - 用过即隐藏（ONCE）。
func TestCountermeasureChainPlayerFeedback(t *testing.T) {
	svc := counterTestService(t)
	svc.agent.ActionPoints = 100
	states := svc.contentStates[svc.silo.ID]
	if states == nil {
		states = map[string]model.ContentEventState{}
		svc.contentStates[svc.silo.ID] = states
	}

	for _, pair := range countermeasureChainActionPairs {
		t.Run(pair.Chain, func(t *testing.T) {
			key := "special:" + pair.Chain
			delete(states, key)
			if meta := actionByID(svc.availablePlayerActions(), pair.Action); meta != nil {
				t.Fatalf("action %s visible before chain %s fired", pair.Action, pair.Chain)
			}

			states[key] = model.ContentEventState{Triggered: true, TriggerCount: 1}
			meta := actionByID(svc.availablePlayerActions(), pair.Action)
			if meta == nil {
				t.Fatalf("chain %s fired but action %s is not visible", pair.Chain, pair.Action)
			}
			if !meta.Enabled {
				t.Fatalf("action %s is visible but not enabled: %s", pair.Action, meta.DisabledReason)
			}
			if meta.Label != pair.Label {
				t.Fatalf("action %s label = %q, want %q", pair.Action, meta.Label, pair.Label)
			}
			if strings.TrimSpace(meta.Description) == "" {
				t.Fatalf("action %s has no player-facing description", pair.Action)
			}

			handled, result, _, _ := svc.executePlayerActionEvents(model.AgentAction{
				Type: model.ActionPlayerEvent, ActionID: pair.Action, Cost: float64(meta.APCost),
			})
			if !handled || !result.Executed {
				t.Fatalf("action %s did not execute: handled=%v message=%q", pair.Action, handled, result.Message)
			}
			if !strings.Contains(result.Message, pair.Title) {
				t.Fatalf("action %s receipt lost the event title %q: %q", pair.Action, pair.Title, result.Message)
			}

			if again := actionByID(svc.availablePlayerActions(), pair.Action); again != nil {
				t.Fatalf("action %s still visible after use", pair.Action)
			}
			delete(states, key)
		})
	}
}

// TestCountermeasureChainNeglectCost 验证 20 分册 §4.7 的“看见但不管”代价：
// 后续链点火后 3 个月，若对应回应动作仍未完成，则点火一条未回应事件；
// 动作完成（content 完成键住册）后不再点火。全部只读既有内容状态。
func TestCountermeasureChainNeglectCost(t *testing.T) {
	svc := counterTestService(t)
	svc.silo.CurrentYear = 126
	svc.silo.CurrentMonth = 6

	for _, pair := range countermeasureChainActionPairs {
		t.Run(pair.Chain, func(t *testing.T) {
			states := map[string]engine.ContentEventRuntime{
				"special:" + pair.Chain: {
					Triggered:              true,
					TriggerCount:           1,
					LastTriggeredTimestamp: engine.ContentGameTimestamp(126, 1),
				},
			}
			def := couplingDefinition(t, svc, pair.Neglect)
			if !def.ScriptHooks.Apply {
				t.Fatalf("neglect event %s has no cost effects", pair.Neglect)
			}
			if !couplingCanTrigger(svc, def, states) {
				t.Fatalf("neglect event %s did not fire when the response was left undone", pair.Neglect)
			}

			states["player_action:"+pair.ActionEvent] = engine.ContentEventRuntime{Triggered: true, TriggerCount: 1}
			if couplingCanTrigger(svc, def, states) {
				t.Fatalf("neglect event %s still fired after the response was completed", pair.Neglect)
			}
		})
	}
}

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
	// 20 分册 §4.5 修订 (2026-12-02)：正常版与变体是先后关系，不再互斥。
	// T1-3 冷却常驻后，正常版仍必须先进入公共生活；变体要求正常版已点火。
	svc.silo.Countermeasure.RelationCooldown = map[string]int{"IT": 4}
	if !couplingCanTrigger(svc, normalCopies, states) {
		t.Fatal("clause copies suppressed during relation cooldown; normal node must still circulate first")
	}
	if couplingCanTrigger(svc, variantCopies, states) {
		t.Fatal("copies_stall_at_one_floor fired before clause_copies_circulate")
	}
	states["special:clause_copies_circulate"] = engine.ContentEventRuntime{Triggered: true, TriggerCount: 1}
	if !couplingCanTrigger(svc, variantCopies, states) {
		t.Fatal("copies_stall_at_one_floor did not continue during relation cooldown")
	}

	svc.silo.VerifiedEvidence = []string{"Judicial_1"}
	normalReceipt := couplingDefinition(t, svc, "verification_receipt")
	variantReceipt := couplingDefinition(t, svc, "receipt_comes_unsigned")
	if !couplingCanTrigger(svc, normalReceipt, states) {
		t.Fatal("verification receipt suppressed during relation cooldown; normal node must still fire first")
	}
	if couplingCanTrigger(svc, variantReceipt, states) {
		t.Fatal("receipt_comes_unsigned fired before verification_receipt")
	}
	states["special:verification_receipt"] = engine.ContentEventRuntime{Triggered: true, TriggerCount: 1}
	if !couplingCanTrigger(svc, variantReceipt, states) {
		t.Fatal("receipt_comes_unsigned did not continue during relation cooldown")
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
