defineEvent({
  id: "wall_gets_a_second_review",
  title: "墙又退回一页",
  description: "同一份材料第二次被退回来。这次退件单上没有署名，只多了一行：『近期部门间往来复核，暂缓归档。』你去问复核到哪一步，窗口的人说在走流程；你问流程要多久，对方把笔放下，说这个他答不了。纸做的墙没有加高，只是门从里面闩上了。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5 第二批：procedural_wall 之后，T1-3 关系冷却把程序阻力
  // 延长成第二次退件。只读关系冷却账本，只产生处境成本。
  trigger: all(
    eventTriggered("special", "procedural_wall"),
    monthsSinceEventGte("special", "procedural_wall", 1) // initial calibration, TODO(balance)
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
          siloMetricDelta("dept_tension", 0.02),          // initial calibration, TODO(balance)
          professionMetricDeltaAll("panic_value", 0.01),  // initial calibration, TODO(balance)
          orgSuspicionDelta(0.02),                        // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
