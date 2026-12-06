import type { MeterView, Raw } from '../game/types';
import { placeLabel, yearLabel } from '../game/derive';

interface Props {
  state: Raw;
  meters: MeterView[];
  slotsUsed: number;
  slotLimit: number;
  enforced: boolean;
  clientKind: 'engine' | 'debug';
  busy: boolean;
  onOpenDrawer: () => void;
  onSave: () => void;
}

export function TopBar({
  state,
  meters,
  slotsUsed,
  slotLimit,
  enforced,
  clientKind,
  busy,
  onOpenDrawer,
  onSave,
}: Props) {
  const seed = state?.world?.seed;
  const place = placeLabel(state?.silo?.name);
  const archetype = state?.silo?.archetype;
  const horizon = state?.ending_horizon;
  const horizonMonths = Number(horizon?.months_to_horizon ?? -1);
  const horizonSource = String(horizon?.ending_horizon_source || 'none');
  // confidence: hard | estimated | none；旧快照没有该字段时按 estimated 兼容。
  const horizonConfidence = String(
    horizon?.ending_horizon_confidence ||
      (horizon?.ending_horizon_estimated ? 'estimated' : 'hard'),
  );
  const horizonOverdue = Boolean(horizon?.ending_horizon_overdue);
  // 已越过阈值时 months_to_horizon=-1，但仍要提示"等待结算"，不能视为无收束。
  const showHorizon =
    Boolean(horizon) &&
    horizonSource !== 'none' &&
    horizonSource !== 'resolved' &&
    (horizonOverdue || horizonMonths > 0) &&
    !state?.silo?.victory_status;
  return (
    <header className="topbar">
      <div className="datename">
        <span className="date">{yearLabel(state)}</span>
        <span className="place">{place}</span>
        {archetype ? <span className="arch">{archetypeLabel(String(archetype))}</span> : null}
        {typeof seed === 'number' ? <span className="seed">种子 {seed}</span> : null}
        {showHorizon ? (
          <span
            className={`horizon ${horizon.ending_horizon_source || 'warn'}${
              horizonOverdue ? ' overdue' : ''
            }`}
            title={String(horizon.ending_horizon_label || '')}
            data-testid="ending-horizon"
          >
            {horizonOverdue
              ? '已越过收束阈值，等待结算'
              : `还剩 ${horizonMonths} 月自然收束`}
            {!horizonOverdue && horizonConfidence === 'estimated' ? '（估算）' : ''}
          </span>
        ) : null}
      </div>

      <div className="meters">
        {meters.map((m) => (
          <div key={m.key} className={`meter ${m.tone}`} title={m.hint}>
            <div className="row">
              <span>{m.label}</span>
              <b>{m.value}</b>
            </div>
            <div className="bar">
              <i style={{ width: `${Math.round(m.ratio * 100)}%` }} />
            </div>
          </div>
        ))}
        <div className="slotbar" data-testid="slot-count">
          <span>本月指令{enforced ? ' · 服务端' : ''}</span>
          <span className="pips" aria-label={`已用 ${slotsUsed} / ${slotLimit}`}>
            {Array.from({ length: slotLimit }).map((_, i) => (
              <i key={i} className={`pip ${i < slotsUsed ? 'on' : ''}`} />
            ))}
          </span>
          <b>
            {slotsUsed}/{slotLimit}
          </b>
        </div>
      </div>

      <div className="top-actions">
        <button className="ghost" onClick={onOpenDrawer} data-testid="open-drawer">
          态势
        </button>
        <button
          className="ghost"
          onClick={onSave}
          disabled={busy || clientKind === 'debug'}
          title={clientKind === 'debug' ? '调试模式由引擎进程自动落盘，无需手动存档' : '手动保存当前局面'}
        >
          存档
        </button>
      </div>
    </header>
  );
}

function archetypeLabel(raw: string): string {
  const map: Record<string, string> = {
    bedrock: '岩层',
    rift: '裂隙',
    famine: '荒年',
  };
  return map[raw] || raw;
}
