defineEvent({
  id: "distortion_sets_in",
  title: "走样的版本成了唯一版本",
  description: "原件的复本没有回来。几个月后，两个部门各自引用的说法已经完全一致——一致地错着。再有人提起最初那句话，所有人都点头，没有人记得它原本不是这个意思。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 20 分册 §4.7：distortion_goes_unchecked 的回应动作没有完成时的后续代价。
  trigger: all(
    eventTriggered("special", "distortion_goes_unchecked"),
    monthsSinceEventGte("special", "distortion_goes_unchecked", 3) // initial calibration, TODO(balance)
  ),
  script: {
    canTrigger: function(ctx) {
      var done = ctx.states && ctx.states["player_action:distortion_restore_original"];
      return !(done && done.triggered);
    },
    apply: function(ctx) {
      return {
        effects: [
          siloMetricDelta("dept_tension", 0.03),         // initial calibration, TODO(balance)
          professionMetricDeltaAll("panic_value", 0.02), // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
