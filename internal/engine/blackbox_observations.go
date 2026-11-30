package engine

// 黑箱观测产生 (22 黑箱学习系列 01 卷 §2.2/§5.2/§7.1)。属观测核心格实现。
//
// RNG 纪律 (22-01 §7.3、00 卷裁决 3；22-05 §6)：每堡每月先消耗 1 次
// DrawFloat64 推进伪装力度漂移 P (首次为对称初始化，之后为随机游走步长)；
// 首次启用月再按信号升序为每信号各消耗 2 次初始化独立姿态 ρ_k 与口径偏置 c_k，
// 之后每产生信号消耗 5 次——姿态步进 1 + 口径步进 1 + 伪装判定 1 + 噪声取样 2
// (Box-Muller)。首次月把「姿态步进 + 口径步进」替换成一次性落数 (同为每信号
// 2 次)，故单月总消耗恒为 1 + 5×信号数。堡按 SiloID 升序 (调用方保证)、信号
// 按类型升序固定取样；功能关闭 → 零消耗，与既有 parity 基线逐位一致。
//
// 结构不变性 (23-05 §3.3)：盲区经营注入只改三个标量参数
// (p_disg_eff/d_k_eff/σ_k_eff)，DrawFloat64 调用次数/顺序与队列结构逐位不变。
//
// 代理口径 (22-02 §6 缺口清单短期替代)：三信号载体侧的代理读数定义在
// blackBoxSignalBase；除物理层 Θ 外不引用任何黑箱真值 (Θ' 是 4.65 的合法输入，
// 22-01 §5.2)。

import (
	"math"

	"silo40/internal/model"
)

// 22 基线信号参数 (22-01 §5.2)：延迟 δ_k (月)、噪声 σ_k、伪装偏移 d_k。
// 均 TODO(balance)。
const (
	bbReceiptDelayDelayMonths = 1 // δ receipt_delay：专线例行流量
	bbExecutionGapDelayMonths = 2 // δ execution_gap：复核耗时
	bbLineToneDelayMonths     = 2 // δ line_tone：例行汇报周期
	bbReceiptDelaySigma       = 0.10
	bbExecutionGapSigma       = 0.12
	bbLineToneSigma           = 0.15
	bbReceiptDelayDisguise    = 0.05
	bbExecutionGapDisguise    = 0.15
	bbLineToneDisguise        = 0.25
	bbDisguiseProbThetaLo     = 0.30 // p_disg(Θ') = clamp01((Θ'−0.30)/0.40)
	bbDisguiseProbThetaSpan   = 0.40 // 戒心过半才开始系统性粉饰太平
	bbReceiptDelayBaseline    = 0.10 // receipt_delay 常量基线 (见 blackBoxSignalBase)
)

// bbSignalSpec 单个观测信号的产生参数。
type bbSignalSpec struct {
	signalType  string
	delayMonths int
	sigma       float64                 // σ_k 基线噪声
	disguise    float64                 // d_k 基线伪装偏移
	dCap        float64                 // d_k^cap 注入上限 (23-05 §3.1)
	weights     [bbChannelCount]float64 // 通道权重 w_{k,c} (23-05 §3.2)
}

// bbSignalSpecs 固定产生顺序：22-01 §5.2 表序 / §7.1 伪代码
// 「for k in [receipt_delay, execution_gap, line_tone] 升序」。顺序写死为切片，
// 不依赖 map 遍历 (确定性纪律)。
var bbSignalSpecs = [...]bbSignalSpec{
	{model.BlackBoxSignalReceiptDelay, bbReceiptDelayDelayMonths, bbReceiptDelaySigma, bbReceiptDelayDisguise, bbInjectDCapReceiptDelay, bbWeightsReceiptDelay},
	{model.BlackBoxSignalExecutionGap, bbExecutionGapDelayMonths, bbExecutionGapSigma, bbExecutionGapDisguise, bbInjectDCapExecutionGap, bbWeightsExecutionGap},
	{model.BlackBoxSignalLineTone, bbLineToneDelayMonths, bbLineToneSigma, bbLineToneDisguise, bbInjectDCapLineTone, bbWeightsLineTone},
}

