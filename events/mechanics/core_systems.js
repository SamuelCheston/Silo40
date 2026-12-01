defineMechanics([
  {
    id: "agent_update",
    event_type: "AGENT_UPDATE",
    apply(ctx) {
      const deltaYears = ctx.event.delta_years || 0;
      if (deltaYears <= 0 || !ctx.actor) {
        return {};
      }

      const mutations = [];
      const logs = [];

      if (ctx.actor.profession === "Medical" && randomFloat() < 0.2) {
        const known = {};
        (ctx.actor.known_fragments || []).forEach((fragment) => {
          known[fragment] = true;
        });
        const available = (ctx.all_fragments || []).filter((fragment) => !known[fragment]);
        if (available.length > 0) {
          const fragment = available[randomInt(available.length)];
          mutations.push({ type: "actor_fragment_add", fragment });
          // C8 搭载：诊疗听闻可能顺带听到派系传闻 (Go 权威侧掷骰/吸收)。
          mutations.push({ type: "faction_rumor_piggyback" });
          logs.push("[Medical Passive] " + ctx.actor.label + " overheard rumors about " + fragment + ".");
        }
      }

      // 政治威望全层派生 (24 篇 §2)：prestige = 50×(Ambition+Influence)。
      // 年度结算以期初威望为口径 (与 agent_stats 展示一致)，影响力演化
      // 只影响下一期。演化与 Go updateActorEconomy 同构：玩家由野心驱动
      // 增长，部门向 PowerLevel/10 收敛；RESIDENT 由 updateKeyResidents 独占。
      const ambition = ctx.actor.ambition || 0;
      const influence = ctx.actor.influence || 0;
      const prestige = 50 * (ambition + influence);
      if (ctx.actor.kind === "PLAYER") {
        const growth = (0.005 + ambition * 0.05) * deltaYears;
        mutations.push({ type: "actor_metric_delta", field: "influence", value: growth });
      } else if (ctx.actor.kind === "NPC") {
        const target = clamp((ctx.actor.power_level || 0) / 10, 0, 1);
        const next = clamp(influence + (target - influence) * 0.15 * deltaYears, 0, 1);
        mutations.push({ type: "actor_metric_set", field: "influence", value: next });
      }

      // AP 经济 (TODO(balance))：两个口径合并后的取值——
      // 1) 17-information-economy §3：流通动词 (成本 2–4) 必须可持续跑赢恒定淡忘，
      //    校准为年恢复 36 (~3/月)；
      // 2) 10 §7.4 拆台节奏：首档 60–75AP/4–6 月、covenant 累计 125–150AP/12–16 月，
      //    曾按 ~6–8/月 校准。
      // 合并裁决：取信息线的 36/年——FRACTURE / RULE_OF_LAW / 共证等可玩线
      // 的日历节奏都按该值标定 (拆台线在 84/年 下会把 FRACTURE 崩塌链打到
      // 124 年闸之前)。拆台日历目标 (§7.4 首档 4–6 月) 需在 36/年 下重新测量。
      // 开发期 AP 放开 (ADR-0023)：内容封版前玩家不被 AP 经济挡住。只放开
      // 玩家堡 (ActiveSiloID=1)；邻堡代理与部门 AP 保持原经济。开发值见
      // engine.DevPlayerInitialAP/DevPlayerAPPerYear/DevPlayerAPMax。
      // TODO(balance): 开发期放开值，非最终平衡；内容封版后统一回收。
      const isDevPlayer = ctx.silo && ctx.silo.id === 1;
      const apCap = isDevPlayer ? 10000 : 100;
      const apGainRate = isDevPlayer ? 120000 : 36 + prestige * 0.05;
      const nextAP = clamp(ctx.actor.action_points + apGainRate * deltaYears, 0, apCap);
      mutations.push({ type: "actor_metric_set", field: "action_points", value: nextAP });

      const nextSuspicion = Math.max(0, ctx.actor.suspicion_level - 0.05 * deltaYears);
      mutations.push({ type: "actor_metric_set", field: "suspicion_level", value: nextSuspicion });

      return { mutations, logs };
    },
  },
  {
    id: "resource_update",
    event_type: "RESOURCE_UPDATE",
    apply(ctx) {
      const deltaYears = ctx.event.delta_years || 0;
      if (deltaYears <= 0) {
        return {};
      }
      const metrics = ctx.silo.metrics || {};
      const resources = ctx.silo.resources || {};
      const professions = ctx.silo.professions || [];
      const totalPop = ctx.silo.total_population || 0;
      const isRebelling = (metrics.rebellion || 0) > 0.7;

      // Average floor stability of a zone (1.0 for a pristine silo; missing
      // floor data degrades to 1.0 so the mechanic stays neutral).
      function zoneStability(zone) {
        const floors = ctx.silo.floors || [];
        let total = 0;
        let count = 0;
        for (const floor of floors) {
          if (floor.zone !== zone) {
            continue;
          }
          total += typeof floor.stability === "number" ? floor.stability : 1;
          count += 1;
        }
        return count > 0 ? total / count : 1;
      }

      function efficiency(name) {
        const profession = professionByName(ctx, name);
        if (!profession) {
          return 0;
        }
        // Structural stability scales zone production: factor 1.0 at
        // stability 1.0, 0.5 at stability 0.
        const stabilityFactor = 0.5 + 0.5 * zoneStability(profession.zone);
        const productivity = typeof profession.productivity === "number"
          ? clampUnit(profession.productivity)
          : 1;
        return (isRebelling ? 0.3 : 1.0) * (profession.population || 0) * stabilityFactor * productivity;
      }

      const prodRate = 4.5;
      const perCapita = { Supplies: 1.0, Energy: 1.0, Materials: 1.0 };

      const energyProdRate = prodRate * perCapita.Energy * efficiency("Mechanical");
      const energyConsPopRate = perCapita.Energy * totalPop;
      const materialsProdRate = prodRate * perCapita.Materials * efficiency("Mines");
      const materialsConsPopRate = perCapita.Materials * totalPop;
      const agriCapacityRate = prodRate * perCapita.Supplies * efficiency("Agricultural");
      const supplyCapacityRate = prodRate * perCapita.Supplies * efficiency("Supply");
      const suppliesConsPopRate = perCapita.Supplies * totalPop;

      const energyAvailable = Math.max(0, (resources.Energy || 0) / deltaYears + energyProdRate - energyConsPopRate);
      const actualAgriSuppliesProd = Math.min(agriCapacityRate, energyAvailable);
      const materialsAvailable = Math.max(0, (resources.Materials || 0) / deltaYears + materialsProdRate - materialsConsPopRate);
      const actualSupplySuppliesProd = Math.min(supplyCapacityRate, materialsAvailable);

      const energyNet = energyProdRate - energyConsPopRate - actualAgriSuppliesProd;
      const materialsNet = materialsProdRate - materialsConsPopRate - actualSupplySuppliesProd;
      const suppliesNet = actualAgriSuppliesProd + actualSupplySuppliesProd - suppliesConsPopRate;

      return {
        mutations: [
          { type: "resource_net_balance_set", resource: "Energy", value: energyNet },
          { type: "resource_net_balance_set", resource: "Materials", value: materialsNet },
          { type: "resource_net_balance_set", resource: "Supplies", value: suppliesNet },
          { type: "resource_delta", resource: "Energy", value: energyNet * deltaYears },
          { type: "resource_delta", resource: "Materials", value: materialsNet * deltaYears },
          { type: "resource_delta", resource: "Supplies", value: suppliesNet * deltaYears },
        ],
      };
    },
  },
  {
    id: "ideology_update",
    event_type: "IDEOLOGY_UPDATE",
    apply(ctx) {
      const deltaYears = ctx.event.delta_years || 0;
      if (deltaYears <= 0) {
        return {};
      }
      const mutations = [];
      const stability = ctx.silo.metrics.cohesion || 0;

      for (const cohort of ctx.silo.cohorts || []) {
        const profession = (ctx.silo.professions || []).find((item) => item.id === cohort.profession_id);
        if (!profession) {
          continue;
        }
        let drift = 0;
        if ((profession.panic_value || 0) > 0.3 && stability < 0.5) {
          drift += profession.panic_value * (1.0 - stability) * deltaYears * 0.01;
        }
        if ((profession.panic_value || 0) > 0) {
          drift += profession.panic_value * 0.10 * deltaYears;
        }
        if (drift !== 0) {
          // 思潮轴修复 (13-ideology-axes §0.2, 17-information-economy §修复C):
          // 恐慌推向闭守与排外，不产生开放。旧单轴口径把恐慌漂成 pro_foreign，
          // 使零操作局靠恐慌漂移拿到开放快照获胜；按既定设计改为漂向忠诚。
          mutations.push({
            type: "cohort_ideology_delta",
            ideology: "loyalty",
            int_value: cohort.id,
            value: drift,
          });
        }
      }

      if ((ctx.silo.traits || []).includes("psychoactive_meds")) {
        const itDept = professionByName(ctx, "IT");
        if (itDept) {
          for (const cohort of ctx.silo.cohorts || []) {
            const profession = (ctx.silo.professions || []).find((item) => item.id === cohort.profession_id);
            if (!profession || profession.name === "IT") {
              continue;
            }
            const target = (itDept.ideologies || {});
            const current = cohort.ideologies || {};
            for (const key of Object.keys(target)) {
              const diff = (target[key] || 0) - (current[key] || 0);
              if (diff !== 0) {
                mutations.push({
                  type: "cohort_ideology_delta",
                  ideology: key,
                  int_value: cohort.id,
                  value: diff * 0.05 * deltaYears,
                });
              }
            }
          }
        }
      }

      for (const profession of ctx.silo.professions || []) {
        if ((profession.panic_value || 0) > 0) {
          mutations.push({
            type: "profession_metric_set",
            profession: profession.name,
            field: "panic_value",
            value: Math.max(0, profession.panic_value - profession.panic_value * 0.10 * deltaYears),
          });
        }
      }

      mutations.push({ type: "sync_profession_ideologies_from_cohorts" });
      return { mutations };
    },
  },
  {
    id: "metrics_update",
    event_type: "METRICS_UPDATE",
    apply(ctx) {
      const deltaYears = ctx.event.delta_years || 0;
      if (deltaYears <= 0) {
        return {};
      }
      const metrics = ctx.silo.metrics || {};
      const mutations = [];

      mutations.push({
        type: "silo_metric_delta",
        metric: "event_trigger",
        value: (1.0 - (metrics.cohesion || 0)) * deltaYears * 0.1,
      });

      let totalInf = 0;
      let weightedCohesion = 0;
      let radicalInf = 0;
      for (const faction of ctx.silo.factions || []) {
        totalInf += faction.influence || 0;
        weightedCohesion += (faction.cohesion || 0) * (faction.influence || 0);
        if ((faction.cohesion || 0) < 0.4) {
          radicalInf += (faction.influence || 0) * (0.4 - (faction.cohesion || 0));
        }
      }

      let rebellion = metrics.rebellion || 0;
      if (totalInf > 0) {
        const cohesion = weightedCohesion / totalInf;
        mutations.push({ type: "silo_metric_set", metric: "cohesion", value: cohesion });
        // legitimacy（市长个人正统性）不是凝聚力的派生值：它由离散写入
        // （内容效果、跨堡行动、谈判层、18 号链）与月度叛乱侵蚀
        // （引擎 runMonthlyPoliticalDispatch）维护。此处曾把它覆写为
        // 凝聚力，导致所有增减活不过一个月——禁止在月度指标更新里碰它。
        const stressFactor = radicalInf / totalInf;
        if (stressFactor > 0.05) {
          rebellion += (stressFactor - 0.05) * deltaYears * 0.1;
        } else {
          rebellion -= 0.02 * deltaYears;
        }
      }
      mutations.push({ type: "silo_metric_set", metric: "rebellion", value: clampUnit(rebellion) });

      let totalRel = 0;
      let relCount = 0;
      const relationProfessions = (ctx.silo.professions || []).slice().sort((a, b) => {
        if (a.id !== b.id) return a.id - b.id;
        return String(a.name).localeCompare(String(b.name));
      });
      for (const profession of relationProfessions) {
        const relations = profession.relations || {};
        for (const key of Object.keys(relations).sort()) {
          totalRel += relations[key] || 0;
          relCount += 1;
        }
      }
      if (relCount > 0) {
        mutations.push({
          type: "silo_metric_set",
          metric: "dept_tension",
          value: 1.0 - totalRel / relCount,
        });
      }

      let deathRate = 0.001;
      for (const value of Object.values(ctx.silo.resources || {})) {
        if (value <= 0) {
          deathRate += 0.05;
        }
      }
      // Degraded structural stability costs lives: neutral above 0.8, up to
      // +0.20/year extra mortality at stability 0.
      const floors = ctx.silo.floors || [];
      if (floors.length > 0) {
        let stabilityTotal = 0;
        for (const floor of floors) {
          stabilityTotal += typeof floor.stability === "number" ? floor.stability : 1;
        }
        const avgStability = stabilityTotal / floors.length;
        if (avgStability < 0.8) {
          deathRate += (0.8 - avgStability) * 0.25;
        }
      }
      if ((metrics.rebellion || 0) > 0.8) {
        deathRate += ((metrics.rebellion || 0) - 0.8) * 0.2;
      }
      const deaths = Math.floor((ctx.silo.total_population || 0) * deathRate * deltaYears);
      if (deaths > 0) {
        mutations.push({ type: "apply_population_deaths", int_value: deaths });
      }
      mutations.push({ type: "refresh_profession_population_from_cohorts" });
      return { mutations };
    },
  },
  {
    id: "victory_check",
    event_type: "VICTORY_CHECK",
    apply(ctx) {
      // G9 semantics (ending system 12 §6.2): hard failures settle immediately
      // in P0 order (DEATH facts first, then AGENT_COMPROMISED); historical
      // triggers only REQUEST the terminal evaluation, which the service-side
      // arbitration may accept, redirect, or reject (continue simulating).
      const silo = ctx.silo || {};
      const metrics = silo.metrics || {};
      const actor = ctx.actor || {};

      if ((metrics.safeguard_risk || silo.safeguard_risk || 0) >= 1.0) {
        return {
          mutations: [{
            type: "victory_status_set",
            field: "DEATH",
            bool_value: false,
            text: "1 号远程启动了终止程序。致命毒剂经分层输送管网泵入驻地地堡，全堡被彻底清洗。",
          }],
        };
      }

      if ((silo.total_population || 0) <= 0) {
        return {
          mutations: [{
            type: "victory_status_set",
            field: "DEATH",
            bool_value: false,
            text: "地堡内已无生命迹象。曾经熙攘的分层街市，沦为了一座寂静的坟墓。",
          }],
        };
      }

      if ((actor.suspicion_level || 0) >= 1.0) {
        return {
          mutations: [{
            type: "victory_status_set",
            field: "AGENT_COMPROMISED",
            bool_value: false,
            text: "一次次行动留下的痕迹终于被串了起来。你的特工身份彻底暴露，司法部已经下达逮捕令。",
          }],
        };
      }

      if ((silo.professions || []).length > 0) {
        // INFORMATION 结构桥 (改读渗透成熟态，与仲裁侧
        // allDepartmentsHoldFragments 对齐)：每个部门须持有至少
        // information_gate_fact_count 个已成熟事实 (B 连续 >= 0.30 (qual_rumor)
        // 满渗透月数)。门槛从 Go 侧 InformationConfig.GateFactCount 注入
        // (ctx.information_gate_fact_count)，脚本不写死数字；QualRumor 与
        // PermeationMonths 同属 engine.InformationConfig。
        // 成熟粘性不回退：B 可以淡忘，证据不收回。
        // leak:/faction: 是感知情报，不计入证据门槛 (与 MaturedFactCount 同口径)。
        // 门槛从 Go 侧 InformationConfig.GateFactCount 注入
        // (ctx.information_gate_fact_count)。fail-closed：注入缺失/非法时
        // 不发请求，避免 NaN 比较让"0 条成熟"也放行、开局首次评估就落下结局。
        const informationGate = Number(ctx.information_gate_fact_count);
        let beliefGate = Number.isFinite(informationGate) && informationGate > 0;
        for (const profession of silo.professions) {
          let matured = 0;
          for (const belief of profession.beliefs || []) {
            const factID = String(belief.fact_id || "");
            if (belief.matured && !factID.startsWith("leak:") && !factID.startsWith("faction:")) {
              matured += 1;
            }
          }
          if (matured < informationGate) {
            beliefGate = false;
            break;
          }
        }
        if (beliefGate) {
          return {
            mutations: [{
              type: "victory_status_set",
              field: "INFORMATION",
              bool_value: true,
              text: "终局评估请求：跨部门公共事实达成。是否成立《共证》由资格与加权仲裁决定。",
            }],
          };
        }
      }

      if (silo.pact_locked) {
        return {
          mutations: [{
            type: "victory_status_set",
            field: "RULE_OF_LAW",
            bool_value: true,
            text: "终局评估请求：公开约章已经锁定。是否成立《公议》须经统一资格与加权仲裁。",
          }],
        };
      }

      if (silo.silo1_destroyed) {
        return {
          mutations: [{
            type: "victory_status_set",
            field: "TIME",
            bool_value: true,
            text: "终局评估请求：一号地堡覆灭事实成立。是否成立《无人裁决》须经覆灭前夕思潮闸与加权仲裁。",
          }],
        };
      }

      // PERSONAL_RULE 自足入口 (结局体系 12 §6.2)：不再只搭别的终局请求
      // 的便车。条件须与 weighted_endings.go personalRuleEligible 及
      // engine.DefaultAuthorityConfig() 同口径：MayorOpenW=30 /
      // MayorMinLegitimacy=0.35 / PersonalRuleMinObedience=0.60，
      // Judicial 未回到 IT。
      if ((silo.mayor_holder_resident_id || 0) !== 0 &&
          (silo.authority_w || 0) <= 30 &&
          (metrics.legitimacy || 0) >= 0.35 &&
          (silo.police_obedience || 0) >= 0.60 &&
          String(silo.judicial_regime || "") !== "IT") {
        return {
          mutations: [{
            type: "victory_status_set",
            field: "PERSONAL_RULE",
            bool_value: true,
            text: "终局评估请求：具名 Mayor 已实际接管秩序。是否成立《人治》须经统一资格与加权仲裁。",
          }],
        };
      }

      if ((metrics.rebellion || 0) >= 1.0) {
        return {
          mutations: [{
            type: "victory_status_set",
            field: "REBELLION",
            bool_value: true,
            text: "终局评估请求：叛乱达到顶点。高叛乱不等于《越岭》，须有实际逃离并存续的群体。",
          }],
        };
      }

      // EXCLUSIONIST 自足入口 (结局体系 12 §6.3)：玩家已用 MAYOR_ALLY_BYPASS
      // 主动放弃公开秩序承接，内容链 mayor_bypass_drift 已点火；若封闭秩序
      // 仍主导，就请求一次加权评估。条件与 Go 兜底 closedOrderDominant 同口径：
      // 人口加权 loyalty > pro_foreign。不读任何日历。
      if (silo.public_order_vacuum) {
        let loyalty = 0;
        let proForeign = 0;
        let weight = 0;
        for (const cohort of silo.cohorts || []) {
          const count = Number(cohort.count) || 0;
          if (count <= 0) continue;
          const ideologies = cohort.ideologies || {};
          const l = Math.max(0, Math.min(1, Number(ideologies.loyalty) || 0));
          const p = Math.max(0, Math.min(1, Number(ideologies.pro_foreign) || 0));
          loyalty += l * count;
          proForeign += p * count;
          weight += count;
        }
        if (weight > 0 && loyalty / weight > proForeign / weight) {
          return {
            mutations: [{
              type: "victory_status_set",
              field: "EXCLUSIONIST",
              bool_value: true,
              text: "终局评估请求：公开秩序无人承接，常态硬化已成事实。是否成立《深闭》须经统一资格与加权仲裁。",
            }],
          };
        }
      }

      return {};
    },
  },
]);
