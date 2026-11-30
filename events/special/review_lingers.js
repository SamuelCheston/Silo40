defineEvent({
  id: "review_lingers",
  title: "多出来的一道手续",
  description: "交接手续走完了，座位挪了回来，排班表上也重新有了你的名字。但桌角多了一个文件格，专门放『待复核』的单子；住处的门锁换过，钥匙只给了一把。没有人再提那次检查，日常看起来恢复了，只是恢复得比原来多了一道手续。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5 第二批：T3-1b 地点/职务灰置结束后的余波。灰置月数归零
  // 之后才点火；只读既有锁月数，不写身份线状态、不写资格。
  trigger: all(
    any(
      eventTriggered("special", "desk_temporarily_handed_over"),
      eventTriggered("special", "home_checked_while_out")
    ),
    any(
      monthsSinceEventGte("special", "desk_temporarily_handed_over", 1),
      monthsSinceEventGte("special", "home_checked_while_out", 1)
    )
  ),
  script: {
    canTrigger: function(ctx) {
      var cm = ctx.countermeasure || {};
      if (cm.location_lock_months > 0 || cm.profession_lock_months > 0) {
        return false;
      }
      return true;
    },
    apply: function(ctx) {
      return {
        effects: [
          siloMetricDelta("dept_tension", 0.01),          // initial calibration, TODO(balance)
          professionMetricDeltaAll("panic_value", 0.01),  // initial calibration, TODO(balance)
          siloMetricDelta("history_burden", 0.01),        // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
