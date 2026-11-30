defineEvent({
  id: "citation_goes_unattributed",
  title: "引用没有出处",
  description: "那件事被引用得越来越多，却没人说得清最早是谁说的。有人在争执里说『登记册上写过』，翻到那一页却只有转抄；版本越传越像，出处越传越薄。你在场时他们不问你，你不在场时也没有人替你回答。事实留下来了，署名没有。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5 第二批：fact_cited_absent 之后，T1-3 关系冷却期间的余波。
  // 正常节点已经点火；这里只读既有 CountermeasureState，不写完成键、资格或
  // 公共证据，只产生处境成本。同种子同操作逐字节一致，不抽 RNG。
  trigger: all(
    eventTriggered("special", "fact_cited_absent"),
    monthsSinceEventGte("special", "fact_cited_absent", 1) // initial calibration, TODO(balance)
  ),
  script: {
    canTrigger: function(ctx) {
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
          siloMetricDelta("history_burden", 0.01),       // initial calibration, TODO(balance)
          professionMetricDeltaAll("panic_value", 0.01), // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
