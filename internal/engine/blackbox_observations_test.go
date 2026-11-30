package engine

import (
	"math"
	"math/rand"
	"reflect"
	"testing"

	"silo40/internal/model"
)

// bbTestSilo 构造启用黑箱的最小堡：含 IT 部门 (line_tone 代理) 与恐慌分布。
func bbTestSilo(theta float64) *model.Silo {
	silo := &model.Silo{
		CurrentYear:  122,
		CurrentMonth: 3,
		Rebellion:    0.2,
		Professions: []model.Profession{
			{Name: "IT", PanicValue: 0.25},
			{Name: "Mechanical", PanicValue: 0.15},
		},
	}
	silo.BlackBox.Initialized = true
	silo.BlackBox.Theta = theta
	return silo
}

// TestGenerateBlackBoxObservationsSequence 锁定 4.65 的逐位结构：先 1 次伪装
// 力度漂移抽样 (22-05 §4.1)，首次启用月再按信号类型升序
// [receipt_delay, execution_gap, line_tone] 为每信号各 2 次初始化独立姿态 ρ_k
// 与口径偏置 c_k (22-05 §4.4)，随后每信号 3 次 DrawFloat64 (1 伪装判定 +
// 2 Box-Muller 噪声)，判定先于噪声；观测值与参考流逐位一致。首次月总消耗
// 1 + 2×3 + 3×3 = 16，与后续每月 1 + 5×3 相同。
func TestGenerateBlackBoxObservationsSequence(t *testing.T) {
	const seed = int64(2026)
	silo := bbTestSilo(0.55)

	SetRNG(rand.New(rand.NewSource(seed)))
	GenerateBlackBoxObservations(silo)

	// 消耗总数锁定为 1 + 2×信号数 (首月初始化) + 3×信号数 = 16：下一次取样
	// 必须等于参考流第 17 抽。
	ref := rand.New(rand.NewSource(seed))
	for i := 0; i < 1+len(bbSignalSpecs)*(2+3); i++ {
		ref.Float64()
	}
	if got, want := DrawFloat64(), ref.Float64(); got != want {
		t.Fatalf("RNG 消耗次数不是 1+每信号 5 次：下一抽 %v != 参考第 17 抽 %v", got, want)
	}

	// 逐信号重放参考流，校验值/顺序/延迟入队字段。
	ref = rand.New(rand.NewSource(seed))
	tempo := BlackBoxDisguiseTempoCenter +
		BlackBoxDisguiseTempoInitHalf*(2*ref.Float64()-1)
	postures := make([]float64, len(bbSignalSpecs))
	styles := make([]float64, len(bbSignalSpecs))
	for k := range postures {
		postures[k] = BlackBoxDisguisePostureLo +
			(BlackBoxDisguisePostureHi-BlackBoxDisguisePostureLo)*ref.Float64()
		styles[k] = BlackBoxReportStyleHalf * (2*ref.Float64() - 1)
	}
	wantOrder := []string{
		model.BlackBoxSignalReceiptDelay,
		model.BlackBoxSignalExecutionGap,
		model.BlackBoxSignalLineTone,
	}
	if len(silo.BlackBox.PendingObservations) != len(wantOrder) {
		t.Fatalf("观测入队数量 = %d，想要 %d", len(silo.BlackBox.PendingObservations), len(wantOrder))
	}
	for i, obs := range silo.BlackBox.PendingObservations {
		spec := bbSignalSpecs[i]
		if obs.SignalType != wantOrder[i] {
			t.Fatalf("信号 %d 类型 %s 不在升序位 %s", i, obs.SignalType, wantOrder[i])
		}
		if !blackBoxSignalProduced(silo, spec.signalType) {
			t.Fatalf("信号 %s 当月应产生", spec.signalType)
		}
		pDisg, dEff, sigmaEff := blackboxInjectionParams(silo, spec, silo.BlackBox.Theta)
		pDisg = clamp01(pDisg * tempo * postures[i])
		dEff = math.Min(dEff*postures[i], spec.dCap)
		disguised := ref.Float64() < pDisg
		bias := styles[i]
		if disguised {
			bias -= dEff
		}
		eta := boxMuller(ref.Float64(), ref.Float64())
		want := clamp01(silo.BlackBox.Theta + bias + sigmaEff*eta)
		if obs.Value != want {
			t.Fatalf("信号 %s 观测值 %v != 参考重放 %v", spec.signalType, obs.Value, want)
		}
		if obs.Seq != i {
			t.Fatalf("信号 %s Seq = %d，想要 %d", spec.signalType, obs.Seq, i)
		}
		arrive := AdvanceTime(GameTime{Year: 122, Month: 3}, spec.delayMonths)
		if obs.ArriveYear != arrive.Year || obs.ArriveMonth != arrive.Month {
			t.Fatalf("信号 %s 到达月 %d-%d != 当月+δ %d-%d", spec.signalType,
				obs.ArriveYear, obs.ArriveMonth, arrive.Year, arrive.Month)
		}
		if obs.ReflectedYear != 122 || obs.ReflectedMonth != 3 {
			t.Fatalf("信号 %s 反映月 %d-%d != 当月", spec.signalType, obs.ReflectedYear, obs.ReflectedMonth)
		}
	}
	if silo.BlackBox.ObsSeq != len(wantOrder) {
		t.Fatalf("ObsSeq = %d，想要 %d", silo.BlackBox.ObsSeq, len(wantOrder))
	}
}

