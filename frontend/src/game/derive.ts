// 快照 → 视图模型。所有函数都是纯读：不改状态、不掷骰、不推断隐藏值。
// 数值格式与定性标签只是呈现层选择，门槛不在这里裁决。

import { categoryLabel, professionLabel } from '../logic/labels';
import type {
  AgendaCardView,
  FragmentChoice,
  MeterView,
  OptionView,
  Raw,
  ReceiptDelta,
  SeatView,
  SettlementSection,
  SettlementView,
  TargetChoice,
  TimelineItem,
  Tone,
} from './types';

// 议事桌的界面预算：每月最多写入 3 条指令。真正的服务端限制属于 P1，
// 这里只防误操作，不冒充引擎门槛。
export const SLOT_LIMIT = 3;
// 与引擎分享地板一致（events/mechanics 的 INFO_CFG.qual_rumor）。
export const SHARE_FLOOR = 0.3; // TODO(balance)：随并行轨稳定后由配置下发

const RESOURCE_LABELS: Record<string, string> = {
  Energy: '能源',
  Materials: '材料',
  Supplies: '补给',
};

const CLASS_LABELS: Record<string, string> = {
  ELITE: '精英层',
  COMMONER: '平民层',
};

// 引擎里少量动作的说明仍是英文（IT_SURVEILLANCE / IT_COVER_UP），
// 以及说明里沿用了 B、AP 这类内部记号。前端只做展示层转写，不改动作语义。
const DESCRIPTION_ZH: Record<string, string> = {
  IT_SURVEILLANCE: '用部门监控推进人脉：最多为目标部门增加 15 个人脉百分点。',
  IT_COVER_UP: '从部门信念里抹去 1–2 份材料；目标恐慌最多上升 5 个百分点，保障风险上升 3。',
};

export function zhText(text: string): string {
  return text
    .replace(/（B）/g, '（确信）')
    .replace(/\(B\)/g, '（确信）')
    .replace(/\bB\s*≥\s*/g, '确信 ≥ ')
    .replace(/\bB\s*<\s*/g, '确信 < ')
    .replace(/\bB\s*值/g, '确信')
    .replace(/\bAP\b/g, '行动点');
}

export function displayDescription(action: Raw): string {
  const id = String(action?.id || '');
  if (DESCRIPTION_ZH[id]) return DESCRIPTION_ZH[id];
  return zhText(String(action?.description || ''));
}


export function clamp01(v: number): number {
  if (!Number.isFinite(v)) return 0;
  return Math.max(0, Math.min(1, v));
}

export function fmtInt(n: number): string {
  if (!Number.isFinite(n)) return '—';
  return Math.round(n).toLocaleString('zh-CN');
}

export function fmtOne(n: number): string {
  if (!Number.isFinite(n)) return '—';
  return n.toFixed(1);
}

export function fmtPct(n: number): string {
  if (!Number.isFinite(n)) return '—';
  return `${(n * 100).toFixed(0)}%`;
}

export function fmtB(n: number): string {
  if (!Number.isFinite(n)) return '—';
  return n.toFixed(2);
}

export function signed(n: number, digits = 0): string {
  if (!Number.isFinite(n)) return '—';
  const sign = n > 0 ? '+' : '';
  return `${sign}${digits > 0 ? n.toFixed(digits) : fmtInt(n)}`;
}

export function yearLabel(state: Raw): string {
  const silo = state?.silo;
  if (!silo) return '时间未知';
  return `${silo.current_year} 年 ${silo.current_month} 月`;
}

export function isoMonthLabel(state: Raw, addMonths = 0): string {
  const silo = state?.silo;
  if (!silo) return '未知月份';
  const base = (silo.current_year || 122) * 12 + ((silo.current_month || 1) - 1) + addMonths;
  const year = Math.floor(base / 12);
  const month = (base % 12) + 1;
  return `${year} 年 ${month} 月`;
}

function resourceOf(state: Raw, type: string): Raw | undefined {
  return (state?.silo?.resources || []).find((r: Raw) => r.type === type);
}

function resourceAmount(state: Raw, type: string): number {
  return Number(resourceOf(state, type)?.amount || 0);
}

