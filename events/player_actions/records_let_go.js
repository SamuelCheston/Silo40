defineEvent({
  id: "records_let_go",
  title: "这次算了",
  description: "你把写好的调阅单折起来放回口袋。窗口前排着别人，管理员叫下一个号。走廊尽头的档案室还是那扇门，只是你知道，有些材料一旦错过这个月，就再也不在那个架上了。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  player_action: {
    id: "RECORDS_LET_GO",
    label: "这次算了",
    description: "不追这一次调阅：省下摩擦，但材料继续沉在流程里。",
    scope: "common",
    action_type: "PLAYER_EVENT",
    target_type: "NONE",
    ap_cost: 1, // initial calibration, TODO(balance)
    duration_months: 0,
    unavailable_behavior: "hide",
  },
  trigger: playerActionIs("RECORDS_LET_GO"),
  effects: [
    siloMetricDelta("history_burden", 0.015),       // initial calibration, TODO(balance)
    professionMetricDeltaAll("panic_value", -0.01), // initial calibration, TODO(balance)
  ],
});
