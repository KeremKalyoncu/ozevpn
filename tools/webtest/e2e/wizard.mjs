// First run: the wizard opens with a clean settings folder, every step can be skipped, and once
// finished or skipped it does not come back.
export default async function wizard(p, check, { core }) {
  const config = () => p.js(`fetch('/api/config').then((r) => r.json())`);
  const stored = (test) => p.until(`fetch('/api/config').then((r) => r.json()).then((c) => ${test})`);
  const calls = async () => (await (await fetch(`${core}/fake`)).json()).calls;
  const open = () => p.until(`!!document.querySelector('dialog.wizard[open]')`);
  const step = (n) => p.until(`document.querySelector('dialog.wizard p.muted').textContent.startsWith('${n}/6')`);
  const press = (key) => p.click(`dialog.wizard button[data-i18n=${key}]`);
  const reload = async () => {
    await p.send('Page.reload');
    await p.sleep(500);
    await p.until(`!!document.querySelector('.track .chip')`);
    await p.sleep(700);
  };

  check('sihirbaz ilk açılışta gelir', await open() && await step(1));
  const before = await config();
  await p.sleep(300);
  await p.shot('wizard-1');
  for (let n = 2; n <= 6; n++) {
    await press('skipStep');
    check(`sihirbaz: ${n - 1}. adım atlanır`, await step(n));
  }
  await press('skipStep');
  check('atlanan kurulum yalnız tamamlandı yazar', await stored('c.setup_completed === true') && !(await calls())['POST /api/install/setup']);
  const after = await config();
  check('atlamak mod ve yolu değiştirmez', after.mode === before.mode && JSON.stringify(after.service_routes ?? {}) === JSON.stringify(before.service_routes ?? {}));
  await reload();
  check('tamamlanınca bir daha gelmez', await p.js(`!document.querySelector('dialog.wizard')`));

  // Opened again from settings, walked to the end.
  await p.click('#gear');
  await p.click('dialog.sheet button[data-i18n=wizardOpen]');
  await open();
  await press('next');
  await step(2);
  check('izinler gerekçesiyle', await p.js(`document.querySelectorAll('dialog.wizard .reasons dd').length === 4`));
  await p.shot('wizard-2');
  await press('next');
  await step(3);
  check('kurulu uygulamalar bulunur', await p.until(`document.querySelectorAll('dialog.wizard .found li').length === 3`));
  await press('next');
  await step(4);
  check('panel bulunanlarla seçili', await p.js(`document.querySelectorAll('dialog.wizard .picks input:checked').length === 3`));
  await p.shot('wizard-4');
  await p.width(420);
  await p.sleep(400);
  check('sihirbaz dar pencerede taşmaz', await p.js(`document.querySelector('dialog.wizard').scrollWidth <= document.querySelector('dialog.wizard').clientWidth && document.documentElement.scrollWidth <= innerWidth`));
  await p.shot('wizard-narrow');
  await p.width(0);
  await press('next');
  await step(5);
  check('öneriler işaretsiz gelir', await p.js(`document.querySelectorAll('dialog.wizard .picks input').length > 0 && !document.querySelector('dialog.wizard .picks input:checked')`));
  await p.click('dialog.wizard .picks input');
  await p.shot('wizard-5');
  await press('next');
  await step(6);
  await p.shot('wizard-6');
  await p.click('dialog.wizard button.primary');
  check('bitir: kurulum çağrılır', await p.until(`!document.querySelector('dialog.wizard')`) && !!(await calls())['POST /api/install/setup']);
  check('bitir: seçilen öneri yazılır', await stored(`c.service_routes?.discord === 'dpi'`));
  check('bitir: seçilen panel', await p.js(`[...document.querySelectorAll('.track .chip')].map((n) => n.dataset.id).sort().join()`) === 'browsers,discord,steam');
  check('bitir: bağlanır', await p.until(`document.querySelector('#state').textContent === 'Korunuyorsun'`));

  // Back to a fresh state for the checks that follow.
  await p.click('#power');
  await p.until(`document.querySelector('#state').textContent === 'Bağlı değil'`);
  await p.js(`(async () => {
    const c = await (await fetch('/api/config')).json();
    c.service_routes = {};
    await fetch('/api/config', { method: 'POST', body: JSON.stringify(c) });
    localStorage.clear();
  })()`);
  await reload();
}