function highGood(v: number, okAt: number, warnAt: number): Tone {
  if (v >= okAt) return 'ok';
  if (v >= warnAt) return 'warn';
  return 'bad';
}

function lowGood(v: number, okAt: number, warnAt: number): Tone {
  if (v <= okAt) return 'ok';
  if (v <= warnAt) return 'warn';
  return 'bad';
}

// 顶栏只保留 5 个读数：合法性、叛乱、补给、怀疑、本月指令。
// 能源/材料/人口/威望/宣传/1 号读数收进「态势」抽屉。
export function headMeters(state: Raw): MeterView[] {
  const silo = state?.silo || {};
  const agent = state?.agent || {};
  const supplies = resourceAmount(state, 'Supplies');
  const suppliesNet = Number(resourceOf(state, 'Supplies')?.net_balance || 0);
  const suspicion = Number(agent.suspicion_level || 0);
  return [
    {
      key: 'legitimacy',
      label: '合法性',
      value: fmtPct(Number(silo.legitimacy || 0)),
      ratio: clamp01(Number(silo.legitimacy || 0)),
      tone: highGood(Number(silo.legitimacy || 0), 0.6, 0.35),
      hint: '低于 0.35 会进入危险区',
    },
    {
      key: 'rebellion',
      label: '叛乱',
      value: fmtPct(Number(silo.rebellion || 0)),
      ratio: clamp01(Number(silo.rebellion || 0)),
      tone: lowGood(Number(silo.rebellion || 0), 0.25, 0.5),
      hint: '上街的人越多，秩序越难维持',
    },
    {
      key: 'supplies',
      label: '补给',
      value: fmtInt(supplies),
      ratio: clamp01(supplies / 10000),
      tone: suppliesNet < 0 ? (supplies < 1200 ? 'bad' : 'warn') : 'ok',
      hint: `月度净变化 ${signed(suppliesNet, 1)}`,
    },
    {
      key: 'suspicion',
      label: '怀疑',
      value: fmtB(suspicion),
      ratio: clamp01(suspicion),
      tone: lowGood(suspicion, 0.3, 0.6),
      hint: 'IT 对你的单向风险；超过 0.70 会被重点盯防',
    },
  ];
}

export function slotsUsedOf(issued: { dept?: string }[]): number {
  return issued.length;
}

export function professionStatus(
  p: Raw,
  occupied: boolean,
): { status: SeatView['status']; label: string; note: string } {
  const alert = Number(p?.alertness || 0);
  const panic = Number(p?.panic_value || 0);
  if (occupied) return { status: 'occupied', label: '被指派', note: '本月已接过一件指令' };
  if (alert >= 0.5) return { status: 'alarmed', label: '严查', note: '戒备很高，接近会被盯上' };
  if (alert >= 0.3) return { status: 'tense', label: '戒备', note: '对方开始留意异常' };
  if (panic >= 0.5) return { status: 'tense', label: '紧张', note: '部门内部恐慌在扩散' };
  return { status: 'stable', label: '稳定', note: '目前按部就班' };
}

export function buildSeats(state: Raw, occupancy: Record<string, string>): SeatView[] {
  const info = state?.information_progress;
  const coverage = new Map<string, Raw>();
  for (const d of info?.departments || []) coverage.set(String(d.name), d);
  return (state?.silo?.professions || []).map((p: Raw) => {
    const cover = coverage.get(String(p.name));
    const facts = (p.beliefs || [])
      .filter((b: Raw) => Number(b?.b || 0) > 0)
      .map((b: Raw) => ({ factId: String(b.fact_id), b: Number(b.b || 0), matured: Boolean(b.matured) }))
      .sort((a: Raw, b: Raw) => b.b - a.b);
    const status = professionStatus(p, Boolean(occupancy[p.name]));
    return {
      id: Number(p.id || 0),
      name: String(p.name || ''),
      label: professionLabel(String(p.name || '')),
      classType: CLASS_LABELS[String(p.class_type || '')] || String(p.class_type || ''),
      population: Number(p.population || 0),
      status: status.status,
      statusLabel: status.label,
      statusNote: status.note,
      alertness: Number(p.alertness || 0),
      panic: Number(p.panic_value || 0),
      productivity: Number(p.productivity || 0),
      suspicion: Number(p.suspicion_level || 0),
      imprint: Number(p.player_imprint || 0),
      channelImprint: Number(p.channel_imprint || 0),
      aboveFloor: Number(cover?.above_floor || 0),
      matured: Number(cover?.matured || 0),
      facts,
    };
  });
}

