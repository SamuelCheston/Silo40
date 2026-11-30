defineEvent({
  id: "reset_countermeasure_offer",
  title: "分发托管",
  description: "你接下这项反制：累计完成两次分享，把材料副本交到手，让任何一次封档都无法把它们同时抹掉。两次可以交给同一个接收者——关键是真的交出去，而不是一份留在你手里的计划。",
  type: "INTERNAL",
  fire_mode: "ONCE",
  player_action: {
    id: "RESET_COUNTERMEASURE_OFFER",
    label: "组织副本托管",
    description: "接受分发托管反制。累计两次分享即可成立（不限接收者，接单前的分享也计入）。",
    scope: "common",
    action_type: "PLAYER_EVENT",
    target_type: "NONE",
    ap_cost: 1,
    duration_months: 0,
    unavailable_behavior: "hide",
  },
  trigger: playerActionIs("RESET_COUNTERMEASURE_OFFER"),
  script: {
    apply: function(ctx) {
      return { effects: [], emit: [] };
    },
  },
});
