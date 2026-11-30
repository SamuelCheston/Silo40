defineEvent({
  id: "terms_thin_out",
  title: "条款少了几个名字",
  description: "中间人把新拟的条款带回来，纸张比上一版薄。几条关于交接与赦免的措辞被划掉了，旁边写着『再议』。他说对方不是拒绝，只是现在不能写死。你们争论的那几项，恰好都是最需要有人签名的几项。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5：T2-4 保障侵蚀后的谈判面。只读 guarantee_eroded；
  // 代价落在凝聚、部门张力与组织怀疑度上，不改保障数值本身 (已侵蚀)。
  // 点火时机由筹备暴露跨过门槛决定，不按日历。
  trigger: siloMetricGte("event_trigger", 0),
  script: {
    canTrigger: function(ctx) {
      var cm = ctx.countermeasure || {};
      if (!cm.guarantee_eroded) {
        return false;
      }
      var prep = ctx.escape_prep || {};
      return (prep.prep_exposure || 0) >= 0.40; // initial calibration, TODO(balance)
    },
    apply: function(ctx) {
      return {
        effects: [
          siloMetricDelta("cohesion", -0.02),    // initial calibration, TODO(balance)
          siloMetricDelta("dept_tension", 0.02), // initial calibration, TODO(balance)
          orgSuspicionDelta(0.04),               // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
