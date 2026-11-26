defineEvent({
  id: "evidence_custody_delay",
  title: "延迟执行",
  description: "递上去的旁证记录有了收讫章，然后就没有然后了。它躺在一个永远排不到的队列里，书记官说『按程序走』，而程序没有期限。没有查封，没有驳回——只是不动。你看着那份足以说明问题的材料，在公文格里一天天变旧。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  // 约章线中期摩擦（10-it-control-credibility/05 §5.3「延迟与选择性执行」、
  // 01-rule-of-law §2 L-5 前奏）：已有公开证据登记、约章尚未锁定、低叛乱路线上，
  // IT 以行政拖延消解证据。只读登记簿与锁定事实，不写权威三路径。
  trigger: all(
    timestampAtOrAfter(125, 1), // initial calibration, TODO(balance)
    siloMetricLte("rebellion", 0.5) // initial calibration, TODO(balance)
  ),
  script: {
    canTrigger: function(ctx) {
      var a = ctx.authority || {};
      var reg = ctx.public_evidence || [];
      return reg.length >= 1 && !a.pact_locked;
    },
    apply: function(ctx) {
      return {
        effects: [
          siloMetricDelta("dept_tension", 0.02),         // initial calibration, TODO(balance)
          professionMetricDeltaAll("panic_value", 0.02), // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
