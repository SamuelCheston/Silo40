defineEvent({
  id: "supply_ledger_echo",
  title: "旧账被翻出来了",
  description: "配给站那件事过去一个月了，但有人开始在下班后自己核对旧账。不是正式调查，也没人组织，只是几个值夜班的人把各自记得的数目写在纸上对一对。第二天，那几张纸不见了；第三天，又出现了新的。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  trigger: all(
    eventTriggered("special", "supply_ledger_dispute"),
    timestampAtOrAfter(122, 9) // initial calibration, TODO(balance)
  ),
  effects: [
    professionMetricDeltaAll("panic_value", 0), // 纯叙事补点：不改任何状态
  ],
});
