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
  rumors: TimelineItem[];
  suspicion: number;
  busy: boolean;
  clientKind: 'engine' | 'debug';
  onEndMonth: () => void;
  onSave: () => void;
  onOpenDrawer: () => void;
}

export function TimelineColumn({
  issued,
  queued,
  pending,
  rumors,
  suspicion,
  busy,
  clientKind,
  onEndMonth,
  onSave,
  onOpenDrawer,
}: Props) {
  const items: Raw[] = pending?.items || [];
  const hasPending = pending !== null;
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
        {hasPending && items.length === 0 && (
          <div className="empty">没有待结算的跨月后果。</div>
        )}
        {hasPending &&
          items.map((item: Raw) => {
            const effects: string[] = item.effects_known ? item.expected_effects || [] : [];
            const due =
              Number(item.due_year) > 0 && Number(item.due_month) > 0
                ? `${item.due_year} 年 ${item.due_month} 月`
                : '';
            const remaining = Number(item.remaining_months || 0);
            const meta = [
              consequenceStatus(item.status),
              due,
              remaining > 0 ? `还剩 ${remaining} 月` : '',
            ]
              .filter(Boolean)
              .join(' · ');
            return (
              <div className={`tl-item ${consequenceTone(item.status)}`} key={String(item.id)}>
                <div className="t">{String(item.title || '未命名后果')}</div>
                {meta && <div className="d">{meta}</div>}
                {effects.length > 0 && (
                  <div className="d">预计：{zhEffect(effects.join('；'))}</div>
                )}
                {!item.effects_known && <div className="d">效果在结算时决定</div>}
                {item.rewritten && (
                  <div className="d">
                    {item.rewritten_by === 'target_ended'
                      ? '已被改写：目标已结束，原样不会生效'
                      : `已被改写：${item.rewritten_by || '来源已变化'}`}
                  </div>
                )}
                {item.resolution && <div className="d">{String(item.resolution)}</div>}
              </div>
            );
          })}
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
};

function zhEffect(text: string): string {
  let out = text;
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
