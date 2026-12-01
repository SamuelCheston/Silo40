package service

import (
	"path/filepath"
	"strings"
	"testing"

	"silo40/internal/engine"
	"silo40/internal/model"
)

// 20 分册第 5 批（T1-3/T2-4/T3-1b/T3-2）的固定输入复现测试。
// 数值为设计起点值：B 0.45 / 12 月、prep_exposure 0.4 / -0.15、B 0.60 /
// 关系 -0.10 / 3 月 / 怀疑度 +0.03、身份线灰置 1 月。

// 20 分册 §3.2：玩家一次流通会在 IT/Judicial 留下 leak: 观察；泄漏事实
// 只淡忘、永不成熟，也不计入部门成熟事实数 (23 共证资格门不受污染)。
func TestLeakObservationFromShareStaysImmature(t *testing.T) {
	svc := counterTestService(t)
	svc.agent.Beliefs = []model.FactBelief{{FactID: "Mayor_archive", B: 0.9}}
	svc.agent.ActionPoints = 50

	result := svc.engine.ExecuteAgentAction(svc.silo, svc.agent, model.AgentAction{
		Type: model.ActionShareInfo, TargetDept: "Supply", FragmentIds: []string{"Mayor_archive"}, Cost: 2,
	})
	if !result.Executed {
		t.Fatalf("share not executed: %s", result.Message)
	}
	for _, name := range []string{"IT", "Judicial"} {
		prof := counterProfession(t, svc, name)
		leakB := 0.0
		for _, belief := range prof.Beliefs {
			if belief.FactID == engine.LeakFactPrefix+"Mayor_archive" {
				leakB = belief.B
			}
		}
		if leakB <= 0 {
			t.Fatalf("%s did not observe the leak, beliefs=%+v", name, prof.Beliefs)
		}
	}

	engine.ApplyPermeation(svc.silo, engine.InformationConfig{PermeationMonths: 1, QualRumor: 0})
	for _, name := range []string{"IT", "Judicial"} {
		prof := counterProfession(t, svc, name)
		for _, belief := range prof.Beliefs {
			if belief.FactID == engine.LeakFactPrefix+"Mayor_archive" && belief.Matured {
				t.Fatalf("%s leaked observation matured", name)
			}
		}
		if got := engine.MaturedFactCount(prof); got != 0 {
			t.Errorf("%s matured fact count = %d, want 0 (leak excluded)", name, got)
		}
	}
}

