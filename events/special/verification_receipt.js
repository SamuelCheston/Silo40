defineEvent({
  id: "verification_receipt",
  title: "核验回执",
  description: "第一份独立核验有了回音。接收者没有只说『收到了』——他们附上了自己核对的过程：哪一页对上了，哪一处存疑，旁证来自哪本旧账。这条事实从此有了第二个家，一个你够不着、也烧不掉的家。回执很短，你读了两遍。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 信息线中期里程碑：首条证据被独立核验（ctx.verified_evidence 非空）。
  // 与 independent_receivers_met（≥2 条登记）、public_fact_cross_dept（≥3 条）
  // 口径不同——本节点认的是「核验」而非「登记」。约章锁定后不再点火。
  // 核验回执是中期里程碑：开发期 AP 下首份核验可能在开局 5–6 月就完成，
  // ONCE 节点会被提前用掉；最早第 25 月（Y124M1）起才进入可观察面
  // (TODO(balance))。这是内容自身的时序，不是观测窗放宽。
  trigger: all(
    eventTriggered("player_action", "action_share_info"),
    timestampAtOrAfter(124, 1)
  ),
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
      // 20 分册 §4.5 修订 (2026-12-02)：T1-3 冷却常驻后，"任何部门冷却即不
      // 点火"会让正常回执永远不出现。改为正常版只看核验档案与分享门槛；
      // 冷却造成的无署名回执由 receipt_comes_unsigned 在其后续写（先后关系）。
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
