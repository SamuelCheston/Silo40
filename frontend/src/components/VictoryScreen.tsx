import type { Raw } from '../game/types';
import { placeLabel, zhText } from '../game/derive';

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

const KIND_LABELS: Record<string, string> = {
  resident: '居民代表',
  department: '部门',
  silo1: '结构主体',
};

const ACTION_LABELS: Record<string, string> = {
  SHARE_INFO: '分享材料',
  GATHER_INFO: '探查',
  BUILD_CONNECTION: '建立人脉',
  PLAYER_EVENT: '个人事件',
  PROFESSION_ACTION: '职务行动',
  STATION_OPERATION: '驻地行动',
  SILO1_OPERATION: '1 号行动',
  RESOURCE: '资源调拨',
};

function endingTitle(id: unknown): string {
  const key = String(id || '');
  return ENDING_TITLES[key] || key;
}

function pct(value: unknown): string {
  const n = Number(value || 0);
  if (!Number.isFinite(n)) return '—';
  return `${Math.round(n * 100)}%`;
}

interface Props {
  state: Raw;
  onRestart: () => void;
}

export function VictoryScreen({ state, onRestart }: Props) {
  const victory = state?.silo?.victory_status || state?.victory_status;
  const type = String(victory?.type || '');
  const title = endingTitle(type || '结局');
  const won = Boolean(victory?.is_won);
  const score = victory?.score;
  const decision = victory?.decision;
  const recap: Raw[] = decision?.recap || [];
  const hasWeights =
    decision?.scores && WEIGHTED.some((id) => Number(decision.scores[id] || 0) > 0);
  const selected = String(decision?.selected || type);
  const candidates = Object.entries(decision?.scores || {})
    .map(([id, value]) => ({ id, value: Number(value || 0) }))
    .filter((c) => c.value > 0)
    .sort((a, b) => b.value - a.value);
  const selectedScore = candidates.find((c) => c.id === selected)?.value;
  const runnerUp = candidates.find((c) => c.id !== selected);
  const excludedDetails = decision?.excluded_details;
  const excluded: [string, string][] =
    excludedDetails && typeof excludedDetails === 'object' && Object.keys(excludedDetails).length > 0
      ? Object.entries(excludedDetails).map(([id, detail]: [string, Raw]) => [
          id,
          String(detail?.text || ''),
        ])
      : (Object.entries(decision?.excluded || {}) as [string, string][]);
  const share = decision?.score_share?.[selected];
  const contributors: Raw[] = (decision?.contributions || [])
    .filter((c: Raw) => Number(c?.scores?.[selected] || 0) > 0.05)
    .sort((a: Raw, b: Raw) => Number(b?.scores?.[selected] || 0) - Number(a?.scores?.[selected] || 0))
    .slice(0, 6);
  const actionTypes = Object.entries(decision?.action_types || {})
    .map(([id, count]) => ({ id, count: Number(count || 0) }))
    .sort((a, b) => b.count - a.count);
  const narrative = state?.ending_narrative ? String(state.ending_narrative) : '';
  const showNarrative =
    Boolean(narrative) &&
    narrative !== String(victory?.description || '') &&
    !String(victory?.description || '').includes(narrative);

  return (
    <div className="overlay" role="dialog" aria-modal="true" aria-label="结局">
      <div className={`sheet ending ${won ? 'won' : 'lost'}`}>
        <div className="sheet-head">
          <div>
            <div className="sheet-kicker">{won ? '任务成立' : '任务失败'}</div>
            <h2>{title}</h2>
          </div>
          <span>{placeLabel(state?.silo?.name)} · {state?.silo?.current_year} 年 {state?.silo?.current_month} 月</span>
        </div>
        <div className="sheet-body">
          {victory?.description && <p className="ending-text">{zhText(String(victory.description))}</p>}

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

          {decision && (
            <div className="ending-block" data-testid="ending-why">
              <h3>为什么是这个结局</h3>
              <p className="body">
                {candidates.length > 0 ? (
                  <>
                    引擎在 {candidates.length} 个候选结局里选中了{endingTitle(selected)}
                    {selectedScore !== undefined ? `（${selectedScore.toFixed(2)} 分）` : ''}
                    {runnerUp
                      ? `，第二名是${endingTitle(runnerUp.id)}（${runnerUp.value.toFixed(2)} 分）。`
                      : '。'}
                  </>
                ) : (
                  <>本局没有达标的加权候选：{endingTitle(selected)}由硬失败条件直接成立，加权仲裁未参与。</>
                )}
              </p>
              {excluded.length > 0 && (
                <div className="ending-excluded">
                  <div className="ending-sub">没有成立的结局</div>
                  {excluded.map(([id, reason]) => (
                    <div className="excluded-row" key={id}>
                      <b>{endingTitle(id)}</b>
                      <span>{reason}</span>
                    </div>
                  ))}
                </div>
              )}
            </div>
          )}

          {decision && share && (
            <div className="ending-block" data-testid="ending-share">
              <h3>推力构成</h3>
              <p className="body">
                结构推力 {pct(share.structural_share)} · 你的行动 {pct(share.player_share)}。
                结构票不替你署名；下面只列真正把分数推给这个结局的主体。
              </p>
              {contributors.length > 0 && (
                <div className="contrib-list">
                  {contributors.map((c: Raw) => (
                    <div className="contrib-row" key={String(c.entity_id)}>
                      <span className="contrib-name">
                        {zhText(String(c.name || c.entity_id))}
                        <em>{KIND_LABELS[String(c.kind || '')] || String(c.kind || '')}</em>
                      </span>
                      <b>{Number(c?.scores?.[selected] || 0).toFixed(2)}</b>
                    </div>
                  ))}
                </div>
              )}
            </div>
          )}

          {decision && actionTypes.length > 0 && (
            <div className="ending-block" data-testid="ending-actions">
              <h3>这一局的行动构成</h3>
              <div className="action-chips">
                {actionTypes.map((a) => (
                  <span key={a.id}>
                    {ACTION_LABELS[a.id] || a.id} <b>{a.count}</b>
                  </span>
                ))}
              </div>
            </div>
          )}

          {hasWeights && (
            <div className="ending-block">
              <h3>结局候选得分（多主体加权）</h3>
              <div className="weights">
                {WEIGHTED.map((id) => (
                  <span key={id} className={id === selected ? 'picked' : ''}>
                    {endingTitle(id)} <b>{Number(decision.scores[id] || 0).toFixed(2)}</b>
                  </span>
                ))}
              </div>
            </div>
          )}

          {showNarrative && (
            <div className="ending-block">
              <h3>引擎旁白</h3>
              <p className="body">{zhText(narrative)}</p>
            </div>
          )}

          {recap.length > 0 && (
            <div className="ending-block" data-testid="ending-recap">
              <h3>本局关键抉择回读</h3>
              {recap.map((entry: Raw, i: number) => (
                <div className="beat ok" key={`${entry.key || i}-${i}`}>
                  <div className="beat-head">
                    <span className="kind">
                      {entry.year} 年 {entry.month} 月
                    </span>
                    <span className="t">{zhText(String(entry.title))}</span>
                  </div>
                  {entry.description && <div className="body">{zhText(String(entry.description))}</div>}
                  {entry.consequence && <div className="body">{zhText(String(entry.consequence))}</div>}
                </div>
              ))}
            </div>
          )}

          {score?.history_influence && (
            <div className="ending-block">
              <h3>历史引导 · {score.history_influence.grade}</h3>
              <p className="body">{zhText(String(score.history_influence.summary))}</p>
              {(score.history_influence.silos || []).map((b: Raw) => (
                <div className="beat flat" key={b.silo_id}>
                  <div className="beat-head">
                    <span className="t">{zhText(String(b.name))}</span>
                    <span className="kind">+{b.points} · {b.operation_count} 次行动</span>
                  </div>
                  <div className="body">{zhText(String(b.summary))}</div>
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
