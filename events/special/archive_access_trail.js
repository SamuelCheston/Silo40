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
    eventTriggered("special", "archive_review_opened"),
    monthsSinceEventGte("special", "archive_review_opened", 4), // initial calibration, TODO(balance)
    actorMetricGte("suspicion_level", 0.3) // initial calibration, TODO(balance)
  ),
  effects: [
    // 被盯上的压力：部门紧张与全员恐慌微增（负向），
    // initial calibration, TODO(balance)。
    siloMetricDelta("dept_tension", 0.02),
    professionMetricDeltaAll("panic_value", 0.02),
  ],
});
