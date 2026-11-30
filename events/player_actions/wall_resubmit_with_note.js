defineEvent({
  id: "wall_resubmit_with_note",
  title: "附说明重递",
  description: "你把退回来的材料重新整理，在封面加了一页说明：哪一页、因何暂缓、由谁复核。窗口收下了，并在回执上第一次写了日期。门还没有开，但门缝里透出一点流程的声音。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5 第二批：wall_gets_a_second_review 之后的回应选项。按对方
  // 的规程补齐信息，换回一点流程进展，也留下一次主动上门的记录。
  player_action: {
    id: "WALL_RESUBMIT_WITH_NOTE",
    label: "附说明重递",
    description: "在退件封面补一页复核说明，按对方规程重新递交。",
    scope: "common",
    action_type: "PLAYER_EVENT",
    target_type: "NONE",
    ap_cost: 1, // initial calibration, TODO(balance)
    duration_months: 0,
    unavailable_behavior: "hide",
  },
  trigger: all(
    playerActionIs("WALL_RESUBMIT_WITH_NOTE"),
    eventTriggered("special", "wall_gets_a_second_review")
  ),
  script: {
    apply: function(ctx) {
      return {
        effects: [
          siloMetricDelta("dept_tension", -0.01), // initial calibration, TODO(balance)
          orgSuspicionDelta(0.01),                // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
