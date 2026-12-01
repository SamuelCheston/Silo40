defineEvent({
  id: "hearing_open_schedule",
  title: "公开排期",
  description: "你在排期表上签了『公开』。日期贴出去的那天，配给站门口围了一圈人，有人抄下时间，有人只是站着看。司法侧没有反对，但把旁听席的围栏加高了一截。从这一刻起，听证不再只是两个部门之间的事。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  player_action: {
    id: "HEARING_OPEN_SCHEDULE",
    label: "公开排期",
    description: "让所有人旁听：程序更透明，但部门的紧张会摆到明面上。",
    scope: "common",
    action_type: "PLAYER_EVENT",
    target_type: "NONE",
    ap_cost: 4, // initial calibration, TODO(balance)
    duration_months: 1,
    unavailable_behavior: "hide",
  },
  trigger: playerActionIs("HEARING_OPEN_SCHEDULE"),
  effects: [
    siloMetricDelta("dept_tension", 0.03), // initial calibration, TODO(balance)
    orgSuspicionDelta(0.02),               // initial calibration, TODO(balance)
    siloMetricDelta("history_burden", 0.01), // initial calibration, TODO(balance)
  ],
});
