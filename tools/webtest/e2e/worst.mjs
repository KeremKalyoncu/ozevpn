// The longest realistic values on every screen, at both widths and in both languages: nothing may
// push the window sideways or past a card.
import literal from './literal.mjs';

export default async function worst(p, check, { core }) {
  const knobs = (value) => fetch(`${core}/fake`, { method: 'POST', body: JSON.stringify(value) });
  const post = (change) => p.js(`(async () => {
    const c = await (await fetch('/api/config')).json();
    (${change})(c);
    await fetch('/api/config', { method: 'POST', body: JSON.stringify(c) });
  })()`);
  const fits = () => p.js(`(() => {
    if (document.documentElement.scrollWidth > innerWidth) return false;
    return [...document.querySelectorAll('.card, .map, .lane, .field, .stats div, .help, dialog[open], .toast')].every((box) => box.scrollWidth <= box.clientWidth + 1);
  })()`);
  const reload = async () => {
    await p.send('Page.reload');
    await p.sleep(500);
    await p.until(`!!document.querySelector('.track .chip') || !document.querySelector('[data-view=simple]').checkVisibility()`);
    await p.sleep(700);
  };
  const label = 'a'.repeat(63);
  const lastError = 'sing-box: FATAL[0000] start service: initialize inbound/tun[tun-in]: configure tun interface: Cannot create a file when that file already exists. (C:\\\\ProgramData\\\\OzeVPN\\\\runtime\\\\0123456789ab\\\\bin\\\\sing-box.exe)';

  const before = await p.js(`fetch('/api/config').then((r) => r.json())`);
  await knobs({ worst: true });
  await post(`(c) => {
    c.custom_bypass = ['${label}.${label}.example.com', ...Array.from({ length: 199 }, (_, i) => 'site' + i + '.example.org')];
    c.custom_tunnel = ['xn--nxasmq6b.xn--o3cw4h.${label}.net'];
    c.custom_bypass_apps = ['Microsoft.SharePoint.Workspace.OfflineSynchronisationService.Helper.x64.exe'];
  }`);
  await p.js(`fetch('/api/connect', { method: 'POST' })`);
  check('en kötü veri: bağlı durumda sınanır', await p.until(`!!document.querySelector('.lynx.on')`));

  for (const [width, name] of [[0, 'wide'], [420, 'narrow']]) {
    await p.width(width);
    await reload();
    await p.click('[data-show=simple]');
    await p.sleep(400);
    check(`en kötü veri ${name}: sade`, await fits());
    await p.click('#gear');
    await p.sleep(400);
    check(`en kötü veri ${name}: ayarlar`, await fits());
    await p.shot(`worst-settings-${name}`);
    await p.js(`document.querySelectorAll('dialog').forEach((d) => d.close())`);
    await p.click('[data-show=advanced]');
    for (const tab of ['connection', 'apps', 'sites', 'network', 'engine', 'log']) {
      await p.click(`#tab-${tab}`);
      await p.sleep(600);
      check(`en kötü veri ${name}: ${tab}`, await fits());
      if (name === 'narrow' && (tab === 'connection' || tab === 'sites')) await p.shot(`worst-${tab}`);
    }
  }
  await knobs({ worst: true, last_error: lastError });
  await p.sleep(2500);
  await p.click('[data-show=simple]');
  check('en kötü veri: hata metni sığar', await fits());
  await p.click('#why');
  await p.sleep(1500);
  check('en kötü veri: tanı penceresi sığar', await fits());
  await p.shot('worst-why');
  await p.js(`document.querySelectorAll('dialog').forEach((d) => d.close())`);

  await knobs({});
  await p.width(0);
  await p.js(`fetch('/api/disconnect', { method: 'POST' })`);
  await post(`(c) => Object.assign(c, { custom_bypass: ${literal(before.custom_bypass ?? [])}, custom_tunnel: ${literal(before.custom_tunnel ?? [])}, custom_bypass_apps: ${literal(before.custom_bypass_apps ?? [])} })`);
  await reload();
}
