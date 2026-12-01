defineEvent({
  id: "archive_access_trail",
  title: "调阅留痕",
  description: "档案室换了新的登记册，每一次调阅都留下姓名、时辰和卷宗号。你翻过的那些卷子，被人按顺序誊在了一张单子上——单子的末尾画了一个圈。没有人和你对质，但再去调阅时，管理员会多看一眼你手里的条子，然后才慢吞吞地起身。痕迹已经在了，它不会自己消失。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  // 档案线中期摩擦：archive_review_opened（身份链计数≥5）之后 4 个月，
  // 调阅痕迹被注意到。仅当操作者已有一定怀疑度时点火（痕迹被盯上需要前因）。
  // 不新增机制：读既有事件完成键 + actorMetricGte。
  // 身份链的档案复查可能在开局期就完成（第五次秘密行动 + 4 月），但调阅
  // 留痕是中期摩擦，不应在 16 月就整段结算掉；最早从第 25 月（Y124M1）起
  // 才进入可观察面 (TODO(balance))。这是内容自身的时序，不是观测窗放宽。
  trigger: all(
    eventTriggered("special", "archive_review_opened"),
    timestampAtOrAfter(124, 1)
  ),
  script: {
    canTrigger: function(ctx) {
      // 20 分册 §4.5：联系人被监视 (T3-2) 时，问话会把档案线带出来。
      // T3-2 同源一次性去重后监视窗口会归零，但键保留；只要这条线曾被问话
      // 带出过，就按"档案室整理上报"路径取消怀疑度门槛。其余情况维持 4 个
      // 月间隔 + 怀疑度 0.30 门。只读既有 actor 与反制账本。
      var cm = ctx.countermeasure || {};
      var watch = cm.contact_watch || {};
      var watched = false;
      for (var dept in watch) {
        watched = true;
        break;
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
