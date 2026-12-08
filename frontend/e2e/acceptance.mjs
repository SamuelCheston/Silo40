// L3 自动验收：用真实宿主验证地图、界面反馈与结算结果。
//
// 运行（在仓库任意位置）：
//   npm --prefix frontend run test:acceptance
//
// 脚本会自己完成：
//   1. 从仓库根目录 go build 无头宿主 cmd/agenthost（不改 Go 源码，也不跑 Go 测试）；
//   2. 在随机空闲端口和临时 SQLite 文件上启动宿主，并起一个静态服务托管 frontend/dist；
//   3. 用 Playwright 无头 Chromium 打开页面，按真实交互走完关键路径；
//   4. 结束后关闭宿主、静态服务、浏览器并删除临时目录。
//
// 可选环境变量：
//   SILO40_HOST_URL=http://127.0.0.1:18091   复用已启动的宿主（跳过 go build/拉起）
//   PLAYWRIGHT_CHROMIUM_EXECUTABLE=/path/to/chrome  指定 Chromium 可执行文件
//
// 任一步失败会打印「第 N 步 / 步骤名 / 当前局面 / 页面可见文本尾部」，并以退出码 1 结束。

import { chromium } from 'playwright';
import { spawn } from 'node:child_process';
import http from 'node:http';
import fs from 'node:fs';
import net from 'node:net';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const HERE = path.dirname(fileURLToPath(import.meta.url));
const FRONTEND_DIR = path.resolve(HERE, '..');
const REPO_ROOT = path.resolve(FRONTEND_DIR, '..');
const DIST_DIR = path.join(FRONTEND_DIR, 'dist');

const FIXED_SEED = 2401;
const AGENT_NAME = '验收员';
const MONTHLY_LIMIT = 3;
const HISTORY_LIMIT = 8;

const MIME = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
  '.jpg': 'image/jpeg',
  '.jpeg': 'image/jpeg',
  '.webp': 'image/webp',
  '.woff': 'font/woff',
  '.woff2': 'font/woff2',
  '.map': 'application/json; charset=utf-8',
};

let browser = null;
let page = null;
let host = null;
let staticServer = null;
let currentStep = { index: 0, total: 0, name: '启动' };

function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

async function freePort() {
  const server = net.createServer();
  await new Promise((resolve, reject) => {
    server.once('error', reject);
    server.listen(0, '127.0.0.1', resolve);
  });
  const { port } = server.address();
  await new Promise((resolve) => server.close(resolve));
  return port;
}

async function waitFor(label, fn, { timeout = 15000, interval = 200 } = {}) {
  const started = Date.now();
  let lastError = null;
  while (Date.now() - started < timeout) {
    try {
      const value = await fn();
      if (value) return value;
    } catch (err) {
      lastError = err;
    }
    await sleep(interval);
  }
  throw new Error(`等待「${label}」超时（${timeout}ms）${lastError ? `：${lastError.message}` : ''}`);
}

async function getJSON(url) {
  const resp = await fetch(url);
  const text = await resp.text();
  if (!resp.ok) throw new Error(`GET ${url} → HTTP ${resp.status} ${text.slice(0, 200)}`);
  return text ? JSON.parse(text) : null;
}

async function postJSON(url, body) {
  const resp = await fetch(url, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });
  const text = await resp.text();
  if (!resp.ok) throw new Error(`POST ${url} → HTTP ${resp.status} ${text.slice(0, 200)}`);
  return text ? JSON.parse(text) : null;
}

function assert(condition, message) {
  if (!condition) throw new Error(message);
}

