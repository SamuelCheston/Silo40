defineEvent({
  id: "crosscheck_goes_void",
  title: "核对就此作废",
  description: "你没有再申请那一卷副本。被调走的那一卷没有回来，留在桌上的一卷也被人收进了柜子。两个并排的编号从此只剩下一个，核对这件事没有人再提。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  // 20 分册 §4.7：crosscheck_under_inquiry 的回应动作没有完成时的后续代价。
  trigger: all(
    eventTriggered("special", "crosscheck_under_inquiry"),
    monthsSinceEventGte("special", "crosscheck_under_inquiry", 3) // initial calibration, TODO(balance)
  ),
  script: {
    canTrigger: function(ctx) {
      var done = ctx.states && ctx.states["player_action:crosscheck_request_copy"];
      return !(done && done.triggered);
    },
    apply: function(ctx) {
      return {
        effects: [
          siloMetricDelta("history_burden", 0.02), // initial calibration, TODO(balance)
          siloMetricDelta("dept_tension", 0.02),   // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
