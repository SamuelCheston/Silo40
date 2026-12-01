defineEvent({
  id: "hearing_closed_held",
  title: "听证那天，门是关着的",
  description: "听证按闭门排期开了。门关着，走廊里只剩下值班的人。会议记录后来归档，编号很整齐，能看的人不多。事情算是走完了程序，只是外面的人再提起那天，只能凭猜测。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  trigger: all(
    eventTriggered("player_actions", "hearing_closed_schedule"),
    timestampAtOrAfter(126, 6) // initial calibration, TODO(balance)
  ),
  effects: [
    professionMetricDeltaAll("panic_value", -0.005), // initial calibration, TODO(balance)
    siloMetricDelta("history_burden", 0.015),        // initial calibration, TODO(balance)
  ],
});
