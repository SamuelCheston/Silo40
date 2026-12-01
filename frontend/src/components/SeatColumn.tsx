import type { SeatView } from '../game/types';
import { fmtInt, fmtPct } from '../game/derive';

interface Props {
  seats: SeatView[];
  onSelect: (seat: SeatView) => void;
}

export function SeatColumn({ seats, onSelect }: Props) {
  return (
    <section className="panel" aria-label="议事桌座位">
      <div className="section-head">
        <h2>议事桌</h2>
        <span>九个座位 · 点击看它知道什么</span>
      </div>
      <div className="seats">
        {seats.map((seat) => (
          <button
            key={seat.id}
            className={`seat ${seat.status}`}
            onClick={() => onSelect(seat)}
            data-testid={`seat-${seat.name}`}
            title={seat.statusNote}
          >
            <span className="name">{seat.label}</span>
            <span className="tag">{seat.statusLabel}</span>
            <span className="npc">
              {seat.classType} · {fmtInt(seat.population)} 人
              {seat.matured > 0 ? ` · 成熟事实 ${seat.matured}` : seat.aboveFloor > 0 ? ` · 过线事实 ${seat.aboveFloor}` : ''}
            </span>
            <span className="need">
              戒备 {fmtPct(seat.alertness)} · 恐慌 {fmtPct(seat.panic)}
              {seat.status === 'occupied' ? ` · ${seat.statusNote}` : ''}
            </span>
            <span className="imprint" title="玩家在这个部门留下的影响">
              {seat.imprint > 0 ? `印记 ${Math.round(seat.imprint * 100)}%` : '尚无印记'}
            </span>
          </button>
        ))}
        {seats.length === 0 && <div className="empty">还没有部门状态。</div>}
      </div>
    </section>
  );
}
