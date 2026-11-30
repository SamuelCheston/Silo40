defineEvent({
  id: "volunteers_stop_asking",
  title: "想走的人不再来问",
  description: "前些天还会在交班后留下来问两句的人，这几天不问了。有人把已经收拾好的包裹又打开，把不必要的东西放了回去。楼梯间里关于『外面』的话题还在，只是说到一半就有人换话题，像是在等一个更确定的消息。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5：T2-4 保障侵蚀之后，离开意愿的日常面收缩。
  // 只读 guarantee_eroded；代价是恐慌上行与凝聚下行，不判负、不锁路径。
  // 点火时机由筹备暴露跨过更高门槛决定，不按日历。
  trigger: siloMetricGte("event_trigger", 0),
  script: {
    canTrigger: function(ctx) {
      var cm = ctx.countermeasure || {};
      if (!cm.guarantee_eroded) {
        return false;
      }
      var prep = ctx.escape_prep || {};
      return (prep.prep_exposure || 0) >= 0.60; // initial calibration, TODO(balance)
    },
    apply: function(ctx) {
      return {
        effects: [
          professionMetricDeltaAll("panic_value", 0.02), // initial calibration, TODO(balance)
          siloMetricDelta("cohesion", -0.01),            // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
