defineEvent({
  id: "verify_evidence",
  title: "核验档案",
  description: "把材料送进可复核的渠道：比对编号、核对签发栏、让经手人确认。核验过的档案才算得上已核验来源，这是公开发布的前置。",
  type: "SOCIAL",
  fire_mode: "REPEATABLE",
  cooldown_months: 1,
  player_action: {
    id: "verify_evidence",
    label: "核验档案",
    scope: "common",
    action_type: "PLAYER_EVENT",
    target_type: "NONE",
    ap_cost: 15,
    duration_months: 1,
    // 核验是卡片常驻、按材料状态锁定的动作：不能因为暂时没有够硬的材料
    // 就从列表里消失，否则阶段提示会让玩家去找一个看不见的按钮。
    unavailable_behavior: "disable",
    unavailable_reason: "需要一份尚未核验、确信度 ≥ 0.85 的司法核心事实",
  },
  script: {
    // §3.6：B ≥ 0.85 才能支撑正式举报/申请归档级的核验。
    canTrigger: function(ctx) {
      return findVerifiableFact(ctx) !== "";
    },
    apply: function(ctx) {
      var fact = findVerifiableFact(ctx);
      if (fact === "") return {};
      // 20 分册 §3.2：送审本身是一次可被追查的流通——IT/Judicial 各记一条
      // leak 观察，走 Share 同款吸收 (同源折减、只淡忘不成熟)。强度与 Share
      // 完全同口径：absorbed = B·transmit·receptivity 逐观察方计算，反制
      // 观察不得比一次私下流通更强 (否则单次送审即触发关系冷却)。
      return {
        effects: [
          evidenceVerify(fact),
          { type: "profession_belief_absorb", profession: "IT", fragment: "leak:" + fact, source: "player", value: leakAbsorbed(ctx, fact, "IT") },
          { type: "profession_belief_absorb", profession: "Judicial", fragment: "leak:" + fact, source: "player", value: leakAbsorbed(ctx, fact, "Judicial") },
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

// 确定性选择：已核验名单之外、确信 ≥0.85 的核心事实，按 ID 升序取第一个。
function findVerifiableFact(ctx) {
  var beliefs = (ctx.actor && ctx.actor.beliefs) || [];
  var verified = ctx.verified_evidence || [];
  var candidates = [];
  for (var i = 0; i < beliefs.length; i++) {
    var belief = beliefs[i];
    if (belief.fact_id !== "Judicial_1" && belief.fact_id !== "Judicial_2") continue;
    if ((belief.b || 0) < 0.85) continue;
    if (verified.indexOf(belief.fact_id) !== -1) continue;
    candidates.push(belief.fact_id);
  }
  candidates.sort();
  return candidates.length > 0 ? candidates[0] : "";
}
