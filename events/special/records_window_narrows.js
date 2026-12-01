defineEvent({
  id: "records_window_narrows",
  title: "调阅窗口缩短了",
  description: "你常去的那间档案室换了值班表：开放调阅的时间从每周三天缩到一天，理由是『复核任务增加』。窗口还在，只是更窄了。管理员压低声音说，这一批单子最好这个月递，下个月归谁管他也不知道。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  // 内容厚度补点（123-08 起）：把 125 年才出现的程序摩擦提前露一个口，
  // 让公开问责线在 123 年下半年有可回应的内容。只读日历与叛乱，不写资格。
  trigger: all(
    timestampAtOrAfter(123, 8), // initial calibration, TODO(balance)
    siloMetricLte("rebellion", 0.9) // initial calibration, TODO(balance)
  ),
  effects: [
    professionMetricDeltaAll("panic_value", 0), // 纯叙事补点：不改任何状态
  ],
});
