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

// 议事桌的界面预算：每月最多写入 3 条指令。服务端门槛开启时以
// state.directive_budget 为准；这里只做未开启时的界面兜底。
export const SLOT_LIMIT = 3;
// 服务端账本里「本月已接过指令」的部门，在目标选择里的占位文案。
export const BUDGET_OCCUPY = '本月已接过一条指令';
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

// 引擎的内容/故事/回执文本里仍夹带英文部门名、历法与阶层标记。
// 这里只在展示层做转写：不改 action id、不改结算、不改任何隐藏值。
// 部门名按长词优先，且用词边界，避免误伤 Mayor_1 / Supply_1 这类素材键。
const DEPT_TEXT_ZH: [RegExp, string][] = [
  [/\bAgricultural\b/g, '农业部'],
  [/\bMechanical\b/g, '机械部'],
  [/\bJudicial\b/g, '司法部'],
  [/\bMedical\b/g, '医疗部'],
  [/\bPolice\b/g, '警察局'],
  [/\bSupply\b/g, '补给部'],
  [/\bMines\b/g, '矿业部'],
  [/\bMayor\b/g, '市长办公室'],
  // 已经是「IT 部」的不要重复成「IT 部 部」。
  [/\bIT\b(?!\s*部)/g, 'IT 部'],
];

export function zhText(text: string): string {
  if (!text) return '';
  let out = text
    .replace(/（B）/g, '（确信）')
    .replace(/\(B\)/g, '（确信）')
    .replace(/\bB\s*≥\s*/g, '确信 ≥ ')
    .replace(/\bB\s*<\s*/g, '确信 < ')
    .replace(/\bB\s*值/g, '确信')
    .replace(/\bAP\b/g, '行动点')
    // 引擎少量文案仍写 "Silo 1"/"Silo 18"；展示层统一为中文堡名，不改引擎文本。
    .replace(/\bSilo\s*(\d+)\b/g, '$1 号地堡')
    .replace(/\bSTATION\b/g, '驻地');
  // 历法：Year 122 Month 1 → 122 年 1 月。
  out = out
    .replace(/\bYear\s+(\d{1,4})\b/gi, '$1 年')
    .replace(/\bMonth\s+(\d{1,2})\b/gi, '$1 月');
  // 阶层标记：COMMONER CLASS / SOCIETY RANK: ELITE 等旧壳残留。
  out = out
    .replace(/\bCOMMONER\s+CLASS\b/gi, '平民阶层')
    .replace(/\bELITE\s+CLASS\b/gi, '精英阶层')
    .replace(/\bSOCIETY\s+RANK\s*:\s*ELITE\b/gi, '社会阶层：精英层')
    .replace(/\bSOCIETY\s+RANK\s*:\s*COMMONER\b/gi, '社会阶层：平民层')
    .replace(/\bCOMMONER\b/g, '平民层')
    .replace(/\bELITE\b/g, '精英层');
  for (const [re, zh] of DEPT_TEXT_ZH) out = out.replace(re, zh);
  return out;
}

// 阶层字段可能是 COMMONER / ELITE / "COMMONER CLASS" 等写法；统一到中文。
export function classLabel(raw: unknown): string {
  const key = String(raw || '')
    .toUpperCase()
    .replace(/\s+/g, ' ')
    .trim();
  if (CLASS_LABELS[key]) return CLASS_LABELS[key];
  if (key.includes('COMMONER')) return '平民层';
  if (key.includes('ELITE')) return '精英层';
  return String(raw || '');
}

