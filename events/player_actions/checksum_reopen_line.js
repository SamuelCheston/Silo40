defineEvent({
  id: "checksum_reopen_line",
  title: "重开例行校验",
  description: "你绕开停摆的终端，用旧口令在备用线路上重开了一次校验。应答回来了，时间戳仍然对不上。你把这次应答记进自己的本子，没有交给任何人。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5 第二批：checksum_goes_silent 之后的回应选项。自己恢复
  // 校验能压一点部门摩擦，但绕线操作本身会留下被注意的痕迹。
  player_action: {
    id: "CHECKSUM_REOPEN_LINE",
    label: "重开例行校验",
    description: "用旧口令在备用线路上恢复一次例行校验，自己留底。",
    scope: "common",
    action_type: "PLAYER_EVENT",
    target_type: "NONE",
    ap_cost: 2, // initial calibration, TODO(balance)
    duration_months: 0,
    unavailable_behavior: "hide",
  },
  trigger: all(
    playerActionIs("CHECKSUM_REOPEN_LINE"),
    eventTriggered("special", "checksum_goes_silent")
  ),
  script: {
    apply: function(ctx) {
      return {
        effects: [
          siloMetricDelta("dept_tension", -0.01), // initial calibration, TODO(balance)
          orgSuspicionDelta(0.02),                // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
