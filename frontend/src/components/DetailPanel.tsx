import { useMemo } from 'react';
import type { ReactNode, RefObject } from 'react';
import type { AgendaCardView, MapZone, OptionView, Raw, Receipt, SettlementView } from '../game/types';
import { fmtB, fmtOne, zhText } from '../game/derive';
import { professionLabel } from '../logic/labels';
import { OptionBody } from './OptionBody';
import { SettlementScreen } from './SettlementScreen';

interface Props {
  place: MapZone | null;
  cards: AgendaCardView[];
  intel: 'silo1' | 'station' | null;
  world?: Raw;
  stationName: string;
  deceiveOption?: OptionView | null;
  onCloseIntel: () => void;
  settlement: SettlementView | null;
  pendingEnding: boolean;
  onSettlementContinue: () => void;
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
  intel,
  world,
  stationName,
  deceiveOption,
  onCloseIntel,
  settlement,
  pendingEnding,
  onSettlementContinue,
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

  // 截获通讯情报：1 号=world.silo1_*；驻地=world.station_*（纯情报，无行动）。
  const intelData = useMemo(() => {
    if (!intel || !world) return null;
    const isS1 = intel === 'silo1';
    return {
      alive: isS1 ? Boolean(world.silo1_alive) : true,
      exposure: Number(isS1 ? world.silo1_exposure : world.station_exposure) || 0,
      stage: Number(isS1 ? world.silo1_counterintel_stage : world.station_counterintel_stage) || 0,
      departments: (isS1 ? world.silo1_departments : []) || [],
      report: String((isS1 ? world.silo1_last_report : world.station_last_report) || ''),
      operations: (isS1 ? world.silo1_operations : world.station_operations) || [],
    };
  }, [intel, world]);

  const target = selectedEntry ? targets[selectedEntry.option.key] : undefined;
  const isExecuted = selectedEntry
    ? executedKeys.has(`${selectedEntry.option.key}@${target || ''}`)
    : false;

  return (
    <aside className="detail" aria-label="地点详情与行动">
      {settlement && (
        <SettlementScreen
          key={`${settlement.fromLabel}→${settlement.toLabel}`}
          settlement={settlement}
          pendingEnding={pendingEnding}
          onContinue={onSettlementContinue}
        />
      )}
      {intel && (
        <div className="place-head">
          <div className="detail-head">
            <span className="eyebrow">
              截获通讯 / {intel === 'silo1' ? '1 号地堡' : stationName}
            </span>
            <span className="flag intel">情报</span>
          </div>
          <div className="intel-title-row">
            <h2>{intel === 'silo1' ? '1 号地堡' : stationName}</h2>
            <button className="intel-close" data-testid="intel-close" onClick={onCloseIntel}>
              关闭
            </button>
          </div>
          {intelData ? (
            <>
              <div className="facts">
                <div>
                  <span>状态</span>
                  <b>{intel === 'silo1' ? (intelData.alive ? '活跃' : '静默') : '本站'}</b>
                </div>
                <div>
                  <span>曝光</span>
                  <b>{fmtB(intelData.exposure)}</b>
                </div>
                <div>
                  <span>反情报</span>
                  <b>阶段 {intelData.stage}</b>
                </div>
              </div>
              {intelData.departments.length > 0 && (
                <div className="intel-depts">
                  {intelData.departments.map((d: string) => (
                    <span className="chip" key={d}>
                      {zhText(d)}
                    </span>
                  ))}
                </div>
              )}
              {intelData.report ? (
                <div className="intel-report">{zhText(intelData.report)}</div>
              ) : (
                <p className="quiet">信道静默：本月没有截获到月报。</p>
              )}
              {intelData.operations.length > 0 && (
                <div className="intel-ops">
                  <div className="targets-head">行动排期</div>
                  {intelData.operations.map((op: Raw) => (
                    <div className="intel-op" key={String(op?.id)}>
                      <b>{zhText(String(op?.label || op?.action_id || ''))}</b>
                      <span>
                        {String(op?.status || '')} · {Number(op?.due_year)} 年{' '}
                        {Number(op?.due_month)} 月到期
                      </span>
                      {op?.resolution && <span>{zhText(String(op.resolution))}</span>}
                    </div>
                  ))}
                </div>
              )}
              {intel === 'silo1' &&
                (deceiveOption ? (
                  <div className="place-orders">
                    <div className="targets-head">跨堡行动</div>
                    <button
                      className={`order ${selected === deceiveOption.key ? 'on' : ''}`}
                      data-testid="intel-action-SILO1_DECEIVE"
                      aria-pressed={selected === deceiveOption.key}
                      disabled={busy}
                      onClick={() =>
                        onSelect(selected === deceiveOption.key ? '' : deceiveOption.key)
                      }
                    >
                      <b>{deceiveOption.label}</b>
                      <span>
                        {deceiveOption.apCost} 行动点
                        {deceiveOption.durationMonths > 0
                          ? ` · 耗时 ${deceiveOption.durationMonths} 月`
                          : ' · 延迟回执'}
                      </span>
                      {!deceiveOption.enabled && (
                        <span>
                          当前不可执行：{deceiveOption.disabledReason || '条件未满足'}
                        </span>
                      )}
                    </button>
                  </div>
                ) : (
                  <p className="quiet">1 号跨堡信道尚未建立。</p>
                ))}
            </>
          ) : (
            <p className="quiet">暂无截获通讯。</p>
          )}
        </div>
      )}

      {place && !intel && (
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
