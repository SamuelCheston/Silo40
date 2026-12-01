defineEvent({
  id: "receipt_comes_unsigned",
  title: "没有署名的回执",
  description: "回执来了，只有一枚收讫章，没有署名，也没有附核对过程。你认得那枚章的编号，知道它属于哪个窗口，却不知道是谁盖的。这封回执证明材料被收下了，不证明它被读过。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5 修订 (2026-12-02)：verification_receipt 的续写。正常回执
  // 先出现；之后部门进入 T1-3 关系冷却，后续回执只盖章不署名。
  // 点火时机由成功分享累计次数与"正常版已发生"共同决定，不按日历；
  // 与正常版是先后关系，不再互斥。
  trigger: eventTriggered("player_action", "action_share_info"),
  script: {
    canTrigger: function(ctx) {
      var orig = ctx.states["special:verification_receipt"];
      if (!(orig && orig.triggered)) {
        return false;
      }
      var a = ctx.authority || {};
      var verified = ctx.verified_evidence || [];
      if (!(verified.length >= 1 && !a.pact_locked)) {
        return false;
      }
      var sh = ctx.states["player_action:action_share_info"];
      if (!(sh && sh.trigger_count >= 30)) { // initial calibration, TODO(balance)
        return false;
      }
      var cm = ctx.countermeasure || {};
      var rel = cm.relation_cooldown || {};
      for (var dept in rel) {
        if (rel[dept] > 0) {
          return true;
        }
      }
      return false;
    },
    apply: function(ctx) {
      return {
        effects: [
          siloMetricDelta("dept_tension", 0.02),          // initial calibration, TODO(balance)
          professionMetricDeltaAll("panic_value", 0.01),  // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
