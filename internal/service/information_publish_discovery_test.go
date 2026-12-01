package service

import (
	"fmt"
	"path/filepath"
	"testing"

	"silo40/internal/engine"
	"silo40/internal/model"
)

// 发布路径的可发现性与可负担性测量：模拟一个只知道面板提示、没有攻略的
// 玩家——开局做一次探查+分享打开档案，之后把 AP 优先留给「核验档案 →
// 公开发布证据」，仅在不影响维生时做部门维护。全程只读可见快照
// (availablePlayerActions / information_progress)，不读结算内部状态。
//
// 记录：核验/发布第一次出现在动作列表的月份（玩家第一次能点到）、第一次
// 真的可执行（AP 足够）的月份、两件事各花多少 AP、同期的维生压力、怀疑度
// 峰值、居民门打开的月份，以及是否在居民门之前被 P0 收掉。
type publishProbe struct {
	Archetype               string
	FirstVisibleVerify      int
	FirstEnabledVerify      int
	FirstVisiblePublish     int
	FirstEnabledPublish     int
	APAtFirstVerify         float64
	APAtFirstPublish        float64
	VerifyAP                float64
	PublishAP               float64
	VerifiedFacts           []string
	PublishedFacts          []string
	ResidentGateMonth       int
	GameOverMonth           int
	Ending                  string
	PeakSuspicion           float64
	MinSupplies             float64
	RationActions           int
	MaintenanceShares       int
	FirstVisibleInvestigate int
	ResidentSummary         []string
	// FirstGuidedMonth 是第一条自然引出「建立联系/核验/发布」的叙事卡或
	// 通知出现的月份；用于验证非司法职业在居民门打开前就能从游戏本身学到
	// 这条路径，而不是只能从进度面板读。
	FirstGuidedMonth int
}

func TestPublishRouteDiscoverabilityAndAffordability(t *testing.T) {
	for _, archetype := range []string{engine.ArchetypeBedrock, engine.ArchetypeRift, engine.ArchetypeFamine} {
		t.Run(archetype, func(t *testing.T) {
			probe := runPublishProbe(t, archetype, "Judicial", 2401)
			t.Logf("ARCH=%s visible_verify=M%d enabled_verify=M%d visible_publish=M%d enabled_publish=M%d "+
				"AP@verify=%.1f AP@publish=%.1f verify_cost=%.1f publish_cost=%.1f verified=%v published=%v "+
				"guided=M%d resident_gate=M%d game_over=M%d ending=%s peak_susp=%.2f min_supplies=%.0f rations=%d shares=%d",
				probe.Archetype, probe.FirstVisibleVerify, probe.FirstEnabledVerify,
				probe.FirstVisiblePublish, probe.FirstEnabledPublish,
				probe.APAtFirstVerify, probe.APAtFirstPublish, probe.VerifyAP, probe.PublishAP,
				probe.VerifiedFacts, probe.PublishedFacts, probe.FirstGuidedMonth, probe.ResidentGateMonth,
				probe.GameOverMonth, probe.Ending, probe.PeakSuspicion, probe.MinSupplies,
				probe.RationActions, probe.MaintenanceShares)

			if probe.FirstVisibleVerify == 0 {
				t.Errorf("%s: 核验档案从未出现在可见动作里", archetype)
			}
			if probe.FirstVisibleVerify > 14 {
				t.Errorf("%s: 核验档案第一次可见太晚（M%d）", archetype, probe.FirstVisibleVerify)
			}
			if probe.FirstVisiblePublish == 0 || probe.FirstVisiblePublish > 16 {
				t.Errorf("%s: 公开发布第一次可见月份 = M%d", archetype, probe.FirstVisiblePublish)
			}
			if probe.ResidentGateMonth == 0 {
				t.Errorf("%s: 居民门在 96 个月内没有打开（published=%v）", archetype, probe.PublishedFacts)
			}
			if probe.FirstGuidedMonth == 0 || probe.FirstGuidedMonth >= probe.ResidentGateMonth {
				t.Errorf("%s: 「建立联系/核验/发布」的叙事引导月份 = M%d，居民门 = M%d（引导必须在居民门打开之前出现）",
					archetype, probe.FirstGuidedMonth, probe.ResidentGateMonth)
			}
			if probe.GameOverMonth > 0 && (probe.ResidentGateMonth == 0 || probe.GameOverMonth < probe.ResidentGateMonth) {
				t.Errorf("%s: 居民门打开前被 P0 收掉（game over M%d, gate M%d, ending=%s）",
					archetype, probe.GameOverMonth, probe.ResidentGateMonth, probe.Ending)
			}
		})
	}
}

