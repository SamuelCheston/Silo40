defineEvent({
  id: "line_routine_checksum",
  title: "例行校验",
  description: "固定时辰，终端亮起，专线那头发来一段例行校验请求。应答是自动的，你甚至不必在场。你忽然意识到：这套程序从未迟到过一次，从未写错过一个字节，也从未问过你这边好不好。它不像一个人，倒像一座钟——而你已经很久没有想过，钟的背后究竟有没有人。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  // 世界观纹理（silo40-graft §89/§152、22-silo1-stewardship §1/§7）：IT 主任
  // 眼中专线那头只是「一套系统、一个声音」，1 号用软件掩盖值班更换。本节点
  // 只写主任可观察到的例行仪式，不以「1 号」为主语、不揭示背后真人。
  // 低叛乱信息路线专属：玩家已在分享信息、叛乱压在低位。
  trigger: all(
    timestampAtOrAfter(125, 6), // initial calibration, TODO(balance)
    eventTriggered("player_action", "action_share_info"),
    siloMetricLte("rebellion", 0.4) // initial calibration, TODO(balance)
  ),
  effects: [
    siloMetricDelta("history_burden", 0.02),        // initial calibration, TODO(balance)
    professionMetricDeltaAll("panic_value", 0.01),  // initial calibration, TODO(balance)
  ],
});
