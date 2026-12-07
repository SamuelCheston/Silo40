import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import './App.css';
import { BriefColumn } from './components/BriefColumn';
import { DetailPanel } from './components/DetailPanel';
import { DetailSheet } from './components/DetailSheet';
import { MapPanel } from './components/MapPanel';
import { StartScreen } from './components/StartScreen';
import { TimelineColumn, type IssuedInstruction } from './components/TimelineColumn';
import { TopBar } from './components/TopBar';
import { VictoryScreen } from './components/VictoryScreen';
import { resolveClient } from './game/client';
import { STATIC_FRAGMENT_IDS, STATIC_FRAGMENT_LIBRARY } from './logic/fragmentLibraryStatic';
import {
  BUDGET_OCCUPY,
  SLOT_LIMIT,
  buildAgenda,
  buildAgendaFromView,
  buildMapModel,
  buildSettlement,
  headMeters,
  infoSummary,
  isoMonthLabel,
  metricDeltas,
  monthKey,
  neighborItems,
  placeLabel,
  yearLabel,
  zhText,
} from './game/derive';
import type { GameClient, OptionView, Raw, Receipt, SeatView, SettlementView } from './game/types';

interface VictoryView {
  type?: string;
  is_won?: boolean;
}

interface AgendaChangeView {
  month: string;
  known: boolean;
  changed: boolean;
  ids: Set<string>;
}

const EMPTY_IDS = new Set<string>();

function victoryOf(state: Raw | null): VictoryView | null {
  return state?.silo?.victory_status || state?.victory_status || null;
}