function targetChoices(
  state: Raw,
  targetType: string,
  occupancy: Record<string, string>,
): TargetChoice[] {
  if (targetType === 'DEPT') {
    return (state?.silo?.professions || []).map((p: Raw) => {
      const occupiedBy = occupancy[p.name];
      const alert = Number(p.alertness || 0);
      const tone: Tone = alert >= 0.5 ? 'bad' : alert >= 0.3 ? 'warn' : 'ok';
      return {
        value: String(p.name),
        label: professionLabel(String(p.name)),
        note: occupiedBy
          ? `本月已接「${occupiedBy}」`
          : `戒备 ${fmtB(alert)}`,
        tone: occupiedBy ? 'flat' : tone,
        disabled: Boolean(occupiedBy),
        disabledReason: occupiedBy ? `该部门本月已承接「${occupiedBy}」` : undefined,
      };
    });
  }
  if (targetType === 'RESOURCE') {
    return ['Energy', 'Materials', 'Supplies'].map((type) => {
      const r = resourceOf(state, type);
      const net = Number(r?.net_balance || 0);
      return {
        value: type,
        label: RESOURCE_LABELS[type] || type,
        note: `${fmtInt(Number(r?.amount || 0))}（${signed(net, 1)}/月）`,
        tone: (net < 0 ? 'warn' : 'ok') as Tone,
      };
    });
  }
  return [];
}

function fragmentChoices(state: Raw, library: Map<string, Raw>, knownOnly: boolean): FragmentChoice[] {
  const agent = state?.agent || {};
  const known = new Set<string>(agent.known_fragments || []);
  const beliefs = new Map<string, number>();
  for (const b of agent.beliefs || []) beliefs.set(String(b.fact_id), Number(b.b || 0));
  const out: FragmentChoice[] = [];
  for (const id of known) {
    const b = beliefs.get(id);
    out.push({
      id,
      label: String(library.get(id)?.title || id),
      b,
      shareable: typeof b === 'number' && b >= SHARE_FLOOR,
      fake: false,
    });
  }
  if (!knownOnly) {
    for (const [id, meta] of library) {
      if (known.has(id)) continue;
      out.push({
        id,
        label: String(meta?.title || id),
        shareable: false,
        fake: true,
      });
    }
  }
  return out.sort((a, b) => Number(b.b || 0) - Number(a.b || 0));
}

interface CardDef {
  id: string;
  title: string;
  kicker: string;
  match: (a: Raw) => boolean;
}

const CARD_DEFS: CardDef[] = [
  {
    id: 'evidence',
    title: '取材料',
    kicker: '情报',
    match: (a) => a.action_type === 'GATHER_INFO',
  },
  {
    id: 'share',
    title: '让事实离手',
    kicker: '共证',
    match: (a) => a.action_type === 'SHARE_INFO',
  },
  {
    id: 'channel',
    title: '经营关系与通道',
    kicker: '关系',
    match: (a) =>
      a.action_type === 'BUILD_CONNECTION' || String(a.id || '').startsWith('ESCAPE_SPILLOVER'),
  },
];

function cardNote(def: CardDef, state: Raw, librarySize: number): string {
  const agent = state?.agent || {};
  const beliefs = new Map<string, number>();
  for (const b of agent.beliefs || []) beliefs.set(String(b.fact_id), Number(b.b || 0));
  const shareable = [...beliefs.values()].filter((b) => b >= SHARE_FLOOR).length;
  if (def.id === 'evidence') {
    const maxAlert = Math.max(
      0,
      ...(state?.silo?.professions || []).map((p: Raw) => Number(p.alertness || 0)),
    );
    return `探查是把传闻变成材料的唯一入口。当前最高戒备 ${fmtB(maxAlert)}；失败会继续抬高目标戒备。`;
  }
  if (def.id === 'share') {
    if (shareable === 0) {
      return '还没有够格离手的材料。先取材料：同一部门要连续被说服，确信才会越过 0.30。';
    }
    return `手里有 ${shareable} 份够格材料（确信 ≥ ${SHARE_FLOOR.toFixed(2)}）。交给部门后，事实开始不依赖你而存在。`;
  }
  if (def.id === 'channel') {
    return '建联留下渠道印记；专线与信号信道面向驻地之外。被指派过的部门本月不再接第二件事。';
  }
  return '职务动作以岗位为掩护，驻地行动把本地关系变成可核验的结果。';
}

