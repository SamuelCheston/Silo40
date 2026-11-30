defineEvent({
  id: "crosscheck_request_copy",
  title: "调阅副本",
  description: "你按规程递上调阅申请，要求复制被借走的那一卷。回执给了，副本没有。窗口说复制需要两个部门会签，而会签名单里，正好有那个把卷宗借走的人。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5 第二批：crosscheck_under_inquiry 之后的回应选项。申请
  // 留痕，减轻一点历史负担，也让自己重新进入对方的记录。
  player_action: {
    id: "CROSSCHECK_REQUEST_COPY",
    label: "申请调阅副本",
    description: "按规程申请复制被调走的那一卷，把核对重新拉回桌面。",
    scope: "common",
    action_type: "PLAYER_EVENT",
    target_type: "NONE",
    ap_cost: 2, // initial calibration, TODO(balance)
    duration_months: 0,
    unavailable_behavior: "hide",
  },
  trigger: all(
    playerActionIs("CROSSCHECK_REQUEST_COPY"),
    eventTriggered("special", "crosscheck_under_inquiry")
  ),
  script: {
    apply: function(ctx) {
      return {
        effects: [
          siloMetricDelta("history_burden", -0.01), // initial calibration, TODO(balance)
          orgSuspicionDelta(0.02),                  // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
