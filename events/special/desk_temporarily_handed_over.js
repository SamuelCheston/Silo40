defineEvent({
  id: "desk_temporarily_handed_over",
  title: "职务暂时交接",
  description: "你的座位被挪到了里侧，桌上多了别人的签收本。主管说只是暂时的，等手续走完。需要你签字的单子从那天起改由另一个人接。你还能进那间屋，但名字不在当天的排班表上，交接簿的末尾一栏写着『暂代』。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5：T3-1b 职务复查留下的日常余波。只读
  // archive_review_bound (复查确实发生过)，不写任何身份线状态。
  trigger: all(
    timestampAtOrAfter(124, 6) // initial calibration, TODO(balance)
  ),
  script: {
    canTrigger: function(ctx) {
      var cm = ctx.countermeasure || {};
      return !!cm.archive_review_bound;
    },
    apply: function(ctx) {
      return {
        effects: [
          professionMetricDeltaAll("panic_value", 0.01), // initial calibration, TODO(balance)
          siloMetricDelta("dept_tension", 0.01),         // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
