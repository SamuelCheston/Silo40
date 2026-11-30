defineEvent({
  id: "accusation_reaches_the_table",
  title: "收走的是草稿",
  description: "约谈的名单越拉越长，终于拉到了起草桌旁。那天来的人没有问条款，只把桌上散着的草稿一张张收进纸袋，按页码排好。没有人撕，也没有人读。第二天，起草会照常开，只是少了两把椅子，谁也没提那两把椅子去了哪里。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5 第二批：charter_supporter_accused 之后，T3-2 问话留下的
  // 余波。读监视的历史痕迹（键保留、窗口可归零），不写资格、不写公共证据。
  trigger: all(
    eventTriggered("special", "charter_supporter_accused"),
    monthsSinceEventGte("special", "charter_supporter_accused", 1) // initial calibration, TODO(balance)
  ),
  script: {
    canTrigger: function(ctx) {
      var cm = ctx.countermeasure || {};
      var watch = cm.contact_watch || {};
      for (var dept in watch) {
        return true;
      }
      return false;
    },
    apply: function(ctx) {
      return {
        effects: [
          siloMetricDelta("cohesion", -0.02),             // initial calibration, TODO(balance)
          professionMetricDeltaAll("panic_value", 0.015), // initial calibration, TODO(balance)
          orgSuspicionDelta(0.03),                        // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
