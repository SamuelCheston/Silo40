defineEvent({
  id: "distortion_goes_unchecked",
  title: "没人再对原件",
  description: "走样的版本没有再被纠正。往常总有人愿意翻出原件对一对，这段时间，那些愿意对的人都说手头忙。两个部门各自记着自己那一版，谁也不肯先改口。你认得最初那句话，但它已经不在任何一张纸上。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5 第二批：retelling_distortion 之后，T1-3 冷却让纠偏停摆。
  // 只读既有关系冷却账本；成本型后果，不写任何资格或公共证据。
  trigger: all(
    eventTriggered("special", "retelling_distortion"),
    monthsSinceEventGte("special", "retelling_distortion", 2) // initial calibration, TODO(balance)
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
          siloMetricDelta("dept_tension", 0.02),         // initial calibration, TODO(balance)
          professionMetricDeltaAll("panic_value", 0.01), // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
