import { useEffect, useMemo, useState } from 'react';
import { zhText } from '../game/derive';
import type { Raw, TimelineItem, Tone } from '../game/types';
import { professionLabel } from '../logic/labels';

export interface IssuedInstruction {
  key: string;
  label: string;
  dept?: string;
  ap: number;
  durationMonths: number;
  dueLabel?: string;
}

interface Props {
  issued: IssuedInstruction[];
  queued: TimelineItem[];
  pending: Raw | null;
  resolved: Raw | null;
  resolvedLoading: boolean;
  onLoadResolved: () => void;
  rumors: TimelineItem[];
  history: Raw[];
  monthKey: string;
  historyHasMore: boolean;
  historyLoading: boolean;
  onLoadMoreHistory: () => void;
  suspicion: number;
  busy: boolean;
  clientKind: 'engine' | 'debug';
  onEndMonth: () => void;
  onSave: () => void;
  onOpenDrawer: () => void;
}

// 仍在排期里的状态；其余（triggered/resolved/failed/...）视为已经落地的历史。
const ACTIVE_STATUS = new Set(['pending', 'scheduled', 'in_progress']);

export function TimelineColumn({
  issued,
  queued,
  pending,
  resolved,
  resolvedLoading,
  onLoadResolved,
  rumors,
  history,
  monthKey,
  historyHasMore,
  historyLoading,
  onLoadMoreHistory,
  suspicion,
  busy,
  clientKind,
  onEndMonth,
  onSave,
  onOpenDrawer,
}: Props) {
  const items: Raw[] = pending?.items || [];
  const hasPending = pending !== null;
  const [resolvedOpen, setResolvedOpen] = useState(false);

  const activeItems = useMemo(
    () => items.filter((i: Raw) => ACTIVE_STATUS.has(String(i.status))),
    [items],
  );
  // 延迟事件会按楼层/地堡各排一条；同标题只留一行并标数量与最近到期。
  const activeGroups = useMemo(() => {
    const groups = new Map<
      string,
      { key: string; item: Raw; count: number; remaining: number; dueYear: number; dueMonth: number }
    >();
    for (const item of activeItems) {
      const title = String(item.title || '未命名后果');
      const key = item.kind === 'scheduled_event' ? title : String(item.id || title);
      const remaining = Number(item.remaining_months || 0);
      const dueYear = Number(item.due_year || 0);
      const dueMonth = Number(item.due_month || 0);
      const g = groups.get(key);
      if (!g) {
        groups.set(key, { key, item, count: 1, remaining, dueYear, dueMonth });
        continue;
      }
      g.count += 1;
      if (remaining < g.remaining) g.remaining = remaining;
      if (dueYear * 12 + dueMonth < g.dueYear * 12 + g.dueMonth) {
        g.dueYear = dueYear;
        g.dueMonth = dueMonth;
      }
    }
    return [...groups.values()].sort((a, b) => a.remaining - b.remaining);
  }, [activeItems]);
  const resolvedItems = useMemo<Raw[]>(
    () => (resolved?.items || []).filter((i: Raw) => !ACTIVE_STATUS.has(String(i.status))),
    [resolved],
  );
  // 引擎默认只回未结算项；resolved_count 是过滤前的权威总数，不靠前端累计。
  const resolvedCount = Number(pending?.resolved_count || 0);
  // 换月后 App 会清掉已载入的历史；面板跟着收起，避免显示成“没有已结算”。
  useEffect(() => {
    if (!resolved && !resolvedLoading && resolvedOpen) setResolvedOpen(false);
  }, [resolved, resolvedLoading, resolvedOpen]);
  // 同一条后果会在不同楼层/地堡各排一次；按标题合并，避免右栏变成计数墙。
  const resolvedGroups = useMemo(() => {
    const groups = new Map<
      string,
      { title: string; count: number; year: number; month: number; tone: Tone }
    >();
    for (const item of resolvedItems) {
      const title = String(item.title || '未命名后果');
      const g = groups.get(title) || {
        title,
        count: 0,
        year: 0,
        month: 0,
        tone: consequenceTone(item.status),
      };
      g.count += 1;
      const y = Number(item.applied_year || item.due_year || 0);
      const m = Number(item.applied_month || item.due_month || 0);
      if (y * 12 + m > g.year * 12 + g.month) {
        g.year = y;
        g.month = m;
      }
      groups.set(title, g);
    }
    return [...groups.values()].sort(
      (a, b) => b.year * 12 + b.month - (a.year * 12 + a.month) || b.count - a.count,
    );
  }, [resolvedItems]);
  const resolvedThisMonth = useMemo(
    () =>
      resolvedItems.filter((i: Raw) => {
        const y = Number(i.applied_year || 0);
        const m = Number(i.applied_month || 0);
        return y > 0 && m > 0 && `${y}-${m}` === monthKey;
      }).length,
    [resolvedItems, monthKey],
  );
  // 延迟事件只给 source_event_id；用事件历史把 ID 还原成标题，显示真实来源。
  const eventTitle = useMemo(() => {
    const map = new Map<string, string>();
    for (const ev of history || []) {
      const id = String(ev?.event_id || '');
      if (id && !map.has(id)) map.set(id, String(ev?.title || id));
    }
    return (sourceEventId: unknown): string => {
      const raw = String(sourceEventId || '');
      if (!raw) return '';
      const inner = raw.includes('content#') ? raw.split('content#')[1] : raw;
      const id = inner.split('#')[0].replace(/^(special|crisis|history|rules):/, '');
      return map.get(id) || '';
    };
  }, [history]);
  const recentEvents = useMemo(() => history || [], [history]);

  return (
    <aside className="panel future" aria-label="后果时间轴">
      <div className="section-head">
        <h2>后果时间轴</h2>
        <span>已经写下的与将要回来的</span>
      </div>

      {suspicion >= 0.6 && (
        <div className={`warnbox ${suspicion >= 0.7 ? 'bad' : ''}`} data-testid="risk-warning">
          <b>{suspicion >= 0.7 ? 'IT 已经盯上你' : 'IT 在重点观察你'}</b>
          <span>怀疑 {suspicion.toFixed(2)} · 没有洗掉怀疑的动作</span>
        </div>
      )}

      <div className="box">
        <h3>本月指令</h3>
        {issued.length === 0 && <div className="empty">还没有写入任何指令。</div>}
        {issued.map((item) => (
          <div className="order-item" key={item.key}>
            <span>
              <b>{item.label}</b>
              <span className="who"> · {item.dept ? professionLabel(item.dept) : '你亲自'}</span>
            </span>
            <span className="cost">{item.ap} 行动点</span>
          </div>
        ))}
      </div>

      <div className="box" data-testid="pending-consequences">
        <h3>待结算后果</h3>
        <div className="box-note">
          {hasPending
            ? '来自引擎排期：到期月与状态是实值；效果未定的条目只报来源，不预填结果。'
            : '引擎未下发排期，暂以本月指令的耗时作参考。'}
        </div>
        {hasPending && activeGroups.length === 0 && (
          <div className="empty">没有待结算的跨月后果。</div>
        )}
        {hasPending &&
          activeGroups.map(({ key, item, count, remaining, dueYear, dueMonth }) => {
            const effects: string[] = item.effects_known ? item.expected_effects || [] : [];
            const due =
              dueYear > 0 && dueMonth > 0 ? `${dueYear} 年 ${dueMonth} 月` : '';
            const meta = [
              consequenceStatus(item.status),
              due,
              remaining > 0 ? `还剩 ${remaining} 月` : '',
            ]
              .filter(Boolean)
              .join(' · ');
            const origin = item.source_action
              ? `来自：${actionLabel(String(item.source_action))}`
              : eventTitle(item.source_event_id)
                ? `源自：${eventTitle(item.source_event_id)}`
                : '';
            return (
              <div className={`tl-item ${consequenceTone(item.status)}`} key={key}>
                <div className="t">
                  {zhText(String(item.title || '未命名后果'))}
                  {count > 1 ? <span className="tl-count"> ×{count}</span> : null}
                </div>
                {meta && <div className="d">{meta}</div>}
                {origin && <div className="d tl-origin">{origin}</div>}
                {item.description && <div className="d tl-desc">{zhText(String(item.description))}</div>}
                {effects.length > 0 && (
                  <div className="d">预计：{zhEffect(effects.join('；'))}</div>
                )}
                {!item.effects_known && <div className="d">效果在结算时决定</div>}
                {item.rewritten && (
                  <div className="d">
                    {item.rewritten_by === 'target_ended'
                      ? '已被改写：目标已结束，原样不会生效'
                      : `已被改写：${zhText(String(item.rewritten_by || '来源已变化'))}`}
                  </div>
                )}
                {item.resolution && <div className="d">{zhText(String(item.resolution))}</div>}
              </div>
            );
          })}
        {hasPending && resolvedCount > 0 && (
          <div className="tl-resolved" data-testid="resolved-consequences">
            <button
              className="tl-resolved-toggle"
              onClick={() => {
                if (!resolvedOpen) onLoadResolved();
                setResolvedOpen((v) => !v);
              }}
              data-testid="resolved-toggle"
            >
              <span>
                已结算 {resolvedCount} 条
                {resolvedOpen && resolved ? ` · 已载入 ${resolvedItems.length}` : ''}
                {resolvedThisMonth > 0 ? ` · 本月 ${resolvedThisMonth} 条` : ''}
              </span>
              <b>{resolvedLoading ? '读取中…' : resolvedOpen ? '收起' : '查看最近 12 月'}</b>
            </button>
            {resolvedOpen && resolvedLoading && <div className="d">正在向引擎读取已结算历史…</div>}
            {resolvedOpen && !resolvedLoading && resolvedGroups.length === 0 && (
              <div className="d">最近 12 个月没有已结算条目。</div>
            )}
            {resolvedOpen &&
              !resolvedLoading &&
              resolvedGroups.map((g) => (
                <div className={`tl-item ${g.tone}`} key={`resolved-${g.title}`}>
                  <div className="t">
                    {zhText(g.title)}
                    {g.count > 1 ? <span className="tl-count"> ×{g.count}</span> : null}
                  </div>
                  <div className="d">
                    最近 {g.year > 0 ? `${g.year} 年 ${g.month} 月` : '时间未记录'} 已结算
                  </div>
                </div>
              ))}
          </div>
        )}
        {!hasPending &&
          queued.map((item) => (
            <div className={`tl-item ${item.tone || ''}`} key={item.id}>
              <div className="t">{item.title}</div>
              <div className="d">预计 {item.due} · 按动作耗时推算</div>
            </div>
          ))}
        {!hasPending && queued.length === 0 && (
          <div className="empty">没有跨月排期。</div>
        )}
      </div>

      <div className="box" data-testid="world-feed">
        <h3>最近发生</h3>
        <div className="box-note">
          {recentEvents.length > 0
            ? '按月倒序；「你的分享」「你的行动后续」之后出现的传言与排期，就是外部反应。可继续往前翻。'
            : '事件历史暂不可用；不会用本地推算替代。'}
        </div>
        {recentEvents.length === 0 && <div className="empty">还没有可读的事件记录。</div>}
        <div className="world-feed-list">
          {recentEvents.map((ev: Raw, i: number) => (
            <div className={`tl-item feed ${eventTone(String(ev?.category || ''))}`} key={`${ev?.year}-${ev?.month}-${ev?.event_id}-${i}`}>
              <div className="t">
                <span className="tl-when">
                  {ev?.year} 年 {ev?.month} 月
                </span>
                {ev?.title ? zhText(String(ev.title)) : '未命名事件'}
              </div>
              <div className="d">
                {sourceLabel(String(ev?.source || ''))}
                {ev?.description ? ` · ${zhText(String(ev.description))}` : ''}
              </div>
            </div>
          ))}
        </div>
        {historyHasMore ? (
          <button
            className="tl-more"
            onClick={onLoadMoreHistory}
            disabled={historyLoading}
            data-testid="load-more-history"
          >
            {historyLoading ? '读取中…' : '再往前看 12 条'}
          </button>
        ) : null}
      </div>

      <div className="box">
        <h3>外部风声</h3>
        {rumors.length === 0 && <div className="empty">还没有可辨认的外部信号。</div>}
        {rumors.map((item) => (
          <div className={`tl-item rumor ${item.tone || ''}`} key={item.id}>
            <div className="t">{item.title}</div>
            <div className="d">
              {item.due}
              {item.detail ? ` · ${item.detail}` : ''}
            </div>
          </div>
        ))}
      </div>

      <div className="box endbox">
        <button className="endbtn" onClick={onEndMonth} disabled={busy} data-testid="end-month">
          {busy ? '结算中…' : '结束本月'}
        </button>
        <div className="hint">
          未指派的议题不会等你；结束本月后，世界按自己的逻辑走一步。
        </div>
        <div className="end-links">
          <button className="ghost" onClick={onOpenDrawer}>
            态势与记录
          </button>
          <button
            className="ghost"
            onClick={onSave}
            disabled={busy || clientKind === 'debug'}
            title={clientKind === 'debug' ? '调试模式由引擎进程自动落盘' : '手动保存当前局面'}
          >
            存档
          </button>
        </div>
      </div>
    </aside>
  );
}

