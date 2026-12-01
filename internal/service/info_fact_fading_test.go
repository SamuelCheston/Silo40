package service

import (
	"path/filepath"
	"testing"

	"silo40/internal/engine"
	"silo40/internal/model"
)

// info_fact_fading_test.go —— 淡忘预警 (events/special/info_fact_fading.js) 的
// 默认可达性守护。此前它只有 SILO40_MIDGAME_LEDGER=1 的 12 局观测账验证，默认
// 全部 skip，等于没有 CI 守护。这里补两个默认就运行的定点测试：
//
//  1. 语义面：canTrigger 只在「部门信念已成熟且 B 跌破 0.30 地板、但尚未归零」
//     时放行；成熟仍在高位、未成熟、已淡忘到 0 都必须静默。
//  2. 真实面：固定种子 + 固定策略，让一条事实先成熟、再自行淡忘跌破地板，事件
//     必须在 125-01 时间门之后真实点亮。
//
// 两个用例都保持确定性：语义面直接播种状态，不耗 RNG；真实面只使用种子化游戏
// 本体，不引入额外随机源。

// infoFactFadingDefinition 取出 events/ 里真实加载的淡忘预警定义。
func infoFactFadingDefinition(t *testing.T, boot *GameService) engine.ContentEventDefinition {
	t.Helper()
	for _, def := range boot.contentDefinitions {
		if def.Key == "special:info_fact_fading" {
			return def
		}
	}
	t.Fatal("special:info_fact_fading did not load from events/special/")
	return engine.ContentEventDefinition{}
}

// TestInfoFactFadingRequiresMaturedBelowFloor 锁 canTrigger 的读态口径：
// matured 保证事实曾越过 0.30 地板，0 < B < 0.30 保证它正在淡忘而非从未达标
// （或已彻底归零）。四种状态逐一走真实的月度内容派发路径。
func TestInfoFactFadingRequiresMaturedBelowFloor(t *testing.T) {
	boot := bootstrapRealContent(t)
	def := infoFactFadingDefinition(t, boot)

	cases := []struct {
		name    string
		beliefs []model.FactBelief
		want    bool
	}{
		{
			name:    "matured and below floor fires",
			beliefs: []model.FactBelief{{FactID: "Judicial_1", B: 0.20, Matured: true}},
			want:    true,
		},
		{
			name:    "matured and above floor stays silent",
			beliefs: []model.FactBelief{{FactID: "Judicial_1", B: 0.50, Matured: true}},
			want:    false,
		},
		{
			name:    "immature and below floor stays silent",
			beliefs: []model.FactBelief{{FactID: "Judicial_1", B: 0.20}},
			want:    false,
		},
		{
			name:    "matured and fully forgotten stays silent",
			beliefs: []model.FactBelief{{FactID: "Judicial_1", B: 0, Matured: true}},
			want:    false,
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			svc := chainTestService(def)
			svc.silo.CurrentYear, svc.silo.CurrentMonth = 125, 1
			svc.silo.Professions = []model.Profession{{
				ID: 1, SiloID: svc.silo.ID, Name: "Judicial", Population: 200, Beliefs: tc.beliefs,
			}}
			svc.statesMapFor(svc.silo.ID)["player_action:action_share_info"] = model.ContentEventState{
				SiloID: svc.silo.ID, EventKey: "player_action:action_share_info", Triggered: true, TriggerCount: 1,
			}

			svc.queueSystemContentEvents("TEST")
			svc.drainQueuedEvents()

			got := contentTriggered(svc, "special:info_fact_fading")
			if got != tc.want {
				t.Fatalf("info_fact_fading fired=%v, want %v for beliefs %+v", got, tc.want, tc.beliefs)
			}
		})
	}
}

