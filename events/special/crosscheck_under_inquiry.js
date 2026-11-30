defineEvent({
  id: "crosscheck_under_inquiry",
  title: "只剩下一卷",
  description: "两卷档案并排放在桌上的第二天，其中一卷被调走了。不是查封，只是『按程序借阅』，借阅单上没有归还日期。司法部那间办公室的灯还是亮到很晚，但桌上只剩下一卷。核对到一半的编号，停在半空。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5 第二批：judicial_crosscheck 之后，T3-2 问话留下的余波。
  // 监视窗口只有 3 个月，远早于本节点；这里读的是『该部门被问过话』这一
  // 既有历史事实（窗口归零后键仍保留），不是『当前正在监视』。
  trigger: all(
    eventTriggered("special", "judicial_crosscheck"),
    monthsSinceEventGte("special", "judicial_crosscheck", 3) // initial calibration, TODO(balance)
  ),
  script: {
    canTrigger: function(ctx) {
      var cm = ctx.countermeasure || {};
      var watch = cm.contact_watch || {};
      return watch["Judicial"] !== undefined;
    },
    apply: function(ctx) {
      return {
        effects: [
          siloMetricDelta("history_burden", 0.01),       // initial calibration, TODO(balance)
          siloMetricDelta("dept_tension", 0.01),         // initial calibration, TODO(balance)
          professionMetricDeltaAll("panic_value", 0.01), // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
