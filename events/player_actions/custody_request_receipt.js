defineEvent({
  id: "custody_request_receipt",
  title: "索要转出回执",
  description: "你要求保管方出具一份转出回执：转出日期、接收人、存放位置。对方翻了很久，最后给了一张只填了日期的空白回执。你把它收好——至少从这一刻起，这份材料有了下落。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5 第二批：custody_window_closes 之后的回应选项。拿到回执
  // 减轻一点历史负担，但追着保管方要下落会被记进怀疑账。
  player_action: {
    id: "CUSTODY_REQUEST_RECEIPT",
    label: "索要转出回执",
    description: "向保管方索要转出回执，把材料的去向钉在纸上。",
    scope: "common",
    action_type: "PLAYER_EVENT",
    target_type: "NONE",
    ap_cost: 2, // initial calibration, TODO(balance)
    duration_months: 0,
    unavailable_behavior: "hide",
  },
  trigger: all(
    playerActionIs("CUSTODY_REQUEST_RECEIPT"),
    eventTriggered("special", "custody_window_closes")
  ),
  script: {
    apply: function(ctx) {
      return {
        effects: [
          siloMetricDelta("history_burden", -0.015), // initial calibration, TODO(balance)
          orgSuspicionDelta(0.02),                   // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
