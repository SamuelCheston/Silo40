// 前端只读视图类型。
//
// 引擎快照本身字段很多，且随契约库演进；这里只声明呈现端真正读取的部分，
// 其余一律走 `Raw = any`。所有类型都不参与引擎判定，只用于把快照整理成
// 「议事桌」需要的视图模型。

export type Raw = any;

export interface CreateReq {
  silo_name: string;
  start_year: number;
  trait_ids: string[];
  agent_name: string;
  profession: string;
  seed?: number;
  include_silo1?: boolean;
  neighbor?: Record<string, unknown>;
  enforce_directive_budget?: boolean;
}

// GameClient 是前端唯一的引擎边界。生产用 Wails 绑定，浏览器联调用同一进程
// 的调试 HTTP。两者下发的 DTO 形状一致，动作语义完全由引擎决定。
export interface GameClient {
  readonly kind: 'engine' | 'debug';
  hasActiveGame(): Promise<boolean>;
  getState(): Promise<Raw>;
  createGame(req: CreateReq): Promise<Raw>;
  executeAction(action: Raw): Promise<Raw>;
  passTime(months: number): Promise<Raw>;
  getEventHistory(limit: number): Promise<Raw>;
  getEventHistoryBefore(limit: number, beforeEventID: number): Promise<Raw>;
  getPendingConsequences(): Promise<Raw>;
  getPendingConsequencesFiltered(filter: {
    include_resolved?: boolean;
    since_year?: number;
    since_month?: number;
  }): Promise<Raw>;
  getAgendaView(): Promise<Raw>;
  getAllFragments(): Promise<string[]>;
  getFragmentLibrary(): Promise<Raw[]>;
  saveGame(): Promise<void>;
}

export type Tone = 'ok' | 'warn' | 'bad' | 'flat';

export interface MeterView {
  key: string;
  label: string;
  value: string;
  hint?: string;
  ratio: number; // 0..1，用于进度条；非比例指标按阈值归一
  tone: Tone;
}

export interface SeatView {
  id: number;
  name: string;
  label: string;
  classType: string;
  population: number;
  status: 'occupied' | 'alarmed' | 'tense' | 'stable';
  statusLabel: string;
  statusNote: string;
  alertness: number;
  panic: number;
  productivity: number;
  suspicion: number;
  imprint: number; // 玩家印记 [0,1]
  channelImprint: number;
  aboveFloor: number;
  matured: number;
  facts: {
    factId: string;
    kind?: string;
    displayTitle?: string;
    title?: string;
    b: number;
    matured: boolean;
    shareable?: boolean;
    permeating?: boolean;
    monthsLeft?: number;
    leak?: boolean;
    faction?: boolean;
  }[];
}

export interface TargetChoice {
  value: string;
  label: string;
  note?: string;
  tone?: Tone;
  disabled?: boolean;
  disabledReason?: string;
}

export interface FragmentChoice {
  id: string;
  label: string;
  b?: number;
  shareable: boolean;
  fake: boolean;
}

export interface OptionView {
  key: string;
  actionKey: string;
  action: Raw;
  label: string;
  description: string;
  apCost: number;
  durationMonths: number;
  targetType: string;
  enabled: boolean;
  disabledReason?: string;
  targets: TargetChoice[];
  fragments: FragmentChoice[];
  fakeFragments: FragmentChoice[];
  presetTarget?: string;
  presetFragments?: string[];
  defer?: boolean;
  tag?: string;
  expectedEffect?: string;
  knownRisk?: string;
}

export interface AgendaCardView {
  id: string;
  title: string;
  kicker: string;
  note: string;
  options: OptionView[];
  severity?: Tone;
  catalog?: boolean;
  deadline?: string;
}

// ---------- 地图模型（纯展示层，不参与引擎判定） ----------

export interface MapZone {
  id: string;
  name: string;
  floorLabel: string;
  minLevel: number;
  maxLevel: number;
  population: number;
  stability: number;
  departments: string[];
  room: 'court' | 'servers' | 'housing' | 'grow' | 'water' | 'mining';
  tone: 'warn' | 'intel' | 'flat';
  hasIntel: boolean;
  statusLabel: string;
  cardIds: string[];
  x: number; // 百分比坐标（相对 900×620 剖面）
  y: number;
}

export interface MapRelation {
  from: string; // 部门 id
  to: string;
  value: number;
}

export interface MapModel {
  zones: MapZone[];
  relations: MapRelation[];
}

export interface TimelineItem {
  id: string;
  title: string;
  due: string;
  kind: 'queued' | 'done' | 'rumor';
  detail?: string;
  tone?: Tone;
}

export interface ReceiptDelta {
  label: string;
  from: string;
  to: string;
  tone: Tone;
}

export interface Receipt {
  kind: 'ok' | 'fail' | 'warn';
  title: string;
  message: string;
  deltas: ReceiptDelta[];
  stories: { title: string; silo?: string; category?: string; description?: string }[];
  spawnedCount?: number;
  timeAdvanced?: string;
}

export interface SettlementSection {
  id: string;
  title: string;
  note?: string;
  items: { title: string; body?: string; meta?: string; tone?: Tone; count?: number }[];
}

export interface SettlementView {
  fromLabel: string;
  toLabel: string;
  sections: SettlementSection[];
  slotsKept: number;
}
