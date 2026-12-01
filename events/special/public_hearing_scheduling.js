defineEvent({
  id: "public_hearing_scheduling",
  title: "听证要排期了",
  description: "那份材料终于被排进了日程：下个季度，司法侧要开一次听证，讨论调度事故里谁该到场、哪些记录可以当庭读出来。书记官问你，是公开排期、让所有人都能旁听，还是闭门排期、只留必要的人。走廊里已经有人在打听日期了。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 内容厚度补点（125-09 起）：把公开问责线在 125 年下半年的长空档接上，
  // 给玩家一次真正的公开/闭门分歧；后续两条不同的听证结果事件各自承接。
  trigger: all(
    timestampAtOrAfter(125, 9), // initial calibration, TODO(balance)
    siloMetricLte("rebellion", 0.9) // initial calibration, TODO(balance)
  ),
  effects: [
    professionMetricDeltaAll("panic_value", 0), // 纯叙事补点：不改任何状态
  ],
});
