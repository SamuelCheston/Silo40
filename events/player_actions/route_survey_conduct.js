defineEvent({
  id: "route_survey_conduct",
  title: "随行：把丈量走完",
  description: "勘察不该只靠机械侧的职务身份。你替他打掩护、记路线、在传感盲区里数步子：哪一段能走、哪一段要绕、哪一段的传感还活着。路线是事实，不是计划——事实要有人真的走一遍才会成形。",
  type: "TECHNICAL",
  fire_mode: "ONCE",
  // 路线勘察的玩家侧载体（职业无关）：接受委托后，由玩家亲自随行完成丈量。
  // 旧实现只订阅机械/矿业职务动作，非机械/矿业主角（如 IT）的界面里
  // 不存在这些动作，撤离线因此整条不可达。本卡为零时长 PLAYER_EVENT，
  // 与职务动作并列触发 special:route_survey_step。
  player_action: {
    id: "ROUTE_SURVEY_CONDUCT",
    label: "随行丈量路线",
    description: "随机械侧联系人走完勘察：记下通行段、绕行段与传感盲区。",
    scope: "common",
    action_type: "PLAYER_EVENT",
    target_type: "NONE",
    ap_cost: 1, // TODO(balance)
    duration_months: 0,
    unavailable_behavior: "hide",
  },
  trigger: playerActionIs("ROUTE_SURVEY_CONDUCT"),
  script: {
    apply: function(ctx) {
      return { effects: [], emit: [] };
    },
  },
});
