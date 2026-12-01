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
    // 回声只结算部门层观感，不写全局恐慌/叛乱：分享回声是感知事件，
    // 单次开场分享不应改变一号地堡的 order_pressure（0.6*rebellion +
    // 0.4*panic），否则会把与分享无关的结局路线推早一整年。
    siloMetricDelta("dept_tension", 0.005),
  ],
});
