import { useMemo } from 'react';
import type { AgendaCardView, OptionView, Raw, Receipt } from '../game/types';
import { fmtOne, zhText } from '../game/derive';
import { ReceiptBlock } from './OptionBody';

interface Props {
  cards: AgendaCardView[];
  slotsUsed: number;
  slotLimit: number;
  enforced?: boolean;
  busy: boolean;
  receipts: Record<string, Receipt>;
  executedKeys: Set<string>;
  unchanged?: Set<string>;
  changed?: Set<string>;
  calmMonth?: boolean;
  shareableCount?: number;
  shareableFacts?: Raw[];
  selected: string;
  targets: Record<string, string>;
  deferred: Set<string>;
  catalogOpen: boolean;
  onSelect: (key: string) => void;
  onToggleDefer: (cardId: string) => void;
  onCatalogToggle: (open: boolean) => void;
  professionOptions: OptionView[];
  intelPanel: 'silo1' | 'station' | null;
  onOpenIntel: (kind: 'silo1' | 'station') => void;
  stationName: string;
  world?: Raw;
  onCollapse: () => void;
}

// 截获通讯摘要：月报首句；无月报=信道静默；无 world=暂无截获。
function intelSummary(world: Raw, report: unknown): string {
  if (!world) return '暂无截获';
  const text = zhText(String(report || '')).trim();
  if (!text) return '信道静默';
  const m = text.match(/^[^。！？!?\n]*[。！？!?]?/);
  const first = (m ? m[0] : text).trim();
  return first.length > 42 ? `${first.slice(0, 42)}…` : first;
}

