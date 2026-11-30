defineEvent({
  id: "receipt_comes_unsigned",
  title: "没有署名的回执",
  description: "回执来了，只有一枚收讫章，没有署名，也没有附核对过程。你认得那枚章的编号，知道它属于哪个窗口，却不知道是谁盖的。这封回执证明材料被收下了，不证明它被读过。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5：verification_receipt 的改写变体。核验档案已存在，
  // 但部门处在 T1-3 关系冷却——流程走完了，署名与旁证没有被留下。
  // 点火时机由成功分享累计次数决定，不按日历；与正常版互斥。
  trigger: eventTriggered("player_action", "action_share_info"),
  script: {
    canTrigger: function(ctx) {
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
