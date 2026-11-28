defineEvent({
  id: "clause_copies_circulate",
  title: "条款抄本",
  description: "起草的条款有了手抄本，在楼层之间悄悄传。人们争的不再是传闻，而是措辞——这一条该不该加『任何』两个字，那一条的期限算不算数。争得面红耳赤，却谁也没有去告发谁。一份共同的文本，让这座堡第一次有了可以一起对着吵的东西。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 约章线中期纹理：起草心跳（charter_draft_step）推进≥3 次后，条款抄本
  // 进入公共生活。低叛乱路线专属。后果为凝聚力微增、恐慌微降——真实起草
  // 进展的社会后果，非资格助力（不写权威/登记/信念）。
  trigger: all(
    timestampAtOrAfter(125, 1), // initial calibration, TODO(balance)
    siloMetricLte("rebellion", 0.5) // initial calibration, TODO(balance)
  ),
  script: {
    canTrigger: function(ctx) {
      var st = ctx.states["special:charter_draft_step"];
      return !!(st && st.trigger_count >= 3); // initial calibration, TODO(balance)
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
