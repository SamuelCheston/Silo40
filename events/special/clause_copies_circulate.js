defineEvent({
  id: "clause_copies_circulate",
  title: "条款抄本",
  description: "起草的条款有了手抄本，在楼层之间悄悄传。人们争的不再是传闻，而是措辞——这一条该不该加『任何』两个字，那一条的期限算不算数。争得面红耳赤，却谁也没有去告发谁。一份共同的文本，让这座堡第一次有了可以一起对着吵的东西。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 约章线中期纹理：起草心跳推进、成功分享累计到门槛后，条款抄本进入
  // 公共生活。低叛乱路线专属。点火由玩家侧累计动作决定，不按日历。
  // 后果为凝聚力微增、恐慌微降——真实起草进展的社会后果，非资格助力。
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
      // 20 分册 §4.5：只要有部门处在 T1-3 关系冷却，抄本就传不动，
      // 由 copies_stall_at_one_floor 变体接管（两节点互斥）。
      var cm = ctx.countermeasure || {};
      var rel = cm.relation_cooldown || {};
      for (var dept in rel) {
        if (rel[dept] > 0) {
          return false;
        }
      }
      return (ctx.silo_metrics.rebellion || 0) <= 0.5; // initial calibration, TODO(balance)
    },
    apply: function(ctx) {
      return {
        effects: [
          siloMetricDelta("cohesion", 0.01),             // initial calibration, TODO(balance)
          professionMetricDeltaAll("panic_value", -0.01), // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