function App() {
  const [client] = useState<GameClient | null>(() => resolveClient());
  const [booted, setBooted] = useState(false);
  const [state, setState] = useState<Raw | null>(null);
  const [busy, setBusy] = useState(false);
  const [issued, setIssued] = useState<IssuedInstruction[]>([]);
  const [occupancy, setOccupancy] = useState<Record<string, string>>({});
  const [receipts, setReceipts] = useState<Record<string, Receipt>>({});
  const [executed, setExecuted] = useState<Set<string>>(new Set());
  const [settlement, setSettlement] = useState<SettlementView | null>(null);
  const [drawer, setDrawer] = useState<{ seat: SeatView | null } | null>(null);
  const [history, setHistory] = useState<Raw[]>([]);
  const [library, setLibrary] = useState<Map<string, Raw>>(new Map());
  const [allFragments, setAllFragments] = useState<string[]>([]);
  const [agenda, setAgenda] = useState<Raw | null>(null);
  const [pending, setPending] = useState<Raw | null>(null);
  const [resolvedPending, setResolvedPending] = useState<Raw | null>(null);
  const [resolvedLoading, setResolvedLoading] = useState(false);
  const [agendaChange, setAgendaChange] = useState<AgendaChangeView | null>(null);
  const [historyCursor, setHistoryCursor] = useState(0);
  const [historyHasMore, setHistoryHasMore] = useState(false);
  const [historyLoading, setHistoryLoading] = useState(false);
  const [toast, setToast] = useState('');
  // 议事状态从 AgendaColumn 提升到 App：左栏选、右栏详情，跨卡唯一选中。
  const [selected, setSelected] = useState<string>('');
  const [targets, setTargets] = useState<Record<string, string>>({});
  const [fragments, setFragments] = useState<Record<string, string[]>>({});
  const [fakeOpen, setFakeOpen] = useState<Record<string, boolean>>({});
  const [deferred, setDeferred] = useState<Set<string>>(new Set());
  const [catalogOpen, setCatalogOpen] = useState(false);
  // 地图选中地点：纯展示层状态，不参与引擎判定。
  const [selectedPlace, setSelectedPlace] = useState<string | null>(null);
  // 简报折叠：宽屏保留三栏；窄于 1020px 三栏放不下时自动折叠，可手动重开。
  const [briefCollapsed, setBriefCollapsed] = useState(false);
  // 截获通讯情报面板：与地图选点互斥，右栏承载。
  const [intelPanel, setIntelPanel] = useState<'silo1' | 'station' | null>(null);
  const lastReceiptRef = useRef<HTMLDivElement | null>(null);
  const toastTimer = useRef<number | null>(null);
  const agendaMonthRef = useRef<string | null>(null);
  const resolvedMonthRef = useRef('');

  // 5B：优先三栏，只有三栏放不下（<1020px）时才折叠简报；回到宽屏自动展开。
  useEffect(() => {
    const mq = window.matchMedia('(max-width: 1020px)');
    const apply = () => setBriefCollapsed(mq.matches);
    apply();
    mq.addEventListener('change', apply);
    return () => mq.removeEventListener('change', apply);
  }, []);

  const showToast = useCallback((text: string) => {
    setToast(text);
    if (toastTimer.current) window.clearTimeout(toastTimer.current);
    toastTimer.current = window.setTimeout(() => setToast(''), 4200);
  }, []);

  const loadLibrary = useCallback(async (c: GameClient) => {
    try {
      const remote = (await c.getFragmentLibrary()) || [];
      const list = remote.length > 0 ? remote : STATIC_FRAGMENT_LIBRARY;
      const map = new Map<string, Raw>();
      list.forEach((f: Raw) => map.set(String(f.id), f));
      setLibrary(map);
      const remoteIds = (await c.getAllFragments()) || [];
      setAllFragments(remoteIds.length > 0 ? remoteIds : STATIC_FRAGMENT_IDS);
    } catch {
      // 碎片库是展示增强；读取失败时回退裸键，不阻塞对局。
    }
  }, []);

  useEffect(() => {
    let alive = true;
    (async () => {
      if (!client) {
        setBooted(true);
        return;
      }
      try {
        const active = await client.hasActiveGame();
        if (active && alive) {
          const current = await client.getState();
          if (alive) setState(current);
        }
      } catch (err) {
        if (alive) showToast(`读取局面失败：${errText(err)}`);
      } finally {
        if (alive) setBooted(true);
      }
      void loadLibrary(client);
    })();
    return () => {
      alive = false;
    };
  }, [client, loadLibrary, showToast]);

  // 只读投影随局面刷新：议程与待结算后果都由引擎给实值，前端不再自己推算。
  useEffect(() => {
    let alive = true;
    if (!client || !state) {
      setAgenda(null);
      setPending(null);
      setResolvedPending(null);
      setAgendaChange(null);
      agendaMonthRef.current = null;
      return () => {
        alive = false;
      };
    }
    Promise.all([
      client.getAgendaView().catch(() => null),
      client.getPendingConsequences().catch(() => null),
    ]).then(([nextAgenda, nextPending]) => {
      if (!alive) return;
      setAgenda(nextAgenda);
      setPending(nextPending);
      if (!nextAgenda) return;
      const fresh =
        Number(nextAgenda.year) === Number(state?.silo?.current_year) &&
        Number(nextAgenda.month) === Number(state?.silo?.current_month);
      if (!fresh) return;
      const key = String(
        nextAgenda.month_key || `${nextAgenda.year}-${nextAgenda.month}`,
      );
      if (agendaMonthRef.current === key) return;
      const known = agendaMonthRef.current !== null;
      agendaMonthRef.current = key;
      // 服务端按上一次读取做权威比较；只在换月后的第一份议程里采样，
      // 同月内的动作刷新不会把“与上月相同”翻成“变了”。
      setAgendaChange({
        month: key,
        known,
        changed: known && Boolean(nextAgenda.changed_since_last_view),
        ids: new Set<string>(
          known && Array.isArray(nextAgenda.changed_card_ids)
            ? nextAgenda.changed_card_ids.map(String)
            : [],
        ),
      });
    });
    return () => {
      alive = false;
    };
  }, [client, state]);

  const budget = state?.directive_budget;
  const budgetLimit = Number(budget?.limit || SLOT_LIMIT);
  const budgetUsed = Number(budget?.used ?? issued.length);
  const budgetEnforced = Boolean(budget?.enforced);
  const effectiveOccupancy = useMemo(() => {
    const out: Record<string, string> = { ...occupancy };
    for (const dept of budget?.departments || []) {
      if (!out[String(dept)]) out[String(dept)] = BUDGET_OCCUPY;
    }
    return out;
  }, [occupancy, budget]);

  const cards = useMemo(() => {
    if (!state) return [];
    const fresh =
      agenda &&
      Number(agenda.year) === Number(state?.silo?.current_year) &&
      Number(agenda.month) === Number(state?.silo?.current_month);
    if (fresh) {
      return buildAgendaFromView(agenda, state, effectiveOccupancy, library, allFragments);
    }
    return buildAgenda(state, effectiveOccupancy, library, allFragments);
  }, [state, agenda, effectiveOccupancy, library, allFragments]);
  const meters = useMemo(() => (state ? headMeters(state) : []), [state]);
  const info = useMemo(() => (state ? infoSummary(state) : null), [state]);
  const rumors = useMemo(() => (state ? neighborItems(state) : []), [state]);

  // 材料账本与分享资格同源：优先读 InformationProgress.player_facts。
  const shareableFacts = useMemo(() => {
    const player = (state?.information_progress?.player_facts || []).filter(
      (f: Raw) => Boolean(f?.shareable),
    );
    if (player.length > 0) return player;
    return agenda?.shareable_facts || [];
  }, [state, agenda]);
  const shareableCount = useMemo(() => {
    if (state?.information_progress?.shareable_fact_count !== undefined) {
      return Number(state.information_progress.shareable_fact_count);
    }
    if (agenda?.shareable_fact_count !== undefined) return Number(agenda.shareable_fact_count);
    return shareableFacts.length;
  }, [state, agenda, shareableFacts]);

  // 「与上月相同」改为引擎权威标记：换月后的第一份议程里采样
  // changed_since_last_view / changed_card_ids，前端不再比标题。
  const mk = state ? monthKey(state) : '';
  const changeKnown = Boolean(agendaChange && agendaChange.month === mk && agendaChange.known);
  const changedCards =
    changeKnown && agendaChange?.changed ? agendaChange.ids : EMPTY_IDS;
  const unchangedCards = useMemo(() => {
    if (!changeKnown) return EMPTY_IDS;
    if (!agendaChange?.changed) {
      return new Set<string>(cards.map((c) => c.id));
    }
    return new Set<string>(cards.filter((c) => !agendaChange.ids.has(c.id)).map((c) => c.id));
  }, [changeKnown, agendaChange, cards]);
  const calmMonth =
    changeKnown &&
    !agendaChange?.changed &&
    cards.some((c) => !c.catalog);

  // ---------- 议事状态（原 AgendaColumn 内部逻辑，语义原样上移） ----------
  const allOptions = useMemo(() => cards.flatMap((c) => c.options), [cards]);
  // 职务行动常驻组：跨卡按 actionKey 去重，优先 catalog 版本（无预设目标）。
  const professionOptions = useMemo(() => {
    const byAction = new Map<string, OptionView>();
    for (const card of cards) {
      for (const o of card.options) {
        if (o.defer || o.action?.action_type !== 'PROFESSION_ACTION') continue;
        if (!byAction.has(o.actionKey) || card.catalog) byAction.set(o.actionKey, o);
      }
    }
    return [...byAction.values()];
  }, [cards]);
  const deceiveOption = useMemo(
    () => allOptions.find((o) => o.actionKey === 'SILO1_OPERATION:SILO1_DECEIVE') || null,
    [allOptions],
  );
  const openIntel = useCallback((kind: 'silo1' | 'station') => {
    setIntelPanel((prev) => (prev === kind ? null : kind));
    setSelectedPlace(null);
  }, []);
  const selectPlace = useCallback((id: string | null) => {
    setSelectedPlace(id);
    setIntelPanel(null);
  }, []);
  const newestReceiptKey = Object.keys(receipts).slice(-1)[0];

  // 月份推进后清空「按住」标记；这是本月议事状态，不跨月。
  useEffect(() => {
    setDeferred(new Set());
  }, [mk]);

  // 策展选项可以预设「交给谁 / 哪份材料」；只在玩家还没改过时写入默认值。
  useEffect(() => {
    setTargets((prev) => {
      let changed = false;
      const next = { ...prev };
      for (const o of allOptions) {
        if (next[o.key] === undefined && o.presetTarget) {
          next[o.key] = o.presetTarget;
          changed = true;
        }
      }
      return changed ? next : prev;
    });
    setFragments((prev) => {
      let changed = false;
      const next = { ...prev };
      for (const o of allOptions) {
        if (next[o.key] === undefined && o.presetFragments && o.presetFragments.length > 0) {
          next[o.key] = o.presetFragments;
          changed = true;
        }
      }
      return changed ? next : prev;
    });
  }, [allOptions]);

  // 回执在右栏详情体内；执行后把它滚进视野，避免玩家以为点击没反应。
  useEffect(() => {
    if (!newestReceiptKey) return;
    lastReceiptRef.current?.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
  }, [newestReceiptKey]);

  // 默认展开第一张卡的第一项：玩家一进来就看见「谁去做」，而不是一张标题墙。
  useEffect(() => {
    if (allOptions.length === 0) return;
    if (!allOptions.some((o) => o.key === selected)) {
      setSelected(allOptions[0].key);
    }
  }, [allOptions, selected]);

  const slotsExhausted = budgetUsed >= budgetLimit;

  const executeReason = (option: OptionView): string | null => {
    if (option.defer) return null;
    if (busy) return '正在结算上一条指令';
    if (executed.has(option.actionKey)) return '本月已写入这条指令';
    if (slotsExhausted) return '本月指令已用尽——结束本月，或保留给下个月';
    if (!option.enabled) return option.disabledReason || '当前状态不可执行';
    if (option.targetType === 'DEPT' && !targets[option.key]) return '先选择一个部门';
    if (option.targetType === 'RESOURCE' && !targets[option.key]) return '先选择一项资源';
    if (option.action.action_type === 'SHARE_INFO' && (fragments[option.key] || []).length === 0) {
      return '先选择至少一份要交出去的材料';
    }
    return null;
  };

  const toggleFragment = (key: string, id: string) => {
    setFragments((prev) => {
      const cur = prev[key] || [];
      return { ...prev, [key]: cur.includes(id) ? cur.filter((x) => x !== id) : [...cur, id] };
    });
  };

  const toggleDefer = (cardId: string) => {
    setDeferred((prev) => {
      const next = new Set(prev);
      if (next.has(cardId)) next.delete(cardId);
      else next.add(cardId);
      return next;
    });
  };

  const mapModel = useMemo(
    () => buildMapModel(state, cards),
    [state, cards],
  );
  const place = useMemo(
    () => mapModel.zones.find((z) => z.id === selectedPlace) || null,
    [mapModel, selectedPlace],
  );
  // 换月首份议程的 changed_card_ids → 功能区：地图高亮与左栏 changed-tag 同源，月内常驻。
  const changedZoneIds = useMemo(
    () =>
      new Set(
        mapModel.zones
          .filter((z) => z.cardIds.some((id) => changedCards.has(id)))
          .map((z) => z.id),
      ),
    [mapModel, changedCards],
  );

  const queued = useMemo(
    () =>
      issued
        .filter((i) => i.durationMonths > 0)
        .map((i) => ({
          id: `due-${i.key}`,
          title: i.label,
          due: i.dueLabel || '待定',
          kind: 'queued' as const,
          detail: i.dept ? `交给 ${i.dept}` : '你亲自执行',
          tone: 'warn' as const,
        })),
    [issued],
  );

  const resetMonthLedger = useCallback(() => {
    setIssued([]);
    setOccupancy({});
    setExecuted(new Set());
    setReceipts({});
  }, []);

  const HISTORY_INITIAL = 8;
  const HISTORY_PAGE = 12;

  const refreshHistory = useCallback(async () => {
    if (!client) return;
    try {
      const h = await client.getEventHistory(HISTORY_INITIAL);
      setHistory(h?.events || []);
      setHistoryCursor(Number(h?.next_before_event_id || 0));
      setHistoryHasMore(Boolean(h?.has_more));
    } catch {
      // 记录是审计增强，读取失败不打断对局。
    }
  }, [client]);

  const loadMoreHistory = useCallback(async () => {
    if (!client || !historyHasMore || historyCursor <= 0 || historyLoading) return;
    setHistoryLoading(true);
    try {
      const h = await client.getEventHistoryBefore(HISTORY_PAGE, historyCursor);
      setHistory((prev) => [...prev, ...(h?.events || [])]);
      setHistoryCursor(Number(h?.next_before_event_id || 0));
      setHistoryHasMore(Boolean(h?.has_more));
    } catch {
      showToast('更早的记录没有读取成功');
    } finally {
      setHistoryLoading(false);
    }
  }, [client, historyHasMore, historyCursor, historyLoading, showToast]);

  useEffect(() => {
    if (!client || !state) return;
    void refreshHistory();
  }, [client, state, refreshHistory]);

  const loadResolvedConsequences = useCallback(async () => {
    if (!client || !state || resolvedLoading) return;
    setResolvedLoading(true);
    try {
      const year = Number(state?.silo?.current_year || 0);
      const month = Number(state?.silo?.current_month || 0);
      const index = year * 12 + (month - 1) - 12;
      const sinceYear = Math.floor(index / 12);
      const sinceMonth = (index % 12) + 1;
      const res = await client.getPendingConsequencesFiltered({
        include_resolved: true,
        since_year: sinceYear,
        since_month: sinceMonth,
      });
      setResolvedPending(res);
      resolvedMonthRef.current = monthKey(state);
    } catch {
      showToast('已结算历史没有读取成功');
    } finally {
      setResolvedLoading(false);
    }
  }, [client, state, resolvedLoading, showToast]);

  useEffect(() => {
    if (!resolvedPending) return;
    if (resolvedMonthRef.current && resolvedMonthRef.current !== mk) {
      setResolvedPending(null);
    }
  }, [mk, resolvedPending]);

  const onStarted = useCallback(
    (next: Raw) => {
      setState(next);
      resetMonthLedger();
      setSettlement(null);
      setDrawer(null);
      setToast('');
    },
    [resetMonthLedger],
  );

  const onExecute = useCallback(
    async (option: OptionView, target: string | undefined, fragments: string[], usedFake: boolean) => {
      if (!client || !state || busy || option.defer) return;
      const before = state;
      const meta = option.action;
      const payload: Raw = { type: meta.action_type, cost: option.apCost };
      if (
        meta.action_type === 'PLAYER_EVENT' ||
        meta.action_type === 'SILO1_OPERATION' ||
        meta.action_type === 'STATION_OPERATION'
      ) {
        payload.action_id = meta.id;
      }
      if (meta.action_type === 'PROFESSION_ACTION') payload.profession_action = meta.id;
      if (meta.action_type === 'SHARE_INFO') payload.fragment_ids = fragments;
      if (option.targetType === 'DEPT' && target) payload.target_dept = target;
      if (option.targetType === 'RESOURCE' && target) payload.resource_target = target;

      setBusy(true);
      setToast('');
      try {
        const outcome = await client.executeAction(payload);
        const after = await client.getState();
        const result = outcome?.result || {};
        const failed = Boolean(result.failed) || result.executed === false;
        const monthChanged = monthKey(before) !== monthKey(after);
        const receipt: Receipt = {
          kind: failed ? 'fail' : result.executed === false ? 'warn' : 'ok',
          title: failed ? '这次没有办成' : result.executed === false ? '引擎没有执行' : '已经写入并结算',
          message: zhText(String(result.message || '动作已结算。')),
          deltas: metricDeltas(before, after),
          stories: (outcome?.stories || []).map((s: Raw) => ({
            title: zhText(String(s?.title || '')),
            silo: s?.silo_name ? zhText(String(s.silo_name)) : undefined,
            category: s?.category ? String(s.category) : undefined,
            description: s?.description ? zhText(String(s.description)) : undefined,
          })),
          spawnedCount: Array.isArray(result.spawned_consequence_ids)
            ? result.spawned_consequence_ids.length
            : 0,
          timeAdvanced: monthChanged ? yearLabel(after) : undefined,
        };
        if (usedFake) {
          receipt.kind = receipt.kind === 'ok' ? 'warn' : receipt.kind;
        }

        const instruction: IssuedInstruction = {
          key: `${option.key}-${Date.now()}`,
          label: option.label,
          dept: option.targetType === 'DEPT' ? target : undefined,
          ap: option.apCost,
          durationMonths: option.durationMonths,
          dueLabel:
            option.durationMonths > 0 ? isoMonthLabel(before, option.durationMonths) : undefined,
        };

        setState(after);
        if (monthChanged) {
          const nextIssued = [...issued, instruction];
          setSettlement(
            buildSettlement(
              before,
              after,
              outcome?.stories || [],
              Math.max(0, SLOT_LIMIT - nextIssued.length),
              nextIssued,
            ),
          );
          resetMonthLedger();
          // 换月回地图：清掉地点/情报选中，让玩家看到高亮变化。
          setSelectedPlace(null);
          setIntelPanel(null);
        } else {
          setReceipts((prev) => ({ ...prev, [option.key]: receipt }));
          setExecuted((prev) => new Set(prev).add(`${option.key}@${target || ''}`));
          if (target && option.targetType === 'DEPT') {
            setOccupancy((prev) => ({ ...prev, [target]: option.label }));
          }
          setIssued((prev) => [...prev, instruction]);
        }
        void refreshHistory();
      } catch (err) {
        const reason = errText(err);
        setReceipts((prev) => ({
          ...prev,
          [option.key]: {
            kind: 'warn',
            title: /指令|部门|预算/.test(reason) ? '引擎拒绝这条指令' : '请求没有送达引擎',
            message: reason,
            deltas: [],
            stories: [],
          },
        }));
        showToast(`动作执行失败：${reason}`);
      } finally {
        setBusy(false);
      }
    },
    [client, state, busy, issued, refreshHistory, resetMonthLedger, showToast],
  );

  const onEndMonth = useCallback(async () => {
    if (!client || !state || busy) return;
    const before = state;
    setBusy(true);
    setToast('');
    try {
      const tick = await client.passTime(1);
      const after = await client.getState();
      setState(after);
      setSettlement(
        buildSettlement(
          before,
          after,
          tick?.stories || [],
          Math.max(0, SLOT_LIMIT - issued.length),
          issued,
        ),
      );
      resetMonthLedger();
      setSelectedPlace(null);
      setIntelPanel(null);
      void refreshHistory();
    } catch (err) {
      showToast(`时间推进失败：${errText(err)}`);
    } finally {
      setBusy(false);
    }
  }, [client, state, busy, issued, refreshHistory, resetMonthLedger, showToast]);

  const onSave = useCallback(async () => {
    if (!client) return;
    try {
      await client.saveGame();
      showToast(`已保存 ${placeLabel(state?.silo?.name)}（${yearLabel(state || {})}）。`);
    } catch (err) {
      showToast(`保存失败：${errText(err)}`);
    }
  }, [client, state, showToast]);

  const openSituation = useCallback(() => {
    setDrawer({ seat: null });
    void refreshHistory();
  }, [refreshHistory]);

  const restart = useCallback(() => {
    setState(null);
    resetMonthLedger();
    setSettlement(null);
    setDrawer(null);
    setHistory([]);
  }, [resetMonthLedger]);

  if (!booted) {
    return (
      <div className="boot">
        <div className="boot-mark">Silo 40</div>
        <div>正在读取局面…</div>
      </div>
    );
  }

  if (!state) {
    return <StartScreen client={client} onStarted={onStarted} />;
  }

  const victory = victoryOf(state);

  if (victory && !settlement && !drawer) {
    return <VictoryScreen state={state} onRestart={restart} />;
  }

  return (
    <div className="app">
      <TopBar
        state={state}
        meters={meters}
        slotsUsed={budgetUsed}
        slotLimit={budgetLimit}
        enforced={budgetEnforced}
        clientKind={client?.kind || 'debug'}
        busy={busy}
        onOpenDrawer={openSituation}
        onSave={onSave}
      />

      <main className={`workspace ${briefCollapsed ? 'brief-collapsed' : ''}`}>
        {briefCollapsed ? (
          <button
            className="brief-rail"
            data-testid="brief-reopen"
            onClick={() => setBriefCollapsed(false)}
            aria-label="展开本月简报"
            title="展开本月简报"
          >
            展开简报
          </button>
        ) : (
        <BriefColumn
          cards={cards}
          slotsUsed={budgetUsed}
          slotLimit={budgetLimit}
          enforced={budgetEnforced}
          busy={busy}
          receipts={receipts}
          executedKeys={executed}
          unchanged={unchangedCards}
          changed={changedCards}
          calmMonth={calmMonth}
          shareableCount={shareableCount}
          shareableFacts={shareableFacts}
          selected={selected}
          targets={targets}
          deferred={deferred}
          catalogOpen={catalogOpen}
          onSelect={setSelected}
          onToggleDefer={toggleDefer}
          onCatalogToggle={setCatalogOpen}
          professionOptions={professionOptions}
          intelPanel={intelPanel}
          onOpenIntel={openIntel}
          stationName={placeLabel(state?.silo?.name)}
          world={state?.world}
          onCollapse={() => setBriefCollapsed(true)}
        />
        )}
        <MapPanel
          model={mapModel}
          placeName={placeLabel(state?.silo?.name)}
          selectedPlace={selectedPlace}
          onSelectPlace={selectPlace}
          changedZoneIds={changedZoneIds}
        />
        <DetailPanel
          place={place}
          cards={cards}
          intel={intelPanel}
          world={state?.world}
          stationName={placeLabel(state?.silo?.name)}
          deceiveOption={deceiveOption}
          onCloseIntel={() => setIntelPanel(null)}
          settlement={settlement}
          pendingEnding={Boolean(victory)}
          onSettlementContinue={() => setSettlement(null)}
          selected={selected}
          onSelect={setSelected}
          busy={busy}
          targets={targets}
          fragments={fragments}
          fakeOpen={fakeOpen}
          receipts={receipts}
          executedKeys={executed}
          executeReason={executeReason}
          newestReceiptKey={newestReceiptKey}
          receiptRef={lastReceiptRef}
          onTarget={(key, value) => setTargets((prev) => ({ ...prev, [key]: value }))}
          onToggleFragment={toggleFragment}
          onToggleFake={(key) => setFakeOpen((prev) => ({ ...prev, [key]: !prev[key] }))}
          onExecute={onExecute}
          onClearFragments={(key) => setFragments((prev) => ({ ...prev, [key]: [] }))}
        >
          <TimelineColumn
            issued={issued}
            queued={queued}
            pending={pending}
            resolved={resolvedPending}
            resolvedLoading={resolvedLoading}
            onLoadResolved={loadResolvedConsequences}
            rumors={rumors}
            history={history}
            monthKey={monthKey(state)}
            historyHasMore={historyHasMore}
            historyLoading={historyLoading}
            onLoadMoreHistory={loadMoreHistory}
            suspicion={Number(state?.agent?.suspicion_level || 0)}
          />
        </DetailPanel>
      </main>

      <footer className="footer">
        <div className="month">
          <span>当前回合</span>
          <b>{yearLabel(state)}</b>
        </div>
        <div className="footer-mid">
          <div className="budget">
            <span>本月指令{budgetEnforced ? ' · 服务端门槛' : ''}</span>
            <span className="dots" aria-hidden="true">
              {Array.from({ length: budgetLimit }).map((_, i) => (
                <i key={i} className={i < budgetUsed ? 'used' : ''} />
              ))}
            </span>
            <b>
              {budgetUsed}/{budgetLimit}
            </b>
          </div>
          <div className="due" aria-live="polite">
            {queued.length > 0
              ? `${queued[0].due} 待回执 · ${queued[0].title}`
              : '未指派的议题不会等你；结束本月后世界自己走一步。'}
          </div>
        </div>
        <button className="endbtn" onClick={onEndMonth} disabled={busy} data-testid="end-month">
          {busy ? '结算中…' : '结束本月'}
        </button>
      </footer>

      {toast && <div className="toast">{toast}</div>}

      {drawer && info && (
        <DetailSheet
          state={state}
          info={info}
          seat={drawer.seat}
          history={history}
          onClose={() => setDrawer(null)}
        />
      )}
    </div>
  );
}

function errText(err: unknown): string {
  if (err instanceof Error) return err.message;
  return String(err);
}

export default App;
