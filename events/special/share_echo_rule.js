defineEvent({
  id: "share_echo_rule",
  title: "走廊里的回声",
  description: "分享出去的说法在别的楼层被转述；过一阵，它会以走样的版本回来。",
  type: "SOCIAL",
  fire_mode: "REPEATABLE",
  cooldown_months: 6,
  script: {
    canTrigger: function(ctx) {
      // 只在下一次分享后的两个月窗口内排期：持续分享才会有持续回声，
      // 不是一次性把分享键当成永久开关。
      var sh = ctx.states["player_action:action_share_info"];
      if (!(sh && sh.triggered)) {
        return false;
      }
      var elapsed = (ctx.timestamp || 0) - (sh.last_triggered_timestamp || 0);
      return elapsed >= 0 && elapsed <= (ctx.days_per_month || 30) * 2;
    },
    apply: function(ctx) {
      return {
        effects: [
          // 延迟两个月后由 scheduled-only 节点结算；这里只排期，不叠即时效果。
          scheduleEvent("share_echo_settles", 2),
        ],
      };
    },
  },
});