// TestInfoFactFadingFiresInRealPlay 用固定种子跑真实一局：开局一次探查打开分享
// 阶段，随后把同一条事实连续喂给 Mayor 十二次（同源转述边际递减，约十次才把
// B 推过「覆盖地板 + 30 月淡忘」的成熟线），之后完全停手。事实先成熟、再以
// 0.005/月 自行淡忘跌破 0.35 预警线，淡忘预警必须在 125-01 时间门后点亮。全程只做
// 真实动作与月度推进，不白盒写状态。
func TestInfoFactFadingFiresInRealPlay(t *testing.T) {
	svc := newGatedService(t, filepath.Join(t.TempDir(), "info-fact-fading.db"))
	if _, err := svc.CreateGame(model.CreateGameRequest{
		SiloName: "FadingStation", AgentName: "Player", Profession: "IT", Seed: 2401,
	}); err != nil {
		t.Fatalf("create game: %v", err)
	}
	if _, err := svc.ExecuteAction(model.AgentAction{Type: model.ActionGatherInfo, TargetDept: "Mayor"}); err != nil {
		t.Fatalf("opening gather: %v", err)
	}
	fragment := ""
	best := 0.0
	for _, belief := range svc.agent.Beliefs {
		if belief.B >= engine.DefaultInformationConfig().QualRumor && belief.B > best {
			fragment, best = belief.FactID, belief.B
		}
	}
	if fragment == "" {
		t.Fatalf("no opening belief at or above the share floor: %+v", svc.agent.Beliefs)
	}

	const (
		feedTarget = "Mayor"
		// Mayor 与 IT 的初始关系为 0、开放思潮约 0，单次吸收强度只有 ~0.16，
		// 同源转述还要再乘 IndependenceRe。约 10 次分享才能把 B 推过「地板
		// 0.30 + 30 月淡忘 0.15 = 0.45」的成熟线；留 12 次余量。
		feedShares = 12
		maxMonths  = 90
	)
	execute := func(action model.AgentAction) {
		t.Helper()
		outcome, err := svc.ExecuteAction(action)
		if err != nil {
			t.Fatalf("execute %+v: %v", action, err)
		}
		if !outcome.Result.Executed {
			t.Fatalf("execute %+v rejected: %+v", action, outcome.Result)
		}
	}
	shares, firedAt := 0, 0
	for month := 1; month <= maxMonths && !svc.gameOver(); month++ {
		if shares < feedShares && svc.agent.ActionPoints >= model.ACTION_COSTS[model.ActionShareInfo] {
			outcome, err := svc.ExecuteAction(model.AgentAction{
				Type: model.ActionShareInfo, TargetDept: feedTarget, FragmentIds: []string{fragment},
			})
			if err == nil && outcome.Result.Executed {
				shares++
			}
		}
		if _, err := svc.PassTime(1); err != nil {
			t.Fatalf("advance at month %d: %v", month, err)
		}
		if svc.gameOver() {
			break
		}
		// 只做观测的淡忘路线也必须真实回应 RESET 链，否则会在 124 年被整体
		// 重置截断（观察路线与结局验收同口径，不写完成键）。
		progressResetCountermeasureForRoute(t, svc, execute)
		if contentTriggered(svc, "special:info_fact_fading") {
			firedAt = month
			break
		}
	}
	if firedAt == 0 {
		status := "nil"
		if svc.silo.VictoryStatus != nil {
			status = svc.silo.VictoryStatus.Type
			if svc.silo.VictoryStatus.Decision != nil {
				status += "/" + svc.silo.VictoryStatus.Decision.Selected
			}
		}
		target := model.FactBelief{}
		for i := range svc.silo.Professions {
			if svc.silo.Professions[i].Name != feedTarget {
				continue
			}
			for _, belief := range svc.silo.Professions[i].Beliefs {
				if belief.FactID == fragment {
					target = belief
				}
			}
		}
		t.Fatalf("info_fact_fading never fired in real play (shares=%d/%d fragment=%s B=%.3f year=%d-%02d gameOver=%v status=%s targetB=%.4f matured=%v permeation=%d obs=%d)",
			shares, feedShares, fragment, playerCoreBelief(svc, fragment),
			svc.silo.CurrentYear, svc.silo.CurrentMonth, svc.gameOver(), status,
			target.B, target.Matured, target.PermeationCounter, target.ObsCount)
	}

	// 点火原因必须是「已成熟且跌破地板、尚未归零」的部门信念，而不是其他路径。
	fading := ""
	for i := range svc.silo.Professions {
		prof := &svc.silo.Professions[i]
		for _, belief := range prof.Beliefs {
			// 预警线取 0.35（事件内容阈值，TODO(balance)）：成熟事实跌破预警线
			// 即点亮，绝对分享地板 0.30 是同一条事实更深一档，由冷却再次预警。
			if belief.Matured && belief.B > 0 && belief.B < 0.35 {
				fading = prof.Name + ":" + belief.FactID
				break
			}
		}
	}
	if fading == "" {
		t.Fatalf("event fired without a matured-below-floor belief (professions=%+v)", svc.silo.Professions)
	}
	if !contentTriggered(svc, "player_action:action_share_info") {
		t.Fatal("share completion key missing though the route shared")
	}
	t.Logf("info_fact_fading fired at game month %d (calendar %d-%02d): shares=%d fragment=%s fading=%s",
		firedAt, svc.silo.CurrentYear, svc.silo.CurrentMonth, shares, fragment, fading)
}
