// End-to-end test of the interface in its real window: builds the fake core (tools/uidev) and the
// interface program with the debugging port, drives it through WebView2, then stops both.
//
//   node tools/webtest/ui-e2e.mjs [screenshot folder, default dist/e2e]
//
// Windows only. It never talks to an installed OzeVPN: both programs use a temporary data folder.
import { spawn, spawnSync } from 'node:child_process';
import fs from 'node:fs';
import net from 'node:net';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import literal from './e2e/literal.mjs';
import wizard from './e2e/wizard.mjs';
import worst from './e2e/worst.mjs';
import scenario from './e2e/scenario.mjs';
import advanced from './e2e/advanced.mjs';
import flows from './e2e/flows.mjs';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', '..');
const shots = path.resolve(process.argv[2] ?? path.join(root, 'dist', 'e2e'));
const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'ozevpn-e2e-'));
const data = path.join(tmp, 'data');
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const started = [];
let failed = 0;

function build(cwd, out, ...args) {
  const r = spawnSync('go', ['build', '-o', out, ...args], { cwd, stdio: 'inherit' });
  if (r.status !== 0) throw new Error(`derleme başarısız: ${cwd}`);
}

const freePort = () => new Promise((resolve, reject) => {
  const server = net.createServer().on('error', reject);
  server.listen(0, '127.0.0.1', () => {
    const { port } = server.address();
    server.close(() => resolve(port));
  });
});

function start(exe, args, env = {}) {
  const log = fs.openSync(path.join(tmp, `${path.basename(exe)}.log`), 'a');
  const child = spawn(exe, args, { env: { ...process.env, ...env }, stdio: ['ignore', log, log] });
  child.done = new Promise((r) => child.once('exit', r));
  started.push(child);
  return child;
}

function check(name, ok, extra = '') {
  if (!ok) failed++;
  console.log(`${ok ? 'PASS' : 'FAIL'} ${name}${extra === '' || extra === undefined ? '' : ` (${extra})`}`);
}

// page connects to the window's debugging port and returns the helpers a scenario uses.
async function page(port) {
  let target;
  for (let i = 0; i < 120 && !target; i++) {
    try {
      const list = await (await fetch(`http://127.0.0.1:${port}/json`)).json();
      target = list.find((x) => x.type === 'page');
    } catch { /* not listening yet */ }
    if (!target) await sleep(250);
  }
  if (!target) throw new Error('pencere açılmadı (WebView2 var mı?)');
  const ws = new WebSocket(target.webSocketDebuggerUrl);
  await new Promise((r, reject) => {
    ws.addEventListener('open', r);
    ws.addEventListener('error', reject);
  });
  let id = 0;
  const waiting = new Map();
  const errors = [];
  ws.addEventListener('message', (event) => {
    const m = JSON.parse(event.data);
    const settle = waiting.get(m.id);
    if (typeof settle === 'function') {
      waiting.delete(m.id);
      settle(m);
    }
    if (m.method === 'Runtime.exceptionThrown') {
      errors.push(m.params.exceptionDetails.exception?.description ?? m.params.exceptionDetails.text);
    }
    if (m.method === 'Runtime.consoleAPICalled' && m.params.type === 'error') {
      errors.push(m.params.args.map((a) => a.value ?? a.description).join(' '));
    }
    if (m.method === 'Log.entryAdded' && m.params.entry.level === 'error') {
      errors.push(`${m.params.entry.text} ${m.params.entry.url ?? ''}`);
    }
  });
  const send = (method, params = {}) => new Promise((resolve, reject) => {
    waiting.set(++id, (m) => (m.error ? reject(new Error(`${method}: ${m.error.message}`)) : resolve(m.result)));
    ws.send(JSON.stringify({ id, method, params }));
  });
  const js = async (expression) => {
    const r = await send('Runtime.evaluate', { expression, awaitPromise: true, returnByValue: true });
    if (r.exceptionDetails) throw new Error(r.exceptionDetails.exception?.description ?? expression);
    return r.result.value;
  };
  const until = async (expression, ms = 8000) => {
    for (const end = Date.now() + ms; Date.now() < end; await sleep(100)) {
      if (await js(expression)) return true;
    }
    return false;
  };
  await send('Runtime.enable');
  await send('Log.enable');
  await send('Page.enable');
  // A real key press, so the browser does what it does for the user (Escape closes a dialog).
  const key = async (name, code, virtual, modifiers = 0) => {
    const base = { key: name, code, windowsVirtualKeyCode: virtual, modifiers };
    await send('Input.dispatchKeyEvent', { type: 'keyDown', ...base, text: name.length === 1 && !modifiers ? name : name === 'Enter' ? '\r' : undefined });
    await send('Input.dispatchKeyEvent', { type: 'keyUp', ...base });
  };
  return {
    send, js, until, sleep, errors, key,
    press: {
      escape: () => key('Escape', 'Escape', 27),
      enter: () => key('Enter', 'Enter', 13),
      tab: (shift) => key('Tab', 'Tab', 9, shift ? 8 : 0),
      right: () => key('ArrowRight', 'ArrowRight', 39),
      alt: (letter) => key(letter, `Key${letter.toUpperCase()}`, letter.toUpperCase().charCodeAt(0), 1),
    },
    choose: (selector, value) => js(`(() => { const n = document.querySelector(${literal(selector)}); n.value = ${literal(value)}; n.dispatchEvent(new Event('change', { bubbles: true })); })()`),
    text: (selector) => js(`document.querySelector(${literal(selector)})?.textContent`),
    click: (selector) => js(`document.querySelector(${literal(selector)}).click()`),
    shot: async (name) => {
      const { data: png } = await send('Page.captureScreenshot');
      fs.writeFileSync(path.join(shots, `${name}.png`), Buffer.from(png, 'base64'));
    },
    width: (width) => (width
      ? send('Emulation.setDeviceMetricsOverride', { width, height: 720, deviceScaleFactor: 1, mobile: false })
      : send('Emulation.clearDeviceMetricsOverride')),
    close: () => ws.close(),
  };
}

