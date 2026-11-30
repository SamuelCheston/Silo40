defineEvent({
  id: "checksum_silence_holds",
  title: "沉默被当成正常",
  description: "例行校验再没有来过。第三个月，值班表上那一格被划掉，备注写着『线路调整』。没有人问调整到哪去，也没有人记得上一次应答是什么时候。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  // 20 分册 §4.7：checksum_goes_silent 的回应动作没有完成时的后续代价。
  trigger: all(
    eventTriggered("special", "checksum_goes_silent"),
    monthsSinceEventGte("special", "checksum_goes_silent", 3) // initial calibration, TODO(balance)
  ),
  script: {
    canTrigger: function(ctx) {
      var done = ctx.states && ctx.states["player_action:checksum_reopen_line"];
      return !(done && done.triggered);
    },
    apply: function(ctx) {
      return {
        effects: [
          professionMetricDeltaAll("panic_value", 0.025), // initial calibration, TODO(balance)
          siloMetricDelta("dept_tension", 0.02),           // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