// 20 分册 §3.2：verify/publish 与 Share 一样给 IT/Judicial 留 leak 观察；
// 强度与 Share 完全同口径 (B·transmit·receptivity 逐观察方)、同源折减
// (第二次增量更小)、只淡忘永不成熟；低人脉下单次送审不触发关系冷却。
func TestLeakObservationFromVerifyPublish(t *testing.T) {
	svc := counterTestService(t)
	svc.agent.Beliefs = []model.FactBelief{{FactID: "Judicial_1", B: 0.92}}
	svc.agent.ActionPoints = 50
	for _, name := range []string{"IT", "Judicial"} {
		setConnection(t, svc, counterProfession(t, svc, name).ID, 0.2)
	}

	runAction := func(id string, cost float64) {
		t.Helper()
		action := model.AgentAction{Type: model.ActionPlayerEvent, ActionID: id, Cost: cost}
		handled, result, err := svc.queuePlayerActionEvents(action)
		if err != nil || !handled || !result.Executed {
			t.Fatalf("%s failed: handled=%v result=%+v err=%v", id, handled, result, err)
		}
		svc.drainQueuedEvents()
		svc.completePlayerAction(action)
		svc.drainQueuedEvents()
	}
	leakB := func(name string) float64 {
		prof := counterProfession(t, svc, name)
		for _, belief := range prof.Beliefs {
			if belief.FactID == engine.LeakFactPrefix+"Judicial_1" {
				return belief.B
			}
		}
		return 0
	}

	runAction("verify_evidence", 15)
	first := map[string]float64{}
	for _, name := range []string{"IT", "Judicial"} {
		first[name] = leakB(name)
		if first[name] <= 0 {
			t.Fatalf("%s did not observe the verify leak", name)
		}
		// 强度口径：absorbed = B·(0.5+0.5·connection)·(0.5+0.5·pro_foreign)
		// 逐观察方计算后走同款吸收，不是玩家原始确信直传。
		prof := counterProfession(t, svc, name)
		conn := counterConnection(t, svc, prof.ID)
		absorbed := 0.92 * (0.5 + 0.5*conn) * (0.5 + 0.5*prof.Ideologies["pro_foreign"])
		var scratch []model.FactBelief
		engine.AbsorbLeakObservation(engine.DefaultInformationConfig(), &scratch, engine.LeakFactPrefix+"Judicial_1", "player", 130, 1, absorbed)
		want := scratch[0].B
		if diff := first[name] - want; diff > 1e-9 || diff < -1e-9 {
			t.Errorf("%s verify leak B = %.6f, want Share-formula absorbed %.6f", name, first[name], want)
		}
	}

	// 低人脉 (0.2) 下单次送审不足以把泄漏确信推到 T1-3 冷却门槛 0.45。
	if logs, stories := svc.runCountermeasureMonth(svc.silo); len(logs) != 0 || len(stories) != 0 {
		t.Fatalf("single verify triggered countermeasures: %v %v", logs, stories)
	}

	// §3.2 去重键含年-月：同月重复流通不刷反制确信，跨月才记新观察。
	if _, err := svc.PassTime(1); err != nil {
		t.Fatalf("pass month before publish: %v", err)
	}
	runAction("publish_evidence", 20)
	for _, name := range []string{"IT", "Judicial"} {
		after := leakB(name)
		if after <= first[name] {
			t.Fatalf("%s publish leak not absorbed: %.4f -> %.4f", name, first[name], after)
		}
		if after-first[name] >= first[name] {
			t.Errorf("%s same-source discount missing: first=%.4f second delta=%.4f", name, first[name], after-first[name])
		}
	}

	engine.ApplyPermeation(svc.silo, engine.InformationConfig{PermeationMonths: 1, QualRumor: 0})
	for _, name := range []string{"IT", "Judicial"} {
		prof := counterProfession(t, svc, name)
		for _, belief := range prof.Beliefs {
			if belief.FactID == engine.LeakFactPrefix+"Judicial_1" && belief.Matured {
				t.Fatalf("%s leaked observation matured", name)
			}
		}
	}
}

// 20 分册 §3.2 去重键 leak:<fact>:<actor>:<年-月>：同一人同一事实同月只记
// 一次观察 (重复分享不刷反制确信)；跨月流通仍累积，且同源折减。
func TestLeakObservationMonthlyDedup(t *testing.T) {
	svc := counterTestService(t)
	svc.agent.Beliefs = []model.FactBelief{{FactID: "Mayor_archive", B: 0.9}}
	svc.agent.ActionPoints = 50
	setConnection(t, svc, counterProfession(t, svc, "IT").ID, 0.2)

	share := func() {
		t.Helper()
		result := svc.engine.ExecuteAgentAction(svc.silo, svc.agent, model.AgentAction{
			Type: model.ActionShareInfo, TargetDept: "Supply", FragmentIds: []string{"Mayor_archive"}, Cost: 2,
		})
		if !result.Executed {
			t.Fatalf("share not executed: %s", result.Message)
		}
	}
	leakB := func() float64 {
		for _, belief := range counterProfession(t, svc, "IT").Beliefs {
			if belief.FactID == engine.LeakFactPrefix+"Mayor_archive" {
				return belief.B
			}
		}
		return 0
	}

	share()
	first := leakB()
	if first <= 0 {
		t.Fatal("first share did not leave a leak observation")
	}
	share()
	if got := leakB(); got != first {
		t.Fatalf("same-month repeat share changed leak B: %.6f -> %.6f", first, got)
	}

	if _, err := svc.PassTime(1); err != nil {
		t.Fatalf("pass month: %v", err)
	}
	before := leakB()
	share()
	after := leakB()
	if after <= before {
		t.Fatalf("cross-month share not absorbed: %.6f -> %.6f", before, after)
	}
	if after-before >= first {
		t.Errorf("same-source discount missing: first=%.6f later delta=%.6f", first, after-before)
	}
}

