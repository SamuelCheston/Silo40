defineEvent({
  id: "archive_access_trail",
  title: "调阅留痕",
  description: "档案室换了新的登记册，每一次调阅都留下姓名、时辰和卷宗号。你翻过的那些卷子，被人按顺序誊在了一张单子上——单子的末尾画了一个圈。没有人和你对质，但再去调阅时，管理员会多看一眼你手里的条子，然后才慢吞吞地起身。痕迹已经在了，它不会自己消失。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  // 档案线中期摩擦：archive_review_opened（身份链计数≥5）之后 4 个月，
  // 调阅痕迹被注意到。仅当操作者已有一定怀疑度时点火（痕迹被盯上需要前因）。
  // 不新增机制：读既有事件完成键 + actorMetricGte。
  trigger: all(
    eventTriggered("special", "archive_review_opened")
  ),
  script: {
    canTrigger: function(ctx) {
      // 20 分册 §4.5：联系人被监视 (T3-2) 时，问话会把档案线带出来，
      // 调阅留痕更容易被注意到：监视窗口内取消怀疑度门槛，并允许
      // 复查当月就暴露；其余情况维持 4 个月间隔 + 怀疑度 0.30 门。
      // 只读既有 actor 与反制账本。
      var cm = ctx.countermeasure || {};
      var watch = cm.contact_watch || {};
      var watched = false;
      for (var dept in watch) {
        if (watch[dept] > 0) {
          watched = true;
          break;
        }
      }
      var st = ctx.states["special:archive_review_opened"];
      if (!(st && st.triggered)) {
        return false;
      }
      var needMonths = watched ? 0 : 4; // initial calibration, TODO(balance)
      var elapsed = ctx.timestamp - st.last_triggered_timestamp;
      var months = Math.floor(elapsed / ctx.days_per_month);
      if (months < needMonths) {
        return false;
      }
      var a = ctx.actor || {};
      var threshold = watched ? 0.0 : 0.30; // initial calibration, TODO(balance)
      return (a.suspicion_level || 0) >= threshold;
    },
    apply: function(ctx) {
      return {
        effects: [
          // 被盯上的压力：部门紧张与全员恐慌微增（负向），
          // initial calibration, TODO(balance)。
          siloMetricDelta("dept_tension", 0.02),
          professionMetricDeltaAll("panic_value", 0.02),
        ],
      };
    },
  },
});