// TestPublishRouteDiscoverabilityOtherProfessions 测量「不是司法职业」的新
// 玩家能否自然看到核验/发布：不预设玩家知道要去向 Judicial 深挖。
func TestPublishRouteDiscoverabilityOtherProfessions(t *testing.T) {
	for _, profession := range []string{"Supply", "IT", "Mines"} {
		probe := runPublishProbe(t, engine.ArchetypeBedrock, profession, 2401)
		t.Logf("PROF=%s visible_verify=M%d enabled_verify=M%d visible_publish=M%d enabled_publish=M%d "+
			"visible_investigate=M%d guided=M%d resident_gate=M%d game_over=M%d ending=%s peak_susp=%.2f "+
			"verified=%v published=%v resident=%v",
			profession, probe.FirstVisibleVerify, probe.FirstEnabledVerify,
			probe.FirstVisiblePublish, probe.FirstEnabledPublish, probe.FirstVisibleInvestigate,
			probe.FirstGuidedMonth, probe.ResidentGateMonth, probe.GameOverMonth, probe.Ending, probe.PeakSuspicion,
			probe.VerifiedFacts, probe.PublishedFacts, probe.ResidentSummary)

		// 面板提示（建立联系→定向调查→核验→发布）必须让非司法职业也能
		// 在合理月份把两条核心事实送进居民层，而不是只停在第一条。
		if probe.FirstVisibleVerify == 0 || probe.FirstVisibleVerify > 8 {
			t.Errorf("%s: 核验档案可见月份 = M%d（面板提示后应在 8 个月内出现）",
				profession, probe.FirstVisibleVerify)
		}
		if probe.FirstVisiblePublish == 0 || probe.FirstVisiblePublish > 10 {
			t.Errorf("%s: 公开发布可见月份 = M%d", profession, probe.FirstVisiblePublish)
		}
		if probe.ResidentGateMonth == 0 {
			t.Errorf("%s: 居民门没有打开（published=%v）", profession, probe.PublishedFacts)
		}
		if probe.FirstGuidedMonth == 0 || probe.FirstGuidedMonth >= probe.ResidentGateMonth {
			t.Errorf("%s: 「建立联系/核验/发布」的叙事引导月份 = M%d，居民门 = M%d（引导必须在居民门打开之前出现）",
				profession, probe.FirstGuidedMonth, probe.ResidentGateMonth)
		}
		if probe.GameOverMonth > 0 && (probe.ResidentGateMonth == 0 || probe.GameOverMonth < probe.ResidentGateMonth) {
			t.Errorf("%s: 居民门打开前被 P0 收掉（game over M%d, gate M%d, ending=%s）",
				profession, probe.GameOverMonth, probe.ResidentGateMonth, probe.Ending)
		}
	}
}

func probeConnectionTo(svc *GameService, dept string) float64 {
	for _, profession := range svc.silo.Professions {
		if profession.Name != dept {
			continue
		}
		for _, connection := range svc.agent.Connections {
			if connection.ProfessionID == profession.ID {
				return connection.Value
			}
		}
		return 0
	}
	return 0
}