func counterTestService(t *testing.T) *GameService {
	t.Helper()
	svc := newGatedService(t, filepath.Join(t.TempDir(), "countermeasures.db"))
	if _, err := svc.CreateGame(twoSiloRequest(707)); err != nil {
		t.Fatalf("create game: %v", err)
	}
	return svc
}

func counterProfession(t *testing.T, svc *GameService, name string) *model.Profession {
	t.Helper()
	for i := range svc.silo.Professions {
		if svc.silo.Professions[i].Name == name {
			return &svc.silo.Professions[i]
		}
	}
	t.Fatalf("profession %q not found", name)
	return nil
}

func counterConnection(t *testing.T, svc *GameService, professionID uint) float64 {
	t.Helper()
	for _, connection := range svc.agent.Connections {
		if connection.ProfessionID == professionID {
			return connection.Value
		}
	}
	return 0
}

func setConnection(t *testing.T, svc *GameService, professionID uint, value float64) {
	t.Helper()
	for i := range svc.agent.Connections {
		if svc.agent.Connections[i].ProfessionID == professionID {
			svc.agent.Connections[i].Value = value
			return
		}
	}
	svc.agent.Connections = append(svc.agent.Connections, model.Connection{ProfessionID: professionID, Value: value})
}

func setBelief(svc *GameService, profession *model.Profession, factID string, b float64) {
	for i := range profession.Beliefs {
		if profession.Beliefs[i].FactID == factID {
			profession.Beliefs[i].B = b
			return
		}
	}
	profession.Beliefs = append(profession.Beliefs, model.FactBelief{FactID: factID, B: b})
}

// T1-3：部门对泄漏事实 B ≥ 0.45 → 关系冷却 12 月，冷却期内 Build 关系
// 增长减半；回执措辞变化由同一账本驱动 (JS 读 relation_cooldown)。
func TestT13RelationCoolingHalvesBuild(t *testing.T) {
	svc := counterTestService(t)
	mayor := counterProfession(t, svc, "IT")
	setBelief(svc, mayor, "leak:Mayor_archive", 0.45)

	// 基线：无冷却时的单次建联增量。
	setConnection(t, svc, mayor.ID, 0.2)
	base := svc.engine.ExecuteAgentAction(svc.silo, svc.agent, model.AgentAction{
		Type: model.ActionBuildConnection, TargetDept: "IT", Cost: 4,
	})
	if !base.Executed {
		t.Fatalf("baseline build not executed: %s", base.Message)
	}
	full := counterConnection(t, svc, mayor.ID) - 0.2
	if full <= 0 {
		t.Fatalf("baseline build did not raise connection: %+v", base)
	}

	// 触发 T1-3。
	svc.runCountermeasureMonth(svc.silo)
	if got := svc.silo.Countermeasure.RelationCooldown["IT"]; got != 12 {
		t.Fatalf("relation cooldown = %d months, want 12", got)
	}

	setConnection(t, svc, mayor.ID, 0.2)
	cooled := svc.engine.ExecuteAgentAction(svc.silo, svc.agent, model.AgentAction{
		Type: model.ActionBuildConnection, TargetDept: "IT", Cost: 4,
	})
	if !cooled.Executed {
		t.Fatalf("cooled build not executed: %s", cooled.Message)
	}
	half := counterConnection(t, svc, mayor.ID) - 0.2
	if diff := half - full/2; diff > 1e-9 || diff < -1e-9 {
		t.Errorf("cooled build delta = %.6f, want half of %.6f", half, full)
	}
	if !strings.Contains(cooled.Message, "比上次谨慎") {
		t.Errorf("cooled build message = %q, want cautious wording", cooled.Message)
	}

	// 冷却期内重复越线不刷新、不叠加。
	svc.runCountermeasureMonth(svc.silo)
	if got := svc.silo.Countermeasure.RelationCooldown["IT"]; got != 11 {
		t.Errorf("relation cooldown after next month = %d, want 11 (no refresh)", got)
	}
}

