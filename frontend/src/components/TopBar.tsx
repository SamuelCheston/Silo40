import type { MeterView, Raw } from '../game/types';
import { yearLabel } from '../game/derive';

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
  const place = state?.silo?.name || '驻地';
  const archetype = state?.silo?.archetype;
  const horizon = state?.ending_horizon;
  const horizonMonths = Number(horizon?.months_to_horizon ?? -1);
  const showHorizon =
    Boolean(horizon) &&
    String(horizon.ending_horizon_source || 'none') !== 'none' &&
    String(horizon.ending_horizon_source || '') !== 'resolved' &&
    horizonMonths >= 0 &&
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
            className={`horizon ${horizon.ending_horizon_source || 'warn'}`}
            title={String(horizon.ending_horizon_label || '')}
            data-testid="ending-horizon"
          >
            {horizonMonths > 0
              ? `还剩 ${horizonMonths} 月自然收束`
              : '本月可能自然收束'}
            {horizon.ending_horizon_estimated ? '（估算）' : ''}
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
        <button className="ghost" onClick={onSave} disabled={busy || clientKind === 'debug'}>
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