export function buildAgenda(
  state: Raw,
  occupancy: Record<string, string>,
  library: Map<string, Raw>,
  allFragments: string[],
): AgendaCardView[] {
  const actions: Raw[] = state?.available_actions || [];
  const used = new Set<string>();
  const cards: AgendaCardView[] = [];
  const knownIds = new Set<string>(state?.agent?.known_fragments || []);
  const libraryWithAll = new Map(library);
  for (const id of allFragments) {
    if (!libraryWithAll.has(id)) libraryWithAll.set(id, { id, title: id });
  }
  // 调试模式没有全量碎片库：只列已知材料，不伪造「未核实传闻」。
  const knownOnly = allFragments.length === 0;

  const optionsFor = (def: CardDef): OptionView[] =>
    actions
      .filter((a) => !used.has(`${a.action_type}:${a.id}`) && def.match(a))
      .map((a) => {
        used.add(`${a.action_type}:${a.id}`);
        const targetType = String(a.target_type || 'NONE');
        return {
          key: `${a.action_type}:${a.id}`,
          action: a,
          label: String(a.label || a.id),
          description: displayDescription(a),
          apCost: Number(a.ap_cost || 0),
          durationMonths: Number(a.duration_months || 0),
          targetType,
          enabled: Boolean(a.enabled),
          disabledReason: a.disabled_reason ? zhText(String(a.disabled_reason)) : undefined,
          targets: targetChoices(state, targetType, occupancy),
          fragments:
            a.action_type === 'SHARE_INFO'
              ? fragmentChoices(state, libraryWithAll, true).filter((f) => knownIds.has(f.id))
              : [],
          fakeFragments:
            a.action_type === 'SHARE_INFO' && !knownOnly
              ? fragmentChoices(state, libraryWithAll, false).filter((f) => f.fake)
              : [],
        };
      });

  for (const def of CARD_DEFS) {
    const options = optionsFor(def);
    if (options.length === 0) continue;
    cards.push({
      id: def.id,
      title: def.title,
      kicker: def.kicker,
      note: cardNote(def, state, allFragments.length),
      options,
    });
  }

  // 其余动作（职务、驻地、1 号、派系、事件）统一收进「职务与驻地」。
  const rest = actions.filter((a) => !used.has(`${a.action_type}:${a.id}`));
  if (rest.length > 0) {
    const options: OptionView[] = rest.map((a) => {
      const targetType = String(a.target_type || 'NONE');
      return {
        key: `${a.action_type}:${a.id}`,
        action: a,
        label: String(a.label || a.id),
        description: displayDescription(a),
        apCost: Number(a.ap_cost || 0),
        durationMonths: Number(a.duration_months || 0),
        targetType,
        enabled: Boolean(a.enabled),
        disabledReason: a.disabled_reason ? zhText(String(a.disabled_reason)) : undefined,
        targets: targetChoices(state, targetType, occupancy),
        fragments: [],
        fakeFragments: [],
      };
    });
    cards.push({
      id: 'office',
      title: '职务与驻地',
      kicker: '权力',
      note: '职务动作以岗位为掩护；驻地行动把本地关系变成可核验的结果。',
      options,
    });
  }
  return cards;
}

