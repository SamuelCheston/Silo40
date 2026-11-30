defineEvent({
  id: "custody_window_closes",
  title: "这条队不在了",
  description: "你去问那份旁证排到了哪里。窗口的人翻了翻册子，说这一批已经转去别处保管，具体到哪里要再查。册子上没有转出日期，也没有接收人。你留下的那份材料没有丢，也没有被退回，它只是从『在排队』变成了『不在这条队里』。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5 第二批：evidence_custody_delay 之后，T2-4 保障侵蚀让
  // 保管队列被悄悄转走。只读 guarantee_eroded，只产生处境成本。
  trigger: all(
    eventTriggered("special", "evidence_custody_delay"),
    monthsSinceEventGte("special", "evidence_custody_delay", 3) // initial calibration, TODO(balance)
  ),
  script: {
    canTrigger: function(ctx) {
      var cm = ctx.countermeasure || {};
      return !!cm.guarantee_eroded;
    },
    apply: function(ctx) {
      return {
        effects: [
          siloMetricDelta("history_burden", 0.015),      // initial calibration, TODO(balance)
          professionMetricDeltaAll("panic_value", 0.01), // initial calibration, TODO(balance)
          orgSuspicionDelta(0.02),                       // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
