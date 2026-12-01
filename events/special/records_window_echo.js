defineEvent({
  id: "records_window_echo",
  title: "回执没有日期",
  description: "调阅窗口那边回了一张收讫条：编号、经办人、收下的日期都有，唯独『择期调阅』后面空着。书记官说，空着就是还没排到，排到了会通知。你把回执折好收起来——至少从这一刻起，这份材料在流程里有一个自己的位置。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  trigger: all(
    eventTriggered("special", "records_window_narrows"),
    timestampAtOrAfter(123, 11) // initial calibration, TODO(balance)
  ),
  effects: [
    professionMetricDeltaAll("panic_value", 0), // 纯叙事补点：不改任何状态
  ],
});
