defineEvent({
  id: "checksum_goes_silent",
  title: "例行校验没有来",
  description: "固定时辰到了，终端没有亮。你等了一个月，又等了一个月。专线那头的例行校验没有来，也没有故障通知。你翻出旧记录，发现上一次应答的时间戳被改过——改动很轻，不留痕，只是对不上你记忆里的那一格。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5 第二批：line_routine_checksum 之后，IT 被问过话的余波。
  // 读 IT 监视的历史痕迹（键保留、窗口可归零），不声称当前仍在监视。
  trigger: all(
    eventTriggered("special", "line_routine_checksum"),
    monthsSinceEventGte("special", "line_routine_checksum", 1) // initial calibration, TODO(balance)
  ),
  script: {
    canTrigger: function(ctx) {
      var cm = ctx.countermeasure || {};
      var watch = cm.contact_watch || {};
      return watch["IT"] !== undefined;
    },
    apply: function(ctx) {
      return {
        effects: [
          professionMetricDeltaAll("panic_value", 0.015), // initial calibration, TODO(balance)
          siloMetricDelta("dept_tension", 0.01),          // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