// GenerateBlackBoxObservations RunLocalPhase 步骤 4.65：反映结算后的 Θ'，
// 按信号类型升序产生观测并按延迟 δ_k 入队 PendingObservations。
// 门控：BlackBox.Initialized 为 false (功能关闭/旧档/单堡) 时直接返回，零 RNG。
//
// network_jammed (00 卷裁决 2：干扰期观测丢弃) 是世界级事实；本函数签名只有堡级
// 输入、读不到世界 flag，丢弃由服务层黑箱回合抽干侧处理，此处不重复判定。
func GenerateBlackBoxObservations(silo *model.Silo) {
	if silo == nil || !silo.BlackBox.Initialized {
		return
	}
	theta := silo.BlackBox.Theta                          // Θ' = 4.55 结算后的真值 (4.65 合法输入，22-01 §5.2)
	tempo := advanceBlackBoxDisguiseTempo(&silo.BlackBox) // 世界侧伪装力度漂移 (22-05 §4.1)，RNG 消耗 1
	// 22-05 §4.4：每信号各持独立姿态 ρ_k 与口径偏置 c_k。首次启用月按固定信号
	// 序一次性落数 (每信号 2 次 RNG)，之后每月步进；返回值表示本月按下标步进，
	// false 表示本月用的是刚落好的初值。
	latentsReady := ensureBlackBoxSignalLatents(&silo.BlackBox)
	now := GameTime{Year: silo.CurrentYear, Month: silo.CurrentMonth}
	for idx, spec := range bbSignalSpecs {
		if !blackBoxSignalProduced(silo, spec.signalType) {
			continue // 当月不产生 → 零 RNG (22-01 §7.3 双重门控)
		}
		var posture, style float64
		if latentsReady {
			posture = stepBlackBoxSignalPosture(&silo.BlackBox, idx) // RNG 消耗 1
			style = stepBlackBoxReportStyle(&silo.BlackBox, idx)     // RNG 消耗 1
		} else {
			posture = silo.BlackBox.DisguisePosture[idx]
			style = silo.BlackBox.ReportStyle[idx]
		}
		pDisgEff, dEff, sigmaEff := blackboxInjectionParams(silo, spec, theta)
		// 22-05 §4.2：真实伪装频率 = 基线 × P × ρ_k，单次偏移 = d_k × ρ_k
		// （1 号内部只握有基线，视为下限）。P 与 ρ_k 都是 1 号不估计的隐藏量，
		// 且 ρ_k 每信号独立——三信号不再共享唯一未知量，跨信号差分无法约掉它，
		// Θ 与 P 不能被闭式反解。
		pDisgEff = clamp01(pDisgEff * tempo * posture)
		dEff = math.Min(dEff*posture, spec.dCap)
		disguised := DrawFloat64() < pDisgEff // RNG 消耗 1：伪装判定
		// 口径偏置 c_k 是该类报告自己的风格项 (可正可负，02 §5.3 合规剪影的
		// 部门级版本)：1 号的模型里没有它，且逐信号独立，因此单月观测无法把
		// 任一未知量解成 Θ 的函数。没有任何全信号共有的平移项。
		bias := style
		if disguised {
			bias -= dEff // 把报告粉饰得更平静 (22-01 §5.2)
		}
		eta := boxMuller(DrawFloat64(), DrawFloat64()) // RNG 消耗 2+3：噪声取样
		// 22-01 §7.1 权威形式：观测是对结算后 Θ' 的带噪读数；「测到的是服从不是
		// 自保」由伪装混合 (p_disg/d_k) 与噪声产生 (22-02 §5)，不改基值。
		y := clamp01(theta + bias + sigmaEff*eta)
		arrive := AdvanceTime(now, spec.delayMonths)
		silo.BlackBox.PendingObservations = append(silo.BlackBox.PendingObservations, model.BlackBoxPendingObservation{
			ArriveYear:     arrive.Year,
			ArriveMonth:    arrive.Month,
			ReflectedYear:  now.Year,
			ReflectedMonth: now.Month,
			SignalType:     spec.signalType,
			Value:          y,
			Seq:            silo.BlackBox.ObsSeq,
		})
		silo.BlackBox.ObsSeq++
	}
}

