package service

// 锚点移除回归（SPEC L4 判据 7）：默认跑，不门控、不 t.Skip。
//
// Y130 锚点（silo1_destroyed_signal 的 timestampAtOrAfter(130,1) + 18 号链
// N9 的 DueYear:130/DueMonth:1）已按所有者裁决移除。行为锁：无操作局推进
// 到旧锚点月之后，不得再出现"1 号被日历置为覆灭 + 当 tick 结算"的旧路径。
//
// 31 号卷 §11.2 实测（newAcceptanceGame，种子 2300–2304，只 PassTime）：
// 结算月 468/323/229/208/257，全部 FRACTURE，Silo1Destroyed=false。本测试
// 取其中种子 2304（最晚仍远早于 208 月），只推进到 130-02（97 次月 tick），
// 断言：
//   1. 玩家堡 Silo1Destroyed 始终为 false（没有被日历信号镜像）；
//   2. world.Silo1.Alive 始终为 true；
//   3. 世界旗标 WorldFlagSilo1Destroyed 始终为 false；
//   4. 旧锚点月 130-01 及其后一个月内不得结算。
//
// 若未来 idle 局因其他真实机制在 97 月前自然结算，本测试会红并要求重新
// 裁决——这是有意的回归锁，不许放宽为"允许某结局"。

import (
	"fmt"
	"testing"

	"silo40/internal/model"
)

func TestIdleNoCalendarSettlementAtOldAnchor(t *testing.T) {
	const seed = int64(2304)
	svc := newAcceptanceGame(t, seed)
	startYear, startMonth := svc.silo.CurrentYear, svc.silo.CurrentMonth

	for tick := 1; tick <= 97; tick++ {
		if _, err := svc.PassTime(1); err != nil {
			t.Fatalf("idle pass time tick %d: %v", tick, err)
		}
		cal := func() string {
			return fmtCal(svc)
		}
		if svc.silo.Silo1Destroyed {
			t.Fatalf("idle tick %d at %s: Silo1Destroyed was set without a player action; the removed 130/1 anchor must not mirror it", tick, cal())
		}
		if !svc.world.Silo1.Alive {
			t.Fatalf("idle tick %d at %s: world Silo 1 was destroyed by a calendar signal; the 130/1 anchor is removed", tick, cal())
		}
		if svc.world.Flags[model.WorldFlagSilo1Destroyed] {
			t.Fatalf("idle tick %d at %s: WorldFlagSilo1Destroyed was set; no calendar destruction may write it", tick, cal())
		}
		if svc.gameOver() {
			t.Fatalf("idle game settled at tick %d (%s) ending=%q; the removed Y130 anchor must not settle an idle game at month 97",
				tick, cal(), svc.silo.VictoryStatus.Type)
		}
	}
	t.Logf("idle no-anchor regression: %d-%02d -> %d-%02d, no settlement, Silo1Destroyed=false, world Silo1 alive",
		startYear, startMonth, svc.silo.CurrentYear, svc.silo.CurrentMonth)
}

func fmtCal(svc *GameService) string {
	return fmt.Sprintf("%d-%02d", svc.silo.CurrentYear, svc.silo.CurrentMonth)
}