// 左栏「本月简报」：卡片头 + 选项按钮（不含 opt-body，详情体在右栏 DetailPanel）。
export function BriefColumn({
  cards,
  slotsUsed,
  slotLimit,
  enforced,
  busy,
  receipts,
  executedKeys,
  unchanged,
  changed,
  calmMonth,
  shareableCount,
  shareableFacts,
  selected,
  targets,
  deferred,
  catalogOpen,
  onSelect,
  onToggleDefer,
  onCatalogToggle,
  professionOptions,
  intelPanel,
  onOpenIntel,
  stationName,
  world,
  onCollapse,
}: Props) {
  const allOptions = useMemo(() => cards.flatMap((c) => c.options), [cards]);
  // 动作执行后卡组可能重排（例如第一次探查会解锁整套动作），
  // 原卡消失时把回执提到简报顶部，避免玩家看不到结果。
  const orphanReceipts = Object.entries(receipts).filter(
    ([key]) => !allOptions.some((o) => o.key === key),
  );

  return (
    <section className="panel agenda brief" aria-label="本月简报">
      <div className="section-head">
        <h2>本月简报</h2>
        <button
          className="brief-collapse"
          data-testid="brief-collapse"
          onClick={onCollapse}
          aria-label="折叠本月简报"
          title="折叠本月简报"
        >
          ‹ 折叠
        </button>
        <span>
          已写入 {slotsUsed}/{slotLimit} 条 · 未指派的局势不会自动办好
          {enforced ? ' · 服务端门槛' : ''}
        </span>
      </div>

      {typeof shareableCount === 'number' && (
        <div className="player-materials" data-testid="player-materials">
          <span className="pm-head">你的材料</span>
          <span className={`pm-count ${shareableCount > 0 ? 'ok' : 'flat'}`}>
            {shareableCount > 0 ? `${shareableCount} 份够格` : '还没有够格材料'}
          </span>
          {(shareableFacts || []).slice(0, 3).map((f: Raw) => (
            <span className="pm-fact" key={String(f.fact_id || f.display_title)}>
              {String(f.display_title || f.fact_id || '材料')}
              {Number(f.b ?? f.belief) > 0 ? ` · ${fmtOne(Number(f.b ?? f.belief))}` : ''}
            </span>
          ))}
        </div>
      )}

      {calmMonth && (
        <div className="calm-banner" data-testid="calm-month">
          本月没有新的局势卡。世界仍在推进：看右栏「最近发生」与「待结算后果」。
        </div>
      )}

      {cards.filter((c) => !c.catalog).length > 1 && (
        <div className="agenda-nav" aria-label="本月局势">
          {cards
            .filter((c) => !c.catalog)
            .map((c) => (
              <button
                key={c.id}
                className={`nav-chip ${c.severity || ''} ${deferred.has(c.id) ? 'muted' : ''}`}
                onClick={() => {
                  document
                    .querySelector(`[data-card-id="${c.id}"]`)
                    ?.scrollIntoView({ block: 'start', behavior: 'smooth' });
                }}
                data-testid={`nav-${c.id}`}
              >
                <i />
                {c.kicker}
              </button>
            ))}
        </div>
      )}

      {cards.length === 0 && (
        <div className="card">
          <h3>这个月没有可提上桌的事</h3>
          <p>结束本月，让世界自己走一步；下个月会有新的材料与风声进来。</p>
        </div>
      )}

      {orphanReceipts.length > 0 && (
        <div className="card orphan-card" data-testid="orphan-receipts">
          <div className="card-kicker">刚刚的指令</div>
          <h3>这张卡已经随着局势重排</h3>
          {orphanReceipts.map(([key, receipt]) => (
            <ReceiptBlock key={key} receipt={receipt} />
          ))}
        </div>
      )}

      {cards.map((card) => {
        if (card.catalog && !catalogOpen) {
          return (
            <div className="card catalog collapsed" key={card.id} data-testid={`card-${card.id}`} data-card-id={card.id}>
              <div className="card-kicker">{card.kicker}</div>
              <h3>{card.title}</h3>
              <p>{card.note}</p>
              <button
                className="catalog-toggle"
                onClick={() => onCatalogToggle(true)}
                data-testid="catalog-toggle"
              >
                展开全部指令
              </button>
            </div>
          );
        }
        const isDeferred = deferred.has(card.id);
        return (
          <div
            className={`card ${card.severity || ''} ${isDeferred ? 'deferred' : ''}`}
            key={card.id}
            data-testid={`card-${card.id}`}
            data-card-id={card.id}
          >
            <div className="card-headline">
              <div className="card-kicker">{card.kicker}</div>
              {unchanged?.has(card.id) && <span className="calm-tag">与上月相同</span>}
              {changed?.has(card.id) && <span className="changed-tag">本月有变化</span>}
              {isDeferred && <span className="pressed">已按住</span>}
              {card.catalog && (
                <button className="catalog-toggle inline" onClick={() => onCatalogToggle(false)}>
                  收起
                </button>
              )}
            </div>
            <h3>{card.title}</h3>
            <p>{card.note}</p>
            {card.deadline && <div className="card-deadline">{card.deadline}</div>}
            {card.options.map((option) => {
              if (option.defer) {
                return (
                  <div className={`opt-wrap defer ${isDeferred ? 'done' : ''}`} key={option.key}>
                    <button
                      className="opt defer-btn"
                      onClick={() => onToggleDefer(card.id)}
                      disabled={busy}
                      data-testid={`defer-${card.id}`}
                    >
                      <span className="line1">
                        <span className="label">
                          {isDeferred ? '已按住 · 点此撤回' : '按住不动'}
                        </span>
                        <span className="band">不消耗指令</span>
                      </span>
                      <span className="who">不处理这张局势；世界不会等你。</span>
                    </button>
                  </div>
                );
              }
              const isSelected = selected === option.key;
              const target = targets[option.key];
              const isExecuted = executedKeys.has(`${option.key}@${target || ''}`);
              return (
                <div
                  key={option.key}
                  className={`opt-wrap ${isSelected ? 'open' : ''} ${isExecuted ? 'done' : ''}`}
                  data-action-id={option.action.id}
                >
                  <button
                    className={`opt ${isSelected ? 'selected' : ''}`}
                    onClick={() => onSelect(isSelected ? '' : option.key)}
                    disabled={busy}
                    data-testid={`option-${card.id}-${option.action.id}`}
                  >
                    <span className="line1">
                      <span className="label">{option.label}</span>
                      <span className="band">
                        {option.tag ? `${option.tag} · ` : ''}
                        {option.apCost} 行动点
                        {option.durationMonths > 0 ? ` · 耗时 ${option.durationMonths} 月` : ' · 本月结算'}
                        {isExecuted ? ' · 已写入' : ''}
                      </span>
                    </span>
                    <span className="who">
                      {option.enabled
                        ? option.targetType === 'NONE'
                          ? '由你亲自执行；行动点由你承担。'
                          : '交给部门执行；行动点由你承担。'
                        : `当前不可执行：${option.disabledReason || '条件未满足'}`}
                    </span>
                  </button>
                </div>
              );
            })}
          </div>
        );
      })}

      <div className="brief-extra">
        <div className="brief-group">
          <div className="brief-group-head">职务行动</div>
          {professionOptions.length === 0 && (
            <p className="quiet">本月没有可用的职务行动。</p>
          )}
          {professionOptions.map((option) => {
            const isSelected = selected === option.key;
            const isExecuted = executedKeys.has(
              `${option.key}@${targets[option.key] || ''}`,
            );
            return (
              <button
                key={option.actionKey}
                className={`opt brief-prof ${isSelected ? 'selected' : ''}`}
                data-testid={`prof-action-${option.action.id}`}
                disabled={busy}
                aria-pressed={isSelected}
                onClick={() => onSelect(isSelected ? '' : option.key)}
              >
                <span className="line1">
                  <span className="label">{option.label}</span>
                  <span className="band">
                    {option.apCost} 行动点
                    {option.durationMonths > 0
                      ? ` · 耗时 ${option.durationMonths} 月`
                      : ' · 本月结算'}
                    {isExecuted ? ' · 已写入' : ''}
                  </span>
                </span>
                <span className="who">
                  {option.enabled
                    ? option.targetType === 'NONE'
                      ? '由你亲自执行'
                      : '交给部门执行'
                    : `当前不可执行：${option.disabledReason || '条件未满足'}`}
                </span>
              </button>
            );
          })}
        </div>
        <div className="brief-group">
          <div className="brief-group-head">截获通讯</div>
          <button
            className="record-btn"
            data-testid="intel-silo1"
            aria-pressed={intelPanel === 'silo1'}
            onClick={() => onOpenIntel('silo1')}
          >
            <span>来源 · 1 号地堡</span>
            <strong>{intelSummary(world, world?.silo1_last_report)}</strong>
          </button>
          <button
            className="record-btn"
            data-testid="intel-station"
            aria-pressed={intelPanel === 'station'}
            onClick={() => onOpenIntel('station')}
          >
            <span>来源 · {stationName}</span>
            <strong>{intelSummary(world, world?.station_last_report)}</strong>
          </button>
        </div>
      </div>
    </section>
  );
}
