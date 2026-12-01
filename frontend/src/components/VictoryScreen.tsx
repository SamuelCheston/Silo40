import type { Raw } from '../game/types';

const ENDING_TITLES: Record<string, string> = {
  INFORMATION: '《共证》',
  REBELLION: '《越岭》',
  RULE_OF_LAW: '《公议》',
  TIME: '《无人裁决》',
  PERSONAL_RULE: '《人治》',
  EXCLUSIONIST: '《深闭》',
  RESET: '《遗忘》',
  FRACTURE: '《断层》',
  DEATH: '《寂堡》',
  AGENT_COMPROMISED: '《除名》',
};

const WEIGHTED = ['INFORMATION', 'REBELLION', 'RULE_OF_LAW', 'TIME', 'PERSONAL_RULE', 'EXCLUSIONIST'];

interface Props {
  state: Raw;
  onRestart: () => void;
}

export function VictoryScreen({ state, onRestart }: Props) {
  const victory = state?.silo?.victory_status || state?.victory_status;
  const type = String(victory?.type || '');
  const title = ENDING_TITLES[type] || (type ? type : '结局');
  const won = Boolean(victory?.is_won);
  const score = victory?.score;
  const decision = victory?.decision;
  const recap: Raw[] = decision?.recap || [];
  const hasWeights =
    decision?.scores && WEIGHTED.some((id) => Number(decision.scores[id] || 0) > 0);

  return (
    <div className="overlay" role="dialog" aria-modal="true" aria-label="结局">
      <div className={`sheet ending ${won ? 'won' : 'lost'}`}>
        <div className="sheet-head">
          <div>
            <div className="sheet-kicker">{won ? '任务成立' : '任务失败'}</div>
            <h2>{title}</h2>
          </div>
          <span>{state?.silo?.name || '驻地'} · {state?.silo?.current_year} 年 {state?.silo?.current_month} 月</span>
        </div>
        <div className="sheet-body">
          {victory?.description && <p className="ending-text">{victory.description}</p>}

          {score && (
            <div className="ending-stats">
              <span>总分 <b>{score.total}</b></span>
              <span>存续 <b>{score.survival_points}</b></span>
              <span>生产多样 <b>{score.diversity_points}</b></span>
              <span>历史遗产 <b>{score.heritage_points}</b></span>
              <span>思潮开放 <b>{score.ideology_points}</b></span>
              <span>结局倍率 <b>{Number(score.multiplier || 0).toFixed(1)}</b></span>
            </div>
          )}

          {hasWeights && (
            <div className="ending-block">
              <h3>多主体权重分流</h3>
              <div className="weights">
                {WEIGHTED.map((id) => (
                  <span key={id}>
                    {ENDING_TITLES[id] || id} <b>{Number(decision.scores[id] || 0).toFixed(2)}</b>
                  </span>
                ))}
              </div>
            </div>
          )}

          {recap.length > 0 && (
            <div className="ending-block">
              <h3>本局关键抉择回读</h3>
              {recap.map((entry: Raw, i: number) => (
                <div className="beat ok" key={`${entry.key || i}-${i}`}>
                  <div className="beat-head">
                    <span className="kind">
                      {entry.year} 年 {entry.month} 月
                    </span>
                    <span className="t">{entry.title}</span>
                  </div>
                  {entry.description && <div className="body">{entry.description}</div>}
                  {entry.consequence && <div className="body">{entry.consequence}</div>}
                </div>
              ))}
            </div>
          )}

          {score?.history_influence && (
            <div className="ending-block">
              <h3>历史引导 · {score.history_influence.grade}</h3>
              <p className="body">{score.history_influence.summary}</p>
              {(score.history_influence.silos || []).map((b: Raw) => (
                <div className="beat flat" key={b.silo_id}>
                  <div className="beat-head">
                    <span className="t">{b.name}</span>
                    <span className="kind">+{b.points} · {b.operation_count} 次行动</span>
                  </div>
                  <div className="body">{b.summary}</div>
                </div>
              ))}
            </div>
          )}
        </div>
        <div className="sheet-foot">
          <span className="foot-note">结局已经写下；同一颗种子可以重开一局，走另一条路。</span>
          <button className="pri" onClick={onRestart} data-testid="victory-restart">
            开始新一局
          </button>
        </div>
      </div>
    </div>
  );
}
