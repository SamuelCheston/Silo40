defineEvent({
  id: "supply_dispute_bury",
  title: "先压下去",
  description: "你让两边各退一步：账先按现有口径封存，缺的部分记为『运输损耗』，不再往上追。排队的人散了，走廊里的议论也淡了。但那半箱没有回来，账页上多了一行谁都不打算再解释的字。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  player_action: {
    id: "SUPPLY_DISPUTE_BURY",
    label: "先压下去",
    description: "把账目按现有口径封存：摩擦暂时消失，但历史包袱留下。",
    scope: "common",
    action_type: "PLAYER_EVENT",
    target_type: "NONE",
    ap_cost: 2, // initial calibration, TODO(balance)
    duration_months: 0,
    unavailable_behavior: "hide",
  },
  trigger: playerActionIs("SUPPLY_DISPUTE_BURY"),
  effects: [
    siloMetricDelta("dept_tension", -0.01),         // initial calibration, TODO(balance)
    siloMetricDelta("history_burden", 0.02),        // initial calibration, TODO(balance)
    professionMetricDeltaAll("panic_value", -0.01), // initial calibration, TODO(balance)
  ],
});
