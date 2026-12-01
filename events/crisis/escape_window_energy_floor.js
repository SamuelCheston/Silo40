defineEvent({
  id: "escape_window_energy_floor",
  title: "窗口期最低维生",
  description: "撤离窗口打开后，驻地进入最后的选择月：能源不再被允许跌到零，以免一个清点、更新或谈判动作先把《断层》落下，而出发本身还没被评估。",
  type: "RULE",
  fire_mode: "REPEATABLE",
  // 窗口内保底：非发射动作不应自己把最后一点能量推到 0 从而触发
  // fracture_point_of_no_return。这里把窗口期的 Energy 钳在 1，
  // 让「更新/清点/谈判」不会先于发射落下《断层》；发射后的原堡
  // 崩坏仍走既有逃出群体例外，不改结局资格。
  trigger: all(
    eventTriggered("special", "escape_window_open"),
    { type: "silo_resource_lte", metric: "Energy", value: 0 },
  ),
  effects: [
    { type: "silo_resource_delta", metric: "Energy", value: 1 },
  ],
});