// 引擎效果文案里的指标键名是内部标识；只做展示层替换，不改引擎文本。
const EFFECT_ZH: Record<string, string> = {
  silo_population_delta: '人口变化',
  floor_stability_delta: '楼层稳定变化',
  history_burden: '历史包袱',
  panic_value: '恐慌',
  dept_tension: '部门张力',
  productivity: '生产力',
  legitimacy: '合法性',
  rebellion: '叛乱',
  cohesion: '凝聚力',
  alertness: '戒备',
  population: '人口',
  materials: '材料',
  supplies: '补给',
  energy: '能源',
  schedule_event: '后续排期',
};

function zhEffect(text: string): string {
  // 效果数组里会混入 schedule_event 这类内部标记；已知的转中文，未知的直接隐藏。
  const parts = text
    .split('；')
    .map((s) => s.trim())
    .filter(Boolean)
    .filter((s) => !/^[a-z][a-z0-9_]*$/.test(s) || s === 'schedule_event');
  let out = parts.join('；');
  for (const key of Object.keys(EFFECT_ZH).sort((a, b) => b.length - a.length)) {
    out = out.split(key).join(EFFECT_ZH[key]);
  }
  return out;
}

function consequenceStatus(status: unknown): string {  switch (String(status || '')) {
    case 'pending':
    case 'scheduled':
      return '待结算';
    case 'in_progress':
      return '进行中';
    case 'resolved':
    case 'completed':
    case 'triggered':
      return '已结算';
    case 'failed':
      return '未办成';
    case 'superseded':
      return '已作废';
    default:
      return String(status || '状态未知');
  }
}

