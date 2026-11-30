defineEvent({
  id: "requisition_held_at_desk",
  title: "领用单压在桌上",
  description: "机械层的领用窗口换了值守的人。单子被压在一摞文件底下，对方说流程改了，要等复核。你要的东西就在后面的架子上，看得见，拿不走。第二天再去，单子还在原来的位置，只是上面多了一个没见过的签章。",
  type: "TECHNICAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5：T1-3 关系冷却把部门间的日常配合变成复核，
  // 代价落在物资领用的实际可得量上，而不是 AP 数字。
  trigger: all(
    timestampAtOrAfter(125, 3) // initial calibration, TODO(balance)
  ),
  script: {
    canTrigger: function(ctx) {
      var cm = ctx.countermeasure || {};
      var rel = cm.relation_cooldown || {};
      for (var dept in rel) {
        if (rel[dept] > 0) {
          return true;
        }
      }
      return false;
    },
    apply: function(ctx) {
      return {
        effects: [
          siloResourceDelta("Materials", -15), // initial calibration, TODO(balance)
          siloMetricDelta("dept_tension", 0.01), // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
