import { useMemo } from 'react';
import type { ReactNode, RefObject } from 'react';
import type { AgendaCardView, MapZone, OptionView, Receipt } from '../game/types';
import { fmtOne } from '../game/derive';
import { professionLabel } from '../logic/labels';
import { OptionBody } from './OptionBody';

interface Props {
  place: MapZone | null;
  cards: AgendaCardView[];
  selected: string;
  onSelect: (key: string) => void;
  busy: boolean;
  targets: Record<string, string>;
  fragments: Record<string, string[]>;
  fakeOpen: Record<string, boolean>;
  receipts: Record<string, Receipt>;
  executedKeys: Set<string>;
  executeReason: (option: OptionView) => string | null;
  newestReceiptKey?: string;
  receiptRef: RefObject<HTMLDivElement | null>;
  onTarget: (key: string, value: string) => void;
  onToggleFragment: (key: string, id: string) => void;
  onToggleFake: (key: string) => void;
  onExecute: (
    option: OptionView,
    target: string | undefined,
    fragments: string[],
    usedFake: boolean,
  ) => void;
  onClearFragments: (key: string) => void;
  children?: ReactNode; // TimelineColumn（去 endbox）
}

// 右栏：选中地点信息 + 地点相关行动（place-order-*，与左栏 option-* 不重复）
// + 当前选中选项的 OptionBody + 时间线。整列 overflow-y:auto。
export function DetailPanel({
  place,
  cards,
  selected,
  onSelect,
  busy,
  targets,
  fragments,
  fakeOpen,
  receipts,
  executedKeys,
  executeReason,
  newestReceiptKey,
  receiptRef,
  onTarget,
  onToggleFragment,
  onToggleFake,
  onExecute,
  onClearFragments,
  children,
}: Props) {
  const selectedEntry = useMemo(() => {
    for (const card of cards) {
      for (const option of card.options) {
        if (option.key === selected && !option.defer) return { cardId: card.id, option };
      }
    }
    return null;
  }, [cards, selected]);

  const placeOptions = useMemo(() => {
    if (!place) return [];
    const seen = new Set<string>();
    const out: { cardId: string; option: OptionView }[] = [];
    for (const card of cards) {
      if (!place.cardIds.includes(card.id)) continue;
      for (const option of card.options) {
        if (option.defer || seen.has(option.key)) continue;
        seen.add(option.key);
        out.push({ cardId: card.id, option });
      }
    }
    return out;
  }, [cards, place]);

  const target = selectedEntry ? targets[selectedEntry.option.key] : undefined;
  const isExecuted = selectedEntry
    ? executedKeys.has(`${selectedEntry.option.key}@${target || ''}`)
    : false;

  return (
    <aside className="detail" aria-label="地点详情与行动">
      {place && (
        <div className="place-head">
          <div className="detail-head">
            <span className="eyebrow">
              {place.floorLabel} / {place.name}
            </span>
            <span className={`flag ${place.tone}`}>{place.statusLabel}</span>
          </div>
          <h2>{place.name}</h2>
          <div className="facts">
            <div>
              <span>人口</span>
              <b>{Math.round(place.population)}</b>
            </div>
            <div>
              <span>稳定</span>
              <b>{place.id === 'surface' ? '—' : fmtOne(place.stability)}</b>
            </div>
            <div>
              <span>部门</span>
              <b>
                {place.departments.length > 0
                  ? place.departments.map((d) => professionLabel(d)).join('、')
                  : '—'}
              </b>
            </div>
          </div>
          {placeOptions.length > 0 && (
            <div className="place-orders">
              <div className="targets-head">地点相关行动</div>
              {placeOptions.map(({ option }) => (
                <button
                  key={option.key}
                  className={`order ${selected === option.key ? 'on' : ''}`}
                  data-testid={`place-order-${option.key}`}
                  aria-pressed={selected === option.key}
                  disabled={busy}
                  onClick={() => onSelect(selected === option.key ? '' : option.key)}
                >
                  <b>{option.label}</b>
                  <span>
                    {option.apCost} 行动点
                    {option.durationMonths > 0 ? ` · 耗时 ${option.durationMonths} 月` : ' · 本月结算'}
                  </span>
                </button>
              ))}
            </div>
          )}
        </div>
      )}

      {selectedEntry && (
        <div className={`opt-wrap open ${isExecuted ? 'done' : ''}`}>
          <OptionBody
            cardId={selectedEntry.cardId}
            option={selectedEntry.option}
            busy={busy}
            target={target}
            picked={fragments[selectedEntry.option.key] || []}
            fakeOpen={Boolean(fakeOpen[selectedEntry.option.key])}
            reason={executeReason(selectedEntry.option)}
            isExecuted={isExecuted}
            receipt={receipts[selectedEntry.option.key]}
            receiptRef={
              selectedEntry.option.key === newestReceiptKey ? receiptRef : undefined
            }
            onTarget={(value) => onTarget(selectedEntry.option.key, value)}
            onToggleFragment={(id) => onToggleFragment(selectedEntry.option.key, id)}
            onToggleFake={() => onToggleFake(selectedEntry.option.key)}
            onExecute={onExecute}
            onClearFragments={() => onClearFragments(selectedEntry.option.key)}
          />
        </div>
      )}

      {children}
    </aside>
  );
}
