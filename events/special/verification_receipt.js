defineEvent({
  id: "verification_receipt",
  title: "核验回执",
  description: "第一份独立核验有了回音。接收者没有只说『收到了』——他们附上了自己核对的过程：哪一页对上了，哪一处存疑，旁证来自哪本旧账。这条事实从此有了第二个家，一个你够不着、也烧不掉的家。回执很短，你读了两遍。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 信息线中期里程碑：首条证据被独立核验（ctx.verified_evidence 非空）。
  // 与 independent_receivers_met（≥2 条登记）、public_fact_cross_dept（≥3 条）
  // 口径不同——本节点认的是「核验」而非「登记」。约章锁定后不再点火。
  trigger: all(
    timestampAtOrAfter(124, 6) // 相对 Y2 下半年起，initial calibration, TODO(balance)
  ),
  script: {
    canTrigger: function(ctx) {
      var a = ctx.authority || {};
      var verified = ctx.verified_evidence || [];
      return verified.length >= 1 && !a.pact_locked;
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