export function neighborItems(state: Raw): TimelineItem[] {
  const neighbors: Raw[] = state?.world?.neighbors || [];
  return neighbors.map((n) => {
    const bands: string[] = [];
    if (n.rebellion_band) bands.push(`叛乱 ${bandLabel(String(n.rebellion_band))}`);
    if (n.population_band) bands.push(`人口 ${bandLabel(String(n.population_band))}`);
    return {
      id: `rumor-${n.silo_id}`,
      title: String(n.name || `${n.silo_id} 号地堡`),
      due: bands.join(' · ') || '状态不明',
      kind: 'rumor',
      detail: n.signal_source === 'it_line' ? '专线风声' : '信号风声',
      tone: n.rebellion_band === 'high' ? 'bad' : n.rebellion_band === 'mid' ? 'warn' : 'flat',
    };
  });
}

function bandLabel(band: string): string {
  const map: Record<string, string> = {
    low: '低',
    mid: '中',
    medium: '中',
    high: '高',
    none: '无',
  };
  return map[band] || band;
}

export function monthKey(state: Raw): string {
  return `${state?.silo?.current_year || 0}-${state?.silo?.current_month || 0}`;
}

interface MetricDef {
  key: string;
  label: string;
  read: (s: Raw) => number;
  format: (n: number) => string;
  good: 'up' | 'down';
  eps: number;
}

const METRIC_DEFS: MetricDef[] = [
  { key: 'legitimacy', label: '合法性', read: (s) => Number(s?.silo?.legitimacy || 0), format: (n) => fmtPct(n), good: 'up', eps: 0.005 },
  { key: 'rebellion', label: '叛乱', read: (s) => Number(s?.silo?.rebellion || 0), format: (n) => fmtPct(n), good: 'down', eps: 0.005 },
  { key: 'population', label: '人口', read: (s) => Number(s?.silo?.total_population || 0), format: (n) => fmtInt(n), good: 'up', eps: 0.5 },
  { key: 'suspicion', label: '怀疑', read: (s) => Number(s?.agent?.suspicion_level || 0), format: (n) => n.toFixed(3), good: 'down', eps: 0.001 },
  { key: 'energy', label: '能源', read: (s) => resourceAmount(s, 'Energy'), format: (n) => fmtInt(n), good: 'up', eps: 0.5 },
  { key: 'materials', label: '材料', read: (s) => resourceAmount(s, 'Materials'), format: (n) => fmtInt(n), good: 'up', eps: 0.5 },
  { key: 'supplies', label: '补给', read: (s) => resourceAmount(s, 'Supplies'), format: (n) => fmtInt(n), good: 'up', eps: 0.5 },
  {
    key: 'prestige',
    label: '威望',
    read: (s) => Number(s?.agent_stats?.political_prestige || 0),
    format: (n) => fmtOne(n),
    good: 'up',
    eps: 0.05,
  },
  {
    key: 'propaganda',
    label: '宣传',
    read: (s) => Number(s?.agent_stats?.propaganda_level || 0),
    format: (n) => fmtOne(n),
    good: 'up',
    eps: 0.01,
  },
];

export function metricDeltas(before: Raw, after: Raw): ReceiptDelta[] {
  const out: ReceiptDelta[] = [];
  for (const def of METRIC_DEFS) {
    const from = def.read(before);
    const to = def.read(after);
    if (Math.abs(to - from) < def.eps) continue;
    const better = def.good === 'up' ? to > from : to < from;
    out.push({
      label: def.label,
      from: def.format(from),
      to: def.format(to),
      tone: better ? 'ok' : 'bad',
    });
  }
  return out;
}

export interface SeatDelta {
  name: string;
  label: string;
  changes: { label: string; from: string; to: string; tone: Tone }[];
}

