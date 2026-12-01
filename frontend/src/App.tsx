import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import './App.css';
import { AgendaColumn } from './components/AgendaColumn';
import { DetailSheet } from './components/DetailSheet';
import { SeatColumn } from './components/SeatColumn';
import { SettlementScreen } from './components/SettlementScreen';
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
  buildSeats,
  buildSettlement,
  headMeters,
  infoSummary,
  isoMonthLabel,
  metricDeltas,
  monthKey,
  neighborItems,
  yearLabel,
} from './game/derive';
import type { GameClient, OptionView, Raw, Receipt, SeatView, SettlementView } from './game/types';

interface VictoryView {
  type?: string;
  is_won?: boolean;
}

const EMPTY_IDS = new Set<string>();

function monthIndex(key: string): number {
  const [year, month] = key.split('-').map((v) => Number(v));
  return (year || 0) * 12 + (month || 0);
}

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
  const [toast, setToast] = useState('');
  const toastTimer = useRef<number | null>(null);
  const prevCards = useRef<{ month: string; sig: Map<string, string> } | null>(null);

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

  const seats = useMemo(
    () => (state ? buildSeats(state, effectiveOccupancy) : []),
    [state, effectiveOccupancy],
  );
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
  // 换月后引擎议程会晚一拍到达；在它到达前不做「与上月相同」比较，
  // 避免拿本地推导的卡组去和引擎卡组对比，误报变化。
  const cardsReady = Boolean(
    state &&
      (!agenda ||
        (Number(agenda.year) === Number(state?.silo?.current_year) &&
          Number(agenda.month) === Number(state?.silo?.current_month))),
  );
  const meters = useMemo(() => (state ? headMeters(state) : []), [state]);
  const info = useMemo(() => (state ? infoSummary(state) : null), [state]);
  const rumors = useMemo(() => (state ? neighborItems(state) : []), [state]);

  // 连续几个月没有新局势时，议事桌看起来像在空转。这里只做「与上月相同」的
  // 提示，并把世界侧的变化交给右栏事件流；不生成任何新局势。
  const mk = state ? monthKey(state) : '';
  const cardSignatures = useMemo(() => {
    const map = new Map<string, string>();
    for (const c of cards) {
      map.set(c.id, c.title);
    }
    return map;
  }, [cards]);
  const [calmState, setCalmState] = useState<{ month: string; unchanged: Set<string> }>({
    month: '',
    unchanged: new Set(),
  });
  useEffect(() => {
    if (!state) {
      prevCards.current = null;
      setCalmState({ month: '', unchanged: new Set() });
    }
  }, [state]);
  useEffect(() => {
    if (!mk || cardSignatures.size === 0 || !cardsReady) return;
    const prev = prevCards.current;
    if (prev && prev.month !== mk) {
      // 只有相邻月份才比较；重开一局或跨多月动作不冒充“与上月相同”。
      if (monthIndex(mk) - monthIndex(prev.month) === 1) {
        const out = new Set<string>();
        for (const [id, sig] of cardSignatures) {
          if (prev.sig.get(id) === sig) out.add(id);
        }
        setCalmState({ month: mk, unchanged: out });
      } else {
        setCalmState({ month: mk, unchanged: new Set() });
      }
    } else if (!prev || prev.month !== mk) {
      setCalmState({ month: mk, unchanged: new Set() });
    }
    prevCards.current = { month: mk, sig: cardSignatures };
  }, [mk, cardSignatures, cardsReady]);
  const unchangedCards = calmState.month === mk ? calmState.unchanged : EMPTY_IDS;
  const calmMonth =
    cardsReady &&
    cards.filter((c) => !c.catalog).length > 0 &&
    cards.filter((c) => !c.catalog).every((c) => unchangedCards.has(c.id));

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

  const refreshHistory = useCallback(async () => {
    if (!client) return;
    try {
      const h = await client.getEventHistory(60);
      setHistory(h?.events || []);
    } catch {
      // 记录是审计增强，读取失败不打断对局。
    }
  }, [client]);

  useEffect(() => {
    if (!client || !state) return;
    void refreshHistory();
  }, [client, state, refreshHistory]);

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
          message: String(result.message || '动作已结算。'),
          deltas: metricDeltas(before, after),
          stories: (outcome?.stories || []).map((s: Raw) => ({
            title: String(s?.title || ''),
            silo: s?.silo_name ? String(s.silo_name) : undefined,
            category: s?.category ? String(s.category) : undefined,
            description: s?.description ? String(s.description) : undefined,
          })),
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
      showToast(`已保存 ${state?.silo?.name || '驻地'}（${yearLabel(state || {})}）。`);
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

      <main className="layout">
        <SeatColumn seats={seats} onSelect={(seat) => setDrawer({ seat })} />
        <AgendaColumn
          cards={cards}
          monthKey={monthKey(state)}
          slotsUsed={budgetUsed}
          slotLimit={budgetLimit}
          enforced={budgetEnforced}
          busy={busy}
          receipts={receipts}
          executedKeys={executed}
          unchanged={unchangedCards}
          calmMonth={calmMonth}
          onExecute={onExecute}
        />
        <TimelineColumn
          issued={issued}
          queued={queued}
          pending={pending}
          rumors={rumors}
          history={history}
          monthKey={monthKey(state)}
          suspicion={Number(state?.agent?.suspicion_level || 0)}
          busy={busy}
          clientKind={client?.kind || 'debug'}
          onEndMonth={onEndMonth}
          onSave={onSave}
          onOpenDrawer={openSituation}
        />
      </main>

      <footer className="foot">
        <span>引擎出数，界面不掷骰 · 同种子同一串选择 = 同一局</span>
        <span>
          {client?.kind === 'debug' ? '浏览器联调 · 同一引擎进程' : '桌面版 · Wails 绑定'}
        </span>
      </footer>

      {toast && <div className="toast">{toast}</div>}

      {settlement && (
        <SettlementScreen
          settlement={settlement}
          pendingEnding={Boolean(victory)}
          onContinue={() => setSettlement(null)}
        />
      )}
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