async function startHost() {
  const external = (process.env.SILO40_HOST_URL || '').trim();
  if (external) {
    const base = external.replace(/\/+$/, '');
    await waitFor('复用宿主可读', async () => {
      const resp = await fetch(`${base}/debug/game/active`);
      return resp.ok;
    }, { timeout: 10000 });
    return { base, stop: async () => {} };
  }

  const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), 'silo40-acceptance-'));
  const binPath = path.join(tmpDir, 'agenthost');
  const dbPath = path.join(tmpDir, 'game.db');

  await new Promise((resolve, reject) => {
    const build = spawn('go', ['build', '-o', binPath, './cmd/agenthost'], {
      cwd: REPO_ROOT,
      stdio: ['ignore', 'pipe', 'pipe'],
    });
    let stderr = '';
    build.stderr.on('data', (chunk) => {
      stderr += String(chunk);
    });
    build.on('error', (err) => reject(new Error(`无法执行 go build：${err.message}`)));
    build.on('exit', (code) => {
      if (code === 0) resolve();
      else reject(new Error(`go build ./cmd/agenthost 失败（退出码 ${code}）：${stderr.slice(-800)}`));
    });
  });

  const port = await freePort();
  const child = spawn(binPath, ['-addr', `127.0.0.1:${port}`, '-db', dbPath], {
    cwd: REPO_ROOT,
    env: { ...process.env, SILO40_LLM_MODE: 'off' },
    stdio: ['ignore', 'pipe', 'pipe'],
  });
  let stderr = '';
  child.stderr.on('data', (chunk) => {
    stderr += String(chunk);
  });
  const base = `http://127.0.0.1:${port}`;
  try {
    await waitFor('无头宿主就绪', async () => {
      if (child.exitCode !== null) {
        throw new Error(`宿主提前退出（${child.exitCode}）：${stderr.slice(-500)}`);
      }
      const resp = await fetch(`${base}/debug/game/active`);
      return resp.ok;
    }, { timeout: 20000, interval: 250 });
  } catch (err) {
    child.kill('SIGKILL');
    throw err;
  }

  return {
    base,
    stop: async () => {
      child.kill('SIGTERM');
      await Promise.race([
        new Promise((resolve) => child.once('exit', resolve)),
        sleep(2000).then(() => child.kill('SIGKILL')),
      ]);
      fs.rmSync(tmpDir, { recursive: true, force: true });
    },
  };
}

async function startStaticServer() {
  assert(fs.existsSync(path.join(DIST_DIR, 'index.html')), 'frontend/dist 不存在，请先运行 npm run build');
  const port = await freePort();
  const server = http.createServer((req, res) => {
    const url = new URL(req.url || '/', 'http://127.0.0.1');
    const rel = decodeURIComponent(url.pathname === '/' ? '/index.html' : url.pathname);
    const filePath = path.join(DIST_DIR, path.normalize(rel).replace(/^(\.\.[/\\])+/, ''));
    let target = filePath;
    if (!fs.existsSync(target) || fs.statSync(target).isDirectory()) {
      target = path.join(DIST_DIR, 'index.html');
    }
    try {
      const data = fs.readFileSync(target);
      res.writeHead(200, { 'Content-Type': MIME[path.extname(target)] || 'application/octet-stream' });
      res.end(data);
    } catch {
      res.writeHead(404);
      res.end('not found');
    }
  });
  await new Promise((resolve) => server.listen(port, '127.0.0.1', resolve));
  return {
    base: `http://127.0.0.1:${port}`,
    stop: async () => {
      await new Promise((resolve) => server.close(resolve));
    },
  };
}

function stateMonth(state) {
  return {
    year: Number(state?.silo?.current_year || 0),
    month: Number(state?.silo?.current_month || 0),
    key: state?.directive_budget?.month_key || '',
  };
}

async function readHost() {
  const state = await getJSON(`${host.base}/debug/game/state`);
  return { state, month: stateMonth(state), budget: state?.directive_budget || {} };
}

function victoryOf(state) {
  return state?.silo?.victory_status || state?.victory_status || null;
}

async function visibleText() {
  return (await page.locator('body').innerText()).replace(/\s+/g, ' ').trim();
}

async function diagnostics() {
  const lines = [`步骤：第 ${currentStep.index}/${currentStep.total} 步「${currentStep.name}」`];
  try {
    if (page) lines.push(`URL：${page.url()}`);
  } catch {
    /* ignore */
  }
  try {
    if (host) {
      const { state, month, budget } = await readHost();
      lines.push(
        `宿主：${month.year} 年 ${month.month} 月 · 指令 ${budget.used ?? '?'}/${budget.limit ?? '?'} · 结局 ${victoryOf(state)?.type || '未结算'}`,
      );
    }
  } catch (err) {
    lines.push(`宿主状态读取失败：${err.message}`);
  }
  try {
    if (page) lines.push(`页面尾部：…${(await visibleText()).slice(-700)}`);
  } catch {
    /* ignore */
  }
  return lines.join('\n');
}

