defineEvent({
  id: "share_meets_closed_door",
  title: "递不进去",
  description: "你按老地方把材料递过去。接东西的人换了，是个生面孔。他先看了一眼走廊尽头，又把材料推回来一半：『这个我不能收，你找登记过的人。』你身后有人经过，脚步慢了半拍。材料还在你手里，边角被压出了新的折痕。",
  type: "SOCIAL",
  fire_mode: "REPEATABLE",
  cooldown_months: 6, // initial calibration, TODO(balance)
  // 20 分册 §4.5：T3-2 联系人监视窗口内，分享按老路径走会撞上换人。
  // 挂在分享动作上 (action_type SHARE_INFO)，只读 contact_watch；
  // 不改变分享本身的吸收结算 (那仍由 mechanics 层决定)，只把代价显性化。
  trigger: all(
    playerActionIs("SHARE_INFO")
  ),
  script: {
    canTrigger: function(ctx) {
      var cm = ctx.countermeasure || {};
      var watch = cm.contact_watch || {};
      for (var dept in watch) {
        if (watch[dept] > 0) {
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
        ],
      };
    },
  },
});