// TestGenerateBlackBoxObservationsGatingZeroRNG 门控关闭：零 RNG、
// PendingObservations 不增长、ObsSeq 不变。
func TestGenerateBlackBoxObservationsGatingZeroRNG(t *testing.T) {
	const seed = int64(11)
	silo := bbTestSilo(0.5)
	silo.BlackBox.Initialized = false // 功能未启用 (旧档语义)

	SetRNG(rand.New(rand.NewSource(seed)))
	GenerateBlackBoxObservations(silo)

	ref := rand.New(rand.NewSource(seed))
	if got, want := DrawFloat64(), ref.Float64(); got != want {
		t.Fatalf("门控关闭必须零 RNG：下一抽 %v != 参考首抽 %v", got, want)
	}
	if len(silo.BlackBox.PendingObservations) != 0 {
		t.Fatalf("门控关闭时 PendingObservations 不得增长：%+v", silo.BlackBox.PendingObservations)
	}
	if silo.BlackBox.ObsSeq != 0 {
		t.Fatalf("门控关闭时 ObsSeq 不得变化：%d", silo.BlackBox.ObsSeq)
	}
}

// TestDisguiseTempoBoundedAndSeeded 22-05 §4.1/§4.4：伪装力度、每信号姿态与
// 口径偏置都有界、随种子逐位复现，且同种子两次推进完全一致；每信号潜变量
// 独立 (同一月三信号不全相同)，故三信号不共享唯一未知量。
func TestDisguiseTempoBoundedAndSeeded(t *testing.T) {
	const seed = int64(2205)
	type snap struct {
		tempo   float64
		posture []float64
		style   []float64
	}
	run := func() []snap {
		SetRNG(rand.New(rand.NewSource(seed)))
		silo := bbTestSilo(0.6)
		out := make([]snap, 0, 200)
		for i := 0; i < 200; i++ {
			GenerateBlackBoxObservations(silo)
			out = append(out, snap{
				tempo:   silo.BlackBox.DisguiseTempo,
				posture: append([]float64(nil), silo.BlackBox.DisguisePosture...),
				style:   append([]float64(nil), silo.BlackBox.ReportStyle...),
			})
		}
		return out
	}
	a, b := run(), run()
	if !reflect.DeepEqual(a, b) {
		t.Fatal("同种子伪装力度/信号潜变量两次运行不一致")
	}
	moved := false
	for i, s := range a {
		if s.tempo < BlackBoxDisguiseTempoLo || s.tempo > BlackBoxDisguiseTempoHi {
			t.Fatalf("伪装力度越界：第 %d 月 %v 不在 [%v, %v]",
				i+1, s.tempo, BlackBoxDisguiseTempoLo, BlackBoxDisguiseTempoHi)
		}
		if len(s.posture) != len(bbSignalSpecs) || len(s.style) != len(bbSignalSpecs) {
			t.Fatalf("第 %d 月信号潜变量长度 = %d/%d，想要 %d",
				i+1, len(s.posture), len(s.style), len(bbSignalSpecs))
		}
		for k := range s.posture {
			if s.posture[k] < BlackBoxDisguisePostureLo || s.posture[k] > BlackBoxDisguisePostureHi {
				t.Fatalf("第 %d 月信号 %d 姿态越界：%v 不在 [%v, %v]", i+1, k,
					s.posture[k], BlackBoxDisguisePostureLo, BlackBoxDisguisePostureHi)
			}
			if s.style[k] < -BlackBoxReportStyleHalf || s.style[k] > BlackBoxReportStyleHalf {
				t.Fatalf("第 %d 月信号 %d 口径偏置越界：%v 不在 [−%v, %v]", i+1, k,
					s.style[k], BlackBoxReportStyleHalf, BlackBoxReportStyleHalf)
			}
		}
		if s.posture[0] == s.posture[1] && s.posture[1] == s.posture[2] {
			t.Fatalf("第 %d 月三信号姿态相同，潜变量未逐信号独立", i+1)
		}
		if s.style[0] == s.style[1] && s.style[1] == s.style[2] {
			t.Fatalf("第 %d 月三信号口径偏置相同，潜变量未逐信号独立", i+1)
		}
		if i > 0 && s.tempo != a[i-1].tempo {
			moved = true
		}
	}
	if !moved {
		t.Fatal("伪装力度必须随时间漂移，不能恒定")
	}
}

