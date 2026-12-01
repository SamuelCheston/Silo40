defineEvent({
  id: "supply_dispute_audit",
  title: "要求公开对账",
  description: "你把两本账并排摆在配给站的柜台上，请机械侧和补给侧当着排队的人把每一笔出库对完。对不完的部分不追究，但要记下来。队伍安静了一会儿，然后有人开始报数——从那天起，缺的半箱不再是没人敢提的事。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  player_action: {
    id: "SUPPLY_DISPUTE_AUDIT",
    label: "要求公开对账",
    description: "把两边账目当众对完：代价是把部门摩擦摆到台面上。",
    scope: "common",
    action_type: "PLAYER_EVENT",
    target_type: "NONE",
    ap_cost: 3, // initial calibration, TODO(balance)
    duration_months: 0,
    unavailable_behavior: "hide",
  },
  trigger: playerActionIs("SUPPLY_DISPUTE_AUDIT"),
  effects: [
    siloMetricDelta("dept_tension", 0.03),          // initial calibration, TODO(balance)
    siloMetricDelta("history_burden", 0.01),        // initial calibration, TODO(balance)
    orgSuspicionDelta(0.01),                        // initial calibration, TODO(balance)
  ],
});
