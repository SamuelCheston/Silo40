package service

import (
	"fmt"

	"silo40/internal/model"
)

// 影子印记的可感知化 (28-player-as-shadow §3 的反馈面)：印记本身不上界面时，
// 玩家经营一条信道 10 次也看不到任何回应。这里在动作完成后比较部门
// ChannelImprint 的前后值，跨过 0.25 / 0.50 / 0.75 时发一条故事线，并把
// 结果并入本次动作回执。只读建联渠道印记，分享/煽动留下的 PlayerImprint
// 不触发这条故事线（避免把信息线误报成"渠道已建立"）。
var shadowImprintThresholds = []float64{0.25, 0.50, 0.75}

func (s *GameService) snapshotPlayerImprints() map[uint]float64 {
	if s.silo == nil {
		return nil
	}
	out := make(map[uint]float64, len(s.silo.Professions))
	for i := range s.silo.Professions {
		prof := &s.silo.Professions[i]
		out[prof.ID] = prof.ChannelImprint
	}
	return out
}

func (s *GameService) playerImprintStories(before map[uint]float64) []model.StoryEvent {
	if s.silo == nil || len(before) == 0 {
		return nil
	}
	var stories []model.StoryEvent
	for i := range s.silo.Professions {
		prof := &s.silo.Professions[i]
		prev, ok := before[prof.ID]
		if !ok {
			continue
		}
		for _, threshold := range shadowImprintThresholds {
			if prev >= threshold || prof.ChannelImprint < threshold {
				continue
			}
			stories = append(stories, model.StoryEvent{
				ID:          fmt.Sprintf("shadow:imprint:%d:%d:%.2f", s.silo.ID, prof.ID, threshold),
				Category:    "SOCIAL",
				Type:        "SOCIAL",
				Title:       shadowImprintTitle(prof.Name, threshold),
				Description: shadowImprintDescription(prof.Name, threshold),
				SiloID:      s.silo.ID,
				SiloName:    s.silo.Name,
			})
		}
	}
	return stories
}

func shadowImprintTitle(dept string, threshold float64) string {
	switch {
	case threshold >= 0.75:
		return dept + "几乎按你的节奏行事"
	case threshold >= 0.50:
		return dept + "的一半判断跟着你走"
	default:
		return dept + "开始留意你的渠道"
	}
}

func shadowImprintDescription(dept string, threshold float64) string {
	switch {
	case threshold >= 0.75:
		return "你在" + dept + "经营的信道已经进入骨髓：办事节奏几乎完全跟着你走，外面的人开始把他们当成你的人。"
	case threshold >= 0.50:
		return "你在" + dept + "留下的痕迹已经进入中枢：超过一半的日常判断会先看你的方向。"
	default:
		return "你在" + dept + "留下的痕迹已经能被看见：他们的日常判断开始偶尔参考你的说法。"
	}
}
