defineEvent({
  id: "accusation_widens",
  title: "名单继续变长",
  description: "起草桌旁空出来的椅子没有人去补。下一次约谈名单上多了两个名字，都是那晚在场的人。没有人替他们说话，于是也没有人替下一个人说话。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 20 分册 §4.7：accusation_reaches_the_table 的回应动作没有完成时的后续代价。
  trigger: all(
    eventTriggered("special", "accusation_reaches_the_table"),
    monthsSinceEventGte("special", "accusation_reaches_the_table", 3) // initial calibration, TODO(balance)
  ),
  script: {
    canTrigger: function(ctx) {
      var done = ctx.states && ctx.states["player_action:accusation_stand_with_drafters"];
      return !(done && done.triggered);
    },
    apply: function(ctx) {
      return {
        effects: [
          siloMetricDelta("cohesion", -0.03),            // initial calibration, TODO(balance)
          orgSuspicionDelta(0.04),                       // initial calibration, TODO(balance)
          professionMetricDeltaAll("panic_value", 0.02), // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
