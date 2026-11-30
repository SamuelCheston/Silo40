defineEvent({
  id: "distortion_restore_original",
  title: "重贴原件",
  description: "你把原件重新贴回走廊的公示板，旁边只留一行：以这一版为准。有人停下来看，有人装作没看见。至少下一次有人要引述时，绕不开这张纸。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5 第二批：distortion_goes_unchecked 之后的回应选项。纠偏
  // 降低部门摩擦，但重翻原件本身又给历史账添了一笔。
  player_action: {
    id: "DISTORTION_RESTORE_ORIGINAL",
    label: "重贴原件",
    description: "把原件重新贴回公共位置，标明以这一版为准。",
    scope: "common",
    action_type: "PLAYER_EVENT",
    target_type: "NONE",
    ap_cost: 1, // initial calibration, TODO(balance)
    duration_months: 0,
    unavailable_behavior: "hide",
  },
  trigger: all(
    playerActionIs("DISTORTION_RESTORE_ORIGINAL"),
    eventTriggered("special", "distortion_goes_unchecked")
  ),
  script: {
    apply: function(ctx) {
      return {
        effects: [
          siloMetricDelta("dept_tension", -0.02),    // initial calibration, TODO(balance)
          siloMetricDelta("history_burden", 0.01),  // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