try {
  fs.mkdirSync(shots, { recursive: true });
  const coreExe = path.join(tmp, 'uidev.exe');
  const uiExe = path.join(tmp, 'ui-debug.exe');
  build(root, coreExe, './tools/uidev');
  build(path.join(root, 'ui'), uiExe, '-tags', 'uidebug', '.');
  const [corePort, debugPort] = [await freePort(), await freePort()];
  const core = start(coreExe, ['-dir', data, '-addr', `127.0.0.1:${corePort}`]);
  for (let i = 0; i < 100; i++) {
    try {
      if ((await fetch(`http://127.0.0.1:${corePort}/api/healthz`)).ok) break;
    } catch { /* not listening yet */ }
    await sleep(100);
  }
  const ui = start(uiExe, ['-dir', data], { OZEVPN_UI_DEBUG_PORT: String(debugPort) });
  const p = await page(debugPort);
  const paths = { core: `http://127.0.0.1:${corePort}`, data, tmp };
  for (const part of [wizard, scenario, advanced, flows, worst]) await part(p, check, paths);
  check('konsolda hata yok', p.errors.length === 0, p.errors.join(' | '));
  p.close();
  core.kill();
  const left = await Promise.race([ui.done.then(() => true), sleep(60000).then(() => false)]);
  check('çekirdek kapanınca arayüz çıktı', left);
} catch (error) {
  failed++;
  console.error(`FAIL ${error.stack ?? error}`);
} finally {
  for (const child of started) {
    if (child.exitCode === null && child.signalCode === null) child.kill();
    await child.done;
  }
  // WebView2 keeps its profile open for a moment after the window is gone.
  try {
    fs.rmSync(tmp, { recursive: true, force: true, maxRetries: 10, retryDelay: 500 });
  } catch (error) {
    console.warn(`geçici klasör silinemedi: ${tmp} (${error.code})`);
  }
}
console.log(failed ? `${failed} kontrol başarısız` : 'tüm kontroller geçti');
process.exit(failed ? 1 : 0);
