defineEvent({
  id: "fact_cited_absent",
  title: "不在场的引用",
  description: "你不在场的时候，那件事被人引用了。配给站的争执里，有人脱口而出『登记册上写的是另一回事』；楼梯间的闲聊里，一个你没说过话的人把它当作理所当然的依据。没有人朝你看，没有人等你确认——它已经不需要你在场就能成立。这是你播下去的东西第一次自己走路。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // R-1 公开引用里程碑的余波（23-information-nodes §4：NPC 引用事实不要求
  // 玩家在场）。public_fact_cross_dept（≥3 条公开证据）之后 3 个月，事实进入
  // 公共记忆。后果为历史包袱沉淀 + 恐慌微降（共识带来的安定），非资格助力。
  trigger: all(
    eventTriggered("special", "public_fact_cross_dept"),
    monthsSinceEventGte("special", "public_fact_cross_dept", 3), // initial calibration, TODO(balance)
    timestampAtOrAfter(125, 1) // initial calibration, TODO(balance)
  ),
  effects: [
    siloMetricDelta("history_burden", 0.02),          // initial calibration, TODO(balance)
    professionMetricDeltaAll("panic_value", -0.01),   // initial calibration, TODO(balance)
  ],
});
