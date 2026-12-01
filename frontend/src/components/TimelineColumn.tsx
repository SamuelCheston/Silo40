import type { TimelineItem } from '../game/types';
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
  rumors,
  suspicion,
  busy,
  clientKind,
  onEndMonth,
  onSave,
  onOpenDrawer,
}: Props) {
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

      <div className="box">
        <h3>预计回执</h3>
        <div className="box-note">回执月份按动作耗时推算；引擎尚未下发待结算后果。</div>
        {queued.length === 0 && (
          <div className="empty">没有跨月排期。耗时动作会在这里留下预计回执月份。</div>
        )}
        {queued.map((item) => (
          <div className={`tl-item ${item.tone || ''}`} key={item.id}>
            <div className="t">{item.title}</div>
            <div className="d">
              预计 {item.due} · 按动作耗时推算
            </div>
          </div>
        ))}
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
