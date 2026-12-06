import type { InfoSummary } from '../game/derive';
import { fmtB, fmtInt, fmtPct, zhText } from '../game/derive';
import type { Raw, SeatView } from '../game/types';
import { categoryLabel } from '../logic/labels';

interface Props {
  state: Raw;
  info: InfoSummary;
  seat: SeatView | null;
  history: Raw[];
  onClose: () => void;
}

export function DetailSheet({ state, info, seat, history, onClose }: Props) {
  const silo = state?.silo || {};
  const world = state?.world || {};
  const agent = state?.agent || {};
  const resources = silo.resources || [];
  const lines = state?.lines_progress?.lines || [];
  const omens = state?.lines_progress?.omens || [];
  const branches = state?.witness_tree?.branches || [];

  return (
    <div className="overlay" role="dialog" aria-modal="true" aria-label={seat ? `${seat.label}详情` : '态势与记录'}>
      <div className="sheet drawer">
        <div className="sheet-head">
          <div>
            <div className="sheet-kicker">{seat ? '部门席位' : '态势'}</div>
            <h2>{seat ? seat.label : '态势与记录'}</h2>
          </div>
          <button className="ghost" onClick={onClose} data-testid="drawer-close">
            关闭
          </button>
        </div>
        <div className="sheet-body">
          {seat ? (
            <>
              <div className="kv-grid">
                <KV k="所属阶层" v={seat.classType} />
                <KV k="人口" v={fmtInt(seat.population)} />
                <KV k="状态" v={`${seat.statusLabel} · ${seat.statusNote}`} />
                <KV k="戒备" v={fmtPct(seat.alertness)} />
                <KV k="恐慌" v={fmtPct(seat.panic)} />
                <KV k="生产力" v={fmtB(seat.productivity)} />
                <KV k="怀疑" v={fmtB(seat.suspicion)} />
                <KV k="你的印记" v={fmtPct(seat.imprint)} />
                <KV k="渠道印记" v={fmtPct(seat.channelImprint)} />
              </div>
              <div className="ending-block">
                <h3>它掌握了什么</h3>
                <div className="kv-grid">
                  <KV k="过线事实" v={`${seat.aboveFloor} 份`} />
                  <KV k="成熟事实" v={`${seat.matured} 份`} />
                </div>
                {seat.facts.length > 0 ? (
                  seat.facts.map((f) => (
                    <div className="beat flat" key={f.factId}>
                      <div className="beat-head">
                        <span className="t">{zhText(String(f.displayTitle || f.title || f.factId))}</span>
                        <span className="kind">
                          {factKindLabel(f.kind)}
                          {` · 确信 ${f.b.toFixed(2)}`}
                          {f.matured
                            ? ' · 已成熟'
                            : f.permeating && f.monthsLeft
                              ? ` · 渗透中，还差 ${f.monthsLeft} 月`
                              : ' · 未成事实'}
                        </span>
                      </div>
                    </div>
                  ))
                ) : (
                  <div className="empty">该部门还没有够格的信念材料。</div>
                )}
              </div>
            </>
          ) : (
            <>
              <section className="drawer-section">
                <div className="settle-head">
                  <h3>主线</h3>
                  <span>{zhText(String(info.mainLine))}</span>
                </div>
                {lines.map((l: Raw) => (
                  <div className="line-row" key={l.line}>
                    <span className="line-title">{zhText(String(l.title))}</span>
                    <span className="line-bar">
                      <i style={{ width: `${Math.min(100, Number(l.depth || 0) * 25)}%` }} />
                    </span>
                    <span className="line-note">
                      深度 {l.depth}
                      {l.regressed ? ' · 回摆' : ''}
                      {l.qualified ? ' · 资格成立' : ''}
                    </span>
                    {!l.qualified && l.qual_note && <div className="line-why">{zhText(String(l.qual_note))}</div>}
                  </div>
                ))}
              </section>

              <section className="drawer-section">
                <div className="settle-head">
                  <h3>信息链</h3>
                  <span>门槛 {info.gateFacts} 份成熟事实</span>
                </div>
                <div className="kv-grid">
                  <KV k="部门成熟事实" v={String(info.maturedTotal)} />
                  <KV k="过地板事实" v={String(info.aboveFloorTotal)} />
                  <KV k="渗透期" v={`${info.permeationMonths} 个月`} />
                  <KV
                    k="居民接受层"
                    v={`${Math.round(info.residentPercent * 100)}%${info.residentOpen ? ' · 已开' : ''}`}
                  />
                </div>
                <div className="node-list">
                  {info.nodes.map((n) => (
                    <span key={n.title} className={`node ${n.lit ? 'lit' : ''}`}>
                      {zhText(String(n.title))}
                      {n.count > 1 ? ` ×${n.count}` : ''}
                    </span>
                  ))}
                </div>
              </section>

              <section className="drawer-section">
                <div className="settle-head">
                  <h3>地堡底盘</h3>
                  <span>{silo.name}</span>
                </div>
                <div className="kv-grid">
                  <KV k="合法性" v={fmtPct(Number(silo.legitimacy || 0))} />
                  <KV k="叛乱" v={fmtPct(Number(silo.rebellion || 0))} />
                  <KV k="总人口" v={fmtInt(Number(silo.total_population || 0))} />
                  <KV k="凝聚力" v={fmtB(Number(silo.cohesion || 0))} />
                  <KV k="部门张力" v={fmtB(Number(silo.dept_tension || 0))} />
                  <KV k="历史包袱" v={fmtB(Number(silo.history_burden || 0))} />
                  <KV k="怀疑" v={fmtB(Number(agent.suspicion_level || 0))} />
                  <KV k="威望" v={fmtB(Number(state?.agent_stats?.political_prestige || 0))} />
                  <KV k="宣传" v={fmtB(Number(state?.agent_stats?.propaganda_level || 0))} />
                </div>
                <div className="res-table">
                  {resources.map((r: Raw) => (
                    <div className="res-row" key={r.type}>
                      <span>{resourceLabel(String(r.type))}</span>
                      <b>{fmtInt(Number(r.amount || 0))}</b>
                      <span className={Number(r.net_balance || 0) < 0 ? 'bad' : 'ok'}>
                        {Number(r.net_balance || 0) > 0 ? '+' : ''}
                        {Number(r.net_balance || 0).toFixed(1)} / 月
                      </span>
                    </div>
                  ))}
                </div>
              </section>

              <section className="drawer-section">
                <div className="settle-head">
                  <h3>1 号与外部</h3>
                  <span>邻堡只给档位</span>
                </div>
                <div className="kv-grid">
                  <KV k="1 号存活" v={world.silo1_alive ? '是' : '否'} />
                  <KV k="1 号曝光" v={fmtB(Number(world.silo1_exposure || 0))} />
                  <KV k="1 号反谍阶段" v={String(world.silo1_counterintel_stage || 0)} />
                  <KV k="驻地曝光" v={fmtB(Number(world.station_exposure || 0))} />
                  <KV k="驻地反谍阶段" v={String(world.station_counterintel_stage || 0)} />
                </div>
                <div className="rumor-list">
                  {(world.neighbors || []).map((n: Raw) => (
                    <div className="beat flat" key={n.silo_id}>
                      <div className="beat-head">
                        <span className="t">{zhText(String(n.name))}</span>
                        <span className="kind">
                          叛乱 {band(n.rebellion_band)} · 人口 {band(n.population_band)}
                        </span>
                      </div>
                      <div className="body">{n.signal_source === 'it_line' ? '专线风声' : '信号风声'}</div>
                    </div>
                  ))}
                </div>
              </section>

              <section className="drawer-section">
                <div className="settle-head">
                  <h3>见证者树</h3>
                  <span>点亮的是事实，不是按钮</span>
                </div>
                {branches.map((b: Raw) => {
                  const lit = (b.nodes || []).filter((n: Raw) => n.lit);
                  return (
                    <div className="tree-branch" key={b.branch}>
                      <div className="tree-title">{zhText(String(b.title))}</div>
                      {lit.length === 0 ? (
                        <div className="empty">还没有节点被事实点亮。</div>
                      ) : (
                        <div className="node-list">
                          {lit.map((n: Raw) => (
                            <span className="node lit" key={n.id}>
                              {zhText(String(n.title))}
                              {n.count > 1 ? ` ×${n.count}` : ''}
                            </span>
                          ))}
                        </div>
                      )}
                    </div>
                  );
                })}
              </section>

              {omens.length > 0 && (
                <section className="drawer-section">
                  <div className="settle-head">
                    <h3>已经发生的征兆</h3>
                    <span>只报事实，不点名结局</span>
                  </div>
                  {omens.map((o: Raw) => (
                    <div className="beat bad" key={o.key}>
                      <div className="beat-head">
                        <span className="t">{zhText(String(o.title))}</span>
                        <span className="kind">
                          {o.year ? `${o.year} 年 ${o.month} 月` : ''}
                          {o.count > 1 ? ` · ×${o.count}` : ''}
                        </span>
                      </div>
                    </div>
                  ))}
                </section>
              )}

              <section className="drawer-section">
                <div className="settle-head">
                  <h3>最近记录</h3>
                  <span>你自己做过什么，世界同时发生了什么</span>
                </div>
                {history.length === 0 && <div className="empty">还没有记录。</div>}
                {history.slice(0, 12).map((e: Raw, i: number) => (
                  <div className="beat flat" key={`${e.event_id}-${e.timestamp}-${i}`}>
                    <div className="beat-head">
                      <span className="kind">
                        {e.year} 年 {e.month} 月 · {categoryLabel(e.category)}
                      </span>
                      <span className="t">{zhText(String(e.title))}</span>
                    </div>
                    {e.description && <div className="body">{zhText(String(e.description))}</div>}
                  </div>
                ))}
              </section>
            </>
          )}
        </div>
      </div>
    </div>
  );
}

function KV({ k, v }: { k: string; v: string }) {
  return (
    <div className="kv">
      <span className="k">{k}</span>
      <span className="v">{v}</span>
    </div>
  );
}

function resourceLabel(type: string): string {
  return { Energy: '能源', Materials: '材料', Supplies: '补给' }[type] || type;
}

function factKindLabel(kind?: string): string {
  if (kind === 'leak') return '泄漏情报';
  if (kind === 'faction') return '派系情报';
  return '部门事实';
}

function band(b: unknown): string {
  const map: Record<string, string> = { low: '低', mid: '中', medium: '中', high: '高' };
  return map[String(b)] || '不明';
}