// TestDisguiseLatentsNoFixedDirection 22-05 §5.5：伪装力度、每信号姿态与
// 口径偏置的平稳中心都在基线 (1/1/0) 上——世界侧对 Θ 的读数长期不存在固定
// 符号的系统偏差，玩家无法用长期平均把「该往哪边骗」学走。阈值按平稳标准差
// 与独立样本数推导 (200 个独立种子 × 60 月，SE 约 0.009/0.012/0.003)：
// tempo ±0.03、posture ±0.04、style ±0.015 均取约 3–4 倍 SE。
func TestDisguiseLatentsNoFixedDirection(t *testing.T) {
	const (
		silos  = 200
		months = 60
	)
	var sumTempo, sumPosture, sumStyle float64
	n := 0
	for s := 0; s < silos; s++ {
		SetRNG(rand.New(rand.NewSource(int64(4000 + s))))
		silo := bbTestSilo(0.6)
		for m := 0; m < months; m++ {
			GenerateBlackBoxObservations(silo)
			sumTempo += silo.BlackBox.DisguiseTempo
			for k := range bbSignalSpecs {
				sumPosture += silo.BlackBox.DisguisePosture[k]
				sumStyle += silo.BlackBox.ReportStyle[k]
				n++
			}
		}
	}
	if n == 0 {
		t.Fatal("no latent samples")
	}
	meanTempo := sumTempo / float64(silos*months)
	meanPosture := sumPosture / float64(n)
	meanStyle := sumStyle / float64(n)
	t.Logf("latent means: tempo=%.4f posture=%.4f style=%+.4f", meanTempo, meanPosture, meanStyle)
	if math.Abs(meanTempo-1) > 0.03 {
		t.Fatalf("伪装力度长期均值 %.4f 偏离 1 超过 0.03：存在可学的固定方向", meanTempo)
	}
	if math.Abs(meanPosture-1) > 0.04 {
		t.Fatalf("信号姿态长期均值 %.4f 偏离 1 超过 0.04：存在可学的固定方向", meanPosture)
	}
	if math.Abs(meanStyle) > 0.015 {
		t.Fatalf("口径偏置长期均值 %+.4f 偏离 0 超过 0.015：存在可学的固定方向", meanStyle)
	}
}

// TestInjectionIdentityWhenBlindSpotZero 注入恒等：BlindSpot 未启用 (旧档零值)
// 或已启用但全零时，三参数 == 22 基线。
func TestInjectionIdentityWhenBlindSpotZero(t *testing.T) {
	const theta = 0.62
	wantP := blackBoxDisguiseProb(theta)
	for _, spec := range bbSignalSpecs {
		// 未启用 (含旧档)。
		siloOff := bbTestSilo(theta)
		siloOff.BlindSpot = model.BlindSpotCultivationState{}
		p, d, s := blackboxInjectionParams(siloOff, spec, theta)
		if p != wantP || d != spec.disguise || s != spec.sigma {
			t.Fatalf("信号 %s 未启用注入必须恒等：got (%v,%v,%v) want (%v,%v,%v)",
				spec.signalType, p, d, s, wantP, spec.disguise, spec.sigma)
		}
		// 已启用但全零。
		siloZero := bbTestSilo(theta)
		siloZero.BlindSpot.Initialized = true
		p, d, s = blackboxInjectionParams(siloZero, spec, theta)
		if p != wantP || d != spec.disguise || s != spec.sigma {
			t.Fatalf("信号 %s 全零注入必须恒等：got (%v,%v,%v) want (%v,%v,%v)",
				spec.signalType, p, d, s, wantP, spec.disguise, spec.sigma)
		}
	}
}

