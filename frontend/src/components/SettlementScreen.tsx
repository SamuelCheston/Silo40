import type { SettlementView } from '../game/types';

interface Props {
  settlement: SettlementView;
  pendingEnding: boolean;
  onContinue: () => void;
}

export function SettlementScreen({ settlement, pendingEnding, onContinue }: Props) {
  return (
    <div className="overlay" role="dialog" aria-modal="true" aria-label="散会结算">
      <div className="sheet">
        <div className="sheet-head">
          <div>
            <div className="sheet-kicker">散会</div>
            <h2>
              {settlement.fromLabel} → {settlement.toLabel}
            </h2>
          </div>
          <span>按来源分组 · 不做成长句</span>
        </div>
        <div className="sheet-body">
          {settlement.sections.map((section) => (
            <section className="settle-section" key={section.id}>
              <div className="settle-head">
                <h3>{section.title}</h3>
                {section.note && <span>{section.note}</span>}
              </div>
              {section.items.length === 0 && <div className="empty">没有需要报告的变化。</div>}
              {section.items.map((item, i) => (
                <div className={`beat ${item.tone || 'flat'}`} key={`${section.id}-${i}`}>
                  <div className="beat-head">
                    <span className="t">{item.title}</span>
                    {item.meta && <span className="kind">{item.meta}</span>}
                  </div>
                  {item.body && <div className="body">{item.body}</div>}
                </div>
              ))}
            </section>
          ))}
        </div>
        <div className="sheet-foot">
          <span className="foot-note">
            {settlement.slotsKept > 0
              ? `你保留了 ${settlement.slotsKept} 枚指令；未处理的事已经按世界自己的逻辑发生。`
              : '三枚指令都用完了；接下来看它们把世界推到了哪里。'}
          </span>
          <button className="pri" onClick={onContinue} data-testid="settlement-continue">
            {pendingEnding ? '查看结局' : '继续议事'}
          </button>
        </div>
      </div>
    </div>
  );
}
