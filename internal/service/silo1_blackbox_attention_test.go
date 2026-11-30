package service

import (
	"math/rand"
	"path/filepath"
	"testing"

	"silo40/internal/engine"
	"silo40/internal/model"
)

// TestAttentionDirectReadWhenBlackBoxDisabled 00 卷裁决 6 关闭侧：功能关闭时
// Attention=Rebellion 直读逐位不变。
func TestAttentionDirectReadWhenBlackBoxDisabled(t *testing.T) {
	svc := newTwoSiloService(t, filepath.Join(t.TempDir(), "attention-off.db"))
	if _, err := svc.CreateGame(threeSiloRequest(81)); err != nil {
		t.Fatalf("create game: %v", err)
	}
	if svc.world.Silo1BlackBoxEnabled {
		t.Fatal("threeSiloRequest 默认不应启用黑箱功能")
	}
	for i, silo := range svc.silos {
		silo.Rebellion = 0.11 + 0.23*float64(i) // 各不相同的精确值
	}
	engine.SetRNG(rand.New(rand.NewSource(81)))
	var logs []string
	var stories []model.StoryEvent
	svc.runSilo1StateMachine(&logs, &stories)
	for _, silo := range svc.silos {
		if got := svc.world.Silo1.Attention[silo.ID]; got != silo.Rebellion {
			t.Fatalf("功能关闭必须保持直读：silo %d attention=%v rebellion=%v",
				silo.ID, got, silo.Rebellion)
		}
	}
}

// TestAttentionBandedWhenBlackBoxEnabled 00 卷裁决 6 开启侧：功能开启时
// Attention 为 22-02 §3.7 分档翻转噪声观测，输出只落在合法档位值上。
func TestAttentionBandedWhenBlackBoxEnabled(t *testing.T) {
	svc := newTwoSiloService(t, filepath.Join(t.TempDir(), "attention-on.db"))
	req := threeSiloRequest(82)
	req.Silo1BlackBox = true
	if _, err := svc.CreateGame(req); err != nil {
		t.Fatalf("create game: %v", err)
	}
	// 覆盖 low/mid/high 三个真档。
	rebellions := []float64{0.10, 0.45, 0.90}
	legal := map[float64]bool{0.15: true, 0.45: true, 0.80: true}
	for seed := int64(0); seed < 12; seed++ {
		for i, silo := range svc.silos {
			silo.Rebellion = rebellions[i%len(rebellions)]
		}
		engine.SetRNG(rand.New(rand.NewSource(seed)))
		var logs []string
		var stories []model.StoryEvent
		svc.runSilo1StateMachine(&logs, &stories)
		for _, silo := range svc.silos {
			got := svc.world.Silo1.Attention[silo.ID]
			if !legal[got] {
				t.Fatalf("seed %d silo %d：Attention=%v 不是合法档位值 (真档叛乱=%v)",
					seed, silo.ID, got, silo.Rebellion)
			}
		}
	}
}

// TestAttentionBandFlipDeterministic 分档翻转噪声的确定性：同一种子逐位复现，
// 且每堡恰好消耗 1 次 DrawFloat64 (下一抽等于参考流第 N+1 抽)。
func TestAttentionBandFlipDeterministic(t *testing.T) {
	svc := newTwoSiloService(t, filepath.Join(t.TempDir(), "attention-flip.db"))
	req := threeSiloRequest(84)
	req.Silo1BlackBox = true
	if _, err := svc.CreateGame(req); err != nil {
		t.Fatalf("create game: %v", err)
	}
	for _, silo := range svc.silos {
		silo.Rebellion = 0.45 // mid 档：翻转可去 low 或 high
	}
	run := func(seed int64) map[uint]float64 {
		engine.SetRNG(rand.New(rand.NewSource(seed)))
		var logs []string
		var stories []model.StoryEvent
		svc.runSilo1StateMachine(&logs, &stories)
		out := map[uint]float64{}
		for id, v := range svc.world.Silo1.Attention {
			out[id] = v
		}
		return out
	}
	first, second := run(7), run(7)
	for id, v := range first {
		if second[id] != v {
			t.Fatalf("同种子两次运行 Attention 不一致：silo %d %v != %v", id, v, second[id])
		}
	}
	// 消耗计数：N 堡各 1 次 → 下一抽等于参考流第 N+1 抽。
	engine.SetRNG(rand.New(rand.NewSource(9)))
	var logs []string
	var stories []model.StoryEvent
	svc.runSilo1StateMachine(&logs, &stories)
	ref := rand.New(rand.NewSource(9))
	for range svc.silos {
		ref.Float64()
	}
	if got, want := engine.DrawFloat64(), ref.Float64(); got != want {
		t.Fatalf("Attention 替换消耗次数不是每堡 1 次：%v != %v", got, want)
	}
}

