defineEvent({
  id: "judicial_crosscheck",
  title: "案卷对上了",
  description: "司法部的两个人，各自守着一段旧案卷，终于把编号对上了。深夜调令和越区执法的法警，原本是不相干的两件事，如今在同一段断档的编号里接上了头。他们没有声张，只是把两卷档案并排放在了一张桌上——从此那间办公室的灯，亮得比往常更晚。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  // 信息线/约章线交汇里程碑：司法部两条核心事实（Judicial_1 深夜调令、
  // Judicial_2 越区执法）均已成熟（时间渗透 30 月）后，部门自发交叉核对，
  // 触及第三条事实 Judicial_4（断档的案卷编号）。供给只加速不替代
  // （23-information-nodes §3）：这是玩家长期培育换来的自发深化，非免费助力。
  trigger: all(
    timestampAtOrAfter(125, 1) // initial calibration, TODO(balance)
  ),
  script: {
    canTrigger: function(ctx) {
      var profs = ctx.professions || [];
      for (var i = 0; i < profs.length; i++) {
        if (profs[i].name !== "Judicial") {
          continue;
        }
        var bs = profs[i].beliefs || [];
        var one = false, two = false;
        for (var j = 0; j < bs.length; j++) {
          if (bs[j].fact_id === "Judicial_1" && bs[j].matured) { one = true; }
          if (bs[j].fact_id === "Judicial_2" && bs[j].matured) { two = true; }
        }
        return one && two;
      }
      return false;
    },
    apply: function(ctx) {
      return {
        effects: [
          // 第三条事实的一次自发观察（速率供给，非资格写入），
          // initial calibration, TODO(balance)。
          beliefObserve("Judicial", "Judicial_4", 0.3),
          siloMetricDelta("history_burden", 0.02), // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
