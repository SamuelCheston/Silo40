import { useEffect, useMemo, useRef, useState } from 'react';
import type { AgendaCardView, FragmentChoice, OptionView, Raw, Receipt } from '../game/types';
import { SHARE_FLOOR, fmtOne } from '../game/derive';

interface Props {
  cards: AgendaCardView[];
  monthKey: string;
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
  onExecute: (
    option: OptionView,
    target: string | undefined,
    fragments: string[],
    usedFake: boolean,
  ) => void;
}

export function AgendaColumn({
  cards,
  monthKey,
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
  onExecute,
}: Props) {
  const allOptions = useMemo(() => cards.flatMap((c) => c.options), [cards]);
  const [selected, setSelected] = useState<string>('');
  const [targets, setTargets] = useState<Record<string, string>>({});
  const [fragments, setFragments] = useState<Record<string, string[]>>({});
  const [fakeOpen, setFakeOpen] = useState<Record<string, boolean>>({});
  const [deferred, setDeferred] = useState<Set<string>>(new Set());
  const [catalogOpen, setCatalogOpen] = useState(false);
  const lastReceiptRef = useRef<HTMLDivElement | null>(null);
  const newestReceiptKey = Object.keys(receipts).slice(-1)[0];

  // 月份推进后清空「按住」标记；这是本月议事状态，不跨月。
  useEffect(() => {
    setDeferred(new Set());
  }, [monthKey]);

  // 策展选项可以预设「交给谁 / 哪份材料」；只在玩家还没改过时写入默认值。
  useEffect(() => {
    setTargets((prev) => {
      let changed = false;
      const next = { ...prev };
      for (const o of allOptions) {
        if (next[o.key] === undefined && o.presetTarget) {
          next[o.key] = o.presetTarget;
          changed = true;
        }
      }
      return changed ? next : prev;
    });
    setFragments((prev) => {
      let changed = false;
      const next = { ...prev };
      for (const o of allOptions) {
        if (next[o.key] === undefined && o.presetFragments && o.presetFragments.length > 0) {
          next[o.key] = o.presetFragments;
          changed = true;
        }
      }
      return changed ? next : prev;
    });
  }, [allOptions]);

  // 回执在动作卡内部；执行后把它滚进视野，避免玩家以为点击没反应。
  useEffect(() => {
    if (!newestReceiptKey) return;
    lastReceiptRef.current?.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
  }, [newestReceiptKey]);

  // 默认展开第一张卡的第一项：玩家一进来就看见「谁去做」，而不是一张标题墙。
  useEffect(() => {
    if (allOptions.length === 0) return;
    if (!allOptions.some((o) => o.key === selected)) {
      setSelected(allOptions[0].key);
    }
  }, [allOptions, selected]);

  const slotsExhausted = slotsUsed >= slotLimit;
  // 动作执行后卡组可能重排（例如第一次探查会解锁整套动作），
  // 原卡消失时把回执提到议程顶部，避免玩家看不到结果。
  const orphanReceipts = Object.entries(receipts).filter(
    ([key]) => !allOptions.some((o) => o.key === key),
  );

  const executeReason = (option: OptionView): string | null => {
    if (option.defer) return null;
    if (busy) return '正在结算上一条指令';
    if (executedKeys.has(option.actionKey)) return '本月已写入这条指令';
    if (slotsExhausted) return '本月指令已用尽——结束本月，或保留给下个月';
    if (!option.enabled) return option.disabledReason || '当前状态不可执行';
    if (option.targetType === 'DEPT' && !targets[option.key]) return '先选择一个部门';
    if (option.targetType === 'RESOURCE' && !targets[option.key]) return '先选择一项资源';
    if (option.action.action_type === 'SHARE_INFO' && (fragments[option.key] || []).length === 0) {
      return '先选择至少一份要交出去的材料';
    }
    return null;
  };

  const toggleFragment = (key: string, id: string) => {
    setFragments((prev) => {
      const cur = prev[key] || [];
      return { ...prev, [key]: cur.includes(id) ? cur.filter((x) => x !== id) : [...cur, id] };
    });
  };

  const toggleDefer = (cardId: string) => {
    setDeferred((prev) => {
      const next = new Set(prev);
      if (next.has(cardId)) next.delete(cardId);
      else next.add(cardId);
      return next;
    });
  };

  return (
    <section className="panel agenda" aria-label="本月议程">
      <div className="section-head">
        <h2>本月议程</h2>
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
                onClick={() => setCatalogOpen(true)}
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
                <button className="catalog-toggle inline" onClick={() => setCatalogOpen(false)}>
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
                      onClick={() => toggleDefer(card.id)}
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
              const receipt = receipts[option.key];
              const target = targets[option.key];
              const isExecuted = executedKeys.has(`${option.key}@${target || ''}`);
              const reason = executeReason(option);
              const picked = fragments[option.key] || [];
              return (
                <div
                  key={option.key}
                  className={`opt-wrap ${isSelected ? 'open' : ''} ${isExecuted ? 'done' : ''}`}
                  data-action-id={option.action.id}
                >
                  <button
                    className={`opt ${isSelected ? 'selected' : ''}`}
                    onClick={() => setSelected(isSelected ? '' : option.key)}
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

                  {isSelected && (
                    <div className="opt-body">
                      {option.description && <p className="desc">{option.description}</p>}
                      {option.expectedEffect && <p className="opt-meta">{option.expectedEffect}</p>}
                      {option.knownRisk && <p className="opt-risk">已知风险：{option.knownRisk}</p>}

                      {option.targetType === 'DEPT' && (
                        <div className="targets">
                          <div className="targets-head">交给谁</div>
                          <div className="chips">
                            {option.targets.map((t) => (
                              <button
                                key={t.value}
                                className={`choice ${target === t.value ? 'on' : ''} ${t.tone || ''}`}
                                disabled={busy || t.disabled}
                                title={t.disabledReason}
                                onClick={() =>
                                  setTargets((prev) => ({ ...prev, [option.key]: t.value }))
                                }
                                data-testid={`target-${card.id}-${option.action.id}-${t.value}`}
                                data-target={t.value}
                              >
                                <b>{t.label}</b>
                                {t.note && <span>{t.note}</span>}
                              </button>
                            ))}
                          </div>
                        </div>
                      )}

                      {option.targetType === 'RESOURCE' && (
                        <div className="targets">
                          <div className="targets-head">调拨哪一项</div>
                          <div className="chips">
                            {option.targets.map((t) => (
                              <button
                                key={t.value}
                                className={`choice ${target === t.value ? 'on' : ''} ${t.tone || ''}`}
                                disabled={busy}
                                onClick={() =>
                                  setTargets((prev) => ({ ...prev, [option.key]: t.value }))
                                }
                                data-testid={`target-${card.id}-${option.action.id}-${t.value}`}
                                data-target={t.value}
                              >
                                <b>{t.label}</b>
                                {t.note && <span>{t.note}</span>}
                              </button>
                            ))}
                          </div>
                        </div>
                      )}

                      {option.action.action_type === 'SHARE_INFO' && (
                        <div className="targets">
                          <div className="targets-head">
                            交出去的材料 · 确信 ≥ {SHARE_FLOOR.toFixed(2)} 才够格
                          </div>
                          {option.fragments.length === 0 && (
                            <div className="empty">
                              你还没有可离手的材料。先用「探查」把同一份传闻问到确信 ≥{' '}
                              {fmtOne(SHARE_FLOOR)}。
                            </div>
                          )}
                          <div className="chips">
                            {option.fragments.map((f) => (
                              <FragmentChip
                                key={f.id}
                                f={f}
                                on={picked.includes(f.id)}
                                disabled={busy}
                                onToggle={() => toggleFragment(option.key, f.id)}
                                testId={`frag-${card.id}-${option.action.id}-${f.id}`}
                              />
                            ))}
                          </div>
                          {option.fakeFragments.length > 0 && (
                            <>
                              <button
                                className="fake-toggle"
                                onClick={() =>
                                  setFakeOpen((prev) => ({
                                    ...prev,
                                    [option.key]: !prev[option.key],
                                  }))
                                }
                                data-testid={`fake-toggle-${card.id}-${option.action.id}`}
                              >
                                {fakeOpen[option.key]
                                  ? '收起未核实的传闻'
                                  : '把未核实的传闻也放进去（有风险）'}
                              </button>
                              {fakeOpen[option.key] && (
                                <div className="chips">
                                  {option.fakeFragments.map((f) => (
                                    <FragmentChip
                                      key={f.id}
                                      f={f}
                                      on={picked.includes(f.id)}
                                      disabled={busy}
                                      onToggle={() => toggleFragment(option.key, f.id)}
                                      testId={`frag-${card.id}-${option.action.id}-${f.id}`}
                                    />
                                  ))}
                                </div>
                              )}
                            </>
                          )}
                        </div>
                      )}

                      {reason && <div className="why">{reason}</div>}

                      <div className="exec-row">
                        <button
                          className="exec"
                          disabled={Boolean(reason)}
                          onClick={() => {
                            onExecute(
                              option,
                              target,
                              picked,
                              (option.fakeFragments || []).some((f) => picked.includes(f.id)),
                            );
                            // 交出去的材料立即清空，避免下一轮误指向上一批目标。
                            setFragments((prev) => ({ ...prev, [option.key]: [] }));
                          }}
                          data-testid={`exec-${card.id}-${option.action.id}`}
                          data-exec={option.action.id}
                        >
                          {busy ? '结算中…' : isExecuted ? '已写入本月' : '写入本月指令'}
                        </button>
                        <span className="exec-note">执行后不可撤回</span>
                      </div>

                      {receipt && (
                        <div ref={option.key === newestReceiptKey ? lastReceiptRef : undefined}>
                          <ReceiptBlock receipt={receipt} />
                        </div>
                      )}
                    </div>
                  )}
                </div>
              );
            })}
          </div>
        );
      })}
    </section>
  );
}

