defineEvent({
  id: "charter_supporter_accused",
  title: "指控支持者",
  description: "起草会开过之后，风向变了。几个公开支持约章的人被逐一约谈，罪名不是反对约章——是『散布未经核实的材料』『扰乱登记秩序』。稽查组把条款本身撇开，专挑签署的人下手。支持成了一件需要解释的事，而解释的人，名单越拉越长。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 约章线 L-5 反扑前奏（01-rule-of-law §2 L-5：指控约章支持者；
  // 27-spec K-1 描述同口径）。起草会成立（charter_draft_convened）后、
  // 相对 Y4 起、约章尚未锁定时点火。锁定后反扑失去对象，不再点火。
  trigger: all(
    eventTriggered("special", "charter_draft_convened"),
    timestampAtOrAfter(126, 1) // initial calibration, TODO(balance)
  ),
  script: {
    canTrigger: function(ctx) {
      var a = ctx.authority || {};
      return !a.pact_locked;
    },
    apply: function(ctx) {
      return {
        effects: [
          professionMetricDeltaAll("panic_value", 0.02), // initial calibration, TODO(balance)
          siloMetricDelta("dept_tension", 0.03),         // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