// 建档时引擎接收 ASSIGNED_STATION 这类占位名；真名由引擎回填，兜底不露占位符。
export function placeLabel(raw: unknown): string {
  const name = String(raw || '').trim();
  if (!name || name === 'ASSIGNED_STATION') return '驻地';
  return zhText(name);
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
    // 公开快照的 professions[].beliefs 可能不下发；优先用引擎新补的
    // information_progress.departments[].facts（部门信念层，含 kind/渗透月）。
    const detailed: Raw[] = cover?.facts || [];
    const facts =
      detailed.length > 0
        ? detailed.map((f: Raw) => ({
            factId: String(f.fact_id || ''),
            kind: f.kind ? String(f.kind) : undefined,
            displayTitle: f.display_title ? String(f.display_title) : undefined,
            title: f.title ? String(f.title) : undefined,
            b: Number(f.b || 0),
            matured: Boolean(f.matured),
            shareable: Boolean(f.shareable),
            permeating: Boolean(f.permeating),
            monthsLeft: Number(f.months_left || 0),
            leak: Boolean(f.leak),
            faction: Boolean(f.faction),
          }))
        : (p.beliefs || [])
            .filter((b: Raw) => Number(b?.b || 0) > 0)
            .map((b: Raw) => ({
              factId: String(b.fact_id),
              kind: 'normal',
              b: Number(b.b || 0),
              matured: Boolean(b.matured),
            }))
            .sort((a: Raw, b: Raw) => b.b - a.b);
    const status = professionStatus(p, Boolean(occupancy[p.name]));
    return {
      id: Number(p.id || 0),
      name: String(p.name || ''),
      label: professionLabel(String(p.name || '')),
      classType: classLabel(p.class_type),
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
    const conn = agentConnections(state);
    return (state?.silo?.professions || []).map((p: Raw) => {
      const occupiedBy = occupancy[p.name];
      const alert = Number(p.alertness || 0);
      const tone: Tone = alert >= 0.5 ? 'bad' : alert >= 0.3 ? 'warn' : 'ok';
      return {
        value: String(p.name),
        label: professionLabel(String(p.name)),
        note: occupiedBy
          ? occupiedBy === BUDGET_OCCUPY
            ? occupiedBy
            : `本月已接「${occupiedBy}」`
          : `戒备 ${fmtB(alert)} · 人脉 ${fmtB(Number(conn.get(String(p.name)) || 0))}`,
        tone: occupiedBy ? 'flat' : tone,
        disabled: Boolean(occupiedBy),
        disabledReason: occupiedBy
          ? occupiedBy === BUDGET_OCCUPY
            ? '该部门本月已接过一条指令'
            : `该部门本月已承接「${occupiedBy}」`
          : undefined,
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
  const playerFacts: Raw[] = state?.information_progress?.player_facts || [];
  const known = new Set<string>();
  const out: FragmentChoice[] = [];
  if (playerFacts.length > 0) {
    // 玩家材料账本与 Share Info 的资格同源；不再从 known_fragments 反推。
    for (const f of playerFacts) {
      const id = String(f?.fact_id || '');
      if (!id) continue;
      known.add(id);
      out.push({
        id,
        label: String(f.display_title || library.get(id)?.title || id),
        b: Number(f.b ?? f.belief ?? 0),
        shareable: Boolean(f.shareable),
        fake: false,
      });
    }
  } else {
    const agent = state?.agent || {};
    const beliefs = new Map<string, number>();
    for (const b of agent.beliefs || []) beliefs.set(String(b.fact_id), Number(b.b || 0));
    for (const id of agent.known_fragments || []) {
      const factId = String(id);
      known.add(factId);
      const b = beliefs.get(factId);
      out.push({
        id: factId,
        label: String(library.get(factId)?.title || factId),
        b,
        shareable: typeof b === 'number' && b >= SHARE_FLOOR,
        fake: false,
      });
    }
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

const GROUP_LABELS: Record<string, string> = {
  common: '通用',
  profession: '职务',
  station: '驻地',
  player_event: '事件',
  silo1: '1 号',
  faction: '派系',
};

function agentConnections(state: Raw): Map<string, number> {
  const byId = new Map<number, string>();
  for (const p of state?.silo?.professions || []) byId.set(Number(p.id || 0), String(p.name));
  const out = new Map<string, number>();
  for (const c of state?.agent?.connections || []) {
    const name = byId.get(Number(c.profession_id || 0));
    if (name) out.set(name, Number(c.value || 0));
  }
  return out;
}

function bandRank(band: unknown): number {
  const b = String(band || '');
  if (b === 'high') return 3;
  if (b === 'mid' || b === 'medium') return 2;
  if (b === 'low') return 1;
  return 0;
}

interface BuildCtx {
  state: Raw;
  occupancy: Record<string, string>;
  library: Map<string, Raw>;
  knownIds: Set<string>;
  knownOnly: boolean;
}

function makeOption(
  ctx: BuildCtx,
  cardId: string,
  action: Raw,
  opts: {
    label?: string;
    suffix?: string;
    presetTarget?: string;
    presetFragments?: string[];
    tag?: string;
  } = {},
): OptionView {
  const targetType = String(action.target_type || 'NONE');
  const actionKey = `${action.action_type}:${action.id}`;
  return {
    key: `${cardId}-${actionKey}-${opts.suffix || opts.presetTarget || 'x'}`,
    actionKey,
    action,
    label: zhText(opts.label || String(action.label || action.id)),
    description: displayDescription(action),
    apCost: Number(action.ap_cost || 0),
    durationMonths: Number(action.duration_months || 0),
    targetType,
    enabled: Boolean(action.enabled),
    disabledReason: action.disabled_reason ? zhText(String(action.disabled_reason)) : undefined,
    targets: targetChoices(ctx.state, targetType, ctx.occupancy),
    fragments:
      action.action_type === 'SHARE_INFO'
        ? fragmentChoices(ctx.state, ctx.library, true).filter((f) => ctx.knownIds.has(f.id))
        : [],
    fakeFragments:
      action.action_type === 'SHARE_INFO' && !ctx.knownOnly
        ? fragmentChoices(ctx.state, ctx.library, false).filter((f) => f.fake)
        : [],
    presetTarget: opts.presetTarget,
    presetFragments: opts.presetFragments,
    tag: opts.tag,
  };
}

function deferOption(cardId: string): OptionView {
  return {
    key: `${cardId}-defer`,
    actionKey: `DEFER:${cardId}`,
    action: {
      id: 'DEFER',
      action_type: 'DEFER',
      label: '按住不动',
      target_type: 'NONE',
      ap_cost: 0,
      duration_months: 0,
    },
    label: '按住不动',
    description: '这个月不处理这张局势。不消耗指令，但世界不会等你。',
    apCost: 0,
    durationMonths: 0,
    targetType: 'NONE',
    enabled: true,
    targets: [],
    fragments: [],
    fakeFragments: [],
    defer: true,
  };
}

// 策展式议程：先读本月真实局面，再把可用动作按「局势」重新编排。
// 没有新的局势字段可用，所以标题与正文只引用快照里已经存在的读数；
// 缺的「局势 / 待结算后果」放在 04 文档的只读 DTO 请求里，不在这里编造。
function makeBuildCtx(
  state: Raw,
  occupancy: Record<string, string>,
  library: Map<string, Raw>,
  allFragments: string[],
): BuildCtx {
  const libraryWithAll = new Map(library);
  for (const id of allFragments) {
    if (!libraryWithAll.has(id)) libraryWithAll.set(id, { id, title: id });
  }
  const playerFactIds = (state?.information_progress?.player_facts || [])
    .map((f: Raw) => String(f?.fact_id || ''))
    .filter(Boolean);
  return {
    state,
    occupancy,
    library: libraryWithAll,
    knownIds: new Set<string>(
      playerFactIds.length > 0 ? playerFactIds : state?.agent?.known_fragments || [],
    ),
    knownOnly: allFragments.length === 0,
  };
}

export function buildAgenda(
  state: Raw,
  occupancy: Record<string, string>,
  library: Map<string, Raw>,
  allFragments: string[],
): AgendaCardView[] {
  const actions: Raw[] = (state?.available_actions || []).filter((a: Raw) => a && a.id);
  if (actions.length === 0) return [];
  const ctx = makeBuildCtx(state, occupancy, library, allFragments);
  const byId = new Map<string, Raw>();
  for (const a of actions) byId.set(String(a.id), a);
  const depts: Raw[] = state?.silo?.professions || [];
  const deptByName = new Map<string, Raw>();
  for (const p of depts) deptByName.set(String(p.name), p);
  const conn = agentConnections(state);
  const deptLabel = (p: Raw) => professionLabel(String(p.name));
  const safeRanked = [...depts].sort((a, b) => {
    const alert = Number(a.alertness || 0) - Number(b.alertness || 0);
    if (Math.abs(alert) > 0.001) return alert;
    return Number(conn.get(String(b.name)) || 0) - Number(conn.get(String(a.name)) || 0);
  });
  const alertRanked = [...depts].sort(
    (a, b) => Number(b.alertness || 0) - Number(a.alertness || 0),
  );
  const topAlert = alertRanked[0];
  const safe1 = safeRanked[0];
  const safe2 = safeRanked.find((p) => p.name !== safe1?.name);
  const pickDept = (names: string[]): Raw | undefined =>
    names
      .map((n) => deptByName.get(n))
      .filter((p): p is Raw => Boolean(p))
      .sort((a, b) => Number(a.alertness || 0) - Number(b.alertness || 0))[0];

  const agent = state?.agent || {};
  const playerFacts: Raw[] = state?.information_progress?.player_facts || [];
  const shareable = playerFacts
    .filter((f: Raw) => Boolean(f?.shareable))
    .map((f: Raw) => ({
      id: String(f.fact_id || ''),
      b: Number(f.belief || 0),
      title: String(f.display_title || ''),
    }))
    .sort((a: { b: number }, b: { b: number }) => b.b - a.b);
  const shareableCount =
    state?.information_progress?.shareable_fact_count !== undefined
      ? Number(state.information_progress.shareable_fact_count)
      : shareable.length;
  const strongest = shareable[0];
  const factTitle = (id: string) =>
    zhText(String(shareable.find((f: Raw) => f.id === id)?.title || ctx.library.get(id)?.title || '一份材料'));
  const gather = actions.find((a) => a.action_type === 'GATHER_INFO');
  const share = actions.find((a) => a.action_type === 'SHARE_INFO');
  const build = actions.find((a) => a.action_type === 'BUILD_CONNECTION');

  // 开局只有探查一条路：用四个真实选项表达「先向谁开口」。
  if (actions.length === 1 && gather) {
    const opening = ['Judicial', 'Police', 'Supply']
      .map((n) => deptByName.get(n))
      .filter((p): p is Raw => Boolean(p));
    const options = opening.map((d) =>
      makeOption(ctx, 'opening', gather, {
        label: `先向${deptLabel(d)}开口`,
        suffix: String(d.name),
        presetTarget: String(d.name),
        tag: '开局',
      }),
    );
    options.push(deferOption('opening'));
    return [
      {
        id: 'opening',
        kicker: '开局',
        title: '第一次点名',
        note: '你刚落地，手里只有探查这一条路。先向谁开口，会决定你最早在哪个部门留下痕迹；探查失败会抬高目标戒备。',
        options,
        severity: 'warn',
      },
    ];
  }

  const cards: AgendaCardView[] = [];

  // 1. 底盘：资源曲线与秩序压力。
  const supplies = resourceOf(state, 'Supplies');
  const energy = resourceOf(state, 'Energy');
  const materials = resourceOf(state, 'Materials');
  const supplyAmount = Number(supplies?.amount || 0);
  const supplyNet = Number(supplies?.net_balance || 0);
  const energyAmount = Number(energy?.amount || 0);
  const energyNet = Number(energy?.net_balance || 0);
  const monthsLeft = (amount: number, net: number) =>
    net < 0 ? Math.max(0, Math.floor(amount / -net)) : null;
  const supplyMonths = monthsLeft(supplyAmount, supplyNet);
  const energyMonths = monthsLeft(energyAmount, energyNet);
  const rebellion = Number(state?.silo?.rebellion || 0);
  const groundTitle =
    supplyMonths !== null && supplyMonths <= 24
      ? `补给按当前速度还能撑 ${supplyMonths} 个月`
      : energyMonths !== null && energyMonths <= 24
        ? `能源按当前速度还能撑 ${energyMonths} 个月`
        : rebellion >= 0.25
          ? `叛乱 ${fmtPct(rebellion)}，秩序在松动`
          : '底盘暂时稳住了';
  const groundNote = `补给 ${fmtInt(supplyAmount)}（${signed(supplyNet, 1)}/月）· 能源 ${fmtInt(
    energyAmount,
  )}（${signed(energyNet, 1)}/月）· 材料 ${fmtInt(Number(materials?.amount || 0))}。没有指派的维护不会自己发生。`;
  const groundOptions: OptionView[] = [];
  const basic = byId.get('BASIC_ENERGY_MAINTENANCE');
  if (basic) {
    groundOptions.push(
      makeOption(ctx, 'ground', basic, {
        label: '先组织基础维护，稳住能源与设备',
        tag: '底盘',
      }),
    );
  }
  const resourceAction = actions.find((a) => String(a.target_type || '') === 'RESOURCE');
  if (resourceAction) {
    const worst = ['Supplies', 'Energy', 'Materials']
      .map((type) => resourceOf(state, type))
      .filter(Boolean)
      .sort((a: Raw, b: Raw) => Number(a.amount || 0) - Number(b.amount || 0))[0];
    groundOptions.push(
      makeOption(ctx, 'ground', resourceAction, {
        label: `调拨${RESOURCE_LABELS[String(worst?.type || 'Supplies')] || '库存'}`,
        suffix: String(worst?.type || ''),
        presetTarget: String(worst?.type || ''),
        tag: '底盘',
      }),
    );
  } else if (gather) {
    const d = pickDept(['Supply', 'Agricultural', 'Mechanical']);
    if (d) {
      groundOptions.push(
        makeOption(ctx, 'ground', gather, {
          label: `去${deptLabel(d)}查库存去向`,
          suffix: String(d.name),
          presetTarget: String(d.name),
          tag: '底盘',
        }),
      );
    }
  }
  if (build) {
    const d = pickDept(['Supply', 'Mechanical', 'Agricultural']);
    if (d) {
      groundOptions.push(
        makeOption(ctx, 'ground', build, {
          label: `把${deptLabel(d)}变成你的渠道`,
          suffix: String(d.name),
          presetTarget: String(d.name),
          tag: '底盘',
        }),
      );
    }
  }
  if (groundOptions.length > 0) {
    cards.push({
      id: 'ground',
      kicker: '底盘',
      title: groundTitle,
      note: groundNote,
      severity: supplyMonths !== null && supplyMonths <= 12 ? 'bad' : supplyNet < 0 || energyNet < 0 ? 'warn' : 'ok',
      options: [...groundOptions.slice(0, 3), deferOption('ground')],
    });
  }

  // 2. 人：材料与部门注意力。
  const suspicion = Number(agent.suspicion_level || 0);
  const topAlertValue = Number(topAlert?.alertness || 0);
  const peopleTitle =
    shareableCount > 0
      ? `手里有 ${shareableCount} 份够格材料`
      : topAlert && topAlertValue >= 0.15
        ? `${deptLabel(topAlert)}开始留意你`
        : '还没人认真盯你';
  const peopleNote = `最高戒备 ${topAlert ? `${deptLabel(topAlert)} ${fmtB(topAlertValue)}` : '无'} · 你的怀疑 ${fmtB(
    suspicion,
  )} · 可离手材料 ${shareableCount} 份${
    strongest ? `（最强「${strongest.title || factTitle(strongest.id)}」确信 ${fmtB(strongest.b)}）` : ''
  }。`;
  const peopleOptions: OptionView[] = [];
  if (shareableCount > 0 && share && safe1) {
    peopleOptions.push(
      makeOption(ctx, 'people', share, {
        label: `把「${factTitle(strongest.id)}」交给${deptLabel(safe1)}`,
        suffix: `a-${safe1.name}`,
        presetTarget: String(safe1.name),
        presetFragments: [strongest.id],
        tag: '材料',
      }),
    );
    if (safe2) {
      peopleOptions.push(
        makeOption(ctx, 'people', share, {
          label: `换给${deptLabel(safe2)}，分散接收面`,
          suffix: `b-${safe2.name}`,
          presetTarget: String(safe2.name),
          presetFragments: [strongest.id],
          tag: '材料',
        }),
      );
    }
  } else if (gather) {
    if (topAlert) {
      peopleOptions.push(
        makeOption(ctx, 'people', gather, {
          label: `去${deptLabel(topAlert)}把传闻问实`,
          suffix: `a-${topAlert.name}`,
          presetTarget: String(topAlert.name),
          tag: '材料',
        }),
      );
    }
    if (safe1) {
      peopleOptions.push(
        makeOption(ctx, 'people', gather, {
          label: `去${deptLabel(safe1)}找新的线索`,
          suffix: `b-${safe1.name}`,
          presetTarget: String(safe1.name),
          tag: '材料',
        }),
      );
    }
  }
  if (build && safe1) {
    peopleOptions.push(
      makeOption(ctx, 'people', build, {
        label: `先和${deptLabel(safe1)}建立人脉`,
        suffix: `c-${safe1.name}`,
        presetTarget: String(safe1.name),
        tag: '关系',
      }),
    );
  }
  if (peopleOptions.length > 0) {
    cards.push({
      id: 'people',
      kicker: '人',
      title: peopleTitle,
      note: peopleNote,
      severity:
        suspicion >= 0.6 || topAlertValue >= 0.5
          ? 'bad'
          : shareableCount > 0 || topAlertValue >= 0.15
            ? 'warn'
            : 'ok',
      options: [...peopleOptions.slice(0, 3), deferOption('people')],
    });
  }

  // 3. 墙外：邻堡风声与信道。
  const neighbors: Raw[] = state?.world?.neighbors || [];
  const worstNeighbor = [...neighbors].sort(
    (a, b) => bandRank(b.rebellion_band) - bandRank(a.rebellion_band),
  )[0];
  const wallTitle =
    worstNeighbor && bandRank(worstNeighbor.rebellion_band) >= 2
      ? `${worstNeighbor.name}的叛乱在${bandLabel(String(worstNeighbor.rebellion_band))}`
      : '墙外只有低档风声';
  const wallNote = `邻堡 ${neighbors.length > 0 ? neighbors.length : '无'} 个 · 1 号曝光 ${fmtB(
    Number(state?.world?.silo1_exposure || 0),
  )} · 驻地曝光 ${fmtB(Number(state?.world?.station_exposure || 0))}。邻堡只给档位，不给你精确值。`;
  const wallOptions: OptionView[] = [];
  const wallLabels: Record<string, string> = {
    ESCAPE_SPILLOVER_IT_LINE: '借 IT 专线开一条夹带信道',
    ESCAPE_SPILLOVER_CROSS_SIGNAL: '用跨堡信号试探回应',
    ESCAPE_SPILLOVER_PHYSICAL: '走实体交接，把东西带出去',
  };
  for (const a of actions.filter((x) => wallLabels[String(x.id)])) {
    wallOptions.push(
      makeOption(ctx, 'wall', a, {
        label: wallLabels[String(a.id)],
        suffix: String(a.id),
        tag: '信道',
      }),
    );
    if (wallOptions.length >= 3) break;
  }
  const station = byId.get('STATION_INTEL');
  if (wallOptions.length < 3 && station) {
    wallOptions.push(
      makeOption(ctx, 'wall', station, {
        label: '先从驻地情报网打听墙外',
        tag: '情报',
      }),
    );
  }
  if (wallOptions.length < 3 && gather) {
    const d = pickDept(['IT', 'Mayor']);
    if (d) {
      wallOptions.push(
        makeOption(ctx, 'wall', gather, {
          label: `去${deptLabel(d)}侧面打听墙外`,
          suffix: `side-${d.name}`,
          presetTarget: String(d.name),
          tag: '情报',
        }),
      );
    }
  }
  if (wallOptions.length > 0) {
    cards.push({
      id: 'wall',
      kicker: '墙外',
      title: wallTitle,
      note: wallNote,
      severity:
        bandRank(worstNeighbor?.rebellion_band) >= 3
          ? 'bad'
          : bandRank(worstNeighbor?.rebellion_band) >= 2
            ? 'warn'
            : 'ok',
      options: [...wallOptions.slice(0, 3), deferOption('wall')],
    });
  }

  // 4. 职务：这个月能用的岗位权限与驻地操作。
  const profession = String(agent.profession || '');
  const professionActions = actions.filter((a) => a.action_type === 'PROFESSION_ACTION');
  const officeEvents = actions.filter(
    (a) =>
      a.action_type === 'PLAYER_EVENT' &&
      !String(a.id).startsWith('ESCAPE_SPILLOVER') &&
      String(a.id) !== 'BASIC_ENERGY_MAINTENANCE',
  );
  const officeLabels: Record<string, string> = {
    IT_SURVEILLANCE: '用监控把目标部门拉近',
    IT_COVER_UP: '抹掉目标部门手里的材料',
    STATION_INTEL: '从驻地情报网摸一遍他们的反应',
    investigate_dispatch: '让调度记录替你说话',
    expose_execution_failure: '把一次执行失败摆到台面上',
    ESCAPE_PREP_SUIT_REPAIR: '先修好出逃要用的护具',
    ESCAPE_DRILL: '组织一次不声张的演练',
    SUPPLY_DISPATCH: '让补给部调一笔库存',
  };
  const officeOptions: OptionView[] = [];
  const officeTargets = [topAlert, alertRanked[1], safe1].filter(Boolean) as Raw[];
  professionActions.slice(0, 2).forEach((a, idx) => {
    const target = officeTargets[idx] || officeTargets[0];
    if (!target) return;
    const label = officeLabels[String(a.id)]
      ? `${officeLabels[String(a.id)]}（${deptLabel(target)}）`
      : `${a.label}（${deptLabel(target)}）`;
    officeOptions.push(
      makeOption(ctx, 'office', a, {
        label,
        suffix: String(a.id),
        presetTarget: String(target.name),
        tag: '职务',
      }),
    );
  });
  if (officeOptions.length < 3) {
    const extra = station || officeEvents[0];
    if (extra) {
      officeOptions.push(
        makeOption(ctx, 'office', extra, {
          label: officeLabels[String(extra.id)] || String(extra.label || extra.id),
          suffix: `extra-${extra.id}`,
          tag: extra.action_type === 'STATION_OPERATION' ? '驻地' : '事件',
        }),
      );
    }
  }
  if (officeOptions.length < 3) {
    const extra = officeEvents.find((a) => !officeOptions.some((o) => o.actionKey.endsWith(String(a.id))));
    if (extra) {
      officeOptions.push(
        makeOption(ctx, 'office', extra, {
          label: officeLabels[String(extra.id)] || String(extra.label || extra.id),
          suffix: `second-${extra.id}`,
          tag: '事件',
        }),
      );
    }
  }
  if (officeOptions.length > 0) {
    cards.push({
      id: 'office',
      kicker: '职务',
      title: `${professionLabel(profession)}的职务窗口`,
      note: '职务权限只能在这个月用一次；掩盖与监控都会留下自己的痕迹。',
      severity: 'ok',
      options: [...officeOptions.slice(0, 3), deferOption('office')],
    });
  }

  // 5. 案卷：策展卡之外的指令，默认折叠；保证长尾动作不被藏掉。
  const covered = new Set<string>();
  for (const card of cards) {
    for (const o of card.options) {
      if (!o.defer) covered.add(o.actionKey);
    }
  }
  const rest = actions.filter((a) => !covered.has(`${a.action_type}:${a.id}`));
  if (rest.length > 0) {
    cards.push({
      id: 'catalog',
      kicker: '案卷',
      title: `其余可做的事（${rest.length}）`,
      note: '策展卡之外的指令都在这里；长尾动作不会被藏起来，但不会自动排进议程。',
      severity: 'flat',
      catalog: true,
      options: rest.map((a) =>
        makeOption(ctx, 'catalog', a, {
          tag: GROUP_LABELS[String(a.group || '')] || '',
        }),
      ),
    });
  }

  return cards;
}

function agendaTone(raw: unknown): Tone {
  const v = String(raw || '');
  if (v === 'ok' || v === 'warn' || v === 'bad') return v;
  return 'flat';
}

function deadlineText(card: Raw): string | undefined {
  const year = Number(card?.deadline_year || 0);
  const month = Number(card?.deadline_month || 0);
  const note = String(card?.deadline_note || '').trim();
  if (year > 0 && month > 0) {
    return `${note ? `${note} · ` : '倒计时：'}${year} 年 ${month} 月到期`;
  }
  return note || undefined;
}

// 引擎策展议程：标题、风险分档、倒计时、选项与指令预算都来自
// GetAgendaView；这里只把 action_id 接回动作定义，并补界面自己的
// 「按住不动」与长尾案卷。卡组按 id 对齐，重排不会串卡。
export function buildAgendaFromView(
  view: Raw,
  state: Raw,
  occupancy: Record<string, string>,
  library: Map<string, Raw>,
  allFragments: string[],
): AgendaCardView[] {
  const actions: Raw[] = (state?.available_actions || []).filter((a: Raw) => a && a.id);
  const ctx = makeBuildCtx(state, occupancy, library, allFragments);
  const byId = new Map<string, Raw>();
  for (const action of actions) byId.set(String(action.id), action);

  const cards: AgendaCardView[] = [];
  const covered = new Set<string>();
  for (const raw of view?.cards || []) {
    const id = String(raw?.id || '');
    if (!id) continue;
    const options: OptionView[] = [];
    const rawOptions: Raw[] = raw?.options || [];
    rawOptions.forEach((option: Raw, index: number) => {
      const action = byId.get(String(option?.action_id || ''));
      if (!action) return;
      const built = makeOption(ctx, id, action, {
        label: String(option.label || action.label || action.id),
        suffix: `${String(option.preset_target || 'no-target')}-${index}`,
        presetTarget: option.preset_target ? String(option.preset_target) : undefined,
        presetFragments: Array.isArray(option.preset_fragments)
          ? option.preset_fragments.map(String)
          : undefined,
      });
      // 引擎下发的代价/门槛是权威读数，覆盖动作定义里的默认值。
      built.enabled = Boolean(option.enabled);
      built.disabledReason = option.disabled_reason
        ? zhText(String(option.disabled_reason))
        : undefined;
      built.apCost = Number(option.ap_cost ?? built.apCost);
      built.durationMonths = Number(option.duration_months ?? built.durationMonths);
      built.expectedEffect = option.expected_effect
        ? zhText(String(option.expected_effect))
        : undefined;
      built.knownRisk = option.known_risk ? zhText(String(option.known_risk)) : undefined;
      covered.add(`${action.action_type}:${action.id}`);
      options.push(built);
    });
    if (options.length === 0) continue;
    options.push(deferOption(id));
    cards.push({
      id,
      kicker: zhText(String(raw.kicker || '')),
      title: zhText(String(raw.title || '')),
      note: zhText(String(raw.note || '')),
      severity: agendaTone(raw.severity),
      deadline: deadlineText(raw),
      options,
    });
  }

  // 案卷：引擎没有排进四张局势卡的真实动作，默认折叠。
  const rest = actions.filter((a) => !covered.has(`${a.action_type}:${a.id}`));
  if (rest.length > 0) {
    cards.push({
      id: 'catalog',
      kicker: '案卷',
      title: `其余可做的事（${rest.length}）`,
      note: '引擎没有排进本月局势的长尾指令；在这里仍可执行，但不会自动进入议程。',
      severity: 'flat',
      catalog: true,
      options: rest.map((a) =>
        makeOption(ctx, 'catalog', a, {
          tag: GROUP_LABELS[String(a.group || '')] || '',
        }),
      ),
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
      title: zhText(String(n.name || `${n.silo_id} 号地堡`)),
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
    const silo = zhText(String(story?.silo_name || '本地'));
    const title = zhText(String(story?.title || '未命名事件'));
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
      // 月度故事正文与回执同口径：展示层统一中文，避免中英混排。
      description: story?.description ? zhText(String(story.description)) : undefined,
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
