defineEvent({
  id: "intermediary_turns_away",
  title: "中间人改口",
  description: "你照旧去那间储藏室等人。对方来了，却站在门口没有进来，说这阵子不方便，让你把东西先拿回去。『等风头过去。』他没说是什么风头，也没说什么时候才算过去。回去的路上，你发现平时开着的那扇侧门也锁了。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5：T1-3 关系冷却期间，中间人的日常动作收紧。
  // 只读反制账本 relation_cooldown；不写完成键、不写资格。
  trigger: all(
    timestampAtOrAfter(124, 6), // initial calibration, TODO(balance)
    eventTriggered("player_action", "action_share_info")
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
          siloMetricDelta("dept_tension", 0.02),          // initial calibration, TODO(balance)
          professionMetricDeltaAll("panic_value", 0.01),  // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
