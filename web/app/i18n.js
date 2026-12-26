export const TEXT = {
  tr: {
    loading: 'Yükleniyor…', unreachable: 'OzeVPN’e ulaşılamıyor.', on: 'Bağlı', off: 'Bağlı değil', wait: 'Bağlanıyor…', err: 'Bağlanılamadı',
    onDetail: 'Her şey yolunda, korunuyorsun.', offDetail: 'Koruma kapalı. İnternetin her zamanki gibi.', waitDetail: 'Tünel kuruluyor.', errDetail: 'İnternetini kontrol edip tekrar dene.',
    connect: 'Bağlan', disconnect: 'Bağlantıyı kes', cancel: 'Vazgeç', retry: 'Tekrar dene', via: '{country} üzerinden', time: '{h} sa {m} dk',
    mapTitle: 'Trafiğin nereden çıkıyor', edit: 'Uygulama ekle ya da çıkar', done: 'Bitti',
    hint: 'Yolu değiştirmek için uygulamayı başka şeride sürükle ya da üstüne tıkla.', hintOff: 'Yollar bağlanınca geçerli olur.',
    hintEdit: 'Eklemek için tıkla ya da şeride sürükle. Çıkarmak için buraya sürükle.',
    auto: 'Otomatik', autoSub: 'bağlantı moduna göre', direct: 'Direkt', directSub: 'tünelsiz, tam hız', dpi: 'DPI kırıcı', dpiSub: 'engel aşılır',
    tunnel: 'Hızlı tünel', tunnelSub: 'oyun ve ses', europe: 'Avrupa', europeSub: 'yalnız web', turkishIP: 'Türk IP', abroad: 'Yurt dışı',
    dragHere: 'Buraya sürükle', blocked: 'Engelli', running: 'açık', chip: '{app}, yolu: {route}', remove: 'Panelden çıkar', add: '{app} ekle', none: 'Panelde uygulama yok.',
    suggest: '{app} için önerilen yol: {route}', suggestNote: 'Sen onaylamadan bir şey değişmez.', apply: 'Uygula', notNow: 'Şimdilik kalsın',
    saveFailed: 'Ayar kaydedilemedi: {why}', actionFailed: 'İşlem tamamlanamadı: {why}', langButton: 'English',
  },
  en: {
    loading: 'Loading…', unreachable: 'Cannot reach OzeVPN.', on: 'Connected', off: 'Disconnected', wait: 'Connecting…', err: 'Could not connect',
    onDetail: 'All good, you’re protected.', offDetail: 'Protection is off. Your internet runs as usual.', waitDetail: 'Building the tunnel.', errDetail: 'Check your internet and try again.',
    connect: 'Connect', disconnect: 'Disconnect', cancel: 'Cancel', retry: 'Try again', via: 'Via {country}', time: '{h} h {m} min',
    mapTitle: 'Where your traffic goes', edit: 'Add or remove apps', done: 'Done',
    hint: 'Drag an app to another lane, or click it, to change its route.', hintOff: 'Routes apply once you connect.',
    hintEdit: 'Click or drag onto a lane to add. Drag here to remove.',
    auto: 'Automatic', autoSub: 'follows the connection mode', direct: 'Direct', directSub: 'no tunnel, full speed', dpi: 'DPI bypass', dpiSub: 'gets past blocks',
    tunnel: 'Fast tunnel', tunnelSub: 'games and voice', europe: 'Europe', europeSub: 'web only', turkishIP: 'Turkish IP', abroad: 'Abroad',
    dragHere: 'Drag here', blocked: 'Blocked', running: 'open', chip: '{app}, route: {route}', remove: 'Remove from panel', add: 'Add {app}', none: 'No apps on the panel.',
    suggest: 'Suggested route for {app}: {route}', suggestNote: 'Nothing changes unless you agree.', apply: 'Apply', notNow: 'Not now',
    saveFailed: 'Could not save the setting: {why}', actionFailed: 'That did not work: {why}', langButton: 'Türkçe',
  },
};

export function t(lang, key, vars = {}) {
  const text = (TEXT[lang] || TEXT.tr)[key] ?? key;
  return text.replace(/\{(\w+)\}/g, (all, name) => vars[name] ?? all);
}
