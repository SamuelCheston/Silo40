package engine

import (
	"math"
	"math/rand"
	"testing"

	"silo40/internal/model"
)

// 怀疑度"永久税"结构回归 (SPEC §2 L5 完成判据 1)。两条粘性来源：
//
//  1. 首次公开分享后 PublicEvidence 登记簿永久保留，playerThreatVisible 把
//     "登记簿非空"当"威胁当前可见"——粘性为真，IT 反击候选对旧账永远开启。
//  2. IT counter_investigate_player 无冷却，威胁可见期每月 +0.08 怀疑：
//     单一来源约 13 个月即把怀疑度推满 1.0 (《除名》AGENT_COMPROMISED)。
//
// 修复口径 (不动怀疑阈值、不给玩家加降怀疑动作)：
//   - 反查触发只读"新近登记"的公开证据：登记簿本身永久保留 (Q/E/共证读它)，
//     但 IT 只把最近 12 个月内的登记当新闻——与 T1-3 counterRelationMonths
//     同款"世界反制记忆"量级；
//   - counter_investigate_player 加 12 个月冷却：一次登记至多引发一次反查，
//     持续威胁 (核验名单/成形曝光) 下每冷却期至多 +0.08。
// 本文件用字面量 12 固定该节奏：若生产常量漂移，下面的节奏断言会红。

// TestStalePublicEvidenceIsNotACounterTrigger 锁定来源①：证据淡出的是
// "反查触发"，不是登记记录本身；旧账不再让 counter_investigate_player
// 点火，怀疑税随证据过期自然停止。
func TestStalePublicEvidenceIsNotACounterTrigger(t *testing.T) {
	prev := rng
	SetRNG(rand.New(rand.NewSource(1202)))
	defer SetRNG(prev)

	e := NewGameEngine()
	silo := CreateInitialSilo("Suspicion Tax Fixture", 122, nil)
	InitializeAuthorityState(silo, false)
	InitializeItAuthority(silo)

	// 首次公开分享：登记时间取本堡当前日历 (applyPublicEvidenceWrites 同款)。
	silo.PublicEvidence = []model.PublicEvidenceRecord{
		{FactID: "Judicial_1", Provenance: 1, Coverage: 0.9, Year: silo.CurrentYear, Month: silo.CurrentMonth},
	}
	if !playerThreatVisible(silo) {
		t.Fatal("freshly registered public evidence must be a visible threat")
	}

	// 12 个月后：登记簿仍在 (Q/E/共证语义不变)，但反查触发必须淡出。
	for i := 0; i < 12; i++ {
		AdvanceSiloClock(silo)
	}
	if len(silo.PublicEvidence) != 1 {
		t.Fatalf("evidence registry must stay permanent for Q/E reads: %+v", silo.PublicEvidence)
	}
	if playerThreatVisible(silo) {
		t.Fatal("stale public evidence (registered 12 months ago) must not keep the counter trigger visible")
	}

	// 结构后果：唯一威胁是旧账时，IT 反查不再点火，怀疑度分文不涨。
	silo.ItAuthority.ROp = 80
	agent := &model.Agent{ID: 1, SiloID: silo.ID}
	before := agent.SuspicionLevel
	e.RunITAuthorityMonthly(silo, agent)
	for _, id := range silo.ItAuthority.LastActions {
		if id == "counter_investigate_player" {
			t.Fatalf("stale evidence must not trigger counter_investigate_player: %+v", silo.ItAuthority.LastActions)
		}
	}
	if agent.SuspicionLevel != before {
		t.Fatalf("suspicion tax must stop when the only threat is stale evidence: %v -> %v",
			before, agent.SuspicionLevel)
	}
}

// TestCounterInvestigateCooldownCapsSuspicionTax 锁定来源②：威胁持续可见
// (核验名单渠道，登记无时间戳、天然粘性) 时，counter_investigate_player
// 受冷却约束——26 个月内恰在第 1/13/25 月各反查一次 (每冷却期至多
// +0.08)，不再是每月 +0.08 的常设税收。
func TestCounterInvestigateCooldownCapsSuspicionTax(t *testing.T) {
	prev := rng
	SetRNG(rand.New(rand.NewSource(1202)))
	defer SetRNG(prev)

	e := NewGameEngine()
	silo := CreateInitialSilo("Suspicion Tax Fixture", 122, nil)
	InitializeAuthorityState(silo, false)
	InitializeItAuthority(silo)
	silo.Authority.W = 100 // 反查成本取最低档：隔离冷却语义，排除成本曲线干扰
	// 核验名单是持久状态 (无时间戳可淡出)：该渠道的税封顶只能靠反查冷却。
	silo.VerifiedEvidence = []string{"Judicial_1"}
	agent := &model.Agent{ID: 1, SiloID: silo.ID}

	// counter_investigate_player 是 RunITAuthorityMonthly 里唯一改
	// SuspicionLevel 的动作：怀疑度上涨即本月反查点火 (+0.08 恰一次)。
	var taxMonths []int
	for m := 1; m <= 26; m++ {
		silo.ItAuthority.ROp = 80 // 预算恒足：排除资源枯竭对反击上限的干扰
		before := agent.SuspicionLevel
		e.RunITAuthorityMonthly(silo, agent)
		if agent.SuspicionLevel > before {
			taxMonths = append(taxMonths, m)
		}
	}

	want := []int{1, 13, 25}
	if len(taxMonths) != len(want) {
		t.Fatalf("counter_investigate_player fired %d times in 26 months (%v), want the cooldown cadence %v",
			len(taxMonths), taxMonths, want)
	}
	for i := range want {
		if taxMonths[i] != want[i] {
			t.Fatalf("suspicion tax cadence = %v, want %v (one reaction per 12-month cooldown)", taxMonths, want)
		}
	}
	if math.Abs(agent.SuspicionLevel-3*0.08) > 1e-9 {
		t.Fatalf("suspicion after 26 months = %v, want 0.24 (3 × 0.08)", agent.SuspicionLevel)
	}
}
