// The flows: each with its working, empty, failed and successful state.
import literal from './literal.mjs';

export default async function flows(p, check, { core }) {
  const knobs = (value) => fetch(`${core}/fake`, { method: 'POST', body: JSON.stringify(value) });
  const stored = (test) => p.until(`fetch('/api/config').then((r) => r.json()).then((c) => ${test})`);
  const has = (selector) => p.until(`!!document.querySelector(${literal(selector)})`);
  const shows = (text) => p.until(`(document.querySelector('dialog[open]')?.textContent || '').includes(${literal(text)})`);
  const clickText = (scope, text) => p.js(`[...document.querySelectorAll('${scope} button')].find((b) => b.textContent === ${literal(text)}).click()`);
  const closeAll = () => p.js(`document.querySelectorAll('dialog').forEach((d) => d.close())`);
  const rescue = async (domain) => {
    await p.js(`document.querySelector('#rescueDomain').value = ${literal(domain)}; document.querySelector('#rescueDomain').focus()`);
    await p.press.enter();
  };

  await knobs({ delay_ms: 700 });
  await p.js(`document.activeElement.blur()`);
  await p.key('/', 'Slash', 191);
  check('/ site kurtarmayı açar', await has('dialog #rescueDomain'));
  await rescue('not a domain');
  check('kurtarma: geçersiz adres', await has('dialog .task .error'));
  await rescue('wattpad.com');
  check('kurtarma: yükleniyor', await has('dialog .working'));
  await p.shot('flow-rescue-working');
  check('kurtarma: sonuç', await p.until(`document.querySelectorAll('dialog .results li').length === 4`) && await shows('Suggested route: DPI bypass'));
  await p.sleep(300);
  await p.shot('flow-rescue');
  await clickText('dialog', 'Send through Europe');
  check('kurtarma: Avrupa’ya alınır', await stored(`c.custom_tunnel?.includes('wattpad.com')`));
  await knobs({ blocked: true });
  await rescue('example.net');
  check('kurtarma: hiçbir yol açmadı', await shows('did not open on any route'));
  await knobs({ fail: ['/api/rescue'] });
  await rescue('example.net');
  check('kurtarma: hata', await shows('The check could not run.'));
  await knobs({});
  await clickText('dialog .task', 'Try again');
  check('kurtarma: tekrar deneme', await shows('Suggested route'));
  await closeAll();

  await knobs({ delay_ms: 700 });
  await p.press.alt('t');
  check('Alt+T testi açar', await has('dialog .working'));
  check('test: sonuçlar', await shows('2 of 3 targets open.') && await shows('87.4 Mbps'));
  await p.sleep(300);
  await p.shot('flow-test');
  await knobs({ fail: ['/api/speedtest'] });
  await clickText('dialog', 'Measure again');
  check('test: hız hatası ayrı gösterilir', await shows('The check could not run.') && await shows('2 of 3 targets open.'));
  await knobs({});
  await closeAll();

  await p.click('.track [data-id=roblox]');
  await clickText('#menu', 'Measure the route');
  check('ölçümle öneri', await shows('Suggested route: DPI bypass'));
  await clickText('dialog', 'Apply');
  check('öneri onayla uygulanır', await stored(`c.service_routes?.roblox === 'dpi'`));

  await knobs({ last_error: 'sing-box: handshake timeout' });
  check('bağlanamadı durumu', await has('#why:not([hidden])'));
  check('teknik hata başlık olmaz', await p.js(`!document.querySelector('#hero').textContent.includes('handshake')`));
  await p.click('#why');
  check('tanı: sonuç', await shows('Your internet works') && await has('dialog details'));
  await p.sleep(300);
  await p.shot('flow-why');
  const mode = await p.js(`fetch('/api/config').then((r) => r.json()).then((c) => c.mode)`);
  await clickText('dialog', 'Try DPI bypass');
  await has('dialog.confirm');
  await clickText('dialog.confirm', 'Cancel');
  check('tanı: onaysız mod değişmez', await p.js(`fetch('/api/config').then((r) => r.json()).then((c) => c.mode)`) === mode);
  await knobs({});
  await clickText('dialog.flow', 'Try again');
  check('tanı: tekrar dene bağlanır', await p.until(`document.querySelector('#state').textContent === 'You’re protected'`));

  await knobs({ update: true, fail: ['/api/update/apply'] });
  await p.click('[data-show=advanced]');
  await p.click('#tab-log');
  await p.click('#panel-log button[data-i18n=checkUpdate]');
  check('güncelleme kartı', await has('#update:not([hidden])'));
  await p.click('#update button.primary');
  await has('dialog.confirm');
  await p.click('dialog.confirm .primary');
  check('güncelleme: hata ve elle kurulum', await p.until(`document.querySelector('#update code').textContent.includes('winget')`));
  await p.shot('flow-update-failed');
  await knobs({ update: true });
  await p.click('#update button.primary');
  await has('dialog.confirm');
  await p.click('dialog.confirm .primary');
  check('güncelleme: yeniden başlıyor', await p.until(`document.querySelector('#update').textContent.includes('restarting')`));
  await knobs({});
  await p.click('[data-show=simple]');
  // The failed requests above are expected.
  p.errors.splice(0, p.errors.length, ...p.errors.filter((e) => !/status of (400|500|502)/.test(String(e))));
}