// blackBoxSignalProduced 信号 k 当月是否产生。三信号均为例行报告载体，
// 每月产生 (22-01 §5.2)；保留函数作后续载体条件扩展点 (22-02 §6 缺口通道
// 落地后按通道补充产生条件)。
func blackBoxSignalProduced(silo *model.Silo, signalType string) bool {
	switch signalType {
	case model.BlackBoxSignalReceiptDelay, model.BlackBoxSignalExecutionGap, model.BlackBoxSignalLineTone:
		return true
	}
	return false
}

// advanceBlackBoxDisguiseTempo 推进世界侧伪装力度 P_s(t) (22-05 §4.1)：
// 首次 (零值) 对称初始化到 [1−half, 1+half]；此后做带弱均值回归的有界随机
// 游走 P ← P + κ(P_c − P) + s(2u−1)。恰好消耗 1 次 DrawFloat64，调用点在信号
// 循环之前，保持堡内抽样顺序确定。P 跨越 1，故偏差方向不恒定。
func advanceBlackBoxDisguiseTempo(bb *model.Silo1BlackBoxState) float64 {
	if bb.DisguiseTempo <= 0 {
		// 初值对称落在 1 两侧：初值瞬态不得形成固定方向 (05 §5.5)。
		bb.DisguiseTempo = BlackBoxDisguiseTempoCenter +
			BlackBoxDisguiseTempoInitHalf*(2*DrawFloat64()-1)
		return bb.DisguiseTempo
	}
	u := DrawFloat64()
	bb.DisguiseTempo = clamp(bb.DisguiseTempo+
		BlackBoxDisguiseTempoKappa*(BlackBoxDisguiseTempoCenter-bb.DisguiseTempo)+
		BlackBoxDisguiseTempoStep*(2*u-1),
		BlackBoxDisguiseTempoLo, BlackBoxDisguiseTempoHi)
	return bb.DisguiseTempo
}

// ensureBlackBoxSignalLatents 首次启用月为每信号各落一次独立姿态 ρ_k
// (均匀 [Lo, Hi]) 与口径偏置 c_k (均匀 [−Half, Half])，按固定信号序消耗
// 2×信号数 次 DrawFloat64。已初始化时返回 true，本月改走步进。
func ensureBlackBoxSignalLatents(bb *model.Silo1BlackBoxState) (ready bool) {
	n := len(bbSignalSpecs)
	if len(bb.DisguisePosture) == n && len(bb.ReportStyle) == n {
		return true
	}
	bb.DisguisePosture = make([]float64, n)
	bb.ReportStyle = make([]float64, n)
	for k := 0; k < n; k++ {
		bb.DisguisePosture[k] = BlackBoxDisguisePostureLo +
			(BlackBoxDisguisePostureHi-BlackBoxDisguisePostureLo)*DrawFloat64()
		bb.ReportStyle[k] = BlackBoxReportStyleHalf * (2*DrawFloat64() - 1)
	}
	return false
}

// stepBlackBoxSignalPosture 信号 idx 的伪装姿态 ρ_k 月度步进 (22-05 §4.4)：
// 有界随机游走 (回归拉力 0)，区间对称于 1，故长期无平均方向。消耗 1 次 RNG。
func stepBlackBoxSignalPosture(bb *model.Silo1BlackBoxState, idx int) float64 {
	p := bb.DisguisePosture[idx]
	p = clamp(p+BlackBoxDisguisePostureKappa*(1-p)+
		BlackBoxDisguisePostureStep*(2*DrawFloat64()-1),
		BlackBoxDisguisePostureLo, BlackBoxDisguisePostureHi)
	bb.DisguisePosture[idx] = p
	return p
}