func runPublishProbe(t *testing.T, archetype, profession string, seed int64) publishProbe {
	t.Helper()
	probe := publishProbe{Archetype: archetype + "/" + profession, MinSupplies: 1e9}
	svc := newGatedService(t, filepath.Join(t.TempDir(), "publish-probe-"+archetype+"-"+profession+".db"))
	req := threeSiloArchetypeRequest(seed, archetype)
	req.Profession = profession
	if _, err := svc.CreateGame(req); err != nil {
		t.Fatalf("%s: create game: %v", archetype, err)
	}
	execute := func(action model.AgentAction) bool {
		outcome, err := svc.ExecuteAction(action)
		return err == nil && outcome.Result.Executed
	}
	// 自然开局：探查一次 + 分享一次，打开档案唤醒阶段。
	execute(model.AgentAction{Type: model.ActionGatherInfo, TargetDept: "Mayor"})
	if len(svc.agent.KnownFragments) > 0 {
		execute(model.AgentAction{
			Type: model.ActionShareInfo, TargetDept: "Mayor",
			FragmentIds: []string{svc.agent.KnownFragments[0]},
		})
	}

	rotation := []string{"IT", "Supply", "Mechanical", "Medical", "Judicial", "Mayor", "Police", "Mines", "Agricultural"}
	for month := 1; month <= 96; month++ {
		if svc.gameOver() {
			break
		}
		tick, err := svc.PassTime(1)
		if err != nil {
			t.Fatalf("%s: pass time M%d: %v", archetype, month, err)
		}
		if probe.FirstGuidedMonth == 0 {
			for _, story := range tick.Stories {
				if mentionsInfoGuidance(story.Title + " " + story.Description) {
					probe.FirstGuidedMonth = month
					break
				}
			}
		}
		if svc.gameOver() {
			probe.GameOverMonth = month
			if svc.silo.VictoryStatus != nil {
				probe.Ending = svc.silo.VictoryStatus.Type
			}
			break
		}
		if progress := svc.informationProgress(); progress != nil && progress.Resident.GateOpen && probe.ResidentGateMonth == 0 {
			probe.ResidentGateMonth = month
		}
		if sup := resourceAmount(svc.silo, "Supplies"); sup < probe.MinSupplies {
			probe.MinSupplies = sup
		}
		if svc.agent.SuspicionLevel > probe.PeakSuspicion {
			probe.PeakSuspicion = svc.agent.SuspicionLevel
		}

		actions := svc.availablePlayerActions()
		verify := actionByID(actions, "verify_evidence")
		publish := actionByID(actions, "publish_evidence")
		if investigate := actionByID(actions, "investigate_dispatch"); investigate != nil && probe.FirstVisibleInvestigate == 0 {
			probe.FirstVisibleInvestigate = month
		}
		if verify != nil && probe.FirstVisibleVerify == 0 {
			probe.FirstVisibleVerify = month
			probe.APAtFirstVerify = svc.agent.ActionPoints
		}
		if verify != nil && verify.Enabled && probe.FirstEnabledVerify == 0 {
			probe.FirstEnabledVerify = month
		}
		if publish != nil && probe.FirstVisiblePublish == 0 {
			probe.FirstVisiblePublish = month
			probe.APAtFirstPublish = svc.agent.ActionPoints
		}
		if publish != nil && publish.Enabled && probe.FirstEnabledPublish == 0 {
			probe.FirstEnabledPublish = month
		}

		acted := false
		if verify != nil && verify.Enabled && svc.agent.ActionPoints >= 15 {
			before := svc.agent.ActionPoints
			if execute(model.AgentAction{Type: model.ActionPlayerEvent, ActionID: "verify_evidence"}) {
				probe.VerifyAP += before - svc.agent.ActionPoints
				probe.VerifiedFacts = append([]string{}, svc.silo.VerifiedEvidence...)
				acted = true
			}
		}
		if !acted {
			actions = svc.availablePlayerActions()
			publish = actionByID(actions, "publish_evidence")
			if publish != nil && publish.Enabled && svc.agent.ActionPoints >= 20 {
				before := svc.agent.ActionPoints
				if execute(model.AgentAction{Type: model.ActionPlayerEvent, ActionID: "publish_evidence"}) {
					probe.PublishAP += before - svc.agent.ActionPoints
					probe.PublishedFacts = nil
					for _, rec := range svc.silo.PublicEvidence {
						probe.PublishedFacts = append(probe.PublishedFacts, rec.FactID)
					}
					acted = true
				}
			}
		}
		if acted {
			continue
		}
		// 按面板提示补第二条核心事实：建立与 Judicial 的联系 → 定向调查。
		corePublished := 0
		if progress := svc.informationProgress(); progress != nil {
			for _, fact := range progress.Resident.Facts {
				if fact.Published && (fact.FactID == "Judicial_1" || fact.FactID == "Judicial_2") {
					corePublished++
				}
			}
		}
		if corePublished < 2 {
			actions = svc.availablePlayerActions()
			investigate := actionByID(actions, "investigate_dispatch")
			if investigate != nil && investigate.Enabled && svc.agent.ActionPoints >= 15 {
				if execute(model.AgentAction{Type: model.ActionPlayerEvent, ActionID: "investigate_dispatch"}) {
					continue
				}
			}
			if probeConnectionTo(svc, "Judicial") < 0.2 && svc.agent.ActionPoints >= 4 {
				if build := actionByID(actions, "action_build_connection"); build != nil && build.Enabled {
					if execute(model.AgentAction{Type: model.ActionBuildConnection, TargetDept: "Judicial"}) {
						continue
					}
				}
			}
		}
		// 维生优先：补给过低时先配给，避免为了发布饿死。
		if resourceAmount(svc.silo, "Supplies") < 1500 && svc.agent.ActionPoints >= 15 {
			if execute(model.AgentAction{
				Type: model.ActionProfession, ProfessionAction: "SUPPLY_RATION", ResourceTarget: "Supplies",
			}) {
				probe.RationActions++
			}
			continue
		}
		// 还没攒够下一件事的 AP：存蓄，不做维护。
		if svc.agent.ActionPoints < 35 {
			continue
		}
		// 有余粮时做最低限度的部门维护，让部门渗透继续推进。
		dept := neediestDepartment(svc.silo)
		if fragment, ok := strongestShareableFactFor(svc.agent, departmentByAddress(svc.silo, dept)); ok {
			if execute(model.AgentAction{
				Type: model.ActionShareInfo, TargetDept: dept, FragmentIds: []string{fragment},
			}) {
				probe.MaintenanceShares++
			}
		} else if svc.agent.ActionPoints >= 2 {
			execute(model.AgentAction{
				Type: model.ActionGatherInfo, TargetDept: rotation[month%len(rotation)],
			})
		}
	}
	if probe.GameOverMonth == 0 && svc.gameOver() {
		probe.GameOverMonth = svc.silo.CurrentYear*12 + svc.silo.CurrentMonth
		if svc.silo.VictoryStatus != nil {
			probe.Ending = svc.silo.VictoryStatus.Type
		}
	}
	if progress := svc.informationProgress(); progress != nil {
		for _, fact := range progress.Resident.Facts {
			probe.ResidentSummary = append(probe.ResidentSummary,
				fmt.Sprintf("%s=%d/%d(q=%t,m=%d,pub=%t)",
					fact.FactID, fact.Accepted, fact.Total, fact.Qualifies, fact.MonthsLeft, fact.Published))
		}
	}
	return probe
}
