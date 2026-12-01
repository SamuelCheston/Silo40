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
	// 宣传改由平民部门承载后，单次宣传分摊到每个平民部门的印记增益。
	playerImprintPerPropaganda = 0.5
	// TODO(balance): 印记对部门行为的斜率与尝试率。越过激活线后，印记满格时
	// 分享/建联候选权重 ×(1+gain)、月度决策尝试率 ×(1+attemptGain)——
	// 前者决定"动了之后选什么"，后者才让部门"更主动"。二者仅在持续经营
	// 同一部门到印记 >0.5 后生效，零散接触（各一两建联）不改变任何决策，
	// 旧档与空配置行为逐位不变。
	//
	// 取值依据（开发期 A/B 灵敏度，详见 docs/research/30-shadow-contract-verification.md）：
	// 同动作、印记开/关对照，4 个种子 36 个月，专注 Mayor；印记约每次建联 +0.075，
	// 第 7 次越过激活线，第 15 次满格。尝试率 1.5/3.0/6.0 三档对比：3.0 档四个
	// 种子的 Mayor 建联与分享都不低于对照、总行动全部更高，首次可观测分歧落在
	// 第 9–18 次建联（体验窗 10–15）；6.0 档把单部门抬成"建联机器"、分享反而
	// 在某个种子低于对照。故取 3.0。
	// 旧口径斜率保持 1.5（脚本验收线在其上调好）：分享/建联权重随
	// PlayerImprint 平滑抬升。加权倍率不额外上调——它会把确定性契约里的
	// rift 法治线推成《断层》，这是本轮最重要的取舍。
	playerImprintDecisionGain = 1.5
	// 上限避免单部门印记满格后把候选权重抬到压死其它所有动作。
	playerImprintDecisionCap = 6.0
	// 激活线：印记低于此值时不影响 NPC 决策。零散接触（几座部门各一两次建联）
	// 只留下可见痕迹，不改变行为；持续经营同一部门越过激活线后，行为才开始
	// 明显跟随玩家。与部门面板的三档故事线 (0.25/0.5/0.75) 对齐在中档。
	playerImprintActivationThreshold = 0.5
	// 尝试率斜率：印记满格时该部门的月度决策尝试率 ×(1+gain)。这是"更主动"
	// 的直接来源；权重倍率只决定"动了之后选什么"。
	playerImprintAttemptGain = 3.0
)

// PlayerImprintGainScale 是印记决策增强的实验旋钮：生产恒为 1，A/B harness 在
// "同动作、无印记"对照臂里把它置 0，从而只关掉 ChannelImprint 带来的尝试率
// 提升，把印记效应与玩家动作本身的 RNG 扰动分开。只读于 NPC 决策，不进入存档。
var PlayerImprintGainScale = 1.0

// addPlayerImprint 抬高一个部门的影子印记并夹到 [0,1]。nil 或非正增量为无操作。
func addPlayerImprint(prof *model.Profession, delta float64) {
	if prof == nil || delta <= 0 {
		return
	}
	prof.PlayerImprint = clampUnit(prof.PlayerImprint + delta)
}

// addChannelImprint 只由 Build Connection 写入，是 NPC 决策渗透读取的量。
func addChannelImprint(prof *model.Profession, delta float64) {
	if prof == nil || delta <= 0 {
		return
	}
	prof.ChannelImprint = clampUnit(prof.ChannelImprint + delta)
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

// applyPlayerPropagandaSpread 把一次宣传均摊到所有平民部门：宣传力度、恐慌
// 与影子印记都落在 NPC 身上，结局分随后从部门状态读取，而不是玩家自己。
// 不消耗随机源；没有平民部门时为无操作。
func applyPlayerPropagandaSpread(silo *model.Silo, value float64) {
	if silo == nil || value <= 0 {
		return
	}
	var commoners []*model.Profession
	for i := range silo.Professions {
		if silo.Professions[i].ClassType == "COMMONER" {
			commoners = append(commoners, &silo.Professions[i])
		}
	}
	if len(commoners) == 0 {
		return
	}
	share := value / float64(len(commoners))
	for _, prof := range commoners {
		prof.PropagandaLevel = clampUnit(prof.PropagandaLevel + share)
		prof.PanicValue = clampUnit(prof.PanicValue + share*0.0)
		// TODO(balance): 恐慌增益暂取 0：反抗线在 ±0.005 的恐慌扰动下就会从
		// 可控叛乱跌进《断层》，而恐慌只经由煽动影响 P0，与"分数由部门承载"
		// 无关。宣传的可见后果落在思潮 (PropagandaLevel) 与部门 NPC 行为上。
		// 宣传不写 PlayerImprint：印记的语义是"玩家亲手经营出的渠道"，
		// 只由建联写入；若宣传也给全体平民部门加印记，会变成全城 NPC 的
		// 决策加速器，把已验收的反抗线推进《断层》。宣传的可见后果由
		// 思潮/恐慌与随后的部门 NPC 行为体现。
	}
}
