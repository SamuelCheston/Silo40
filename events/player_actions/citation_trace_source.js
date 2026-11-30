defineEvent({
  id: "citation_trace_source",
  title: "翻到那一页",
  description: "你调出最早的登记册，一页页往前翻，把被反复引用的话追回到第一份转抄。出处找到了，比传言干瘪得多；两个部门抄录时的不同习惯，也一起摆到了同一张桌上。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5 第二批：citation_goes_unattributed 之后，玩家可见的回应
  // 选项。只在后续链点火后出现；用一次即隐藏。读既有账本，不加状态、不抽
  // RNG；代价是追溯本身又把两个部门的抄录差异翻上桌面。
  player_action: {
    id: "CITATION_TRACE_SOURCE",
    label: "追查引用出处",
    description: "回档案里追溯到第一份转抄，把出处重新钉回这句话上。",
    scope: "common",
    action_type: "PLAYER_EVENT",
    target_type: "NONE",
    ap_cost: 2, // initial calibration, TODO(balance)
    duration_months: 0,
    unavailable_behavior: "hide",
  },
  trigger: all(
    playerActionIs("CITATION_TRACE_SOURCE"),
    eventTriggered("special", "citation_goes_unattributed")
  ),
  script: {
    apply: function(ctx) {
      return {
        effects: [
          siloMetricDelta("history_burden", -0.01), // initial calibration, TODO(balance)
          siloMetricDelta("dept_tension", 0.01),    // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