function consequenceTone(status: unknown): Tone {
  switch (String(status || '')) {
    case 'resolved':
    case 'completed':
    case 'triggered':
      return 'ok';
    case 'failed':
      return 'bad';
    case 'superseded':
      return 'flat';
    default:
      return 'warn';
  }
}

// 行动 ID 是引擎内部键；这里只做展示层转写，不改变任何结算。
function actionLabel(action: unknown): string {
  const id = String(action || '');
  const map: Record<string, string> = {
    action_share_info: '你分享的材料',
    action_gather_info: '你的探查',
    action_build_connection: '你建立的人脉',
    SHARE_INFO: '你的分享',
    GATHER_INFO: '你的探查',
    BUILD_CONNECTION: '你建立的人脉',
  };
  return map[id] || id;
}

function sourceLabel(source: string): string {
  if (source.startsWith('ACTION:SHARE_INFO')) return '你的分享';
  if (source.startsWith('ACTION:GATHER_INFO')) return '你的探查';
  if (source.startsWith('ACTION:')) return '你的行动';
  if (source.startsWith('COMPLETION:')) return '你的行动后续';
  if (source === 'SCHEDULED') return '排期后果';
  if (source.startsWith('PASS_TIME')) return '世界推进';
  if (source.startsWith('INTEL') || source === 'CROSS_SIGNAL') return '外部信号';
  if (source.startsWith('SILO18')) return '邻堡动向';
  if (source.startsWith('OPERATION_REPORT:SILO1')) return '1 号行动回执';
  if (source.startsWith('OPERATION_REPORT:STATION')) return '驻地行动回执';
  if (source.startsWith('CROSS_EFFECT')) return '跨堡影响';
  if (source.startsWith('SHADOW:')) return '影子行动';
  if (source.startsWith('SILO1_STEWARD')) return '1 号管控';
  if (source.startsWith('CONTENT') || source === 'static' || source === 'STATIC') return '内容事件';
  // 内部 source 标识不直接给玩家看；未知来源统一中文兜底。
  return '来源未记录';
}

function eventTone(category: string): Tone {
  if (category === 'crisis') return 'bad';
  if (category === 'special') return 'warn';
  if (category === 'history') return 'ok';
  return 'flat';
}
