defineEvent({
  id: "shift_ledger_discrepancy",
  title: "班次账对不上",
  description: "配电房的班次记录被调出来重对。有两处签名的时间重叠，有一段夜班没人认领。这不是第一次，但这次有人把复写件收走了。第二天，走廊里多了一张贴出来的临时排班表，几个名字被圈在一起，旁边写着『待核』。",
  type: "TECHNICAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5：T1-3 冷却期里，往来记录被翻出来逐条对，
  // 代价是实际能源调度的损耗与历史包袱的沉淀。
  trigger: all(
    timestampAtOrAfter(126, 2), // initial calibration, TODO(balance)
    eventTriggered("player_action", "action_share_info")
  ),
  script: {
    canTrigger: function(ctx) {
      var cm = ctx.countermeasure || {};
      var rel = cm.relation_cooldown || {};
      return (rel["IT"] || 0) > 0 || (rel["Judicial"] || 0) > 0;
    },
    apply: function(ctx) {
      return {
        effects: [
          siloResourceDelta("Energy", -12),       // initial calibration, TODO(balance)
          siloMetricDelta("history_burden", 0.015), // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
