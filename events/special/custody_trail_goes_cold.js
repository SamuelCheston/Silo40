defineEvent({
  id: "custody_trail_goes_cold",
  title: "材料彻底失去下落",
  description: "那份旁证没有回执，也没有人再去追问。保管册上它从『转出』一栏被划到『待核』，再往后就只剩一个空格。你手里没有任何一张纸能证明它曾经存在过。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  // 20 分册 §4.7：custody_window_closes 的回应动作没有完成时的后续代价。
  trigger: all(
    eventTriggered("special", "custody_window_closes"),
    monthsSinceEventGte("special", "custody_window_closes", 3) // initial calibration, TODO(balance)
  ),
  script: {
    canTrigger: function(ctx) {
      var done = ctx.states && ctx.states["player_action:custody_request_receipt"];
      return !(done && done.triggered);
    },
    apply: function(ctx) {
      return {
        effects: [
          siloMetricDelta("history_burden", 0.03), // initial calibration, TODO(balance)
          orgSuspicionDelta(0.03),                 // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
