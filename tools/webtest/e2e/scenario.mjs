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

  await p.click('#power');
  await p.sleep(1500);
  check('bağlanırken sorgular sürer', await state() === 'Bağlanıyor…' && await p.text('#power') === 'Vazgeç', await state());
  check('bağlandı', await p.until(`document.querySelector('#state').textContent === 'Bağlı'`), await state());
  await p.shot('simple-on');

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

  check('yasak uç 403', await p.js(`fetch('/api/shutdown', { method: 'POST' }).then((r) => r.status)`) === 403);
  // That request is expected to fail; keep it out of the error log.
  await p.sleep(200);
  p.errors.splice(0, p.errors.length, ...p.errors.filter((e) => !String(e).includes('403')));

  await p.click('#lang');
  check('İngilizce', await p.until(`document.querySelector('#state').textContent === 'Connected'`), await state());
  check('dil çekirdeğe yazıldı', await saved('language', 'en'), await config('language'));
  check('yatay taşma yok', await p.js('document.documentElement.scrollWidth <= innerWidth'));
  await p.shot('simple-en');
  await p.width(420);
  await p.sleep(400);
  check('dar pencerede taşma yok', await p.js('document.documentElement.scrollWidth <= innerWidth'));
  await p.shot('simple-narrow');
  await p.width(0);
}
