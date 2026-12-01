defineEvent({
  id: "hearing_closed_schedule",
  title: "闭门排期",
  description: "你在排期表上签了『闭门』。日期没有贴出去，只发到了几个必要的人手里。司法侧松了口气，书记官把旁听席的椅子搬走了。材料还是那些材料，只是从今往后，能听见它的人少了一圈。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  player_action: {
    id: "HEARING_CLOSED_SCHEDULE",
    label: "闭门排期",
    description: "只留必要的人到场：摩擦更小，但材料重新沉回流程里。",
    scope: "common",
    action_type: "PLAYER_EVENT",
    target_type: "NONE",
    ap_cost: 2, // initial calibration, TODO(balance)
    duration_months: 1,
    unavailable_behavior: "hide",
  },
  trigger: playerActionIs("HEARING_CLOSED_SCHEDULE"),
  effects: [
    professionMetricDeltaAll("panic_value", -0.01), // initial calibration, TODO(balance)
    siloMetricDelta("history_burden", 0.02),        // initial calibration, TODO(balance)
  ],
});
