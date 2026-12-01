defineEvent({
  id: "share_echo_settles",
  title: "说法换了个人讲",
  description: "你分享过的那件事，在别的楼层被换了个人、换了个说法讲出来。听的人未必知道源头，但走廊里的空气紧了一点。",
  type: "SOCIAL",
  fire_mode: "REPEATABLE",
  // Scheduled-only event: fired via schedule_event from share_echo_rule.
  // canTrigger 恒 false，避免月度系统通道提前点火；延迟队列派发不评估 trigger。
  script: {
    canTrigger: function(ctx) {
      return false;
    },
  },
  effects: [
    // initial calibration, TODO(balance)
    siloMetricDelta("dept_tension", 0.005),
    professionMetricDeltaAll("panic_value", 0.002),
  ],
});