// T2-4：prep_exposure ≥ 0.4 → Guarantee −0.15，且同一来源只侵蚀一次。
func TestT24GuaranteeErosionOnce(t *testing.T) {
	svc := counterTestService(t)
	svc.silo.TopStance.Guarantee = 0.5
	svc.silo.EscapePrep.PrepExposure = 0.39

	if logs, stories := svc.runCountermeasureMonth(svc.silo); len(logs) != 0 || len(stories) != 0 {
		t.Fatalf("below threshold produced signals: %v %v", logs, stories)
	}
	if svc.silo.TopStance.Guarantee != 0.5 {
		t.Fatalf("guarantee changed below threshold: %.3f", svc.silo.TopStance.Guarantee)
	}

	svc.silo.EscapePrep.PrepExposure = 0.4
	logs, stories := svc.runCountermeasureMonth(svc.silo)
	if got := svc.silo.TopStance.Guarantee; got < 0.3499 || got > 0.3501 {
		t.Fatalf("guarantee = %.4f, want 0.35 after T2-4", got)
	}
	if !svc.silo.Countermeasure.GuaranteeEroded {
		t.Fatal("T2-4 flag not set")
	}
	if len(logs) != 1 || len(stories) != 1 {
		t.Fatalf("T2-4 signals = %d logs / %d stories, want 1/1", len(logs), len(stories))
	}
	if stories[0].Title != "中间人的措辞" {
		t.Errorf("T2-4 story title = %q", stories[0].Title)
	}

	// 同源去重：暴露继续上升也不再次侵蚀。
	svc.silo.EscapePrep.PrepExposure = 0.8
	if logs, stories := svc.runCountermeasureMonth(svc.silo); len(logs) != 0 || len(stories) != 0 {
		t.Fatalf("T2-4 re-fired: %v %v", logs, stories)
	}
	if got := svc.silo.TopStance.Guarantee; got < 0.3499 || got > 0.3501 {
		t.Errorf("guarantee after re-check = %.4f, want 0.35", got)
	}
}

// T2-4 呈现通道 (20 §4.2)：保障可信度被侵蚀后，谈判叙事与接触卡措辞
// 变模糊 (同一账本 GuaranteeEroded 驱动)，不给数值提示；未侵蚀时保持
// 精确口径。拖延与试探两条叙事都读同一口径。
func TestT24NegotiationWordingBlursAfterErosion(t *testing.T) {
	svc := counterTestService(t)
	svc.silo.Negotiation = model.NegotiationState{Initialized: true, ChannelOpen: true, MayorLean: 0.8}
	result := &engine.NegotiationRoundResult{
		MayorPath:    model.NegotiationPathTalk,
		RebelPosture: model.NegotiationPostureProbe,
	}

	// 基线：未侵蚀时两条叙事都报精确倾向 (0.8 → 准备妥协)。
	baseline := svc.negotiationRoundStories(svc.silo, result)
	if len(baseline) != 2 {
		t.Fatalf("baseline stories = %d, want 2 (talk + probe)", len(baseline))
	}
	for _, story := range baseline {
		if !strings.Contains(story.Description, "准备妥协") {
			t.Fatalf("baseline story lacks precise lean: %q", story.Description)
		}
	}

	svc.silo.EscapePrep.PrepExposure = 0.4
	svc.runCountermeasureMonth(svc.silo)
	if !svc.silo.Countermeasure.GuaranteeEroded {
		t.Fatal("T2-4 flag not set")
	}
	for _, story := range svc.negotiationRoundStories(svc.silo, result) {
		if !strings.Contains(story.Description, "口风含糊") {
			t.Errorf("eroded story not blurred: %q", story.Description)
		}
		if strings.Contains(story.Description, "准备妥协") {
			t.Errorf("eroded story still leaks precise lean: %q", story.Description)
		}
	}
}

