defineEvent({
  id: "records_request_copy",
  title: "赶在窗口关上前递单",
  description: "你把调阅单压在窗口关闭前的最后一个时辰递了进去。管理员收下，盖了收讫章，没有抬头。回执上写着『择期调阅』，没有日期。至少这一份材料，从此在登记册上有了它自己的编号。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  player_action: {
    id: "RECORDS_REQUEST_COPY",
    label: "递上调阅单",
    description: "趁窗口还开，把材料正式送进登记流程：会留下可查的痕迹。",
    scope: "common",
    action_type: "PLAYER_EVENT",
    target_type: "NONE",
    ap_cost: 3, // initial calibration, TODO(balance)
    duration_months: 1,
    unavailable_behavior: "hide",
  },
  trigger: playerActionIs("RECORDS_REQUEST_COPY"),
  effects: [
    siloMetricDelta("history_burden", 0.02), // initial calibration, TODO(balance)
    orgSuspicionDelta(0.01),                 // initial calibration, TODO(balance)
    siloMetricDelta("dept_tension", 0.01),   // initial calibration, TODO(balance)
  ],
});
