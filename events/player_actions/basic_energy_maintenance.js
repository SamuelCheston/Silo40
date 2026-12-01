// 基础维护（通用能源回路）
//
// 问题：能源产出由 Mechanical 部门按 4.5 人份/人结算，而农业转化会按自身
// 满产能持续消耗能源；单次机械大修 +500 低于当月结构性缺口（约 645），
// 且大修耗时 1 个月。结果是非 Mechanical 职业没有可用的能源回路，Mechanical
// 玩家也只能在“维生”和“推进”之间二选一（实测：即便每月大修，能源仍长期为 0）。
//
// 这里补的是一条不占整月、任意职业可用的基础维护动作：每 1 个月可执行一次，
// 消耗 20 AP，补充 800 能源。它不改变能源产消公式，只给玩家一个可负担的
// 维护杠杆——按实测缺口，每月执行一次刚好维持正平衡，漏做则会重新滑向 0。
// 数值均为初始校准，统一标记 TODO(balance)。

defineEvent({
  id: "basic_energy_maintenance",
  title: "基础维护",
  description: "把维护班次排进日常表：不占整月，只消耗行动点，补上一段能源。它不是大修，不能把地堡修好，但足以让灯不灭。",
  type: "SOCIAL",
  fire_mode: "REPEATABLE",
  cooldown_months: 1, // TODO(balance)
  player_action: {
    id: "BASIC_ENERGY_MAINTENANCE",
    label: "组织基础维护",
    description: "调动机组做一轮例行维护，补充 800 能源。不占用整月。",
    scope: "common",
    action_type: "PLAYER_EVENT",
    target_type: "NONE",
    ap_cost: 20, // TODO(balance)
    duration_months: 0,
    unavailable_behavior: "hide",
  },
  trigger: playerActionIs("BASIC_ENERGY_MAINTENANCE"),
  effects: [
    siloResourceDelta("Energy", 800), // TODO(balance)
  ],
});
