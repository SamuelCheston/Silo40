defineMechanics([
  professionAction({
    id: "MAYOR_PUBLIC_ADDRESS",
    profession: "Mayor",
    label: "公开讲话",
    description: "Deliver a rousing speech to the silo. Population loyalty up to +6 percentage points; department panic up to -4.",
    ap_cost: 15,
    target_type: "NONE",
    suspicion_penalty: 0.01,
    apply(ctx) {
      return {
        mutations: [
          { type: "cohort_ideology_delta_all", ideology: "loyalty", value: 0.06 },
          ...allProfessionMutations(ctx, "panic_value", -0.04),
          { type: "actor_metric_delta", field: "action_points", value: -(ctx.action.cost || 0) },
          suspicionDelta(ctx, 0.01),
        ],
        action_result: { executed: true, message: "公开讲话已经传遍地堡。" },
      };
    },
  }),
  professionAction({
    id: "MAYOR_DIRECT_ORDER",
    profession: "Mayor",
    label: "直接下令",
    description: "Issue an executive order to a department. Restore up to 10 percentage points of department productivity and reduce panic by up to 5.",
    ap_cost: 20,
    target_type: "DEPT",
    suspicion_penalty: 0.02,
    apply(ctx) {
      const target = targetProfession(ctx);
      if (!target) return missingTarget();
      return {
        mutations: [
          { type: "profession_metric_delta", profession: target.name, field: "productivity", value: 0.10 },
          { type: "profession_metric_delta", profession: target.name, field: "panic_value", value: -0.05 },
          { type: "actor_metric_delta", field: "action_points", value: -(ctx.action.cost || 0) },
          suspicionDelta(ctx, 0.02),
        ],
        action_result: { executed: true, message: "已向" + target.name + "下达行政命令。" + productivityFeedback(target, 0.10) + " " + boundedFeedback("恐慌", target.panic_value, -0.05) },
      };
    },
  }),
  professionAction({
    id: "JUDICIAL_SEARCH_WARRANT",
    profession: "Judicial",
    label: "搜查令",
    description: "Serve a search warrant on a department to seize intel. Gain 1 fragment; target panic +3%.",
    ap_cost: 15,
    target_type: "DEPT",
    suspicion_penalty: 0.02,
    apply(ctx) {
      const target = targetProfession(ctx);
      if (!target) return missingTarget();
      const unknown = unknownFragmentsFrom(ctx, target.name);
      if (unknown.length === 0) {
        return { action_result: { executed: false, message: "搜查" + target.name + "没有发现新材料。" } };
      }
      const fragment = unknown[randomInt(unknown.length)];
      return {
        mutations: [
          { type: "actor_fragment_add", fragment },
          { type: "profession_metric_delta", profession: target.name, field: "panic_value", value: 0.03 },
          { type: "actor_metric_delta", field: "action_points", value: -(ctx.action.cost || 0) },
          suspicionDelta(ctx, 0.02),
        ],
        action_result: { executed: true, message: "搜查令已执行：从" + target.name + "取到「" + fragmentTitle(fragment) + "」（" + fragment + "）。" },
      };
    },
  }),
  professionAction({
    id: "JUDICIAL_ARREST",
    profession: "Judicial",
    label: "逮捕",
    description: "Arrest key figures in a department. Target loses up to 20 AP; target panic rises by up to 10 percentage points and population loyalty by up to 4.",
    ap_cost: 25,
    target_type: "DEPT",
    suspicion_penalty: 0.03,
    apply(ctx) {
      const target = targetProfession(ctx);
      if (!target) return missingTarget();
      return {
        mutations: [
          { type: "profession_metric_delta", profession: target.name, field: "action_points", value: -20 },
          { type: "profession_metric_delta", profession: target.name, field: "panic_value", value: 0.10 },
          { type: "cohort_ideology_delta_all", ideology: "loyalty", value: 0.04 },
          { type: "actor_metric_delta", field: "action_points", value: -(ctx.action.cost || 0) },
          suspicionDelta(ctx, 0.03),
        ],
        action_result: { executed: true, message: "已在" + target.name + "实施逮捕，法律的权威得到重申。" },
      };
    },
  }),
  professionAction({
    id: "IT_SURVEILLANCE",
    profession: "IT",
    label: "监视",
    description: "Use department surveillance to gain up to 15 percentage points of connection with the target.",
    ap_cost: 15,
    target_type: "DEPT",
    suspicion_penalty: 0,
    apply(ctx) {
      const target = targetProfession(ctx);
      if (!target) return missingTarget();
      return {
        mutations: [
          { type: "actor_connection_delta", connection_dept: target.name, value: 0.15 },
          { type: "actor_metric_delta", field: "action_points", value: -(ctx.action.cost || 0) },
        ],
        action_result: { executed: true, message: "已提交对" + target.name + "的监视报告。" + boundedFeedback("关系", actorConnectionTo(ctx, target.name), 0.15) },
      };
    },
  }),
  professionAction({
    id: "IT_COVER_UP",
    profession: "IT",
    label: "善后掩盖",
    description: "Erase 1–2 fragments from a department. Target panic rises by up to 5 percentage points; Safeguard risk rises by 3.",
    ap_cost: 25,
    target_type: "DEPT",
    suspicion_penalty: 0,
    apply(ctx) {
      const target = targetProfession(ctx);
      if (!target) return missingTarget();
      const known = (target.known_fragments || []).slice();
      if (known.length === 0) {
        return { action_result: { executed: false, message: target.name + " holds no records worth erasing." } };
      }
      const removeCount = randomFloat() < 0.5 ? 2 : 1;
      const fragments = [];
      const pool = known.slice();
      for (let i = 0; i < removeCount && pool.length > 0; i++) {
        const index = randomInt(pool.length);
        fragments.push(pool[index]);
        pool.splice(index, 1);
      }
      return {
        mutations: [
          ...fragments.map((fragment) => ({ type: "profession_fragment_remove", profession: target.name, fragment })),
          { type: "profession_metric_delta", profession: target.name, field: "panic_value", value: 0.05 },
          { type: "silo_metric_delta", metric: "safeguard_risk", value: 0.03 },
          { type: "actor_metric_delta", field: "action_points", value: -(ctx.action.cost || 0) },
        ],
        action_result: { executed: true, message: "已从" + target.name + "抹去记录：" + fragments.map(function (fragment) { return "「" + fragmentTitle(fragment) + "」（" + fragment + "）"; }).join("、") + "。安全风险在上升……" },
      };
    },
  }),
  professionAction({
    id: "POLICE_INTERROGATE",
    profession: "Police",
    label: "审讯",
    description: "Interrogate detainees from a department. Gain 1 fragment; target panic +5%.",
    ap_cost: 15,
    target_type: "DEPT",
    suspicion_penalty: 0.02,
    apply(ctx) {
      const target = targetProfession(ctx);
      if (!target) return missingTarget();
      const unknown = unknownFragmentsFrom(ctx, target.name);
      if (unknown.length === 0) {
        return { action_result: { executed: false, message: "审讯" + target.name + "没有得到新东西。" } };
      }
      const fragment = unknown[randomInt(unknown.length)];
      return {
        mutations: [
          { type: "actor_fragment_add", fragment },
          { type: "profession_metric_delta", profession: target.name, field: "panic_value", value: 0.05 },
          { type: "actor_metric_delta", field: "action_points", value: -(ctx.action.cost || 0) },
          suspicionDelta(ctx, 0.02),
        ],
        action_result: { executed: true, message: "审讯" + target.name + "，拿到关于 " + fragment + " 的情报。" },
      };
    },
  }),
  professionAction({
    id: "POLICE_CRACKDOWN",
    profession: "Police",
    label: "镇压",
    description: "Suppress a department by force. Reduce target panic by up to 15 percentage points, pro-foreign sentiment by up to 5, and productivity by up to 3.",
    ap_cost: 25,
    target_type: "DEPT",
    suspicion_penalty: 0.03,
    apply(ctx) {
      const target = targetProfession(ctx);
      if (!target) return missingTarget();
      return {
        mutations: [
          { type: "profession_metric_delta", profession: target.name, field: "panic_value", value: -0.15 },
          { type: "profession_metric_delta", profession: target.name, field: "productivity", value: -0.03 },
          { type: "cohort_ideology_delta_all", profession: target.name, ideology: "pro_foreign", value: -0.05 },
          { type: "actor_metric_delta", field: "action_points", value: -(ctx.action.cost || 0) },
          suspicionDelta(ctx, 0.03),
        ],
        action_result: { executed: true, message: "已在" + target.name + "实施镇压。" + productivityFeedback(target, -0.03) + " " + boundedFeedback("恐慌", target.panic_value, -0.15) },
      };
    },
  }),
  professionAction({
    id: "MEDICAL_TREAT",
    profession: "Medical",
    label: "社区巡诊",
    description: "Deploy medics to a department. Reduce target panic by up to 12 percentage points and restore up to 5 points of productivity.",
    ap_cost: 15,
    target_type: "DEPT",
    suspicion_penalty: 0.01,
    apply(ctx) {
      const target = targetProfession(ctx);
      if (!target) return missingTarget();
      return {
        mutations: [
          { type: "profession_metric_delta", profession: target.name, field: "panic_value", value: -0.12 },
          { type: "profession_metric_delta", profession: target.name, field: "productivity", value: 0.05 },
          { type: "actor_metric_delta", field: "action_points", value: -(ctx.action.cost || 0) },
          suspicionDelta(ctx, 0.01),
        ],
        action_result: { executed: true, message: "已向" + target.name + "派出医务人员。" + boundedFeedback("恐慌", target.panic_value, -0.12) + " " + productivityFeedback(target, 0.05) },
      };
    },
  }),
  professionAction({
    id: "MEDICAL_QUARANTINE",
    profession: "Medical",
    label: "隔离",
    description: "Quarantine a department for its own safety. Reduce target panic by up to 20 percentage points, productivity by up to 12, and pro-foreign sentiment by up to 4.",
    ap_cost: 20,
    target_type: "DEPT",
    suspicion_penalty: 0.02,
    apply(ctx) {
      const target = targetProfession(ctx);
      if (!target) return missingTarget();
      return {
        mutations: [
          { type: "profession_metric_delta", profession: target.name, field: "panic_value", value: -0.20 },
          { type: "profession_metric_delta", profession: target.name, field: "productivity", value: -0.12 },
          { type: "cohort_ideology_delta_all", profession: target.name, ideology: "pro_foreign", value: -0.04 },
          { type: "actor_metric_delta", field: "action_points", value: -(ctx.action.cost || 0) },
          suspicionDelta(ctx, 0.02),
        ],
        action_result: { executed: true, message: "已对" + target.name + "实施隔离。" + productivityFeedback(target, -0.12) + " " + boundedFeedback("恐慌", target.panic_value, -0.20) },
      };
    },
  }),
  professionAction({
    id: "SUPPLY_RATION",
    profession: "Supply",
    label: "配给调拨",
    description: "Reallocate stockpiles. Add +1000 to a chosen resource.",
    ap_cost: 15,
    target_type: "RESOURCE",
    suspicion_penalty: 0.01,
    apply(ctx) {
      const resource = ctx.action.resource_target;
      if (!resource) {
        return { action_result: { executed: false, message: "无效的资源目标。" } };
      }
      return {
        mutations: [
          { type: "resource_delta", resource, value: 1000 },
          { type: "actor_metric_delta", field: "action_points", value: -(ctx.action.cost || 0) },
          suspicionDelta(ctx, 0.01),
        ],
        action_result: { executed: true, message: "已完成配给调拨：+1000 " + resourceLabel(resource) + "。" },
      };
    },
  }),
  professionAction({
    id: "SUPPLY_SHELTER",
    profession: "Supply",
    label: "安置庇护",
    description: "Offer shelter through the Supply network. Reduce target panic by up to 10 percentage points, gain up to 15 points of connection and restore up to 5 points of productivity.",
    ap_cost: 20,
    target_type: "DEPT",
    suspicion_penalty: 0.01,
    apply(ctx) {
      const target = targetProfession(ctx);
      if (!target) return missingTarget();
      return {
        mutations: [
          { type: "profession_metric_delta", profession: target.name, field: "panic_value", value: -0.10 },
          { type: "profession_metric_delta", profession: target.name, field: "productivity", value: 0.05 },
          { type: "actor_connection_delta", connection_dept: target.name, value: 0.15 },
          { type: "actor_metric_delta", field: "action_points", value: -(ctx.action.cost || 0) },
          suspicionDelta(ctx, 0.01),
        ],
        action_result: { executed: true, message: "补给网已向" + target.name + "提供庇护。" + boundedFeedback("恐慌", target.panic_value, -0.10) + " " + boundedFeedback("关系", actorConnectionTo(ctx, target.name), 0.15) + " " + productivityFeedback(target, 0.05) },
      };
    },
  }),
  professionAction({
    id: "MECHANICAL_OVERHAUL",
    profession: "Mechanical",
    label: "设备大修",
    description: "Overhaul the silo machinery. Add 500 Energy and 200 Materials to stockpiles. Restore up to 5 percentage points of Mechanical productivity.",
    ap_cost: 15,
    target_type: "NONE",
    suspicion_penalty: 0.01,
    apply(ctx) {
      return {
        mutations: [
          { type: "resource_delta", resource: "Energy", value: 500 },
          { type: "resource_delta", resource: "Materials", value: 200 },
          { type: "profession_metric_delta", profession: ctx.actor.profession, field: "productivity", value: 0.05 },
          { type: "actor_metric_delta", field: "action_points", value: -(ctx.action.cost || 0) },
          suspicionDelta(ctx, 0.01),
        ],
        action_result: { executed: true, message: "机械检修完成：库存获得 500 能源与 200 材料。" + productivityFeedback(professionByName(ctx, ctx.actor.profession), 0.05) },
      };
    },
  }),
  professionAction({
    id: "MECHANICAL_PIPE_TAP",
    profession: "Mechanical",
    label: "私接管线",
    description: "Eavesdrop through the pipes that carry every whisper. Gain 1 fragment from a department.",
    ap_cost: 15,
    target_type: "DEPT",
    suspicion_penalty: 0.02,
    apply(ctx) {
      const target = targetProfession(ctx);
      if (!target) return missingTarget();
      const unknown = unknownFragmentsFrom(ctx, target.name);
      if (unknown.length === 0) {
        return { action_result: { executed: false, message: "管道里没有关于" + target.name + "的新消息。" } };
      }
      const fragment = unknown[randomInt(unknown.length)];
      return {
        mutations: [
          { type: "actor_fragment_add", fragment },
          { type: "actor_metric_delta", field: "action_points", value: -(ctx.action.cost || 0) },
          suspicionDelta(ctx, 0.02),
        ],
        action_result: { executed: true, message: "通过管道窃听，从" + target.name + "得知 " + fragment + "。" },
      };
    },
  }),
  professionAction({
    id: "MINES_DEEP_EXCAVATION",
    profession: "Mines",
    label: "深层开挖",
    description: "Push the mines deeper. Add 800 Materials to stockpiles and restore up to 5 percentage points of Mines productivity.",
    ap_cost: 15,
    target_type: "NONE",
    suspicion_penalty: 0.005,
    apply(ctx) {
      return {
        mutations: [
          { type: "resource_delta", resource: "Materials", value: 800 },
          { type: "profession_metric_delta", profession: ctx.actor.profession, field: "productivity", value: 0.05 },
          { type: "actor_metric_delta", field: "action_points", value: -(ctx.action.cost || 0) },
          suspicionDelta(ctx, 0.005),
        ],
        action_result: { executed: true, message: "深层挖掘完成：库存获得 800 材料。" + productivityFeedback(professionByName(ctx, ctx.actor.profession), 0.05) },
      };
    },
  }),
  professionAction({
    id: "MINES_TUNNEL_NETWORK",
    profession: "Mines",
    label: "巷道网络",
    description: "Spin a network through the lower tunnels. All commoner departments connection +10%, ideology +3%.",
    ap_cost: 20,
    target_type: "NONE",
    suspicion_penalty: 0.005,
    apply(ctx) {
      const mutations = [
        { type: "cohort_ideology_delta_all", class_type: "COMMONER", ideology: "pro_foreign", value: 0.03 },
        { type: "actor_metric_delta", field: "action_points", value: -(ctx.action.cost || 0) },
        suspicionDelta(ctx, 0.005),
      ];
      for (const profession of ctx.silo.professions || []) {
        if (profession.class_type === "COMMONER") {
          mutations.push({ type: "actor_connection_delta", connection_dept: profession.name, value: 0.10 });
        }
      }
      return {
        mutations,
        action_result: { executed: true, message: "隧道网络里流传着新的结盟与悄悄话。" },
      };
    },
  }),
  professionAction({
    id: "AGRICULTURAL_INTENSIVE_HARVEST",
    profession: "Agricultural",
    label: "抢收",
    description: "Work the hydroponics around the clock. Add 1500 Supplies to stockpiles and restore up to 8 percentage points of Agricultural productivity.",
    ap_cost: 15,
    target_type: "NONE",
    suspicion_penalty: 0.01,
    apply(ctx) {
      return {
        mutations: [
          { type: "resource_delta", resource: "Supplies", value: 1500 },
          { type: "profession_metric_delta", profession: ctx.actor.profession, field: "productivity", value: 0.08 },
          { type: "actor_metric_delta", field: "action_points", value: -(ctx.action.cost || 0) },
          suspicionDelta(ctx, 0.01),
        ],
        action_result: { executed: true, message: "集中收割完成：库存获得 1500 补给。" + productivityFeedback(professionByName(ctx, ctx.actor.profession), 0.08) },
      };
    },
  }),
  professionAction({
    id: "AGRICULTURAL_FIELD_GOSSIP",
    profession: "Agricultural",
    label: "田间打听",
    description: "Let rumors ripen in the fields. Gain 1 fragment from a department; target ideology +3%.",
    ap_cost: 10,
    target_type: "DEPT",
    suspicion_penalty: 0.015,
    apply(ctx) {
      const target = targetProfession(ctx);
      if (!target) return missingTarget();
      const unknown = unknownFragmentsFrom(ctx, target.name);
      if (unknown.length === 0) {
        return { action_result: { executed: false, message: "田里没有关于" + target.name + "的新消息。" } };
      }
      const fragment = unknown[randomInt(unknown.length)];
      return {
        mutations: [
          { type: "actor_fragment_add", fragment },
          { type: "cohort_ideology_delta_all", profession: target.name, ideology: "pro_foreign", value: 0.03 },
          { type: "actor_metric_delta", field: "action_points", value: -(ctx.action.cost || 0) },
          suspicionDelta(ctx, 0.015),
          // C8 搭载：田间闲聊是传闻的天然场合 (Go 权威侧掷骰/吸收)。
          { type: "faction_rumor_piggyback" },
        ],
        action_result: { executed: true, message: "谣言从田间传开，从" + target.name + "听说 " + fragment + "。" },
      };
    },
  }),
]);

