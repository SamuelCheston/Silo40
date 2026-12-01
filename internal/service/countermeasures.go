package service

import (
	"fmt"
	"strings"

	"silo40/internal/engine"
	"silo40/internal/model"
)

// runCountermeasureMonth 20 分册第 5 批反制的月度回合：T1-3 关系冷却、
// T2-4 谈判可信度侵蚀、T3-1b 身份线日常绑定、T3-2 联系人监视。
//
// 位置与筹备反制层相同：各堡本地结算后、时钟推进前 (单堡路径同)。
// 全部为确定性状态反应，不消耗 RNG；未越线的运行不写任何账本字段。
func (s *GameService) runCountermeasureMonth(silo *model.Silo) ([]string, []model.StoryEvent) {
	if silo == nil {
		return nil, nil
	}
	agent := s.agents[silo.ID]
	if agent == nil {
		agent = s.agent
	}
	// 引擎只对 T3-2/T2-4 产出信号；T1-3 与 T3-1b 是纯状态变化，服务层
	// 用前后快照识别"本月新开的窗口/新绑定的节点"，只补叙事，不重算状态。
	beforeRelation := make(map[string]int, len(silo.Countermeasure.RelationCooldown))
	for dept, months := range silo.Countermeasure.RelationCooldown {
		beforeRelation[dept] = months
	}
	beforeQueryBound := silo.Countermeasure.IdentityQueryBound
	beforeArchiveBound := silo.Countermeasure.ArchiveReviewBound

	signals := engine.AdvanceCountermeasures(silo, agent, engine.CountermeasureTriggers{
		IdentityQuery: s.countermeasureEventFired(silo.ID, "special:identity_query_local"),
		ArchiveReview: s.countermeasureEventFired(silo.ID, "special:archive_review_opened"),
	})

	logs := make([]string, 0, len(signals))
	stories := make([]model.StoryEvent, 0, len(signals))
	contactDepts := map[string]bool{}
	for _, signal := range signals {
		switch signal.Kind {
		case engine.CounterSignalContact:
			contactDepts[signal.Dept] = true
			logs = append(logs, fmt.Sprintf("[Countermeasure] %d-%02d T3-2 部门=%s 联系人调离/问话，关系下降且接触收紧",
				silo.CurrentYear, silo.CurrentMonth, signal.Dept))
			stories = append(stories, s.countermeasureStory(silo, "contact:"+signal.Dept, "夜班调动",
				signal.Dept+" 那边你常找的那个人调去了夜班。接替她的人礼貌、客气，问你有没有登记过的预约。"))
		case engine.CounterSignalGuarantee:
			logs = append(logs, fmt.Sprintf("[Countermeasure] %d-%02d T2-4 prep_exposure=%.2f 保障可信度被侵蚀",
				silo.CurrentYear, silo.CurrentMonth, silo.EscapePrep.PrepExposure))
			stories = append(stories, s.countermeasureStory(silo, "guarantee", "中间人的措辞",
				"中间人回来时话少了很多。他转述的条款听上去比你们递过去的更含糊。"))
		}
	}

	// T1-3 直接故事：本月新授予的关系冷却窗口。与 T3-2 同月同部门时，
	// 联系人调离是更强、更具体的可见事实，只保留后者，避免重复叙事。
	for _, profession := range silo.Professions {
		after := silo.Countermeasure.RelationCooldown[profession.Name]
		before := beforeRelation[profession.Name]
		if after <= 0 || after <= before || contactDepts[profession.Name] {
			continue
		}
		logs = append(logs, fmt.Sprintf("[Countermeasure] %d-%02d T1-3 部门=%s 泄漏说法已站住，关系推进进入 %d 月冷却",
			silo.CurrentYear, silo.CurrentMonth, profession.Name, after))
		stories = append(stories, s.countermeasureStory(silo, "relation:"+profession.Name, "往来变慢",
			profession.Name+" 的门照常开，但经办的人每次回话都比上次晚一点。同一条说法在这里已经能自己站住，不需要再从外面补一遍。"))
	}

	// T3-1b 直接故事：身份线节点首次把地点/职务动作绑住的那个月。
	if silo.Countermeasure.IdentityQueryBound && !beforeQueryBound {
		logs = append(logs, fmt.Sprintf("[Countermeasure] %d-%02d T3-1b 身份复核：地点类动作灰置 %d 月",
			silo.CurrentYear, silo.CurrentMonth, silo.Countermeasure.LocationLockMonths))
		stories = append(stories, s.countermeasureStory(silo, "identity:location", "旧门禁",
			"地点用途复核的通知贴出来了：这一批门禁要按新口径重登记，旧卡刷不开，办完之前只能走侧门。"))
	}
	if silo.Countermeasure.ArchiveReviewBound && !beforeArchiveBound {
		logs = append(logs, fmt.Sprintf("[Countermeasure] %d-%02d T3-1b 档案复查：职务类动作灰置 %d 月",
			silo.CurrentYear, silo.CurrentMonth, silo.Countermeasure.ProfessionLockMonths))
		stories = append(stories, s.countermeasureStory(silo, "identity:profession", "职务复核",
			"职务口径的复查排上了名单：这阵子经办人只按名单办事，名单外的预约一律往后排。"))
	}

	if len(logs) == 0 {
		return nil, nil
	}
	return logs, stories
}

// countermeasureEventFired 内容账本是否已点火该事件 (支持分组前缀键)。
func (s *GameService) countermeasureEventFired(siloID uint, eventKey string) bool {
	states := s.contentStates[siloID]
	if state, ok := states[eventKey]; ok && state.Triggered {
		return true
	}
	for key, state := range states {
		if state.Triggered && strings.HasSuffix(key, ":"+eventKey) {
			return true
		}
	}
	return false
}

// countermeasureStory 反制叙事：只描述发生的事，不指认玩家 (20 分册 §5.2)。
func (s *GameService) countermeasureStory(silo *model.Silo, key, title, description string) model.StoryEvent {
	return model.StoryEvent{
		ID:          fmt.Sprintf("countermeasure:%d:%d:%d:%s", silo.CurrentYear, silo.CurrentMonth, silo.ID, key),
		Category:    "SOCIAL",
		Title:       title,
		Description: description,
		Type:        "SOCIAL",
		SiloID:      silo.ID,
		SiloName:    silo.Name,
	}
}
