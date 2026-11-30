defineEvent({
  id: "desk_temporarily_handed_over",
  title: "职务暂时交接",
  description: "你的座位被挪到了里侧，桌上多了别人的签收本。主管说只是暂时的，等手续走完。需要你签字的单子从那天起改由另一个人接。你还能进那间屋，但名字不在当天的排班表上，交接簿的末尾一栏写着『暂代』。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5：T3-1b 职务复查留下的日常余波。只读
  // archive_review_bound (复查确实发生过)，不写任何身份线状态。
  // 点火时机由身份痕迹累计与全员平均恐慌共同决定，不按日历。
  trigger: eventTriggered("special", "archive_review_opened"),
  script: {
    canTrigger: function(ctx) {
      var cm = ctx.countermeasure || {};
      if (!cm.archive_review_bound) {
        return false;
      }
      var tr = ctx.states["special:identity_trace_accumulates"];
      if (!(tr && tr.trigger_count >= 6)) { // initial calibration, TODO(balance)
        return false;
      }
      var profs = ctx.professions || [];
      var sum = 0, n = 0;
      for (var i = 0; i < profs.length; i++) {
        sum += profs[i].panic_value || 0;
        n++;
      }
      return (n > 0 ? sum / n : 0) >= 0.45; // initial calibration, TODO(balance)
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
