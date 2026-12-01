defineEvent({
  id: "hearing_open_held",
  title: "听证那天，旁听席坐满了",
  description: "听证按公开排期开了。旁听席坐满了人，过道里还站着几个。书记官读到第三页时，后排有人举手要求把一段记录重读一遍；司法侧犹豫了一下，还是读了。散场后没有人被带走，但每个人都记住了那天读到哪一页。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  trigger: all(
    eventTriggered("player_actions", "hearing_open_schedule"),
    timestampAtOrAfter(126, 6) // initial calibration, TODO(balance)
  ),
  effects: [
    siloMetricDelta("dept_tension", 0.01), // initial calibration, TODO(balance)
    siloMetricDelta("history_burden", 0.01), // initial calibration, TODO(balance)
  ],
});
