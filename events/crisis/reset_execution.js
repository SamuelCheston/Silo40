defineEvent({
  id: "reset_execution",
  title: "重置执行令",
  description: "请领单转成了执行令。投药、封档与带人的队伍开始行动；此前是否已经把副本和接收者送出清洗范围，将决定这次处置是完成，还是在抵抗中空转。",
  type: "CRISIS",
  fire_mode: "ONCE",
  script: {
    canTrigger: function(ctx) {
      return false;
    },
    apply: function(ctx) {
      var countermeasure = ctx.states["player_action:reset_countermeasure_done"];
      if (countermeasure && countermeasure.triggered) {
        return { effects: [], emit: [] };
      }
      // 临时口径：没做反制不等于失手。只有玩家实际接下反制窗口却未完成
      // (offer 已触发、done 未触发) 才构成失手事实并 emit 重置完成；
      // 人口/恐慌/历史包袱/叛乱这些压力增量照常施加。
      var offer = ctx.states["player_action:RESET_COUNTERMEASURE_OFFER"];
      var failed = !!(offer && offer.triggered);
      return {
        effects: [
          siloPopulationDelta(-1500),
          siloMetricDelta("history_burden", -0.15),
          professionMetricDeltaAll("panic_value", 0.10),
          siloMetricDelta("rebellion", 0.06),
        ],
        emit: failed ? ["special:reset_completed"] : [],
      };
    },
  },
});
