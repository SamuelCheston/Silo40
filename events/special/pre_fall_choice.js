defineEvent({
  id: "pre_fall_choice",
  title: "覆灭前夕：最后一次先听谁的",
  description: "最后的异常预警过后，驻地面对同一个问题：先听谁的。封闭派系要求暂停全部外部讨论，等待下一道命令；开放派系要求按原计划举行公开核验与质询。双方都真心相信自己在拯救驻地。这是覆灭之前最后一次'先听谁的'——快照会记住这一刻的选择。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // DEAD CONTENT (2026-12-02)：原为 Y130 终局锚点的"覆灭前夕"抉择，靠
  // 相对 Y7 的日历兜底强制拉起。锚点移除后，TIME 已无稳定新局来路，
  // 该事件也不再有任何可衔接的"覆灭"时刻，因此标记为 dead：
  //   - 触发条件只保留状态事实（不再含任何写死年份/截止月）；
  //   - canTrigger 恒 false，内容与三选一动作保留为档案，不参与实际流程。
  // 若将来 TIME 恢复合法来路，应先把 canTrigger 接到那个真实事实上，
  // 再恢复三个动作的解锁，而不是恢复日历。
  trigger: eventTriggered("special", "open_discourse_milestone"),
  script: {
    canTrigger: function(ctx) {
      return false;
    },
    apply: function(ctx) {
      return { effects: [], emit: [] };
    },
  },
});