async function runStep(index, total, name, fn) {
  currentStep = { index, total, name };
  console.log(`\n[${index}/${total}] ${name}`);
  try {
    await fn();
    console.log(`  ✓ ${name}`);
  } catch (err) {
    err.stepName = name;
    err.stepIndex = index;
    throw err;
  }
}

// —— 页面操作 ——

async function waitForGameLoaded() {
  await page.getByTestId('slot-count').waitFor({ state: 'visible', timeout: 20000 });
  await page.locator('[data-card-id]').first().waitFor({ state: 'visible', timeout: 20000 });
}

async function slotText() {
  return (await page.getByTestId('slot-count').innerText()).replace(/\s+/g, ' ').trim();
}

async function clickEndMonthAndContinue() {
  const [response] = await Promise.all([
    page.waitForResponse(
      (resp) => resp.url().includes('/debug/game/agenda') && resp.status() === 200,
      { timeout: 20000 },
    ),
    (async () => {
      await page.getByTestId('end-month').click();
      const continueBtn = page.getByTestId('settlement-continue');
      try {
        await continueBtn.waitFor({ state: 'visible', timeout: 20000 });
        await continueBtn.click();
      } catch {
        // 没有结算面板时直接等议程返回。
      }
    })(),
  ]);
  return await response.json();
}

async function tryWriteOneInstruction(tried) {
  const cards = page.locator('[data-card-id]');
  const cardCount = await cards.count();
  for (let i = 0; i < cardCount; i += 1) {
    const card = cards.nth(i);
    const cardId = await card.getAttribute('data-card-id');
    if (!cardId) continue;
    const options = card.locator('[data-testid^="option-"]');
    const optionCount = await options.count();
    for (let j = 0; j < optionCount; j += 1) {
      const option = options.nth(j);
      if (!(await option.isVisible())) continue;
      const testId = (await option.getAttribute('data-testid')) || '';
      const prefix = `option-${cardId}-`;
      if (!testId.startsWith(prefix)) continue;
      const actionId = testId.slice(prefix.length);
      const text = (await option.innerText()).replace(/\s+/g, ' ');
      if (text.includes('已写入') || text.includes('耗时')) continue;

      await option.click();
      await sleep(120);
      const exec = page.getByTestId(`exec-${cardId}-${actionId}`);
      if (!(await exec.count()) || (await exec.isDisabled())) {
        await option.click();
        continue;
      }

      const targetChips = page.locator(
        `[data-testid^="target-${cardId}-${actionId}-"]:not([disabled])`,
      );
      let targetValue = '';
      if (await targetChips.count()) {
        // 预算开启时同部门每月只能一条；优先避开宿主已占用的部门。
        const { budget } = await readHost();
        const used = new Set((budget.departments || []).map(String));
        const count = await targetChips.count();
        for (let k = 0; k < count; k += 1) {
          const chip = targetChips.nth(k);
          const value = (await chip.getAttribute('data-target')) || '';
          if (value && !used.has(value)) {
            await chip.click();
            targetValue = value;
            break;
          }
        }
        if (!targetValue) {
          await option.click();
          continue;
        }
      }

      const key = `${cardId}:${actionId}:${targetValue}`;
      if (tried.has(key)) {
        await option.click();
        continue;
      }
      tried.add(key);

      const before = await readHost();
      await exec.click();
      let changed = null;
      try {
        changed = await waitFor(
          '指令写入宿主',
          async () => {
            const after = await readHost();
            return after.budget.used > before.budget.used ? after : null;
          },
          { timeout: 6000, interval: 150 },
        );
      } catch {
        // 引擎拒绝（同部门/预算/条件不满足）时不推进计数，换下一条候选。
        await option.click();
        await sleep(200);
        continue;
      }
      assert(
        changed.month.key === before.month.key,
        `指令 ${key} 意外推进月份：${before.month.key} → ${changed.month.key}`,
      );
      return { key, used: Number(changed.budget.used), monthKey: changed.month.key };
    }
  }
  throw new Error('议程里找不到还能写入的零耗时指令（可能预算/目标部门已用满）');
}

