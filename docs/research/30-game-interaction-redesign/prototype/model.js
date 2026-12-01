/* 纯逻辑层：不碰 DOM，可在 node 里直接跑。所有随机都来自同一个 seed。 */
(function () {
  const DATA = typeof require !== "undefined" ? require("./data.js") : window.ProtoData;
  const KEYS = ["legit", "rebellion", "supply", "suspicion"];
  const SLOT_LIMIT = 3;
  const BAND_P = { 高: 0.9, 中: 0.7, 低: 0.5 };
  const METER_NAME = { legit: "合法性", rebellion: "叛乱", supply: "补给", suspicion: "猜忌" };

  function makeRng(seed) {
    let s = (seed >>> 0) || 1;
    return function () {
      s = (Math.imul(s, 1664525) + 1013904223) >>> 0;
      return s / 4294967296;
    };
  }

  function shuffle(arr, rng) {
    const out = arr.slice();
    for (let i = out.length - 1; i > 0; i--) {
      const j = Math.floor(rng() * (i + 1));
      const t = out[i]; out[i] = out[j]; out[j] = t;
    }
    return out;
  }

  function clamp(v) { return Math.max(0, Math.min(100, v)); }

  function round1(v) { return Math.round(v * 10) / 10; }

  function effectsText(effects) {
    return KEYS.filter((k) => effects && effects[k]).map((k) => `${METER_NAME[k]} ${effects[k] > 0 ? "+" : ""}${effects[k]}`).join(" · ");
  }

  function deltasText(deltas) {
    const parts = KEYS.filter((k) => deltas && Math.abs(deltas[k]) >= 0.5)
      .map((k) => `${METER_NAME[k]} ${deltas[k] > 0 ? "+" : ""}${round1(deltas[k])}`);
    return parts.length ? parts.join(" · ") : "没有明显变化";
  }

  function createRun(seed) {
    const run = {
      seed: (seed >>> 0) || 12213,
      month: 1,
      year: 122,
      meters: { legit: 70, rebellion: 15, supply: 55, suspicion: 5 },
      slots: SLOT_LIMIT,
      selected: {},
      deck: [],
      deckPos: 0,
      cards: [],
      pending: [],
      dept: {},
      tags: { charter: 0, evidence: 0, relief: 0 },
      lastResolution: null,
      ended: null,
      history: []
    };
    run._rng = makeRng(run.seed);
    run.deck = shuffle(DATA.CARDS.map((c) => c.id), run._rng);
    DATA.DEPT_DEFS.forEach((d) => {
      run.dept[d.id] = { alertness: 0, imprint: 0, lastAction: "", occupied: false };
    });
    drawCards(run);
    return run;
  }

  function drawCards(run) {
    const n = run.month % 4 === 0 ? 4 : 3;
    const picked = [];
    let guard = 0;
    while (picked.length < n && guard < 200) {
      guard++;
      if (run.deckPos >= run.deck.length) {
        run.deck = shuffle(run.deck, run._rng);
        run.deckPos = 0;
      }
      const id = run.deck[run.deckPos++];
      if (!picked.includes(id)) picked.push(id);
    }
    run.cards = picked.map((id) => DATA.CARDS.find((c) => c.id === id));
  }

  function findCard(run, cardId) { return run.cards.find((c) => c.id === cardId); }
  function findOption(card, optId) { return card && card.options.find((o) => o.id === optId); }

  function selectedCount(run) { return Object.keys(run.selected).length; }

  function deptUsedBy(run, deptId, exceptCardId) {
    for (const cardId of Object.keys(run.selected)) {
      if (cardId === exceptCardId) continue;
      const card = findCard(run, cardId);
      const opt = findOption(card, run.selected[cardId]);
      if (opt && opt.dept === deptId) return cardId;
    }
    return null;
  }

  function canSelect(run, cardId, optId) {
    if (run.ended || run.lastResolution) return { ok: false, reason: "本月已结算" };
    const card = findCard(run, cardId);
    const opt = findOption(card, optId);
    if (!card || !opt) return { ok: false, reason: "无效选项" };
    if (opt.ignore || !opt.dept) return { ok: false, reason: "搁置不是一个指令" };
    if (run.selected[cardId] === optId) return { ok: false, reason: "已经选了这一项" };
    const replacing = Boolean(run.selected[cardId]);
    if (!replacing && selectedCount(run) >= run.slots) return { ok: false, reason: "本月指令已用完" };
    const used = deptUsedBy(run, opt.dept, cardId);
    if (used) {
      const other = findCard(run, used);
      return { ok: false, reason: `该部门已被《${other ? other.title : "另一件事"}》占用` };
    }
    return { ok: true };
  }

  function refreshOccupancy(run) {
    Object.keys(run.dept).forEach((id) => { run.dept[id].occupied = false; });
    Object.keys(run.selected).forEach((cardId) => {
      const opt = findOption(findCard(run, cardId), run.selected[cardId]);
      if (opt && opt.dept && run.dept[opt.dept]) run.dept[opt.dept].occupied = true;
    });
  }

  function selectOption(run, cardId, optId) {
    const check = canSelect(run, cardId, optId);
    if (!check.ok) return check;
    run.selected[cardId] = optId;
    refreshOccupancy(run);
    return { ok: true };
  }

  function withdraw(run, cardId) {
    if (run.lastResolution || run.ended) return { ok: false, reason: "本月已结算" };
    delete run.selected[cardId];
    refreshOccupancy(run);
    return { ok: true };
  }

  function applyEffects(run, effects, scale, deltas) {
    KEYS.forEach((k) => {
      const raw = (effects && effects[k]) || 0;
      if (!raw) return;
      const v = raw * scale;
      run.meters[k] = clamp(run.meters[k] + v);
      deltas[k] += v;
    });
  }

  function resolveMonth(run) {
    if (run.ended) return { beats: [], deltas: {}, ending: run.ended };
    if (run.lastResolution) return run.lastResolution;

    const rng = run._rng;
    const beats = [];
    const deltas = { legit: 0, rebellion: 0, supply: 0, suspicion: 0 };
    const monthLabel = `${run.year} 年 ${run.month} 月`;

    run.cards.forEach((card) => {
      const opt = findOption(card, run.selected[card.id]);
      if (opt && !opt.ignore) {
        const p = BAND_P[opt.band] || 0.7;
        const success = rng() < p;
        const scale = success ? 1 : 0.4;
        applyEffects(run, opt.effects, scale, deltas);
        [opt.tag, opt.tag2].forEach((t) => {
          if (t && run.tags[t] !== undefined) run.tags[t] += 1;
        });
        const st = run.dept[opt.dept];
        if (st) {
          st.alertness = Math.min(5, st.alertness + (success ? 1 : 2));
          st.imprint = Math.min(1, round1(st.imprint + 0.2));
          st.lastAction = opt.label;
        }
        let queue = null;
        if (opt.delay && success) {
          queue = {
            dueMonth: run.month + opt.delay.months,
            title: opt.delay.title,
            desc: opt.delay.desc,
            effects: opt.delay.effects,
            sourceAction: opt.label,
            sourceCard: card.title
          };
          run.pending.push(queue);
        }
        if (!success) {
          run.meters.suspicion = clamp(run.meters.suspicion + 2);
          deltas.suspicion += 2;
        }
        const who = DATA.DEPT_DEFS.find((d) => d.id === opt.dept);
        const effText = effectsText({
          legit: Math.round((opt.effects.legit || 0) * scale),
          rebellion: Math.round((opt.effects.rebellion || 0) * scale),
          supply: Math.round((opt.effects.supply || 0) * scale),
          suspicion: Math.round((opt.effects.suspicion || 0) * scale)
        });
        beats.push({
          type: success ? "ok" : "fail",
          actor: who ? who.npc : "有人",
          title: card.title,
          text: success
            ? `你让${who ? who.npc : "有人"}去${opt.label}。${opt.desc}。${effText || "局势没有立刻变化"}。`
            : `${who ? who.npc : "有人"}失手了：${opt.label}没有办成。${effText || "留下了一点痕迹"}，另外多了猜忌 +2。`,
          queue: queue ? `→ ${opt.delay.months} 个月后：${opt.delay.title}（${opt.delay.desc}）` : ""
        });
      } else {
        const ig = card.options.find((o) => o.ignore) || { effects: { rebellion: 2 } };
        applyEffects(run, ig.effects, 1, deltas);
        beats.push({
          type: "idle",
          actor: "",
          title: card.title,
          text: `《${card.title}》无人处理：${ig.desc}。${effectsText(ig.effects)}。`
        });
      }
    });

    // 到期回执：本月该回来的东西
    const due = run.pending.filter((p) => p.dueMonth === run.month);
    run.pending = run.pending.filter((p) => p.dueMonth !== run.month);
    due.forEach((p) => {
      applyEffects(run, p.effects, 1, deltas);
      beats.push({
        type: "due",
        actor: "",
        title: p.title,
        text: `${p.title}到期：${p.desc}。来源是「${p.sourceAction}」。${effectsText(p.effects)}。`
      });
    });

    // 未被指派的部门自己动一次
    const free = DATA.DEPT_DEFS.filter((d) => !run.dept[d.id].occupied);
    if (free.length) {
      const pick = free[Math.floor(rng() * free.length)];
      const auto = DATA.AUTO[pick.id];
      if (auto) {
        applyEffects(run, auto.effects, 1, deltas);
        beats.push({
          type: "auto",
          actor: pick.npc,
          title: pick.name,
          text: `${pick.npc}自行其是：${auto.text}。${effectsText(auto.effects)}。`
        });
      }
    }

    // 每月底的环境漂移
    const drift = { legit: -1, rebellion: 1, supply: -4 };
    if (run.meters.supply < 25) { drift.legit -= 2; drift.rebellion += 2; }
    applyEffects(run, drift, 1, deltas);
    beats.push({
      type: "drift",
      actor: "",
      title: "月末",
      text: `地堡照常消耗：补给继续下滑，合法性被磨损，叛乱在底层积一点。${effectsText(drift)}。`
    });

    KEYS.forEach((k) => { run.meters[k] = clamp(run.meters[k]); });

    let ending = null;
    if (run.meters.legit <= 5) ending = "deep";
    else if (run.meters.rebellion >= 90) ending = "fault";
    else if (run.meters.suspicion >= 90) ending = "purge";
    else if (run.meters.supply <= 0) ending = "famine";
    else if (run.month >= 12) {
      const charter = run.tags.charter;
      if (charter >= 2 && run.meters.legit >= 50) ending = "council";
      else if (run.meters.legit >= 40) ending = "personal";
      else if (run.meters.suspicion >= 55) ending = "deep";
      else ending = "personal";
    }

    run.ended = ending;
    run.lastResolution = {
      monthLabel,
      beats,
      deltas,
      ending,
      charter: run.tags.charter,
      evidence: run.tags.evidence,
      relief: run.tags.relief
    };
    run.history.push({
      month: run.month,
      meters: JSON.parse(JSON.stringify(run.meters)),
      ending
    });
    return run.lastResolution;
  }

  function advanceMonth(run) {
    if (run.ended) return;
    run.lastResolution = null;
    run.month += 1;
    run.selected = {};
    refreshOccupancy(run);
    run.cards = [];
    drawCards(run);
  }

  function statusOf(run, deptId) {
    const st = run.dept[deptId];
    if (!st) return "稳定";
    if (st.occupied) return "被占用";
    if (st.alertness >= 3) return "戒备";
    if (st.alertness >= 1) return "紧张";
    return "稳定";
  }

  function endingRoster(run, endingKey) {
    const fate = {
      council: "他把这件事写进了记录，签名时没有犹豫。",
      personal: "他替你挡下了一次追责。",
      deep: "清查时他选择了沉默。",
      fault: "他最后站在了楼梯的另一边。",
      purge: "他把你的名字从自己的记录里划掉了。",
      famine: "他把最后一份配给留给了别人。"
    }[endingKey] || "";
    return DATA.DEPT_DEFS.filter((d) => run.dept[d.id].imprint > 0).map((d) => ({
      npc: d.npc,
      dept: d.name,
      action: run.dept[d.id].lastAction || "没有留下具体指令",
      imprint: run.dept[d.id].imprint,
      fate
    }));
  }

  function snapshot(run) {
    return JSON.stringify({
      seed: run.seed,
      month: run.month,
      year: run.year,
      meters: run.meters,
      selected: run.selected,
      cards: run.cards.map((c) => c.id),
      pending: run.pending,
      dept: run.dept,
      ended: run.ended
    });
  }

  const api = {
    SLOT_LIMIT,
    BAND_P,
    METER_NAME,
    KEYS,
    createRun,
    canSelect,
    selectOption,
    withdraw,
    resolveMonth,
    advanceMonth,
    statusOf,
    endingRoster,
    snapshot,
    effectsText,
    deltasText,
    selectedCount
  };
  if (typeof module !== "undefined" && module.exports) module.exports = api;
  if (typeof window !== "undefined") window.ProtoModel = api;
})();