export function seatDeltas(before: Raw, after: Raw): SeatDelta[] {
  const prev = new Map<string, Raw>();
  for (const p of before?.silo?.professions || []) prev.set(String(p.name), p);
  const out: SeatDelta[] = [];
  for (const p of after?.silo?.professions || []) {
    const old = prev.get(String(p.name));
    if (!old) continue;
    const changes: SeatDelta['changes'] = [];
    const popFrom = Number(old.population || 0);
    const popTo = Number(p.population || 0);
    if (Math.abs(popTo - popFrom) >= 0.5) {
      changes.push({
        label: '人口',
        from: fmtInt(popFrom),
        to: fmtInt(popTo),
        tone: popTo >= popFrom ? 'ok' : 'bad',
      });
    }
    const numChange = (label: string, key: string, eps: number, upIsBad: boolean) => {
      const a = Number(old[key] || 0);
      const b = Number(p[key] || 0);
      if (Math.abs(b - a) < eps) return;
      const worse = upIsBad ? b > a : b < a;
      changes.push({ label, from: fmtB(a), to: fmtB(b), tone: worse ? 'bad' : 'ok' });
    };
    numChange('戒备', 'alertness', 0.005, true);
    numChange('恐慌', 'panic_value', 0.005, true);
    numChange('生产力', 'productivity', 0.005, false);
    numChange('你的印记', 'player_imprint', 0.005, false);
    if (changes.length > 0) {
      out.push({ name: String(p.name), label: professionLabel(String(p.name)), changes });
    }
  }
  return out;
}

export interface StoryGroupItem {
  title: string;
  category: string;
  description?: string;
  count: number;
}

export function groupStories(stories: Raw[]): { silo: string; items: StoryGroupItem[] }[] {
  const bySilo = new Map<string, Map<string, StoryGroupItem>>();
  for (const story of stories || []) {
    const silo = String(story?.silo_name || '本地');
    const title = String(story?.title || '未命名事件');
    const category = String(story?.category || '');
    if (!bySilo.has(silo)) bySilo.set(silo, new Map());
    const bucket = bySilo.get(silo)!;
    const existing = bucket.get(title);
    if (existing) {
      existing.count += 1;
      continue;
    }
    bucket.set(title, {
      title,
      category,
      description: story?.description ? String(story.description) : undefined,
      count: 1,
    });
  }
  return [...bySilo.entries()].map(([silo, bucket]) => ({
    silo,
    items: [...bucket.values()],
  }));
}

function storyTone(category: string): Tone {
  if (category === 'crisis') return 'bad';
  if (category === 'special') return 'warn';
  if (category === 'history') return 'ok';
  return 'flat';
}

export function buildSettlement(
  before: Raw,
  after: Raw,
  stories: Raw[],
  slotsKept: number,
  issued: { label: string; dept?: string; ap: number }[],
): SettlementView {
  const sections: SettlementSection[] = [];

  const resourceItems = (after?.silo?.resources || []).map((r: Raw) => {
    const old = (before?.silo?.resources || []).find((x: Raw) => x.type === r.type);
    const from = Number(old?.amount || 0);
    const to = Number(r.amount || 0);
    const net = Number(r.net_balance || 0);
    const diff = to - from;
    const label = RESOURCE_LABELS[r.type] || r.type;
    return {
      title: label,
      body: `${fmtInt(from)} → ${fmtInt(to)}（${signed(diff, 1)}）`,
      meta: `月度净变化 ${signed(net, 1)}`,
      tone: (diff < 0 ? 'bad' : diff > 0 ? 'ok' : 'flat') as Tone,
    };
  });
  if (resourceItems.length > 0) {
    sections.push({ id: 'resources', title: '资源', note: '月结后的库存与净变化', items: resourceItems });
  }

  const deptItems: SettlementSection['items'] = [];
  for (const d of seatDeltas(before, after)) {
    for (const c of d.changes) {
      deptItems.push({
        title: `${d.label} · ${c.label}`,
        body: `${c.from} → ${c.to}`,
        tone: c.tone,
      });
    }
  }
  if (deptItems.length > 0) {
    sections.push({
      id: 'departments',
      title: '部门',
      note: '只列发生变化的读数；未列出的部门保持原状',
      items: deptItems.slice(0, 14),
    });
  } else {
    sections.push({
      id: 'departments',
      title: '部门',
      note: '这个月没有部门读数发生变化',
      items: [],
    });
  }

  const storyItems: SettlementSection['items'] = [];
  for (const group of groupStories(stories)) {
    for (const item of group.items) {
      storyItems.push({
        title: item.title,
        body: item.description,
        meta: `${group.silo} · ${categoryLabel(item.category) || '事件'}${item.count > 1 ? ` · ×${item.count}` : ''}`,
        tone: storyTone(item.category),
        count: item.count,
      });
    }
  }
  sections.push({
    id: 'stories',
    title: '危机与故事',
    note: storyItems.length > 0 ? '按来源地合并了重复条目' : '这个月没有新的故事事件',
    items: storyItems.slice(0, 18),
  });

  const rumors = neighborItems(after);
  if (rumors.length > 0) {
    sections.push({
      id: 'rumors',
      title: '外部风声',
      note: '邻堡只给档位，不给精确值',
      items: rumors.map((r) => ({
        title: r.title,
        body: r.due,
        meta: r.detail,
        tone: r.tone,
      })),
    });
  }

  const suspicion = Number(after?.agent?.suspicion_level || 0);
  if (suspicion >= 0.6) {
    sections.push({
      id: 'warning',
      title: '风险预警',
      note: 'IT 对你是单向风险；没有洗掉怀疑的动作',
      items: [
        {
          title: suspicion >= 0.7 ? 'IT 已经盯上你' : 'IT 在重点观察你',
          body: `当前怀疑 ${suspicion.toFixed(2)}；继续公开活动会把立案概率推高。`,
          meta: '谨言慎行，或换一条不靠公开演讲的路',
          tone: 'bad',
        },
      ],
    });
  }

  sections.push({
    id: 'table',
    title: '议事桌',
    note: '本月写入的指令已经结算，不能撤回',
    items: [
      ...issued.map((i) => ({
        title: i.label,
        body: i.dept ? `交给 ${professionLabel(i.dept)}` : '由你亲自执行',
        meta: `消耗 ${i.ap} 行动点`,
        tone: 'flat' as Tone,
      })),
      {
        title: slotsKept > 0 ? `你保留了 ${slotsKept} 枚指令` : '三枚指令都用完了',
        body:
          slotsKept > 0
            ? '没有指派的事没有被处理，世界按自己的节奏推进。'
            : '这个月你把注意力全部用在了自己选定的方向上。',
        tone: 'flat',
      },
    ],
  });

  return {
    fromLabel: yearLabel(before),
    toLabel: yearLabel(after),
    sections,
    slotsKept,
  };
}

