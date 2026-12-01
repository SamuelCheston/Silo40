package service

import (
	"path/filepath"
	"strings"
	"testing"

	"silo40/internal/engine"
	"silo40/internal/model"
)

// mentionsInfoGuidance 判断一段叙事/通知是否自然引出了《共证》的三件事：
// 建立与部门的联系、核验证据、公开发布。它只读游戏已经产出的文本，
// 不读进度面板，也不读动作标题。
func mentionsInfoGuidance(text string) bool {
	return strings.Contains(text, "建立联系") &&
		strings.Contains(text, "核验") &&
		strings.Contains(text, "发布")
}

// TestInformationEarlyTeachingAudit 锁定「游戏自己教」的契约：在新局前 12
// 个月的叙事卡/通知里，必须自然出现「建立联系 / 核验 / 公开发布」。如果这
// 三件事只在进度面板里，玩家就只能靠面板学会玩法，属于「面板在教、游戏没
// 教」。
//
// 用非司法职业 (Supply) 复验一次：引导不能依赖玩家恰好选了司法职业。
// 居民门需要事实成熟，12 个月内不可能打开，所以这条窗口天然在居民门之前。
func TestInformationEarlyTeachingAudit(t *testing.T) {
	for _, profession := range []string{"Judicial", "Supply"} {
		t.Run(profession, func(t *testing.T) {
			svc := newGatedService(t, filepath.Join(t.TempDir(), "early-teaching-"+profession+".db"))
			req := threeSiloArchetypeRequest(2401, engine.ArchetypeBedrock)
			req.Profession = profession
			if _, err := svc.CreateGame(req); err != nil {
				t.Fatalf("create game: %v", err)
			}
			execute := func(action model.AgentAction) {
				if _, err := svc.ExecuteAction(action); err != nil {
					t.Fatalf("execute %s: %v", action.Type, err)
				}
			}
			// 自然开局：探查一次；有碎片就分享一次，让复制心跳有机会打响。
			execute(model.AgentAction{Type: model.ActionGatherInfo, TargetDept: "Mayor"})
			if len(svc.agent.KnownFragments) > 0 {
				execute(model.AgentAction{
					Type: model.ActionShareInfo, TargetDept: "Mayor",
					FragmentIds: []string{svc.agent.KnownFragments[0]},
				})
			}

			guidedMonth := 0
			gateMonth := 0
			hits := map[string]int{}
			record := func(month int, source, category, id, title, desc string) {
				text := title + " " + desc
				mark := ""
				for _, label := range []string{"建立联系", "核验", "公开发布", "定向调查"} {
					if strings.Contains(text, label) {
						hits[label]++
						mark += " [" + label + "]"
					}
				}
				if guidedMonth == 0 && mentionsInfoGuidance(text) {
					guidedMonth = month
				}
				t.Logf("M%02d src=%s cat=%s id=%s title=%q desc=%q%s",
					month, source, category, id, title, truncateRunes(desc, 140), mark)
			}
			for month := 1; month <= 12; month++ {
				tick, err := svc.PassTime(1)
				if err != nil {
					t.Fatalf("pass time M%d: %v", month, err)
				}
				for _, story := range tick.Stories {
					record(month, "story", story.Category, story.ID, story.Title, story.Description)
				}
				for _, log := range tick.Logs {
					record(month, "log", "", "", "", log)
				}
				if gateMonth == 0 {
					if progress := svc.informationProgress(); progress != nil && progress.Resident.GateOpen {
						gateMonth = month
					}
				}
				if tick.GameOver || svc.gameOver() {
					break
				}
			}

			t.Logf("keyword hits in first 12 months: %v, first_guided_month=M%d, resident_gate=M%d", hits, guidedMonth, gateMonth)
			if guidedMonth == 0 {
				t.Errorf("前 12 个月没有任何叙事卡/通知自然引出「建立联系 / 核验 / 公开发布」；" +
					"这三件事只存在于进度面板，属于「面板在教、游戏没教」")
			}
			if gateMonth > 0 && guidedMonth >= gateMonth {
				t.Errorf("引导出现在居民门打开之后（guided=M%d, gate=M%d）", guidedMonth, gateMonth)
			}
		})
	}
}

func truncateRunes(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "…"
}
