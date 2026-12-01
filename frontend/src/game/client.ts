// 引擎边界：生产走既有 Wails 绑定，浏览器联调走同一进程的调试 HTTP。
//
// 两条路径调用的是同一套 GameService 方法（ExecuteAction / PassTime /
// CreateGame / GetGameState），不改变任何动作语义、结算顺序或随机源。
// 前端唯一的额外工作是把快照整理成视图，见 derive.ts。

import * as wails from '../../wailsjs/go/main/App';
import type { CreateReq, GameClient, Raw } from './types';

const API_KEY = 'silo40.debug.api';

function normalizeBase(raw: string): string {
  const trimmed = raw.trim().replace(/\/+$/, '');
  if (!trimmed) return '';
  return trimmed.startsWith('http') ? trimmed : `http://${trimmed}`;
}

// 仅开发/验收用：?api=127.0.0.1:18091 或预先写入 localStorage。
// Wails 生产壳没有这个参数，也不会读取 localStorage 里的调试地址（不同源）。
export function debugApiBase(): string | null {
  try {
    const fromQuery = new URLSearchParams(window.location.search).get('api');
    if (fromQuery) {
      const base = normalizeBase(fromQuery);
      window.localStorage.setItem(API_KEY, base);
      return base;
    }
    return normalizeBase(window.localStorage.getItem(API_KEY) || '') || null;
  } catch {
    return null;
  }
}

function hasWails(): boolean {
  const w = window as unknown as { go?: { main?: { App?: unknown } } };
  return Boolean(w.go && w.go.main && w.go.main.App);
}

async function httpJSON<T>(base: string, path: string, init?: RequestInit): Promise<T> {
  const resp = await fetch(`${base}${path}`, {
    ...init,
    headers: { 'Content-Type': 'application/json', ...(init?.headers || {}) },
  });
  if (!resp.ok) {
    let detail = '';
    try {
      detail = (await resp.text()).trim();
    } catch {
      /* 忽略读取失败，保留状态码 */
    }
    // 引擎错误体是 {"error":"中文原因"}；直接展示原因，不把 JSON 壳丢给玩家。
    try {
      const parsed = JSON.parse(detail);
      if (parsed && typeof parsed.error === 'string' && parsed.error.trim()) {
        detail = parsed.error.trim();
      }
    } catch {
      /* 非 JSON 错误体按原文展示 */
    }
    throw new Error(detail || `引擎返回 HTTP ${resp.status}`);
  }
  return (await resp.json()) as T;
}

const wailsClient: GameClient = {
  kind: 'engine',
  hasActiveGame: () => wails.HasActiveGame(),
  getState: () => wails.GetGameState() as Promise<Raw>,
  createGame: (req: CreateReq) => wails.CreateGame(req as never) as Promise<Raw>,
  executeAction: (action: Raw) => wails.ExecuteAction(action as never) as Promise<Raw>,
  passTime: (months: number) => wails.PassTime(months) as Promise<Raw>,
  getEventHistory: (limit: number) => wails.GetEventHistory(limit) as Promise<Raw>,
  getEventHistoryBefore: (limit: number, beforeEventID: number) =>
    wails.GetEventHistoryBefore(limit, beforeEventID) as Promise<Raw>,
  getPendingConsequences: async () => (await wails.GetPendingConsequences()) as Raw,
  getPendingConsequencesFiltered: async (filter) =>
    (await wails.GetPendingConsequencesFiltered(filter as never)) as Raw,
  getAgendaView: async () => (await wails.GetAgendaView()) as Raw,
  getAllFragments: () => wails.GetAllFragments(),
  getFragmentLibrary: () => wails.GetFragmentLibrary() as Promise<Raw[]>,
  saveGame: () => wails.SaveGame(),
};

function makeDebugClient(base: string): GameClient {
  return {
    kind: 'debug',
    hasActiveGame: async () => {
      const out = await httpJSON<{ active: boolean }>(base, '/debug/game/active');
      return Boolean(out.active);
    },
    getState: () => httpJSON<Raw>(base, '/debug/game/state'),
    createGame: (req) =>
      httpJSON<Raw>(base, '/debug/game/create', { method: 'POST', body: JSON.stringify(req) }),
    executeAction: (action) =>
      httpJSON<Raw>(base, '/debug/game/action', { method: 'POST', body: JSON.stringify(action) }),
    passTime: (months) =>
      httpJSON<Raw>(base, '/debug/game/pass-time', {
        method: 'POST',
        body: JSON.stringify({ months }),
      }),
    getEventHistory: (limit) => httpJSON<Raw>(base, `/debug/game/events?limit=${limit}`),
    getEventHistoryBefore: (limit, beforeEventID) =>
      httpJSON<Raw>(base, `/debug/game/events?limit=${limit}&before_event_id=${beforeEventID}`),
    getPendingConsequences: () => httpJSON<Raw>(base, '/debug/game/pending-consequences'),
    getPendingConsequencesFiltered: (filter) => {
      const query = new URLSearchParams();
      if (filter.include_resolved) query.set('include_resolved', 'true');
      if (filter.since_year) query.set('since_year', String(filter.since_year));
      if (filter.since_month) query.set('since_month', String(filter.since_month));
      const suffix = query.toString();
      return httpJSON<Raw>(
        base,
        `/debug/game/pending-consequences${suffix ? `?${suffix}` : ''}`,
      );
    },
    getAgendaView: () => httpJSON<Raw>(base, '/debug/game/agenda'),
    // 调试端点没有全量碎片库；分享面板只列玩家已知材料，不伪造未核实列表。
    getAllFragments: async () => [],
    getFragmentLibrary: async () => [],
    saveGame: async () => {
      throw new Error('调试模式由引擎进程自动落盘，无需手动保存。');
    },
  };
}

export function resolveClient(): GameClient | null {
  if (hasWails()) return wailsClient;
  const base = debugApiBase();
  return base ? makeDebugClient(base) : null;
}