// TestAttentionMonthlyOverwrite 抓住「Attention 被逐月覆写」这件事本身，而不是
// 只断言读数非零。同一固定种子、同一注入的旧读数 (0.99：既不是任何堡的叛乱值，
// 也不是合法档位值)，比较「覆写发生」(进入观测相位) 与「覆写不发生」(同一开局、
// 未进入观测相位) 两路：
//   - 不覆写：Attention 保留注入值；
//   - 覆写：每堡被替换为当月观测读数——功能关闭时精确等于叛乱值，开启时落在
//     22-02 §3.7 的合法档位值上。
//
// 三组断言 (对照路保留旧值、覆写后 != 旧值、两路逐堡不同) 共同锁定覆写语义；
// 若有人把赋值改成累加或删掉赋值，测试都会红。
func TestAttentionMonthlyOverwrite(t *testing.T) {
	const seed = int64(95)
	const injected = 0.99
	rebellions := []float64{0.10, 0.45, 0.90}
	legalBands := map[float64]bool{0.15: true, 0.45: true, 0.80: true}

	build := func(t *testing.T, blackBox bool) *GameService {
		t.Helper()
		svc := newTwoSiloService(t, filepath.Join(t.TempDir(), "attention-overwrite.db"))
		req := threeSiloRequest(seed)
		req.Silo1BlackBox = blackBox
		if _, err := svc.CreateGame(req); err != nil {
			t.Fatalf("create game: %v", err)
		}
		for i, silo := range svc.silos {
			silo.Rebellion = rebellions[i%len(rebellions)]
			svc.world.Silo1.Attention[silo.ID] = injected
		}
		return svc
	}

	for _, blackBox := range []bool{false, true} {
		name := "direct_read_off"
		if blackBox {
			name = "banded_observation_on"
		}
		t.Run(name, func(t *testing.T) {
			observed := build(t, blackBox)
			untouched := build(t, blackBox) // 同一开局、同一种子，不进入观测相位

			engine.SetRNG(rand.New(rand.NewSource(seed)))
			var logs []string
			var stories []model.StoryEvent
			observed.runSilo1StateMachine(&logs, &stories)

			for _, silo := range observed.silos {
				before := untouched.world.Silo1.Attention[silo.ID]
				if before != injected {
					t.Fatalf("对照路：silo %d 未进入观测相位，Attention 应保留注入旧值 %v，实际 %v",
						silo.ID, injected, before)
				}
				after := observed.world.Silo1.Attention[silo.ID]
				if after == injected {
					t.Fatalf("silo %d：Attention 仍是注入旧值 %v，未被月度观测覆写", silo.ID, injected)
				}
				if after == before {
					t.Fatalf("silo %d：覆写发生与否两路无差异 (都是 %v)", silo.ID, after)
				}
				if blackBox {
					if !legalBands[after] {
						t.Fatalf("silo %d：黑箱观测读数 %v 不是合法档位值", silo.ID, after)
					}
				} else if after != silo.Rebellion {
					t.Fatalf("silo %d：直读路 Attention=%v 应精确等于叛乱值 %v", silo.ID, after, silo.Rebellion)
				}
			}
		})
	}
}
