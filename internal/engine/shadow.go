package engine

import "silo40/internal/model"

// 影子印记 (28-player-as-shadow §3)：部门状态被玩家动作改写的累积程度。
// 它只回答"这个部门有多少是被玩家塑造的"，不是分数、不是好感度。
//
// 写入纪律：
//   - 只由玩家发起的动作写 (ApplyMutation 按 ActorRef.Kind == PLAYER 把关)；
//     NPC 之间的同类动作不写，否则玩家影子会被 NPC 日常行为自我放大。
//   - 只写进入部门自身状态的改变：吸收的事实、实际增加的人脉、造成的恐慌。
//     泄漏事实 (leak:) 不计——那是"被盯上"，走既有暴露/反制通道。
//   - 纯算术、无随机源、单调累积 (衰减留给后续阶段)，同种子双跑一致。
const (
	// TODO(balance): 三类写入口径的增益为 sim 起点。吸收强度约 0.2–0.34，
	// 0.35 使约 4–6 次有效分享把部门印记推到接近 1；建联与恐慌同理。
	playerImprintPerShare      = 0.35
	playerImprintPerConnection = 1.0
	playerImprintPerPanic      = 0.5
	// TODO(balance): 印记对部门行为的斜率。imprint=1 时分享/建联权重 ×2.5，
	// 让"被玩家塑造过"的部门更愿意沿同一方向继续行动；印记为 0 时乘子为 1，
	// 旧档与空配置行为逐位不变。
	playerImprintDecisionGain = 1.5
)

// addPlayerImprint 抬高一个部门的影子印记并夹到 [0,1]。nil 或非正增量为无操作。
func addPlayerImprint(prof *model.Profession, delta float64) {
	if prof == nil || delta <= 0 {
		return
	}
	prof.PlayerImprint = clampUnit(prof.PlayerImprint + delta)
}

// addProfessionKnownFragment 把一条事实接进部门的可再传播层 (28 篇 P1)。
// 只有玩家分享且部门吸收后自身信念达到传播地板的事实在调用侧写入；这里只
// 负责去重追加，顺序稳定 (先到先得)，不消耗随机源。
func addProfessionKnownFragment(prof *model.Profession, fragment string) {
	if prof == nil || fragment == "" {
		return
	}
	for _, known := range prof.KnownFragments {
		if known == fragment {
			return
		}
	}
	prof.KnownFragments = append(prof.KnownFragments, fragment)
}
