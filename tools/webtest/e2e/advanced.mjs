// Every row of the parity table (docs/UI-DELIVERY.md section 4) on the advanced view: use the
// control, then read what the core stored.
import fs from 'node:fs';
import path from 'node:path';
import literal from './literal.mjs';

export default async function advanced(p, check, { core, tmp }) {
  const config = () => p.js(`fetch('/api/config').then((r) => r.json())`);
  const stored = (test) => p.until(`fetch('/api/config').then((r) => r.json()).then((c) => ${test})`);
  const fake = async () => (await fetch(`${core}/fake`)).json();
  const called = async (name) => {
    for (let i = 0; i < 50; i++, await p.sleep(100)) {
      if ((await fake()).calls[name]) return true;
    }
    return false;
  };
  // The control that belongs to the label with this translation key.
  const id = async (tab, key) => `#${await p.js(`document.querySelector('#panel-${tab} label[data-i18n=${key}]').htmlFor`)}`;
  const toggle = async (tab, key, test, name) => {
    const selector = await id(tab, key);
    await p.click(selector);
    check(name, await stored(test));
  };
  const button = (scope, key) => `${scope} button[data-i18n=${key}]`;
  const open = async (tab) => {
    await p.click(`#tab-${tab}`);
    await p.sleep(400);
    await p.shot(`advanced-${tab}`);
    check(`${tab}: yatay taşma yok`, await p.js('document.documentElement.scrollWidth <= innerWidth'));
  };

  await p.click('[data-show=advanced]');
  await p.js(`document.querySelector('#tab-connection').focus()`);
  await p.press.right();
  check('sekmeler ok tuşuyla gezilir', await p.until(`document.activeElement.id === 'tab-apps' && !document.querySelector('#panel-apps').hidden`));
  await p.key('ArrowDown', 'ArrowDown', 40);
  check('menü aşağı okla da gezilir', await p.until(`document.activeElement.id === 'tab-sites'`));

  await open('connection');
  await p.click('#panel-connection input[value=smart]');
  check('mod yazılır', await stored(`c.mode === 'smart'`));
  const exit = await id('connection', 'exitLabel');
  check('çıkış ülkeleri listelenir', await p.until(`document.querySelectorAll('${exit} option').length === 4`));
  await p.choose(exit, 'de');
  check('ülke için onay sorulur', await p.until(`!!document.querySelector('dialog.confirm[open]')`));
  await p.press.escape();
  check('onay reddedilince yazılmaz', await p.until(`!document.querySelector('dialog') && document.querySelector('${exit}').value === ''`) && !(await config()).tor_exit_country);
  await p.choose(exit, 'de');
  await p.click('dialog.confirm .primary');
  check('çıkış ülkesi yazılır', await stored(`c.tor_exit_country === 'de'`));
  await p.choose(exit, '');
  check('çıkış ülkesi geri alınır', await stored(`!c.tor_exit_country`));
  await toggle('connection', 'adBlockTitle', `c.ad_block_speed === ${!(await config()).ad_block_speed}`, 'reklam engeli yazılır');
  await toggle('connection', 'killSwitchTitle', `c.kill_switch === ${!(await config()).kill_switch}`, 'Kill Switch yazılır');
  await toggle('connection', 'appNotifyTitle', `c.disable_app_notify === ${!(await config()).disable_app_notify}`, 'uygulama bildirimi yazılır');
  await p.click(button('#panel-connection', 'newIp'));
  check('yeni IP istenir', await called('POST /api/new-identity'));
  await p.click(button('#panel-connection', 'ipHide'));
  check('IP gizlenir', await p.until(`document.querySelector('#panel-connection').textContent.includes('•••.•••') && !document.querySelector('#panel-connection').textContent.includes('203.0.113')`));
  await p.click(button('#panel-connection', 'ipShow'));

  await open('apps');
  await p.choose('#route-discord', 'tunnel');
  check('uygulama yolu yazılır', await stored(`c.service_routes?.discord === 'tunnel'`),
    JSON.stringify([(await config()).service_routes, await p.js(`document.querySelector('#route-discord').value`)]));

  const rowsShown = () => p.js(`[...document.querySelectorAll('#panel-apps .field')].filter((n) => n.checkVisibility()).map((n) => n.querySelector('select').id).join()`);
  const search = async (text) => p.js(`(() => { const n = document.querySelector('#appSearch'); n.value = ${literal(text)}; n.dispatchEvent(new Event('input')); })()`);
  await search('İNST');
  check('uygulama araması', await rowsShown() === 'route-instagram', await rowsShown());
  await search('zzz');
  check('arama boş sonucu söyler', await rowsShown() === '' && await p.js(`document.querySelector('#panel-apps [role=status]').textContent !== ''`));
  await search('');

  await open('sites');
  check('hazır gruplar İngilizce', await p.js(`!/[ğışİ]/.test([...document.querySelectorAll('#panel-sites .field label')].map((n) => n.textContent).join())`));
  const preset = (await config()).bypass_presets[0];
  await p.click('#panel-sites input[role=switch]');
  check('hazır grup yazılır', await stored(`c.bypass_presets[0].enabled === ${!preset.enabled}`));
  const add = async (field, value) => {
    await p.js(`document.querySelector('#add-${field}').value = ${literal(value)}`);
    await p.js(`document.querySelector('#add-${field}').focus()`);
    await p.press.enter();
  };
  await add('custom_bypass', 'https://www.Example.com/yol');
  check('direkt site eklenir', await stored(`c.custom_bypass?.includes('example.com')`));
  await add('custom_bypass', 'boşluk var');
  check('geçersiz site açıklanır', await p.until(`document.querySelector('#err-custom_bypass').textContent !== ''`));
  await add('custom_tunnel', 'blocked.example.org');
  check('tünel sitesi eklenir', await stored(`c.custom_tunnel?.includes('blocked.example.org')`));
  await p.js(`document.querySelector('#add-custom_tunnel').closest('.namelist').querySelector('.names button').click()`);
  check('site silinir', await stored(`!c.custom_tunnel?.includes('blocked.example.org')`));
  await p.js(`[...document.querySelectorAll('#panel-sites .quick button')].find((b) => b.textContent === 'steam.exe').click()`);
  check('tünel dışı uygulama eklenir', await stored(`c.custom_bypass_apps?.includes('steam.exe')`));

  await p.click('#gear');
  const sheetSwitch = (key) => `document.querySelector('dialog.sheet #' + document.querySelector('dialog.sheet label[data-i18n=${key}]').htmlFor)`;
  await p.js(`${sheetSwitch('soundTitle')}.click()`);
  check('bildirim sesi kapatılır', await stored(`c.notify_sound === false`));
  await p.js(`${sheetSwitch('muteFullTitle')}.click()`);
  check('tam ekran susturması kapatılır', await stored(`c.notify_mute_fullscreen === false && c.notify_sound === false`));
  await p.shot('settings-notify');
  await p.press.escape();

  await open('network');
  await toggle('network', 'autostartTitle', `c.setup_completed === true`, 'açılışta başlatma kurulumu çağırır');
  // setup_completed is already true after the wizard part, so the installer call is what is awaited.
  for (let i = 0; i < 50 && (await fake()).resident !== true; i++) await p.sleep(100);
  check('sahte kurucu yerleşik oldu', (await fake()).resident === true);
  await toggle('network', 'shareTitle', `c.share_lan_proxy === true && c.block_lan === false`, 'ağ paylaşımı yazılır');
  await toggle('network', 'isolateTitle', `c.block_lan === true`, 'LAN yalıtımı yazılır');
  await toggle('network', 'bridgeTitle', `c.tor_bridge === true`, 'Tor köprüsü yazılır');
  await toggle('network', 'probeTitle', `c.disable_startup_net_probe === true`, 'açılış sorgusu yazılır');
  await toggle('network', 'updateCheckTitle', `c.disable_update_check === true`, 'güncelleme denetimi yazılır');

  await open('engine');
  await p.choose(await id('engine', 'protocolLabel'), 'WireGuard');
  check('protokol yazılır', await stored(`c.protocol === 'WireGuard'`));
  await p.choose(await id('engine', 'mtuLabel'), '1360');
  check('MTU yazılır', await stored(`c.wg_mtu === 1360`));
  await p.choose(await id('engine', 'dnsLabel'), 'full');
  check('DNS filtresi yazılır', await stored(`c.dns_families === 'full'`));
  await p.choose(await id('engine', 'engineLabel'), 'custom');
  check('motor yazılır', await stored(`c.engine_profile === 'custom'`));
  await p.js(`document.querySelector('#customServer').value = 'vless://00000000-0000-4000-8000-000000000000@example.com:443?security=tls'`);
  await p.click(button('#panel-engine', 'saveBtn'));
  check('özel sunucu kaydedilir ve geri gösterilmez', await stored(`c.custom_server_set === true && !c.custom_server`)
    && await p.until(`document.querySelector('#customServer').value === ''`));
  await p.until(`!document.querySelector('#panel-engine button[data-i18n=clearBtn]').disabled`);
  await p.click(button('#panel-engine', 'clearBtn'));
  check('özel sunucu silinir', await stored(`!c.custom_server_set`));
  await p.choose(await id('engine', 'engineLabel'), 'hybrid_eu');
  await stored(`c.engine_profile === 'hybrid_eu'`);

  const downloads = path.join(tmp, 'downloads');
  await p.send('Page.setDownloadBehavior', { behavior: 'allow', downloadPath: downloads });
  await p.click(button('#panel-engine', 'openwrtDownload'));
  const file = path.join(downloads, 'sing-box-openwrt.json');
  let saved = false;
  for (let i = 0; i < 50 && !saved; i++, await p.sleep(100)) saved = fs.existsSync(file) && fs.statSync(file).size > 100;
  check('OpenWrt ayarı iner', saved);
  await p.click(button('#panel-engine', 'pacShow'));
  check('PAC gösterilir', await p.until(`document.querySelector('dialog pre')?.textContent.includes('FindProxyForURL')`));
  await p.press.escape();

  await open('log');
  check('ağ bilgisi', await p.until(`document.querySelector('#panel-log .facts').textContent.includes('Ev modemi')`));
  await p.js(`navigator.clipboard.writeText = async (t) => { window.copied = t; }`);
  await p.click(button('#panel-log', 'copyDiag'));
  check('tanılama kopyalanır, adres içermez', await p.until(`window.copied?.includes('OzeVPN Diagnostic') && !/\\d+\\.\\d+\\.\\d+\\.\\d+/.test(window.copied)`));
  await p.click(button('#panel-log', 'checkUpdate'));
  check('güncelleme denetlenir', await called('GET /api/update/check'));
  await p.click(button('#panel-log', 'emergencyReset'));
  await p.until(`!!document.querySelector('dialog.confirm[open]')`);
  await p.shot('advanced-confirm');
  await p.click('dialog.confirm .danger');
  check('acil sıfırlama', await called('POST /api/emergency-reset')
    && await p.until(`document.querySelector('#state').textContent !== 'You’re protected' && document.querySelector('#state').textContent !== 'Korunuyorsun'`));

  // Real key presses: Chromium closes dialogs opened without a user action together on Escape.
  const activate = async (selector) => {
    await p.js(`document.querySelector('${selector}').focus()`);
    await p.press.enter();
    await p.sleep(100);
  };
  await activate('#gear');
  await activate(button('dialog.sheet', 'quitApp'));
  await p.until(`!!document.querySelector('dialog.confirm[open]')`);
  await p.press.escape();
  check('kapatma onaysız yapılmaz', await p.until(`!document.querySelector('dialog.confirm') && !!document.querySelector('dialog.sheet[open]')`)
    && !(await fake()).calls['POST /api/shutdown']);
  await activate(button('dialog.sheet', 'quitApp'));
  await p.click('dialog.confirm .danger');
  check('uygulamayı kapat', await called('POST /api/shutdown'));

  check('en çok iki bildirim', await p.js(`document.querySelectorAll('.toast').length <= 2`));
  await p.width(420);
  for (const tab of ['connection', 'apps', 'sites', 'network', 'engine', 'log']) {
    await p.click(`#tab-${tab}`);
    await p.sleep(300);
    check(`${tab}: dar pencerede taşma yok`, await p.js('document.documentElement.scrollWidth <= innerWidth'));
    await p.shot(`narrow-${tab}`);
  }
  await p.width(0);
  await p.click('[data-show=simple]');
}