export interface InfoSummary {
  maturedTotal: number;
  aboveFloorTotal: number;
  gateFacts: number;
  permeationMonths: number;
  residentOpen: boolean;
  residentPercent: number;
  mainLine: string;
  lines: { title: string; depth: number; regressed: boolean; note?: string }[];
  nodes: { title: string; lit: boolean; count: number }[];
}

export function infoSummary(state: Raw): InfoSummary {
  const info = state?.information_progress || {};
  const departments: Raw[] = info.departments || [];
  const maturedTotal = departments.reduce((n, d) => n + Number(d.matured || 0), 0);
  const aboveFloorTotal = departments.reduce((n, d) => n + Number(d.above_floor || 0), 0);
  const resident = info.resident || {};
  const totalResidents = Number(resident.total_residents || 0);
  const accepted = Number(resident.accepted_facts || 0);
  const requiredFacts = Number(resident.required_facts || 0);
  const percent =
    requiredFacts > 0 ? clamp01(accepted / requiredFacts) : totalResidents > 0 ? 0 : 0;
  const linesProgress = state?.lines_progress || {};
  const mainLineId = String(linesProgress.main_line || '');
  const lines = (linesProgress.lines || []).map((l: Raw) => ({
    title: String(l.title || l.line || ''),
    depth: Number(l.depth || 0),
    regressed: Boolean(l.regressed),
    note: l.qual_note ? String(l.qual_note) : undefined,
  }));
  const mainLine =
    (linesProgress.lines || []).find((l: Raw) => l.line === mainLineId)?.title || '主线未定';
  const nodes = (info.nodes || []).map((n: Raw) => ({
    title: String(n.title || n.key || ''),
    lit: Boolean(n.lit),
    count: Number(n.count || 0),
  }));
  return {
    maturedTotal,
    aboveFloorTotal,
    gateFacts: Number(info.gate_fact_count || 0),
    permeationMonths: Number(info.permeation_months || 0),
    residentOpen: Boolean(resident.gate_open),
    residentPercent: percent,
    mainLine: String(mainLine),
    lines,
    nodes,
  };
}