function professionAction(def) {
  return {
    id: def.id,
    profession_action: def.id,
    profession: def.profession,
    label: def.label,
    description: def.description,
    ap_cost: def.ap_cost,
    target_type: def.target_type,
    duration_months: 1,
    suspicion_penalty: def.suspicion_penalty,
    apply: def.apply,
  };
}

function targetProfession(ctx) {
  return professionByName(ctx, ctx.action.target_dept || "");
}

function missingTarget() {
  return { action_result: { executed: false, message: "没有找到目标部门。" } };
}

// 资源键 → 玩家可读名。动作回执与界面资源面板用同一套中文名。
function resourceLabel(resource) {
  const labels = { Supplies: "补给", Energy: "能源", Materials: "材料", Food: "食物", Water: "水" };
  return labels[resource] || resource;
}

function allProfessionMutations(ctx, field, value) {
  return (ctx.silo.professions || []).map((profession) => ({
    type: "profession_metric_delta",
    profession: profession.name,
    field,
    value,
  }));
}

function boundedFeedback(label, current, delta) {
  const next = clampUnit(current + delta);
  if (next === current) {
    return label + (delta > 0 ? "已达上限。" : "已达下限。");
  }
  return label + (next > current ? "升至 " : "降至 ") + (next * 100).toFixed(1) + "%。";
}

function productivityFeedback(profession, delta) {
  if (!profession) return "";
  const supplies = profession.name === "Agricultural" || profession.name === "Supply";
  const produces = supplies || profession.name === "Mines" || profession.name === "Mechanical";
  return boundedFeedback(produces ? "产能系数" : "部门生产力评级", profession.productivity, delta);
}