// stepBlackBoxReportStyle 信号 idx 的口径偏置 c_k 月度步进 (22-05 §4.4)：
// 有界随机游走 (回归拉力 0)，区间对称于 0，故长期无平均方向。消耗 1 次 RNG。
func stepBlackBoxReportStyle(bb *model.Silo1BlackBoxState, idx int) float64 {
	c := bb.ReportStyle[idx]
	c = clamp(c+BlackBoxReportStyleKappa*(0-c)+
		BlackBoxReportStyleStep*(2*DrawFloat64()-1),
		-BlackBoxReportStyleHalf, BlackBoxReportStyleHalf)
	bb.ReportStyle[idx] = c
	return c
}

// blackboxInjectionParams 23-05 §3.1 注入映射 (零 RNG，确定性)：由堡盲区经营
// 状态计算信号 k 的产生侧有效参数 (p_disg_eff, d_k_eff, σ_k_eff)。
//
//	p_disg_eff(Θ') = clamp01( p_disg(Θ') · (1 + b_p·ῑ_k) )
//	d_k_eff        = min( d_k + b_d·ῑ_k , d_k^cap )
//	σ_k_eff        = min( σ_k·(1 + b_σ·Σ_c w_{k,c}·Cov_c) , σ_k·(1+s_max) )
//	ῑ_k            = Σ_c w_{k,c}·Cov_c·Bias_c        // 固定通道序累加
//
// 门控 (23-05 §8.2)：BlindSpot 未启用 (含旧档零值) → 22 基线参数 (恒等)；
// 已启用但全零时各式自然退化为恒等。只改三个标量参数，DrawFloat64 调用
// 次数/顺序逐位不变 (§3.3 结构不变性)。
func blackboxInjectionParams(silo *model.Silo, spec bbSignalSpec, theta float64) (pDisgEff, dEff, sigmaEff float64) {
	pDisg := blackBoxDisguiseProb(theta)
	blind := &silo.BlindSpot
	if !blind.Initialized {
		return pDisg, spec.disguise, spec.sigma
	}
	// 固定通道序累加 (equipment→schedule→reports→ledger→census→timing)，
	// 禁止 map 序 (23-05 §2.1 纪律 4)。
	iotaBar := 0.0 // ῑ_k：有效经营量
	covBar := 0.0  // Σ w_{k,c}·Cov_c：噪声膨胀只挂 Cov_c (§2.1 纪律 6)
	for c := 0; c < bbChannelCount; c++ {
		w := spec.weights[c]
		if w == 0 {
			continue
		}
		iotaBar += w * blind.Coverage[c] * blind.Bias[c]
		covBar += w * blind.Coverage[c]
	}
	pDisgEff = clamp01(pDisg * (1 + bbInjectBP*iotaBar))
	dEff = math.Min(spec.disguise+bbInjectBD*iotaBar, spec.dCap)
	sigmaEff = math.Min(spec.sigma*(1+bbInjectBSigma*covBar), spec.sigma*(1+bbInjectSMax))
	return pDisgEff, dEff, sigmaEff
}

// blackBoxDisguiseProb 22 基线伪装概率 p_disg(Θ') = clamp01((Θ'−0.30)/0.40)
// (22-01 §5.2)。TODO(balance)。
func blackBoxDisguiseProb(theta float64) float64 {
	return clamp01((theta - bbDisguiseProbThetaLo) / bbDisguiseProbThetaSpan)
}

// boxMuller Box-Muller 变换：两个 [0,1) 均匀样本 → 一个标准正态样本。
// 取 1−u1 使 log 宗量落在 (0,1]，避免 log(0)。零 RNG：只消费调用方传入的
// 两次 DrawFloat64 结果，不新增抽样。
func boxMuller(u1, u2 float64) float64 {
	return math.Sqrt(-2*math.Log(1-u1)) * math.Cos(2*math.Pi*u2)
}