function resolveChromium() {
  if (process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE) {
    return process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE;
  }
  const cacheRoot = process.env.PLAYWRIGHT_BROWSERS_PATH || path.join(os.homedir(), '.cache', 'ms-playwright');
  try {
    const candidates = fs
      .readdirSync(cacheRoot)
      .filter((name) => name.startsWith('chromium-'))
      .sort()
      .reverse()
      .map((name) => path.join(cacheRoot, name, 'chrome-linux64', 'chrome'))
      .filter((file) => fs.existsSync(file));
    if (candidates.length > 0) return candidates[0];
  } catch {
    /* 没装缓存时交给 Playwright 自己找。 */
  }
  return undefined;
}

async function main() {
  assert(fs.existsSync(DIST_DIR), '缺少 frontend/dist。请用 npm --prefix frontend run test:acceptance，它会先构建前端。');

  host = await startHost();
  staticServer = await startStaticServer();

  const api = new URL(host.base);
  const appUrl = `${staticServer.base}/?api=${api.host}`;

  browser = await chromium.launch({
    headless: true,
    executablePath: resolveChromium(),
  });
  const context = await browser.newContext({ viewport: { width: 1280, height: 720 } });
  page = await context.newPage();
  const consoleErrors = [];
  page.on('console', (msg) => {
    if (msg.type() === 'error') consoleErrors.push(msg.text());
  });
  page.on('pageerror', (err) => consoleErrors.push(`pageerror: ${err.message}`));

  const total = 5;

  await runStep(1, total, '开局：固定种子、服务端预算与驻地地图', async () => {
    await page.goto(appUrl, { waitUntil: 'domcontentloaded' });
    await page.getByTestId('start-seed').waitFor({ state: 'visible', timeout: 20000 });

    await page.getByTestId('start-name').fill(AGENT_NAME);
    await page.getByTestId('start-seed').fill(String(FIXED_SEED));
    await page.getByTestId('start-dept-Mechanical').click();

    const budgetToggle = page.getByTestId('start-enforce-budget');
    if (!(await budgetToggle.isChecked())) await budgetToggle.check();

    await page.getByTestId('start-submit').click();
    await waitForGameLoaded();

    const { state, budget } = await readHost();
    assert(
      Number(state?.world?.seed) === FIXED_SEED,
      `宿主种子应为 ${FIXED_SEED}，实际 ${state?.world?.seed}`,
    );
    assert(Boolean(budget.enforced), '宿主未开启服务端指令预算');
    assert(Number(budget.limit) === MONTHLY_LIMIT, `预算上限应为 ${MONTHLY_LIMIT}`);

    const slot = await slotText();
    assert(slot.includes(`0/${MONTHLY_LIMIT}`), `顶栏指令计数应为 0/${MONTHLY_LIMIT}，实际「${slot}」`);
    const text = await visibleText();
    assert(text.includes(`种子 ${FIXED_SEED}`), `页面未显示种子 ${FIXED_SEED}`);

    const canvas = page.locator('.map-scene canvas');
    await canvas.waitFor({ state: 'visible' });
    const marker = page.locator('.marker').nth(1);
    for (const viewport of [{ width: 1440, height: 900 }, { width: 1280, height: 720 }]) {
      await page.setViewportSize(viewport);
      const surface = page.getByTestId('map-marker-surface');
      await surface.focus();
      await surface.press('Enter');
      assert(await surface.getAttribute('aria-pressed') === 'true', '地图地点按钮应支持键盘选择');

      await waitFor('Phaser 地图尺寸与点击区域就绪', async () => {
        const bounds = await canvas.boundingBox();
        if (!bounds) return false;
        // 第一功能区内的图形，刻意避开 HTML 地点按钮。
        await page.mouse.click(bounds.x + bounds.width * 300 / 900, bounds.y + bounds.height * 117 / 620);
        return await marker.getAttribute('aria-pressed') === 'true';
      });
    }
    for (const layer of ['intel', 'relations', 'situation']) {
      const button = page.locator(`[data-layer="${layer}"]`);
      await button.click();
      assert(await button.getAttribute('aria-pressed') === 'true', `应可切换到地图图层 ${layer}`);
    }
    assert(await canvas.count() === 1, '切换图层应复用同一个 Phaser 画布');
  });

  await runStep(2, total, '写入 3 条指令并看到 n/3 递增', async () => {
    const tried = new Set();
    const usedDepts = new Set();
    for (let n = 1; n <= MONTHLY_LIMIT; n += 1) {
      const result = await tryWriteOneInstruction(tried);
      assert(result.used === n, `宿主指令计数应为 ${n}，实际 ${result.used}`);
      await waitFor(
        `顶栏显示 ${n}/${MONTHLY_LIMIT}`,
        async () => (await slotText()).includes(`${n}/${MONTHLY_LIMIT}`),
        { timeout: 8000 },
      );
      const slot = await slotText();
      assert(
        slot.includes(`${n}/${MONTHLY_LIMIT}`),
        `顶栏应显示 ${n}/${MONTHLY_LIMIT}，实际「${slot}」`,
      );
      const { budget } = await readHost();
      for (const dept of budget.departments || []) usedDepts.add(String(dept));
      console.log(`  · 第 ${n} 条已写入：${result.key}（部门占用：${[...usedDepts].join('、') || '无'}）`);
      await waitFor(
        '议程刷新',
        async () => (await page.locator('[data-card-id]').count()) > 0,
        { timeout: 8000 },
      );
      await sleep(300);
    }
    const { budget } = await readHost();
    assert(Number(budget.used) === MONTHLY_LIMIT, `月末宿主的 used 应为 3，实际 ${budget.used}`);
  });

  await runStep(3, total, '结束本月：变化卡与事件流', async () => {
    const before = await readHost();
    const agenda = await clickEndMonthAndContinue();
    const after = await readHost();
    assert(
      after.month.key !== before.month.key,
      `结束本月后月份没有推进：仍为 ${after.month.key}`,
    );
    assert(
      Number(agenda.year) === after.month.year && Number(agenda.month) === after.month.month,
      `议程月份 ${agenda.year}-${agenda.month} 与宿主 ${after.month.year}-${after.month.month} 不一致`,
    );

    const changedIds = (agenda.changed_card_ids || []).map(String);
    if (agenda.changed_since_last_view) {
      assert(changedIds.length > 0, '宿主报告有变化，但 changed_card_ids 为空');
      for (const id of changedIds) {
        const card = page.getByTestId(`card-${id}`);
        if (!(await card.count())) continue; // 卡被删除时只在 ids 里出现
        const text = await card.innerText();
        assert(text.includes('本月有变化'), `卡片 ${id} 缺少「本月有变化」标记`);
      }
    } else {
      const tags = await page.locator('.changed-tag').count();
      assert(tags === 0, `宿主报告本月无变化，页面却有 ${tags} 个「本月有变化」`);
    }

    const history = await getJSON(`${host.base}/debug/game/events?limit=${HISTORY_LIMIT}`);
    const events = history?.events || [];
    assert(events.length > 0, '宿主事件历史为空，无法验收事件流');
    const feed = page.locator('[data-testid="world-feed"] .tl-item.feed');
    await waitFor(
      '事件流与宿主条数一致',
      async () => (await feed.count()) === events.length,
      { timeout: 8000 },
    );
    const feedText = (await page.getByTestId('world-feed').innerText()).replace(/\s+/g, ' ');
    for (const ev of events) {
      const title = String(ev.title || ev.event_id || '');
      assert(title && feedText.includes(title), `事件流缺少宿主事件标题「${title}」`);
    }
    console.log(`  · ${after.month.year} 年 ${after.month.month} 月 · 变化卡 ${changedIds.length} 张 · 事件流 ${events.length} 条`);
  });

  await runStep(4, total, '展开已结算并翻一页历史', async () => {
    // 同时等两件事：事件多到能翻页、且已经出现已结算条目；不够就继续结束本月。
    let resolvedCount = 0;
    let hasMore = false;
    for (let i = 0; i < 12; i += 1) {
      const [pending, history] = await Promise.all([
        getJSON(`${host.base}/debug/game/pending-consequences`),
        getJSON(`${host.base}/debug/game/events?limit=${HISTORY_LIMIT}`),
      ]);
      resolvedCount = Number(pending?.resolved_count || 0);
      hasMore = Boolean(history?.has_more);
      if (resolvedCount > 0 && hasMore) break;
      await clickEndMonthAndContinue();
      await sleep(250);
    }
    assert(resolvedCount > 0, '推进数月后宿主仍没有已结算条目');
    assert(hasMore, '事件仍未累计到可翻页，无法验收「再往前看 12 条」');
    await waitFor(
      '已结算与翻页按钮出现',
      async () =>
        (await page.getByTestId('resolved-toggle').count()) > 0 &&
        (await page.getByTestId('load-more-history').count()) > 0,
      { timeout: 8000 },
    );

    const [resolvedResponse] = await Promise.all([
      page.waitForResponse(
        (resp) =>
          resp.url().includes('/debug/game/pending-consequences') &&
          resp.url().includes('include_resolved=true') &&
          resp.status() === 200,
        { timeout: 20000 },
      ),
      page.getByTestId('resolved-toggle').click(),
    ]);
    const resolved = await resolvedResponse.json();
    await page.getByTestId('resolved-consequences').waitFor({ state: 'visible', timeout: 20000 });

    resolvedCount = Number(resolved?.resolved_count || 0);
    assert(resolvedCount > 0, '宿主返回的 resolved_count 为 0');
    const resolvedItems = (resolved?.items || []).filter(
      (item) => !['pending', 'scheduled', 'in_progress'].includes(String(item?.status || '')),
    );
    assert(resolvedItems.length > 0, '宿主没有返回可展示的已结算条目');
    const resolvedBox = page.getByTestId('resolved-consequences');
    const resolvedText = (await resolvedBox.innerText()).replace(/\s+/g, ' ');
    assert(
      resolvedText.includes(`已结算 ${resolvedCount} 条`),
      `已结算面板未显示宿主 resolved_count=${resolvedCount}`,
    );
    const firstTitle = String(resolvedItems[0]?.title || '');
    assert(
      firstTitle && resolvedText.includes(firstTitle),
      `已结算面板缺少宿主条目标题「${firstTitle}」`,
    );

    const feed = page.locator('[data-testid="world-feed"] .tl-item.feed');
    const beforeCount = await feed.count();
    const [olderResponse] = await Promise.all([
      page.waitForResponse(
        (resp) =>
          resp.url().includes('/debug/game/events') &&
          resp.url().includes('before_event_id=') &&
          resp.status() === 200,
        { timeout: 20000 },
      ),
      page.getByTestId('load-more-history').click(),
    ]);
    const older = await olderResponse.json();
    const beforeEventID = Number(
      new URL(olderResponse.url()).searchParams.get('before_event_id') || 0,
    );
    const added = older?.events || [];
    assert(beforeEventID > 0, `翻页请求没有带正数 before_event_id：${beforeEventID}`);
    assert(added.length > 0, '翻页响应没有更早的事件');
    assert(
      added.every((ev) => Number(ev?.id || 0) < beforeEventID),
      `翻页结果没有严格早于游标 ${beforeEventID}`,
    );
    await waitFor(
      '事件流追加',
      async () => (await feed.count()) === beforeCount + added.length,
      { timeout: 8000 },
    );
    console.log(`  · 已结算 ${resolvedCount} 条（载入 ${resolvedItems.length}）· 事件 ${beforeCount} → ${beforeCount + added.length}`);
  });

  await runStep(5, total, '快进到结局：为什么 + 没有成立的结局', async () => {
    // 快进种子固定为 2401：Y130 终局锚点移除后不再有固定的收局日历，
    // 这一局靠零输入的维生压力自然走向《断层》（P0 硬失败，本种子约 192 月）。
    await postJSON(`${host.base}/debug/game/create`, {
      silo_name: 'ASSIGNED_STATION',
      start_year: 122,
      trait_ids: [],
      agent_name: AGENT_NAME,
      profession: 'IT',
      seed: FIXED_SEED,
      include_silo1: true,
      neighbor: {},
      enforce_directive_budget: true,
    });
    let state = await getStateWithVictory();
    for (let i = 0; i < 20 && !victoryOf(state); i += 1) {
      await postJSON(`${host.base}/debug/game/pass-time`, { months: 12 });
      state = await getStateWithVictory();
    }
    const victory = victoryOf(state);
    assert(victory, '快进 240 个月后仍未触发结局');
    const decision = victory.decision || {};
    const candidates = Object.entries(decision.scores || {})
      .map(([id, value]) => [id, Number(value || 0)])
      .filter(([, value]) => value > 0);
    const excludedDetails = decision.excluded_details || {};
    const excludedEntries = Object.entries(excludedDetails);
    // 无锚点后零输入局由 P0 硬失败收尾，加权候选为空；此时仍要交代
    // 「为什么是这个结局」与「没有成立的结局」，而不是留白。
    assert(
      candidates.length > 0 || excludedEntries.length > 0,
      '结局 decision 既没有正分候选也没有排除原因',
    );
    for (const [id, detail] of excludedEntries) {
      assert(
        String(detail?.text || '').trim(),
        `结局 ${id} 的 excluded_details 缺少中文说明 text`,
      );
    }

    await page.reload({ waitUntil: 'domcontentloaded' });
    const why = page.getByTestId('ending-why');
    await why.waitFor({ state: 'visible', timeout: 20000 });
    const whyText = (await why.innerText()).replace(/\s+/g, ' ');
    assert(whyText.includes('为什么是这个结局'), '结局页缺少「为什么是这个结局」');
    assert(whyText.includes('没有成立的结局'), '结局页缺少「没有成立的结局」');
    if (candidates.length > 0) {
      assert(
        whyText.includes(`在 ${candidates.length} 个候选结局里`),
        `结局页候选数与宿主不一致：宿主 ${candidates.length} 个`,
      );
    } else {
      assert(
        whyText.includes(`没有达标的加权候选`) && whyText.includes('硬失败条件直接成立'),
        '结局页没有交代 P0 硬失败为何未进入加权仲裁',
      );
    }
    assert(!/gate=|Mayor=\d|IT=\d/.test(whyText), '结局原因仍含内部计数键');
    for (const [id, detail] of excludedEntries) {
      const text = String(detail.text);
      assert(whyText.includes(text), `结局页缺少宿主排除原因「${text}」（${id}）`);
    }
    const rows = await page.locator('.excluded-row').count();
    assert(rows === excludedEntries.length, `排除原因行数 ${rows} 与宿主 ${excludedEntries.length} 不一致`);
    console.log(
      `  · 结局《${victory.type}》· 候选 ${candidates.length} 个 · 排除 ${excludedEntries.length} 条`,
    );
  });

  assert(
    consoleErrors.length === 0,
    `页面存在未捕获错误：\n${consoleErrors.slice(0, 5).join('\n')}`,
  );
  console.log('\n全部通过：开局 → 3 条指令 → 结束本月 → 已结算/翻页 → 结局归因');
}

async function getStateWithVictory() {
  return await getJSON(`${host.base}/debug/game/state`);
}

let cleaning = false;
async function cleanup() {
  if (cleaning) return;
  cleaning = true;
  try {
    if (browser) await browser.close();
  } catch {
    /* ignore */
  }
  try {
    if (staticServer) await staticServer.stop();
  } catch {
    /* ignore */
  }
  try {
    if (host) await host.stop();
  } catch {
    /* ignore */
  }
}

process.on('unhandledRejection', async (err) => {
  console.error('\n✗ 验收失败（未处理的异步错误）');
  try {
    console.error(await diagnostics());
  } catch {
    /* ignore */
  }
  console.error(`\n原因：${err?.message || err}`);
  await cleanup();
  process.exit(1);
});
process.on('SIGINT', async () => {
  await cleanup();
  process.exit(130);
});

main()
  .catch(async (err) => {
    console.error('\n✗ 验收失败');
    console.error(await diagnostics());
    console.error(`\n原因：${err?.message || err}`);
    process.exitCode = 1;
  })
  .finally(cleanup);
