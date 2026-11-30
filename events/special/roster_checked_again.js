defineEvent({
  id: "roster_checked_again",
  title: "名册又被核了一遍",
  description: "夜里换班前，主管拿着一份新打印的名册逐层点名。念到几个不在岗的名字时，他停下来问了句『人呢』。没人回答。第二天，那几行被重新排了班，原本连着的两个班次之间空出了一格。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5：T1-3 冷却期里，IT/Judicial 的往来被反复核对，
  // 日常排班成为审查的副产品。
  trigger: all(
    timestampAtOrAfter(125, 8) // initial calibration, TODO(balance)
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
          professionMetricDeltaAll("panic_value", 0.015), // initial calibration, TODO(balance)
          siloMetricDelta("dept_tension", 0.01),           // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
