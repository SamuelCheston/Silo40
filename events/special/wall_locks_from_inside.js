defineEvent({
  id: "wall_locks_from_inside",
  title: "门从里面闩死了",
  description: "你没有再去敲那扇窗。退件单上的『暂缓归档』变成了『暂停受理』，连窗口的人也不再解释流程。纸做的墙没有再加高，但绕过去的路也被人收走了。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 20 分册 §4.7：wall_gets_a_second_review 的回应动作没有完成时的后续代价。
  trigger: all(
    eventTriggered("special", "wall_gets_a_second_review"),
    monthsSinceEventGte("special", "wall_gets_a_second_review", 3) // initial calibration, TODO(balance)
  ),
  script: {
    canTrigger: function(ctx) {
      var done = ctx.states && ctx.states["player_action:wall_resubmit_with_note"];
      return !(done && done.triggered);
    },
    apply: function(ctx) {
      return {
        effects: [
          siloMetricDelta("dept_tension", 0.03), // initial calibration, TODO(balance)
          orgSuspicionDelta(0.03),               // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
