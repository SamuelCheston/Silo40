defineEvent({
  id: "supply_ledger_dispute",
  title: "配给账对不上",
  description: "配给站的账目和机械侧的出库单在同一个月份对不上：一边记着三箱封存件，一边只有两箱半。没人说得出那半箱去了哪里，也没人愿意先在自己那一页上签字。走廊里开始有人小声议论——不是反对谁，只是想弄清楚以后还会不会少。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 内容厚度补点（122-08 起）：中段低叛乱窗口的一次部门摩擦。只产生处境
  // 成本，不写资格、不写公共证据、不抽 RNG；玩家可要求公开对账或先压下去。
  trigger: all(
    timestampAtOrAfter(122, 8), // initial calibration, TODO(balance)
    siloMetricLte("rebellion", 0.9) // initial calibration, TODO(balance)
  ),
  effects: [
    professionMetricDeltaAll("panic_value", 0), // 纯叙事补点：不改任何状态
  ],
});
