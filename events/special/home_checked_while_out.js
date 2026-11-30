defineEvent({
  id: "home_checked_while_out",
  title: "你不在的时候",
  description: "你回到住处时，门是虚掩的。东西没有少，抽屉却被按原来的角度摆回去了，只是把手上的灰被擦掉了一小块。邻居在楼梯口看见你，点了点头就转身进门，没有像往常那样多问一句。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5：T3-1b 地点复核留下的日常余波。只读
  // identity_query_bound (复核确实发生过)，不写任何身份线状态。
  // 点火时机由身份痕迹累计与全员平均恐慌共同决定，不按日历。
  trigger: eventTriggered("special", "identity_trace_accumulates"),
  script: {
    canTrigger: function(ctx) {
      var cm = ctx.countermeasure || {};
      if (!cm.identity_query_bound) {
        return false;
      }
      var tr = ctx.states["special:identity_trace_accumulates"];
      if (!(tr && tr.trigger_count >= 8)) { // initial calibration, TODO(balance)
        return false;
      }
      var profs = ctx.professions || [];
      var sum = 0, n = 0;
      for (var i = 0; i < profs.length; i++) {
        sum += profs[i].panic_value || 0;
        n++;
      }
      return (n > 0 ? sum / n : 0) >= 0.50; // initial calibration, TODO(balance)
    },
    apply: function(ctx) {
      return {
        effects: [
          professionMetricDeltaAll("panic_value", 0.015), // initial calibration, TODO(balance)
          siloMetricDelta("history_burden", 0.01),        // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
