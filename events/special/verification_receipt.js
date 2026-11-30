defineEvent({
  id: "verification_receipt",
  title: "核验回执",
  description: "第一份独立核验有了回音。接收者没有只说『收到了』——他们附上了自己核对的过程：哪一页对上了，哪一处存疑，旁证来自哪本旧账。这条事实从此有了第二个家，一个你够不着、也烧不掉的家。回执很短，你读了两遍。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 信息线中期里程碑：首条证据被独立核验（ctx.verified_evidence 非空）。
  // 与 independent_receivers_met（≥2 条登记）、public_fact_cross_dept（≥3 条）
  // 口径不同——本节点认的是「核验」而非「登记」。约章锁定后不再点火。
  // 点火时机由成功分享累计次数决定，不按日历。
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
      // 20 分册 §4.5：部门处在 T1-3 关系冷却时，回执只盖章不署名，
      // 由 receipt_comes_unsigned 变体接管（两节点互斥）。
      var cm = ctx.countermeasure || {};
      var rel = cm.relation_cooldown || {};
      for (var dept in rel) {
        if (rel[dept] > 0) {
          return false;
        }
      }
      return true;
    },
    apply: function(ctx) {
      return {
        effects: [
          siloMetricDelta("history_burden", 0.02),        // initial calibration, TODO(balance)
          professionMetricDeltaAll("panic_value", -0.01), // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
