/* 界面层：只读 run 与 model 的纯函数，不自己掷骰。 */
(function () {
  const M = window.ProtoModel;
  const D = window.ProtoData;
  let run = null;
  let modalDept = null;

  const $ = (sel) => document.querySelector(sel);
  const esc = (s) => String(s == null ? "" : s)
    .replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;");

  function meterMeta(key, v) {
    if (key === "legit") return v >= 65 ? ["稳定", "ok"] : v >= 40 ? ["摇晃", "warn"] : ["危险", "bad"];
    if (key === "rebellion") return v <= 25 ? ["低", "ok"] : v <= 50 ? ["抬头", "warn"] : ["失控", "bad"];
    if (key === "supply") return v >= 50 ? ["充足", "ok"] : v >= 25 ? ["下滑", "warn"] : ["见底", "bad"];
    return v <= 20 ? ["低", "ok"] : v <= 45 ? ["有耳", "warn"] : ["盯上", "bad"];
  }

  function chipClass(key, v) {
    const good = key === "legit" || key === "supply" ? v > 0 : v < 0;
    return good ? "chip teal" : "chip neg";
  }

  function chips(effects) {
    return M.KEYS.filter((k) => effects && effects[k])
      .map((k) => `<span class="${chipClass(k, effects[k])}">${M.METER_NAME[k]} ${effects[k] > 0 ? "+" : ""}${effects[k]}</span>`)
      .join("");
  }

  function findCard(cardId) { return run.cards.find((c) => c.id === cardId); }
  function optOf(card, optId) { return card && card.options.find((o) => o.id === optId); }

  function render() {
    renderHeader();
    renderSeats();
    renderAgenda();
    renderFuture();
    renderOverlay();
    $("#seedLine").textContent = `种子 ${run.seed} · 同一颗种子 + 同一串选择，必然同一局`;
  }

  function renderHeader() {
    const m = run.meters;
    const meters = [
      ["legit", "合法性"], ["rebellion", "叛乱"], ["supply", "补给"], ["suspicion", "猜忌"]
    ].map(([k, name]) => {
      const [label, cls] = meterMeta(k, m[k]);
      return `<div class="meter ${cls}">
        <div class="row"><span>${name}</span><b>${label} ${Math.round(m[k])}</b></div>
        <div class="bar"><i style="width:${Math.round(m[k])}%"></i></div>
      </div>`;
    }).join("");
    const used = M.selectedCount(run);
    const pips = Array.from({ length: run.slots }, (_, i) => `<span class="pip ${i < used ? "on" : ""}"></span>`).join("");
    $("#topbar").innerHTML = `
      <div class="datename">
        <span class="date">${run.year} 年 ${run.month} 月</span>
        <span class="place">13 号地堡</span>
        <span class="arch">裂隙</span>
      </div>
      <div class="meters">${meters}</div>
      <div class="slotbar"><span>本月指令</span><div class="pips">${pips}</div><span>${used}/${run.slots}</span></div>
      <div class="seedbox">
        <span>种子</span><input id="seedInput" type="text" value="${run.seed}" />
        <button data-act="restart">重开</button>
      </div>`;
  }

  function renderSeats() {
    const rows = D.DEPT_DEFS.map((d) => {
      const st = run.dept[d.id];
      const status = M.statusOf(run, d.id);
      const cls = st.occupied ? "busy" : st.alertness >= 2 ? "alert" : "";
      const imprint = st.imprint > 0 ? `<span class="imprint">印记 ${st.imprint.toFixed(1)}</span>` : "";
      return `<div class="seat ${cls}" data-act="seat" data-dept="${d.id}" title="点击查看 ${esc(d.npc)} 的状态">
        <span class="name">${esc(d.name)}</span>
        <span class="tag">${status}</span>
        <span class="npc">${esc(d.npc)}</span>
        <span class="need">${esc(st.lastAction ? `上次：${st.lastAction}` : d.need)}</span>
        ${imprint}
      </div>`;
    }).join("");
    $("#seats").innerHTML = `
      <div class="section-head"><h2>议事桌</h2><span>九个座位</span></div>
      <div class="seats">${rows}</div>`;
  }

  function optHtml(card, opt) {
    const isSel = run.selected[card.id] === opt.id;
    const check = M.canSelect(run, card.id, opt.id);
    const disabled = !isSel && !check.ok;
    const reason = disabled ? `<div class="why">${esc(check.reason)}</div>` : "";
    const delay = opt.delay ? `<span class="chip">延后：${esc(opt.delay.title)}</span>` : "";
    return `<button class="opt ${isSel ? "selected" : ""}" data-act="select" data-card="${card.id}" data-opt="${opt.id}" ${disabled ? "disabled" : ""}>
      <span class="line1"><span class="label">${esc(opt.label)}</span><span class="band">把握 ${esc(opt.band)}</span></span>
      <span class="who">${esc(opt.desc)}</span>
      <span class="eff">${chips(opt.effects)}${delay}</span>
      ${reason}
    </button>`;
  }

  function renderAgenda() {
    const cards = run.cards.map((card) => {
      const selId = run.selected[card.id];
      const selOpt = optOf(card, selId);
      const picked = selOpt ? `<div class="picked"><span>已交付：<b>${esc(selOpt.label)}</b> · ${esc((D.DEPT_DEFS.find((d) => d.id === selOpt.dept) || {}).npc || "")}</span><button class="ghost" data-act="withdraw" data-card="${card.id}">撤回</button></div>` : "";
      const opts = card.options.filter((o) => !o.ignore).map((o) => optHtml(card, o)).join("");
      const ig = card.options.find((o) => o.ignore);
      const ignoreLine = ig && !selOpt ? `<div class="ignore-line"><span>不处理：${esc(ig.desc)}</span><b>${M.effectsText(ig.effects)}</b></div>` : "";
      return `<div class="card ${selOpt ? "done" : ""}">
        <h3>${esc(card.title)}</h3>
        <p>${esc(card.text)}</p>
        ${picked}${opts}${ignoreLine}
      </div>`;
    }).join("");
    const extra = run.cards.length > run.slots
      ? `<div class="ignore-line"><span>本月有四件事，桌面上只有三枚指令。</span><b>必须放弃一件</b></div>` : "";
    $("#agenda").innerHTML = `
      <div class="section-head"><h2>本月议程</h2><span>每月三枚指令 · 一个部门一个月只接一件事</span></div>
      <div class="agenda">${cards}${extra}</div>`;
  }

  function renderFuture() {
    const pend = run.pending.slice().sort((a, b) => a.dueMonth - b.dueMonth);
    const groups = {};
    pend.forEach((p) => { (groups[p.dueMonth] = groups[p.dueMonth] || []).push(p); });
    let timeline = "";
    Object.keys(groups).sort((a, b) => a - b).forEach((mk) => {
      timeline += `<div class="tl-month">${run.year} 年 ${mk} 月</div>`;
      groups[mk].forEach((p) => {
        const due = Number(mk) === run.month ? "due" : "";
        timeline += `<div class="tl-item ${due}"><div class="t">${esc(p.title)}</div><div class="d">${esc(p.desc)} · 来源：${esc(p.sourceAction)}</div></div>`;
      });
    });
    if (!timeline) timeline = `<div class="empty">还没有埋下会回来的东西。你做的每件事都会在某个时刻回来。</div>`;

    const orders = Object.keys(run.selected).map((cardId) => {
      const card = findCard(cardId);
      const opt = optOf(card, run.selected[cardId]);
      if (!opt) return "";
      const d = D.DEPT_DEFS.find((x) => x.id === opt.dept) || {};
      return `<div class="order-item"><span><span class="who">${esc(d.npc || "")}</span> · ${esc(opt.label)}</span><button data-act="withdraw" data-card="${cardId}">撤回</button></div>`;
    }).join("") || `<div class="empty">本月还没有下达任何指令。</div>`;

    $("#future").innerHTML = `
      <div class="box">
        <h3>后果时间轴</h3>
        ${timeline}
      </div>
      <div class="box">
        <h3>本月指令</h3>
        ${orders}
        <button class="endbtn" data-act="end-month" ${run.lastResolution || run.ended ? "disabled" : ""}>结束本月</button>
        <div class="hint">未处理的议题会在月末按坏结果结算。少用一枚指令也是一种选择。</div>
      </div>`;
  }

  function beatKind(kind) {
    return { ok: "成事", fail: "失手", idle: "无人处理", due: "回执", auto: "自行其是", drift: "月末" }[kind] || "";
  }

  function renderOverlay() {
    const ov = $("#overlay");
    if (run.ended) {
      renderEnding(ov);
      return;
    }
    if (run.lastResolution) {
      renderResolution(ov, run.lastResolution);
      return;
    }
    if (modalDept) {
      renderDept(ov, modalDept);
      return;
    }
    ov.classList.add("hidden");
    ov.innerHTML = "";
  }

  function renderResolution(ov, res) {
    const beats = res.beats.map((b) => `
      <div class="beat ${b.type}">
        <div class="head"><span class="kind">${beatKind(b.type)}</span><span class="t">${esc(b.title)}</span></div>
        <div class="body">${esc(b.text)}</div>
        ${b.queue ? `<div class="queue">${esc(b.queue)}</div>` : ""}
      </div>`).join("");
    ov.classList.remove("hidden");
    ov.innerHTML = `<div class="sheet">
      <div class="sheet-head">
        <h2>${esc(res.monthLabel)} · 散会</h2>
        <span>本月指令 ${M.selectedCount(run)}/${run.slots}</span>
      </div>
      <div class="sheet-body">${beats}</div>
      <div class="sheet-foot">
        <div class="deltas">本月合计：<b>${esc(M.deltasText(res.deltas))}</b></div>
        <button class="pri" data-act="continue">继续 →</button>
      </div>
    </div>`;
  }

  function renderEnding(ov) {
    const e = D.ENDINGS[run.ended] || D.ENDINGS.deep;
    const roster = M.endingRoster(run, run.ended);
    const rows = roster.length
      ? roster.map((r) => `<div class="row"><span class="npc">${esc(r.npc)}</span><span class="act">${esc(r.dept)} · 你让他做过「${esc(r.action)}」。${esc(r.fate)}</span></div>`).join("")
      : `<div class="row"><span class="npc">没有人</span><span class="act">你没有把任何指令交到具体的人手里。</span></div>`;
    ov.classList.remove("hidden");
    ov.innerHTML = `<div class="sheet ending">
      <div class="sheet-head">
        <h2>${esc(e.title)}</h2>
        <span>${run.year} 年 ${run.month} 月 · 种子 ${run.seed}</span>
      </div>
      <div class="sheet-body">
        <div class="line">${esc(e.line)}</div>
        <div class="text">${esc(e.text)}</div>
        <div class="stats">
          <span>合法性 <b>${Math.round(run.meters.legit)}</b></span>
          <span>叛乱 <b>${Math.round(run.meters.rebellion)}</b></span>
          <span>补给 <b>${Math.round(run.meters.supply)}</b></span>
          <span>猜忌 <b>${Math.round(run.meters.suspicion)}</b></span>
          <span>宪章 <b>${run.tags.charter}</b></span>
          <span>证据 <b>${run.tags.evidence}</b></span>
        </div>
        <div class="roster"><h3>被你推过的人</h3>${rows}</div>
      </div>
      <div class="sheet-foot">
        <div class="deltas">同种子再来一次，会得到同一局。</div>
        <button class="pri" data-act="restart-same">同种子重开</button>
      </div>
    </div>`;
  }

  function renderDept(ov, deptId) {
    const d = D.DEPT_DEFS.find((x) => x.id === deptId);
    const st = run.dept[deptId];
    const status = M.statusOf(run, deptId);
    ov.classList.remove("hidden");
    ov.innerHTML = `<div class="sheet dept-sheet">
      <div class="sheet-head">
        <h2>${esc(d.name)}</h2>
        <span>${esc(d.npc)} · ${status}</span>
      </div>
      <div class="sheet-body">
        <div class="kv"><span class="k">他想要</span><span>${esc(d.need)}</span></div>
        <div class="kv"><span class="k">他怕</span><span>${esc(d.fear)}</span></div>
        <div class="kv"><span class="k">上次指令</span><span>${esc(st.lastAction || "还没有")}</span></div>
        <div class="bars">
          <div class="b"><span>戒备</span><span class="track"><i style="width:${st.alertness * 20}%"></i></span><span>${st.alertness}/5</span></div>
          <div class="b"><span>你的印记</span><span class="track"><i style="width:${st.imprint * 100}%"></i></span><span>${st.imprint.toFixed(1)}</span></div>
        </div>
        <div class="hint">戒备越高，交给他做的事越容易失手；印记越深，结局里越会提到他。</div>
      </div>
      <div class="sheet-foot">
        <div class="deltas">这是人，不是一个数字。</div>
        <button class="pri" data-act="close-modal">知道了</button>
      </div>
    </div>`;
  }

  function start(seed) {
    run = M.createRun(seed);
    modalDept = null;
    render();
  }

  function bind() {
    document.addEventListener("click", (ev) => {
      const el = ev.target.closest("[data-act]");
      if (!el) return;
      const act = el.dataset.act;
      if (act === "select") {
        const cardId = el.dataset.card;
        const optId = el.dataset.opt;
        if (run.selected[cardId] === optId) {
          M.withdraw(run, cardId);
        } else {
          const r = M.selectOption(run, cardId, optId);
          if (!r.ok) return;
        }
        render();
      } else if (act === "withdraw") {
        M.withdraw(run, el.dataset.card);
        render();
      } else if (act === "end-month") {
        if (run.lastResolution || run.ended) return;
        M.resolveMonth(run);
        render();
      } else if (act === "continue") {
        M.advanceMonth(run);
        render();
      } else if (act === "seat") {
        modalDept = el.dataset.dept;
        renderOverlay();
      } else if (act === "close-modal") {
        modalDept = null;
        renderOverlay();
      } else if (act === "restart") {
        const input = document.getElementById("seedInput");
        const seed = parseInt(input && input.value, 10);
        start(Number.isFinite(seed) ? seed : run.seed);
      } else if (act === "restart-same") {
        start(run.seed);
      }
    });
  }

  window.ProtoUI = { start, bind };
})();
