defineEvent({
  id: "procedural_wall",
  title: "程序派的墙",
  description: "起草的材料递进司法部，被退了回来。不是有人反对条款——是程序：这些材料在登记口径里属违禁品，书记官拒绝归档，老法官援引了一条谁也没听过的旧例。墙是纸做的，却一时推不倒。你交上去的每一页，都先要证明自己有权存在。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 约章线中期摩擦（01-rule-of-law §2 L-1/L-3：材料在程序上属违禁品）。
  // 接受接触（首次或二次窗口）之后、IT 威势窗口尚未打开（W>18）时点火：
  // 程序派的墙正是威势未衰时的阻力。只读 ctx.authority.w，不写 W、不自造
  // W 判定（26-rule-of-law-nodes §9）。
  trigger: all(
    any(
      eventTriggered("player_action", "CHARTER_CONTACT_ACCEPT"),
      eventTriggered("player_action", "CHARTER_SECOND_ACCEPT")
    ),
    timestampAtOrAfter(124, 6) // initial calibration, TODO(balance)
  ),
  script: {
    canTrigger: function(ctx) {
      var a = ctx.authority || {};
      // W 仍在锁定窗（≤18）之上：程序派有恃无恐。initial calibration, TODO(balance)。
      return a.initialized && a.w > 18;
    },
    apply: function(ctx) {
      return {
        effects: [
          professionMetricDeltaAll("panic_value", 0.01), // initial calibration, TODO(balance)
          siloMetricDelta("history_burden", 0.02),       // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
