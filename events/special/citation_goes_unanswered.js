defineEvent({
  id: "citation_goes_unanswered",
  title: "出处彻底烂掉",
  description: "没有人去追那句引用的出处。等到再有人想翻登记册时，那一页已经被转抄覆盖，最早的字迹淡得认不出来。此后每个人都引用它，也每个人都可以不认它。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 20 分册 §4.7：citation_goes_unattributed 的玩家回应动作三个月内没有
  // 完成时的后续代价。只读既有内容完成键，不新增字段、不抽 RNG。
  trigger: all(
    eventTriggered("special", "citation_goes_unattributed"),
    monthsSinceEventGte("special", "citation_goes_unattributed", 3) // initial calibration, TODO(balance)
  ),
  script: {
    canTrigger: function(ctx) {
      var done = ctx.states && ctx.states["player_action:citation_trace_source"];
      return !(done && done.triggered);
    },
    apply: function(ctx) {
      return {
        effects: [
          siloMetricDelta("history_burden", 0.02),       // initial calibration, TODO(balance)
          professionMetricDeltaAll("panic_value", 0.02), // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
