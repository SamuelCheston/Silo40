defineEvent({
  id: "review_accept_extra_step",
  title: "把复核手续走完",
  description: "你没有绕开那个多出来的文件格。每一张待复核的单子都按顺序送进去，按日期取回来，把回执订在一起。手续还在，但它不再是一道暗门，只是多走的一步。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5 第二批：review_lingers 之后的回应选项。正面走完多出来的
  // 一道手续，能把摩擦与历史负担各压一点。
  player_action: {
    id: "REVIEW_ACCEPT_EXTRA_STEP",
    label: "补办复核手续",
    description: "按顺序把待复核的单子送进去、取回来，把回执订好。",
    scope: "common",
    action_type: "PLAYER_EVENT",
    target_type: "NONE",
    ap_cost: 1, // initial calibration, TODO(balance)
    duration_months: 0,
    unavailable_behavior: "hide",
  },
  trigger: all(
    playerActionIs("REVIEW_ACCEPT_EXTRA_STEP"),
    eventTriggered("special", "review_lingers")
  ),
  script: {
    apply: function(ctx) {
      return {
        effects: [
          siloMetricDelta("dept_tension", -0.01), // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
