defineEvent({
  id: "accusation_stand_with_drafters",
  title: "留在起草桌旁",
  description: "下一次起草会，你没有挪开椅子，而是替被收走草稿的人把页码重新排好。没有人道谢；散会时，有两个人把挪走的椅子搬回来了一把。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5 第二批：accusation_reaches_the_table 之后的回应选项。
  // 公开站在起草人一侧能弥合一点凝聚力，但会让自己也进入名单。
  player_action: {
    id: "ACCUSATION_STAND_WITH_DRAFTERS",
    label: "为起草人作证",
    description: "在起草会上替被收走草稿的人说话，把页码重新排回去。",
    scope: "common",
    action_type: "PLAYER_EVENT",
    target_type: "NONE",
    ap_cost: 2, // initial calibration, TODO(balance)
    duration_months: 0,
    unavailable_behavior: "hide",
  },
  trigger: all(
    playerActionIs("ACCUSATION_STAND_WITH_DRAFTERS"),
    eventTriggered("special", "accusation_reaches_the_table")
  ),
  script: {
    apply: function(ctx) {
      return {
        effects: [
          siloMetricDelta("cohesion", 0.02), // initial calibration, TODO(balance)
          orgSuspicionDelta(0.03),           // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