// T3-1b：复核期次月灰置地点动作；复查期灰置职务动作；抹除准备期灰置
// 秘密行动 (suspicion ≥ 0.7)。三级绑定都走既有门控与 DisabledReason。
func TestT31bIdentityBindingsGateActions(t *testing.T) {
	svc := counterTestService(t)
	svc.agent.ActionPoints = 50
	completeGateEvent(svc, "observation:first_local")
	states := svc.statesMapFor(svc.silo.ID)

	// 复核期：identity_query_local 点火 → 下一月地点类动作不可用。
	states["special:identity_query_local"] = model.ContentEventState{
		SiloID: svc.silo.ID, EventKey: "special:identity_query_local", Triggered: true, TriggerCount: 1,
	}
	svc.runCountermeasureMonth(svc.silo)
	if got := svc.silo.Countermeasure.LocationLockMonths; got != 1 {
		t.Fatalf("location lock = %d months, want 1", got)
	}
	meta, visible := svc.applyActionGate(model.PlayerActionMeta{ID: "action_gather_info", ActionType: model.ActionGatherInfo, Enabled: true})
	if !visible || meta.Enabled || meta.DisabledReason != "例行核查期间不便前往" {
		t.Fatalf("gather gate = visible:%v enabled:%v reason:%q", visible, meta.Enabled, meta.DisabledReason)
	}
	if err := svc.validateActionGate(model.AgentAction{Type: model.ActionGatherInfo, TargetDept: "IT", Cost: 2}); err == nil {
		t.Fatal("gather action executed during identity review lock")
	}

	// 窗口到期自动恢复。
	svc.runCountermeasureMonth(svc.silo)
	if got := svc.silo.Countermeasure.LocationLockMonths; got != 0 {
		t.Fatalf("location lock after expiry = %d, want 0", got)
	}
	if meta, _ := svc.applyActionGate(model.PlayerActionMeta{ID: "action_gather_info", ActionType: model.ActionGatherInfo, Enabled: true}); !meta.Enabled {
		t.Fatalf("gather still disabled after expiry: %q", meta.DisabledReason)
	}

	// 复查期：archive_review_opened 点火 → 下一月职务动作不可用。
	states["special:archive_review_opened"] = model.ContentEventState{
		SiloID: svc.silo.ID, EventKey: "special:archive_review_opened", Triggered: true, TriggerCount: 1,
	}
	svc.runCountermeasureMonth(svc.silo)
	if got := svc.silo.Countermeasure.ProfessionLockMonths; got != 1 {
		t.Fatalf("profession lock = %d months, want 1", got)
	}
	profMeta, visible := svc.applyActionGate(model.PlayerActionMeta{ActionType: model.ActionProfession, Enabled: true})
	if !visible || profMeta.Enabled || profMeta.DisabledReason != "职务暂时交接" {
		t.Fatalf("profession gate = visible:%v enabled:%v reason:%q", visible, profMeta.Enabled, profMeta.DisabledReason)
	}

	// 抹除准备期：suspicion ≥ 0.7 → 秘密行动类动作不可用。
	svc.agent.SuspicionLevel = 0.7
	secretMeta, visible := svc.applyActionGate(model.PlayerActionMeta{ID: "STATION_INTEL", ActionType: model.ActionStationOperation, Enabled: true})
	if !visible || secretMeta.Enabled {
		t.Fatalf("secret action available at erasure stage: visible:%v enabled:%v", visible, secretMeta.Enabled)
	}
	if !strings.Contains(secretMeta.DisabledReason, "抹除准备期") {
		t.Errorf("secret gate reason = %q", secretMeta.DisabledReason)
	}
	svc.agent.SuspicionLevel = 0.69
	if meta, _ := svc.applyActionGate(model.PlayerActionMeta{ID: "STATION_INTEL", ActionType: model.ActionStationOperation, Enabled: true}); !meta.Enabled {
		t.Errorf("secret action disabled below erasure stage: %q", meta.DisabledReason)
	}
}