// TestInjectionNonZeroAmplifiesWithinCaps 注入非零：p_disg_eff ≥ p_disg、
// d_eff ≥ d、σ_eff ≥ σ，且各自不超过上限 (23-05 §3.1)。
func TestInjectionNonZeroAmplifiesWithinCaps(t *testing.T) {
	const theta = 0.62
	const eps = 1e-12
	for _, spec := range bbSignalSpecs {
		silo := bbTestSilo(theta)
		silo.BlindSpot.Initialized = true
		for c := 0; c < bbChannelCount; c++ {
			silo.BlindSpot.Coverage[c] = 0.8
			silo.BlindSpot.Bias[c] = 0.7
		}
		p, d, s := blackboxInjectionParams(silo, spec, theta)
		p0 := blackBoxDisguiseProb(theta)
		if p < p0-eps || p > 1+eps {
			t.Fatalf("信号 %s p_disg_eff = %v 越出 [%v, 1]", spec.signalType, p, p0)
		}
		if d < spec.disguise-eps || d > spec.dCap+eps {
			t.Fatalf("信号 %s d_eff = %v 越出 [%v, %v]", spec.signalType, d, spec.disguise, spec.dCap)
		}
		sigmaMax := spec.sigma * (1 + bbInjectSMax)
		if s < spec.sigma-eps || s > sigmaMax+eps {
			t.Fatalf("信号 %s σ_eff = %v 越出 [%v, %v]", spec.signalType, s, spec.sigma, sigmaMax)
		}
	}
}

// TestObservationBaseIsTheta 22-01 §7.1 权威形式：观测基值是结算后的 Θ'，
// 「测到的是服从不是自保」由伪装混合与噪声产生 (22-02 §5)，不改基值。
// 三信号均每月产生。
func TestObservationBaseIsTheta(t *testing.T) {
	for _, signal := range []string{
		model.BlackBoxSignalReceiptDelay,
		model.BlackBoxSignalExecutionGap,
		model.BlackBoxSignalLineTone,
	} {
		if !blackBoxSignalProduced(bbTestSilo(0.4), signal) {
			t.Fatalf("信号 %s 应每月产生", signal)
		}
	}

	// 同种子下 Θ 高的堡观测均值必须显著高于 Θ 低的堡 (基值 = Θ' 的直接证据)。
	mean := func(theta float64) float64 {
		total := 0.0
		n := 0
		for i := 0; i < 60; i++ {
			silo := bbTestSilo(theta)
			GenerateBlackBoxObservations(silo)
			for _, obs := range silo.BlackBox.PendingObservations {
				total += obs.Value
				n++
			}
		}
		return total / float64(n)
	}
	hi, lo := mean(0.8), mean(0.2)
	if hi-lo < 0.3 {
		t.Fatalf("观测均值差 %v 过小 (高 Θ %v / 低 Θ %v)：基值未跟随 Θ'", hi-lo, hi, lo)
	}
}

// TestBoxMullerDeterministic Box-Muller 变换的确定性与边界 (u1=0 不产生 NaN)。
func TestBoxMullerDeterministic(t *testing.T) {
	got := boxMuller(0.5, 0.5) // sqrt(-2·ln(0.5))·cos(π)
	want := -math.Sqrt(2 * math.Ln2)
	if math.Abs(got-want) > 1e-12 {
		t.Fatalf("boxMuller(0.5,0.5) = %v，想要 %v", got, want)
	}
	if v := boxMuller(0, 0.25); math.IsNaN(v) || math.IsInf(v, 0) {
		t.Fatalf("boxMuller(0,·) 产生非有限值 %v", v)
	}
}
