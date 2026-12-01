defineEvent({
  id: "underground_coordination",
  title: "地下协调网络",
  description: "各部门的激进分子开始在维修夹层里碰头。不再是各怀怨气，而是有人画出了第一张全堡的行动图。",
  type: "SOCIAL",
  fire_mode: "REPEATABLE",
  cooldown_months: 6,
  // Escalation gate: once rebellion itself crosses the threshold (i.e. the
  // accumulated grievance budget is already spent), the movement snowballs
  // toward the REBELLION ending. Whether a game crosses the threshold early
  // enough for the snowball to finish before Y130 is the intended divider.
  // 既有日历推进保持不变；另加一条早赛跑路径：路线已确认且叛乱自己先到
  // 0.62 时，组织可以提前合流（三档同一口径，不是裂隙专属）。真正的开窗
  // 仍在 escape_window_open 的叛乱 0.72；准备度不参与开窗，可存活容量只做
  // 发射动作的 available 门（不达标不发射、窗口继续），两者彻底分开。
  trigger: all(
    siloMetricGte("rebellion", 0.62),
    any(
      timestampAtOrAfter(126, 1),                        // 既有日历路径
      eventTriggered("special", "route_confirmed"),      // 路线就绪后的早赛跑
    ),
  ),
  effects: [
    siloMetricDelta("rebellion", 0.10),
    professionMetricDeltaAll("panic_value", 0.04),
  ],
});