function FragmentChip({
  f,
  on,
  disabled,
  onToggle,
  testId,
}: {
  f: FragmentChoice;
  on: boolean;
  disabled: boolean;
  onToggle: () => void;
  testId: string;
}) {
  const label =
    typeof f.b === 'number'
      ? `${f.label} · 确信 ${f.b.toFixed(2)}`
      : `${f.label}${f.fake ? '（未核实）' : ''}`;
  const tone = f.fake ? 'bad' : f.shareable ? 'ok' : 'warn';
  return (
    <button
      className={`choice frag ${on ? 'on' : ''} ${tone}`}
      onClick={onToggle}
      disabled={disabled}
      title={
        f.fake
          ? '不在你手里：投递会大幅抬高怀疑并降低接收率'
          : f.shareable
            ? '确信够格，可以作为事实交出去'
            : '仍是私人猜测，未达到 0.30'
      }
      data-testid={testId}
    >
      {label}
    </button>
  );
}

function ReceiptBlock({ receipt }: { receipt: Receipt }) {
  return (
    <div className={`receipt ${receipt.kind}`} data-testid="receipt">
      <div className="receipt-head">
        <b>{receipt.title}</b>
        {receipt.timeAdvanced && <span>时间已推进至 {receipt.timeAdvanced}</span>}
      </div>
      <div className="receipt-msg">{receipt.message}</div>
      {receipt.spawnedCount ? (
        <div className="receipt-spawned" data-testid="receipt-spawned">
          因此排期 {receipt.spawnedCount} 条后续后果 · 见右栏「待结算后果」
        </div>
      ) : null}
      {receipt.deltas.length > 0 && (
        <div className="deltas">
          {receipt.deltas.map((d) => (
            <span key={d.label} className={`delta ${d.tone}`}>
              {d.label} {d.from} → <b>{d.to}</b>
            </span>
          ))}
        </div>
      )}
      {receipt.stories.length > 0 && (
        <div className="receipt-stories">
          <div className="receipt-stories-head">连锁反应</div>
          {receipt.stories.slice(0, 2).map((s, i) => (
            <div className="receipt-story" key={`${s.title}-${i}`}>
              <b>
                {s.silo ? `[${s.silo}] ` : ''}
                {s.title}
              </b>
              {s.description && <span>{s.description}</span>}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
