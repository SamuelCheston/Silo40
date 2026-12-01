defineEvent({
  id: "publish_evidence",
  title: "公开发布证据",
  description: "把核验过的材料放进公共可查的位置：档案室、公告板、每个能读到字的人手里。发布是单向的——从这一刻起，它不再只属于你。一条发布完，若还缺另一条核心事实，就回到建立联系与定向调查，把那一条也核验、发布走完。",
  type: "SOCIAL",
  fire_mode: "REPEATABLE",
  cooldown_months: 2,
  player_action: {
    id: "publish_evidence",
    label: "公开发布证据",
    scope: "common",
    action_type: "PLAYER_EVENT",
    target_type: "NONE",
    ap_cost: 20,
    duration_months: 0,
    unavailable_behavior: "disable",
    unavailable_reason: "需要一份已核验、尚未发布、确信度 ≥ 0.80 的核心事实",
  },
  script: {
    // §3.6：B ≥ 0.80 且材料已核验才可发布；发布过的事实不再重复发布。
    // TODO(balance)：原门槛 0.90，但 Judicial_1 在真实局里稳定停在 0.874，
    // 差 0.026 等于永远发不出第二件核心事实（与 publishW 擦线同类）。
    // 按 ADR-0023「平衡不能挡住内容」先降到 0.80，留出可玩余量，待 sim 校准。
    canTrigger: function(ctx) {
      return findPublishableFact(ctx) !== "";
    },
    apply: function(ctx) {
      var fact = findPublishableFact(ctx);
      if (fact === "") return {};
      // §3.7：已核验档案级 provenance=1.0；coverage 取公开传播档 0.9
      // (TODO(balance): 之后接宣传/威望决定实际覆盖率)。公开传播让全部部门
      // 与具名人物按各自层级吸收 (§3.3)；丑闻动摇法警忠诚与司法部情绪
      // (§4：一次关键忠诚损失 ≈ -5，TODO(balance))。
      // 20 分册 §3.2：公开档同样给 IT/Judicial 记 leak 观察 (Share 同款
      // 吸收、同源折减、只淡忘不成熟)；强度与 Share 完全同口径：
      // absorbed = B·transmit·receptivity 逐观察方计算，不直传原始确信。
      return {
        effects: [
          publicEvidenceRegister(fact, 1.0, 0.9),
          { type: "profession_belief_absorb", profession: "IT", fragment: "leak:" + fact, source: "player", value: leakAbsorbed(ctx, fact, "IT") },
          { type: "profession_belief_absorb", profession: "Judicial", fragment: "leak:" + fact, source: "player", value: leakAbsorbed(ctx, fact, "Judicial") },
          // 《共证》解耦（ADR-0023）：发布只改变公共领域知道什么（公开证据 +
          // 居民层听到），不再直接给全部门铺确信。共证的部门渗透必须来自
          // 真实扩散；一次发布不能独立做完结局。
          beliefObserve("residents", fact, 0.6),
          allianceLoyaltyDelta("bailiff", -0.25),
          allianceLoyaltyDelta("it_internal", -0.15),
          // §4：一次关键忠诚损失 ≈ -5 均衡压力 (经冲击队列，TODO(balance))。
          authorityWShock(-5),
          // 丑闻直接冲击被曝光的司法与 IT 两部门 (§4)，不泛化为全社会恐慌。
          { type: "profession_metric_delta", profession: "Judicial", metric: "panic_value", value: 0.25 },
          { type: "profession_metric_delta", profession: "IT", metric: "panic_value", value: 0.25 },
        ],
      };
    },
  },
});

function playerConviction(ctx, fact) {
  var beliefs = (ctx.actor && ctx.actor.beliefs) || [];
  for (var i = 0; i < beliefs.length; i++) {
    if (beliefs[i].fact_id === fact) return Number(beliefs[i].b || 0);
  }
  return 0;
}

// Share 同款吸收强度 (common_actions.js §3.6)：
// absorbed = B_player · (0.5+0.5·connection) · (0.5+0.5·pro_foreign)，
// 连接与思潮都取观察方自己的，不新造系数。
function leakAbsorbed(ctx, fact, watcher) {
  var connections = (ctx.actor && ctx.actor.connections) || [];
  var conn = 0;
  for (var i = 0; i < connections.length; i++) {
    if (connections[i].profession === watcher) {
      conn = Number(connections[i].value || 0);
      break;
    }
  }
  var professions = ctx.professions || [];
  var proForeign = 0;
  for (var j = 0; j < professions.length; j++) {
    if (professions[j].name === watcher) {
      proForeign = Number((professions[j].ideologies || {}).pro_foreign || 0);
      break;
    }
  }
  return playerConviction(ctx, fact) * (0.5 + 0.5 * conn) * (0.5 + 0.5 * proForeign);
}

// 确定性选择：已核验、未发布、确信 ≥0.80 的核心事实，按 ID 升序取第一个。
// TODO(balance)：见 canTrigger 上方说明，0.90→0.80 为 ADR-0023 下的临时值。
function findPublishableFact(ctx) {
  var beliefs = (ctx.actor && ctx.actor.beliefs) || [];
  var verified = ctx.verified_evidence || [];
  var published = ctx.public_evidence || [];
  var candidates = [];
  for (var i = 0; i < beliefs.length; i++) {
    var belief = beliefs[i];
    if (belief.fact_id !== "Judicial_1" && belief.fact_id !== "Judicial_2") continue;
    if ((belief.b || 0) < 0.80) continue;
    if (verified.indexOf(belief.fact_id) === -1) continue;
    if (published.indexOf(belief.fact_id) !== -1) continue;
    candidates.push(belief.fact_id);
  }
  candidates.sort();
  return candidates.length > 0 ? candidates[0] : "";
}
