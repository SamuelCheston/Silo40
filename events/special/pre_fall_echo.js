defineEvent({
  id: "pre_fall_echo",
  title: "那一夜的余波",
  description: "三个月了。那一夜的选择没有变成过去：队列里的人还记得口号，质询席上的人还记得自己举过手，被砸开的仓库门还没有修好。秩序、质询、火光——无论那一夜选中了哪一个，它都在继续收利息。驻地没有忘记那一夜，正如那一夜没有放过驻地。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // DEAD CONTENT (2026-12-02)：上游 pre_fall_choice 已标记为 dead，三个
  // 分支动作永远不会解锁，本回声也不再有真实来路。保留分支结算代码作为
  // 档案；canTrigger 恒 false，避免旧档或测试夹具之外出现"没有前夜的回声"。
  // 若 TIME 将来恢复合法来路，应连同 pre_fall_choice 一起重新接线。
  //
  // 延迟回访（三选一任一完成键 +3 月，TODO(balance)）：覆灭前夕的抉择
  // 不是快照投影完就结束——三个月后按所选分支回来算账：
  //   忠诚动员 → 队列的惯性继续凝成忠诚（cohort loyalty +0.05），叛乱再压一档；
  //   公开质询 → 为公共讨论承担的风险继续到期（history_burden +0.03）；
  //   全面暴乱 → 维存损耗的第二期（全楼层稳定 −0.05）。
  trigger: any(
    all(
      eventTriggered("player_action", "PRE_FALL_LOYALTY_MOBILIZATION"),
      monthsSinceEventGte("player_action", "PRE_FALL_LOYALTY_MOBILIZATION", 3)
    ),
    all(
      eventTriggered("player_action", "PRE_FALL_OPEN_INQUIRY"),
      monthsSinceEventGte("player_action", "PRE_FALL_OPEN_INQUIRY", 3)
    ),
    all(
      eventTriggered("player_action", "PRE_FALL_TOTAL_RIOT"),
      monthsSinceEventGte("player_action", "PRE_FALL_TOTAL_RIOT", 3)
    )
  ),
  script: {
    canTrigger: function(ctx) {
      return false;
    },
    apply: function(ctx) {
      if (ctx.states["player_action:PRE_FALL_LOYALTY_MOBILIZATION"] &&
          ctx.states["player_action:PRE_FALL_LOYALTY_MOBILIZATION"].triggered) {
        // 忠诚动员：口号停了，队列的惯性没停 (initial calibration, TODO(balance))。
        return {
          effects: [
            cohortIdeologyDelta("loyalty", 0.05),
            siloMetricDelta("rebellion", -0.02),
          ],
        };
      }
      if (ctx.states["player_action:PRE_FALL_OPEN_INQUIRY"] &&
          ctx.states["player_action:PRE_FALL_OPEN_INQUIRY"].triggered) {
        // 公开质询：为不完全受控的公共讨论继续担风险 (initial calibration, TODO(balance))。
        return {
          effects: [siloMetricDelta("history_burden", 0.03)],
        };
      }
      // 全面暴乱：维存损耗的第二期 (initial calibration, TODO(balance))。
      return {
        effects: [floorStabilityDelta("", -0.05)],
      };
    },
  },
});
