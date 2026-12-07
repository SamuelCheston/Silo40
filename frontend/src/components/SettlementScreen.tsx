import { useState } from 'react';
import type { SettlementView } from '../game/types';

interface Props {
  settlement: SettlementView;
  pendingEnding: boolean;
  onContinue: () => void;
}

// 非模态月结回执：嵌在右栏顶部，地图与 footer 仍可操作；完整月报可展开。
export function SettlementScreen({ settlement, pendingEnding, onContinue }: Props) {
  const [expanded, setExpanded] = useState(false);
  return (
    <div className="settle-panel" data-testid="settlement-receipt" aria-label="散会结算">
      <div className="detail-head">
        <span className="eyebrow">散会结算</span>
        <span className="flag">月结</span>
      </div>
      <h2>
        {settlement.fromLabel} → {settlement.toLabel}
      </h2>
      <div className="settle-summary">
        {settlement.sections.map((section) => (
          <div className="settle-line" key={section.id}>
            <span>{section.title}</span>
            <b>{section.items.length > 0 ? `${section.items.length} 项` : '无变化'}</b>
          </div>
        ))}
      </div>
      <button
        className="settle-expand"
        data-testid="settlement-expand"
        aria-expanded={expanded}
        onClick={() => setExpanded((v) => !v)}
      >
        {expanded ? '收起完整月报' : '展开完整月报'}
      </button>
      {expanded && (
        <div className="settle-full">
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
      )}
      <div className="settle-foot">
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
  );
}
