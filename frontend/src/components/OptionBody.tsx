import type { Ref } from 'react';
import type { FragmentChoice, OptionView, Receipt } from '../game/types';
import { SHARE_FLOOR, fmtOne } from '../game/derive';

interface Props {
  cardId: string;
  option: OptionView;
  busy: boolean;
  target?: string;
  picked: string[];
  fakeOpen: boolean;
  reason: string | null;
  isExecuted: boolean;
  receipt?: Receipt;
  receiptRef?: Ref<HTMLDivElement>;
  onTarget: (value: string) => void;
  onToggleFragment: (id: string) => void;
  onToggleFake: () => void;
  onExecute: (
    option: OptionView,
    target: string | undefined,
    fragments: string[],
    usedFake: boolean,
  ) => void;
  onClearFragments: () => void;
}

// 从 AgendaColumn 原样抽出的选项详情体：目标 / 材料 / 伪造 / 执行 / 回执。
export function OptionBody({
  cardId,
  option,
  busy,
  target,
  picked,
  fakeOpen,
  reason,
  isExecuted,
  receipt,
  receiptRef,
  onTarget,
  onToggleFragment,
  onToggleFake,
  onExecute,
  onClearFragments,
}: Props) {
  return (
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
                onClick={() => onTarget(t.value)}
                data-testid={`target-${cardId}-${option.action.id}-${t.value}`}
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
                onClick={() => onTarget(t.value)}
                data-testid={`target-${cardId}-${option.action.id}-${t.value}`}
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
                onToggle={() => onToggleFragment(f.id)}
                testId={`frag-${cardId}-${option.action.id}-${f.id}`}
              />
            ))}
          </div>
          {option.fakeFragments.length > 0 && (
            <>
              <button
                className="fake-toggle"
                onClick={() => onToggleFake()}
                data-testid={`fake-toggle-${cardId}-${option.action.id}`}
              >
                {fakeOpen
                  ? '收起未核实的传闻'
                  : '把未核实的传闻也放进去（有风险）'}
              </button>
              {fakeOpen && (
                <div className="chips">
                  {option.fakeFragments.map((f) => (
                    <FragmentChip
                      key={f.id}
                      f={f}
                      on={picked.includes(f.id)}
                      disabled={busy}
                      onToggle={() => onToggleFragment(f.id)}
                      testId={`frag-${cardId}-${option.action.id}-${f.id}`}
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
            onClearFragments();
          }}
          data-testid={`exec-${cardId}-${option.action.id}`}
          data-exec={option.action.id}
        >
          {busy ? '结算中…' : isExecuted ? '已写入本月' : '写入本月指令'}
        </button>
        <span className="exec-note">执行后不可撤回</span>
      </div>

      {receipt && (
        <div ref={receiptRef}>
          <ReceiptBlock receipt={receipt} />
        </div>
      )}
    </div>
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

export function ReceiptBlock({ receipt }: { receipt: Receipt }) {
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
