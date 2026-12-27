// What a user does with the interface, checked in the real window. p comes from ui-e2e.mjs.
export default async function scenario(p, check) {
  const lane = (app) => p.js(`document.querySelector('.track [data-id=${app}]')?.closest('.lane').dataset.r`);
  const laneIs = (app, want) => p.until(`document.querySelector('.track [data-id=${app}]')?.closest('.lane').dataset.r === '${want}'`);
  const config = (field) => p.js(`fetch('/api/config').then((r) => r.json()).then((c) => c.${field})`);
  const saved = (field, want) => p.until(`fetch('/api/config').then((r) => r.json()).then((c) => c.${field} === '${want}')`);
  const state = () => p.text('#state');

  check('sayfa vekilden yüklendi', await p.until(`location.pathname === '/app/main.html' && !!document.querySelector('.track .chip')`));
  check('başlangıç: bağlı değil', await p.until(`document.querySelector('#state').textContent === 'Bağlı değil'`), await state());
  check('varsayılan uygulamalar', await p.js(`[...document.querySelectorAll('.track .chip')].map((n) => n.dataset.id).join()`) === 'discord,roblox,browsers');
  await p.shot('simple-off');
  check('boş yollar tek satırda', await p.js(`document.querySelectorAll('.vacantLine span').length === 4 && !document.querySelector('.lane[data-r=tunnel]').checkVisibility()`));
  await p.js(`document.querySelector('.track [data-id=roblox]').dispatchEvent(new DragEvent('dragstart', { dataTransfer: new DataTransfer(), bubbles: true }))`);
  check('sürüklerken boş yollar açılır', await p.until(`document.querySelector('.lane[data-r=tunnel]').checkVisibility()`));
  await p.shot('simple-dragging');
  await p.js(`document.querySelector('.track [data-id=roblox]').dispatchEvent(new DragEvent('dragend', { bubbles: true }))`);
  check('bırakınca kapanır', await p.until(`!document.querySelector('.lane[data-r=tunnel]').checkVisibility()`));

  await p.click('#power');
  await p.sleep(1500);
  const action = () => p.js(`document.querySelector('#power').getAttribute('aria-label')`);
  check('bağlanırken sorgular sürer', await state() === 'Bağlanıyor…' && await action() === 'Vazgeç', await state());
  check('bağlandı', await p.until(`document.querySelector('#state').textContent === 'Korunuyorsun'`), await state());
  check('vaşak bağlıyken kes der', await action() === 'Bağlantıyı kes', await action());
  await p.sleep(1000);
  await p.shot('simple-on');
  check('900x720 pencerede kaydırma yok', await p.js('document.documentElement.scrollHeight <= innerHeight'),
    await p.js('`${document.documentElement.scrollHeight} > ${innerHeight}`'));

  await p.click('#apply');
  check('öneri uygulandı', await laneIs('discord', 'dpi'), await lane('discord'));
  check('çekirdek kaydetti', await saved('service_routes?.discord', 'dpi'), await config('service_routes?.discord'));

  await p.click('.track [data-id=roblox]');
  await p.sleep(200);
  const choices = await p.js(`[...document.querySelectorAll('#menu [role=menuitemradio]')].map((n) => n.textContent).join()`);
  check('menü yalnız desteklenen yollar', choices === 'Otomatik,Direkt,DPI kırıcı,Hızlı tünel', choices);
  await p.shot('simple-menu');
  await p.js(`[...document.querySelectorAll('#menu button')].find((b) => b.textContent === 'Direkt').click()`);
  check('menüden yol', await laneIs('roblox', 'direct'), await lane('roblox'));

  await p.js(`(() => {
    const data = new DataTransfer();
    const chip = document.querySelector('.track [data-id=roblox]');
    chip.dispatchEvent(new DragEvent('dragstart', { dataTransfer: data, bubbles: true }));
    const target = document.querySelector('.lane[data-r=tunnel]');
    for (const type of ['dragover', 'drop']) target.dispatchEvent(new DragEvent(type, { dataTransfer: data, bubbles: true, cancelable: true }));
  })()`);
  check('sürükle bırak (olay)', await laneIs('roblox', 'tunnel'), await lane('roblox'));

  check('yasak uç 403', await p.js(`fetch('/api/relaunch-admin', { method: 'POST' }).then((r) => r.status)`) === 403);
  // That request is expected to fail; keep it out of the error log.
  await p.sleep(200);
  p.errors.splice(0, p.errors.length, ...p.errors.filter((e) => !String(e).includes('403')));

  // Shell: settings, keyboard, theme, language, views.
  await p.js(`document.querySelector('#gear').focus()`);
  await p.press.enter();
  check('ayarlar klavyeyle açılır', await p.until(`!!document.querySelector('dialog.sheet[open]')`));
  check('klavyeyle açılan pencere canlanmaz', await p.js(`getComputedStyle(document.querySelector('dialog.sheet')).transitionDuration === '0s'`));
  await p.shot('settings');
  await p.press.escape();
  check('Escape kapatır, odak dişliye döner', await p.until(`!document.querySelector('dialog') && document.activeElement.id === 'gear'`));

  await p.click('#gear');
  const pick = (value) => p.click(`dialog.sheet .segmented [data-value=${value}]`);
  await pick('light');
  check('açık tema', await p.js(`document.documentElement.dataset.theme === 'light' && getComputedStyle(document.body).backgroundColor === 'rgb(238, 242, 247)'`));
  await p.sleep(400);
  await p.shot('settings-light');
  await pick('dark');
  check('koyu tema', await p.js(`getComputedStyle(document.body).backgroundColor === 'rgb(7, 10, 17)'`));
  await pick('system');
  await p.press.escape();
  await p.js(`document.documentElement.dataset.theme = 'light'`);
  await p.sleep(300);
  await p.shot('simple-light');
  await p.click('[data-show=advanced]');
  await p.sleep(400);
  await p.shot('advanced-light');
  await p.click('[data-show=simple]');
  await p.js(`delete document.documentElement.dataset.theme`);
  await p.click('#gear');
  await pick('en');
  check('İngilizce', await p.until(`document.querySelector('#state').textContent === 'You’re protected' && document.querySelector('dialog h2').textContent === 'Settings'`), await state());
  check('dil çekirdeğe yazıldı', await saved('language', 'en'), await config('language'));
  await p.press.escape();

  await p.press.alt('c');
  check('Alt+C bağlantıyı keser', await p.until(`document.querySelector('#state').textContent === 'Disconnected'`), await state());
  await p.press.alt('c');
  check('Alt+C bağlar', await p.until(`document.querySelector('#state').textContent === 'You’re protected'`), await state());
  await p.js(`document.querySelector('#power').focus()`);
  await p.press.enter();
  check('vaşak klavyeyle keser', await p.until(`document.querySelector('#state').textContent === 'Disconnected'`), await state());
  await p.click('#power');
  check('vaşağa tıklayınca bağlanır', await p.until(`document.querySelector('.lynx.on') !== null`), await state());

  await p.js(`document.querySelector('[data-show=advanced]').focus()`);
  await p.press.enter();
  check('gelişmiş görünüm', await p.until(`!document.querySelector('#advanced').hidden && document.querySelector('[data-view=simple]').hidden`));
  await p.js(`document.querySelector('[data-show=simple]').focus()`);
  await p.press.enter();
  check('sade görünüme dönüş', await p.until(`document.querySelector('#advanced').hidden && !document.querySelector('[data-view=simple]').hidden`));

  check('yatay taşma yok', await p.js('document.documentElement.scrollWidth <= innerWidth'));
  await p.shot('simple-en');
  await p.width(420);
  await p.sleep(400);
  check('dar pencerede taşma yok', await p.js('document.documentElement.scrollWidth <= innerWidth'));
  await p.shot('simple-narrow');
  await p.width(0);
}
