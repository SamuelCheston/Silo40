defineEvent({
  id: "copies_stall_at_one_floor",
  title: "抄本停在某一层",
  description: "条款的抄本传到加工层就停住了。那一层的人说，最近查得紧，先放一放。抄本压在工具柜最里面，纸角卷了起来。楼下等着看的人问过两次，后来也不问了。起草还在继续，只是那些争辩声到不了这一层。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5：clause_copies_circulate 的改写变体。起草与分享都已积累
  // 到门槛，但部门处在 T1-3 关系冷却——抄本传不动，公共争辩没有形成。
  // 点火时机由起草心跳与成功分享累计次数共同决定，不按日历。
  // 与正常版互斥：正常版要求没有任何部门在冷却，本变体要求至少一个在冷却。
  trigger: siloMetricGte("event_trigger", 0),
  script: {
    canTrigger: function(ctx) {
      var st = ctx.states["special:charter_draft_step"];
      if (!(st && st.trigger_count >= 20)) { // initial calibration, TODO(balance)
        return false;
      }
      var sh = ctx.states["player_action:action_share_info"];
      if (!(sh && sh.trigger_count >= 40)) { // initial calibration, TODO(balance)
        return false;
      }
      var cm = ctx.countermeasure || {};
      var rel = cm.relation_cooldown || {};
      for (var dept in rel) {
        if (rel[dept] > 0) {
          return (ctx.silo_metrics.rebellion || 0) <= 0.5; // initial calibration, TODO(balance)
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
