import { useState } from 'react';
import type { CreateReq, GameClient, Raw } from '../game/types';
import { professionLabel } from '../logic/labels';

interface TraitOption {
  id: string;
  name: string;
  description: string;
  cost: number;
  type: 'AGENT' | 'SILO';
}

const TRAITS: TraitOption[] = [
  {
    id: 'shadowy',
    name: '隐秘行事',
    description: '解锁「无声探查」：与普通探查同效，但不进入监控抽样、不产生怀疑增量，代价是两倍行动点。所有行动产生的怀疑度降低 20%。',
    cost: 3,
    type: 'AGENT',
  },
  {
    id: 'charismatic',
    name: '魅力非凡',
    description: '初始威望更高，人脉建立更快；组建组织化力量时获得额外增益。',
    cost: 4,
    type: 'AGENT',
  },
  {
    id: 'native',
    name: '地堡土著',
    description: '同阶层免引荐；开局获得所在阶层各部门的一部分人脉。',
    cost: 3,
    type: 'AGENT',
  },
  {
    id: 'abundant',
    name: '资源充沛',
    description: '初始食物与能源翻倍。',
    cost: 3,
    type: 'SILO',
  },
  {
    id: 'leak',
    name: '信息泄漏',
    description: '平民阶层初始亲外度提高。',
    cost: 2,
    type: 'SILO',
  },
  {
    id: 'psychoactive_meds',
    name: '药物常态化',
    description: '各部门思潮会随时间缓慢偏向 IT 部。',
    cost: 3,
    type: 'SILO',
  },
];

const DEPARTMENTS = [
  { id: 'Mayor', note: '身份醒目，部分行动更容易积累怀疑度。开局威望高，各阶层都有人脉。' },
  { id: 'Judicial', note: '可签发搜查令与执行逮捕。开局威望低，各阶层都有人脉。' },
  { id: 'IT', note: '部分行动留下的怀疑度较低；掩盖记录会增加保障风险。与司法部满人脉。' },
  { id: 'Police', note: '部分行动留下的怀疑度较低。与市长和本部门满人脉。' },
  { id: 'Medical', note: '开局威望极低，靠精英与平民的少量人脉起步；随时间会随机获得材料。' },
  { id: 'Supply', note: '可调拨库存，或利用供应网络安抚部门并建立人脉。' },
  { id: 'Mechanical', note: '可检修设备、补充能源与材料，也能通过管道打听消息。' },
  { id: 'Mines', note: '开局威望低；常规行动可避开身份抽样。' },
  { id: 'Agricultural', note: '可组织集中收割补充库存，也能在田间打听消息。' },
];

const MAX_POINTS = 10;

interface Props {
  client: GameClient | null;
  onStarted: (state: Raw) => void;
}

export function StartScreen({ client, onStarted }: Props) {
  const [name, setName] = useState('');
  const [profession, setProfession] = useState('Mechanical');
  const [selected, setSelected] = useState<string[]>([]);
  const [seed, setSeed] = useState('2401');
  const [enforceBudget, setEnforceBudget] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  const spent = selected.reduce((sum, id) => sum + (TRAITS.find((t) => t.id === id)?.cost || 0), 0);
  const left = MAX_POINTS - spent;

  const toggle = (trait: TraitOption) => {
    if (selected.includes(trait.id)) {
      setSelected(selected.filter((x) => x !== trait.id));
      return;
    }
    if (trait.cost <= left) setSelected([...selected, trait.id]);
  };

  const start = async () => {
    if (!client || busy) return;
    setBusy(true);
    setError('');
    try {
      const seedNumber = seed.trim() ? Number(seed) : undefined;
      const req: CreateReq = {
        silo_name: 'ASSIGNED_STATION',
        start_year: 122,
        trait_ids: selected,
        agent_name: name.trim() || '无名特工',
        profession,
        seed: Number.isFinite(seedNumber) ? seedNumber : undefined,
        include_silo1: true,
        neighbor: {},
        enforce_directive_budget: enforceBudget,
      };
      const state = await client.createGame(req);
      onStarted(state);
    } catch (err) {
      setError(`开局失败：${err instanceof Error ? err.message : String(err)}`);
    } finally {
      setBusy(false);
    }
  };

  if (!client) {
    return (
      <div className="start-shell">
        <div className="start-card">
          <div className="start-kicker">Silo 40 · 议事桌</div>
          <h1>未连接引擎</h1>
          <p className="start-lead">
            桌面版请通过 Wails 启动。浏览器验收时，需要先运行同一进程的无头宿主，并在地址后加
            <code> ?api=127.0.0.1:18091</code>。
          </p>
          <div className="start-hint">
            这个页面不会用假数据冒充真实局面；没有引擎时只显示这段说明。
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="start-shell">
      <div className="start-card">
        <div className="start-kicker">Silo 40 · 议事桌</div>
        <h1>你是被派往驻地的那个人</h1>
        <p className="start-lead">
          你不是独立单位，是所有人的影子。每月只有三枚指令；不指派，世界就按自己的逻辑走。
          让真相能被独立核验、被驻地的人保有，而不是只由控制者单方叙述。
        </p>

        <div className="start-grid">
          <label className="field">
            <span>特工代号</span>
            <input
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="无名特工"
              data-testid="start-name"
            />
          </label>
          <label className="field">
            <span>种子</span>
            <input
              value={seed}
              onChange={(e) => setSeed(e.target.value.replace(/[^0-9]/g, ''))}
              placeholder="留空由引擎决议"
              inputMode="numeric"
              data-testid="start-seed"
            />
          </label>
        </div>
        <div className="field-note">同种子 + 同一串选择，会得到同一局。</div>

        <label className="budget-toggle">
          <input
            type="checkbox"
            checked={enforceBudget}
            onChange={(e) => setEnforceBudget(e.target.checked)}
            data-testid="start-enforce-budget"
          />
          <span>由服务端强制「每月 3 条 · 同部门 1 条」（关闭后只剩界面约束）</span>
        </label>

        <h2 className="start-section">你的合法身份</h2>
        <div className="dept-grid">
          {DEPARTMENTS.map((d) => (
            <button
              key={d.id}
              className={`dept-card ${profession === d.id ? 'on' : ''}`}
              onClick={() => setProfession(d.id)}
              data-testid={`start-dept-${d.id}`}
            >
              <b>{professionLabel(d.id)}</b>
              <span>{d.note}</span>
            </button>
          ))}
        </div>

        <h2 className="start-section">
          你的特质
          <span className={`points ${left < 0 ? 'bad' : ''}`}>可用 {left} / {MAX_POINTS}</span>
        </h2>
        <div className="field-note">点数用于购买特质；未花完的点数开局即作废，不会转化为其他优势。</div>
        <div className="trait-grid">
          {TRAITS.map((t) => {
            const on = selected.includes(t.id);
            const can = on || t.cost <= left;
            return (
              <button
                key={t.id}
                className={`trait-card ${on ? 'on' : ''}`}
                disabled={!can}
                title={can ? undefined : '可用点数不足'}
                onClick={() => toggle(t)}
                data-testid={`start-trait-${t.id}`}
              >
                <b>{t.name}</b>
                <span className="cost">{t.cost} 点</span>
                <span className="desc">{t.description}</span>
              </button>
            );
          })}
        </div>

        {error && <div className="start-error">{error}</div>}
        <button className="start-btn" onClick={start} disabled={busy} data-testid="start-submit">
          {busy ? '正在进入地堡…' : '进入地堡'}
        </button>
      </div>
    </div>
  );
}