// T3-1b 缺口B：无声探查与 Gather 同挂地点锁——复核期灰置 (UI 与服务器
// 双侧)、窗口到期恢复；特质解锁口径不变。
func TestT31bSilentProbeLocationLock(t *testing.T) {
	svc := counterTestService(t)
	svc.agent.Traits = append(svc.agent.Traits, "隐秘行事")
	completeGateEvent(svc, "observation:first_local")
	states := svc.statesMapFor(svc.silo.ID)
	states["special:identity_query_local"] = model.ContentEventState{
		SiloID: svc.silo.ID, EventKey: "special:identity_query_local", Triggered: true, TriggerCount: 1,
	}
	svc.runCountermeasureMonth(svc.silo)
	if got := svc.silo.Countermeasure.LocationLockMonths; got != 1 {
		t.Fatalf("location lock = %d months, want 1", got)
	}
	meta, visible := svc.applyActionGate(model.PlayerActionMeta{ID: "action_silent_probe", ActionType: model.ActionSilentProbe, Enabled: true})
	if !visible || meta.Enabled || meta.DisabledReason != "例行核查期间不便前往" {
		t.Fatalf("silent probe gate = visible:%v enabled:%v reason:%q", visible, meta.Enabled, meta.DisabledReason)
	}
	// 特质已在 unlock 时满足：锁定原因不能再声称"需要特质"。
	if strings.Contains(meta.DisabledReason, "需要特质") {
		t.Errorf("lock reason claims the satisfied trait is missing: %q", meta.DisabledReason)
	}
	if err := svc.validateActionGate(model.AgentAction{Type: model.ActionSilentProbe, TargetDept: "IT", Cost: 2}); err == nil {
		t.Fatal("silent probe executed during identity review lock")
	}

	svc.runCountermeasureMonth(svc.silo)
	if meta, _ := svc.applyActionGate(model.PlayerActionMeta{ID: "action_silent_probe", ActionType: model.ActionSilentProbe, Enabled: true}); !meta.Enabled {
		t.Fatalf("silent probe still disabled after expiry: %q", meta.DisabledReason)
	}
}

// T3-2：部门泄漏 B ≥ 0.60 → 关系 −0.10、怀疑度 +0.03、接触动作 3 月
// 不可用、月度故事；窗口到期恢复，同一部门不再二次触发。
func TestT32ContactWatchCostsAndExpires(t *testing.T) {
	svc := counterTestService(t)
	mayor := counterProfession(t, svc, "IT")
	setBelief(svc, mayor, "leak:Mayor_archive", 0.60)
	setConnection(t, svc, mayor.ID, 0.5)
	svc.agent.SuspicionLevel = 0.10

	logs, stories := svc.runCountermeasureMonth(svc.silo)
	if got := counterConnection(t, svc, mayor.ID); got < 0.3999 || got > 0.4001 {
		t.Fatalf("connection = %.4f, want 0.40 after T3-2", got)
	}
	if got := svc.agent.SuspicionLevel; got < 0.1299 || got > 0.1301 {
		t.Fatalf("suspicion = %.4f, want 0.13 after T3-2", got)
	}
	if got := svc.silo.Countermeasure.ContactWatch["IT"]; got != 3 {
		t.Fatalf("contact watch = %d months, want 3", got)
	}
	if len(logs) != 1 || len(stories) != 1 {
		t.Fatalf("T3-2 signals = %d logs / %d stories, want 1/1", len(logs), len(stories))
	}
	if !strings.Contains(stories[0].Description, "夜班") {
		t.Errorf("T3-2 story = %q, want night-shift transfer", stories[0].Description)
	}
	if stories[0].SiloID != svc.silo.ID || stories[0].SiloName != svc.silo.Name {
		t.Errorf("story attribution = (%d,%q), want (%d,%q)", stories[0].SiloID, stories[0].SiloName, svc.silo.ID, svc.silo.Name)
	}

	if err := svc.resolveActionCost(&model.AgentAction{Type: model.ActionBuildConnection, TargetDept: "IT"}); err == nil ||
		!strings.Contains(err.Error(), "没有回应") {
		t.Fatalf("build during contact watch = %v, want refusal", err)
	}

	for i := 0; i < 3; i++ {
		svc.runCountermeasureMonth(svc.silo)
	}
	if got := svc.silo.Countermeasure.ContactWatch["IT"]; got != 0 {
		t.Fatalf("contact watch after 3 months = %d, want 0", got)
	}
	if err := svc.resolveActionCost(&model.AgentAction{Type: model.ActionBuildConnection, TargetDept: "IT"}); err != nil {
		t.Fatalf("build still refused after window: %v", err)
	}

	// 同源一次性：B 仍在门槛上也不再扣关系/加怀疑。
	before := counterConnection(t, svc, mayor.ID)
	svc.agent.SuspicionLevel = 0.10
	if logs, _ := svc.runCountermeasureMonth(svc.silo); len(logs) != 0 {
		t.Fatalf("T3-2 re-fired for the same department: %v", logs)
	}
	if got := counterConnection(t, svc, mayor.ID); got != before {
		t.Errorf("connection changed on repeated watch: %.4f -> %.4f", before, got)
	}
}

