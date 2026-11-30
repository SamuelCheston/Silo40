defineEvent({
  id: "review_becomes_standard",
  title: "多出来的手续成了常例",
  description: "那个待复核的文件格你没有去动。几个月后，别的桌上也摆了一个同样的格子；再后来，排班表上多出一栏『复核交接』。没有人再提那次检查，因为检查已经变成了日常。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  // 20 分册 §4.7：review_lingers 的回应动作没有完成时的后续代价。
  trigger: all(
    eventTriggered("special", "review_lingers"),
    monthsSinceEventGte("special", "review_lingers", 3) // initial calibration, TODO(balance)
  ),
  script: {
    canTrigger: function(ctx) {
      var done = ctx.states && ctx.states["player_action:review_accept_extra_step"];
      return !(done && done.triggered);
    },
    apply: function(ctx) {
      return {
        effects: [
          siloMetricDelta("dept_tension", 0.02),   // initial calibration, TODO(balance)
          siloMetricDelta("history_burden", 0.02), // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