// T1-3 的直接故事 (G4)：本月新开关系冷却窗口时必须有玩家可读的一条叙事，
// 冷却期内不重复；与 T3-2 同月同部门时让位给联系人调离那条更强的可见事实。
func TestT13RelationCoolingHasDirectStory(t *testing.T) {
	svc := counterTestService(t)
	it := counterProfession(t, svc, "IT")
	setBelief(svc, it, "leak:Mayor_archive", 0.50)

	logs, stories := svc.runCountermeasureMonth(svc.silo)
	if len(logs) != 1 || len(stories) != 1 {
		t.Fatalf("T1-3 signals = %d logs / %d stories, want 1/1", len(logs), len(stories))
	}
	if stories[0].Title != "往来变慢" {
		t.Errorf("T1-3 story title = %q", stories[0].Title)
	}
	if stories[0].SiloID != svc.silo.ID || stories[0].SiloName != svc.silo.Name {
		t.Errorf("story attribution = (%d,%q), want (%d,%q)",
			stories[0].SiloID, stories[0].SiloName, svc.silo.ID, svc.silo.Name)
	}
	if got := svc.silo.Countermeasure.RelationCooldown["IT"]; got != 12 {
		t.Fatalf("relation cooldown = %d, want 12", got)
	}
	if logs, stories := svc.runCountermeasureMonth(svc.silo); len(logs) != 0 || len(stories) != 0 {
		t.Fatalf("T1-3 re-narrated inside the cooldown window: %v %v", logs, stories)
	}

	// 与 T3-2 同月同部门：只保留联系人调离的故事，避免同一事实讲两遍。
	svc = counterTestService(t)
	it = counterProfession(t, svc, "IT")
	setBelief(svc, it, "leak:Mayor_archive", 0.60)
	logs, stories = svc.runCountermeasureMonth(svc.silo)
	if len(logs) != 1 || len(stories) != 1 || stories[0].Title != "夜班调动" {
		t.Fatalf("T1-3 must yield to T3-2 when both fire: %v %v", logs, stories)
	}
}

// T3-1b 的直接故事 (G4)：地点/档案复核节点首次绑定动作时各有一条叙事；
// 同源不重复。
func TestT31bIdentityBindingHasDirectStories(t *testing.T) {
	svc := counterTestService(t)
	states := svc.contentStates[svc.silo.ID]
	if states == nil {
		states = map[string]model.ContentEventState{}
		svc.contentStates[svc.silo.ID] = states
	}
	states["special:identity_query_local"] = model.ContentEventState{Triggered: true, TriggerCount: 1}
	states["special:archive_review_opened"] = model.ContentEventState{Triggered: true, TriggerCount: 1}

	logs, stories := svc.runCountermeasureMonth(svc.silo)
	if len(stories) != 2 {
		t.Fatalf("T3-1b stories = %d, want 2 (location + profession)", len(stories))
	}
	titles := map[string]bool{}
	for _, story := range stories {
		titles[story.Title] = true
	}
	if !titles["旧门禁"] || !titles["职务复核"] {
		t.Fatalf("T3-1b story titles = %v, want 旧门禁 + 职务复核", titles)
	}
	if len(logs) != 2 {
		t.Fatalf("T3-1b logs = %d, want 2", len(logs))
	}
	if !svc.silo.Countermeasure.IdentityQueryBound || !svc.silo.Countermeasure.ArchiveReviewBound {
		t.Fatal("T3-1b binding flags must be set")
	}
	if logs, stories := svc.runCountermeasureMonth(svc.silo); len(logs) != 0 || len(stories) != 0 {
		t.Fatalf("T3-1b re-narrated the same bindings: %v %v", logs, stories)
	}
}
