(function () {
  'use strict';

  var repository = 'https://github.com/KeremKalyoncu/ozevpn';
  var releasePage = repository + '/releases/latest';
  var copy = {
    tr: {
      title: 'OzeVPN — Daha açık internet, daha çok kontrol',
      description: 'Windows ve Android için açık kaynak VPN istemcisi. Hesap yok, reklam yok; ağ trafiğinin nasıl yönleneceğini sen seç.',
      skip: 'Ana içeriğe geç',
      brandAria: 'OzeVPN ana sayfa',
      navAria: 'Ana menü',
      navModes: 'Bağlantı modları',
      navPrivacy: 'Güven ve gizlilik',
      navFaq: 'SSS',
      navDownload: 'İndir',
      heroLineOne: 'Her uygulama',
      heroLineTwo: 'kendi yolundan.',
      heroDeck: 'Discord engeli aşsın, oyun tünelden gitsin, bankan doğrudan bağlansın. OzeVPN, Windows ve Android için açık kaynaklı bir VPN istemcisi: hesap yok, tercihlerin cihazında.',
      windowsCta: 'Windows için indir',
      windowsMeta: 'Windows 10 / 11 · 64-bit',
      androidCta: 'Android için indir',
      androidMeta: 'Android 10+ · Root gerekmez',
      sourceLink: 'Kaynak kodu incele',
      releaseLabel: 'En son sürüm',
      modesCopy: 'Trafiğinin ne kadarının tünele gireceğini sen seçersin. Her modun kapsamı farklıdır.',
      architectureLink: 'Mimarinin ayrıntıları',
      modeOneTitle: 'Tam koruma',
      modeOneCopy: 'Trafiği sistem düzeyinde tünele yönlendir. Windows’ta bankalar ve e-Devlet yine doğrudan bağlanır.',
      modeTwoTitle: 'Hibrit yönlendirme',
      modeTwoCopy: 'Seçili trafik tünelden geçerken, belirlediğin yerel servisler doğrudan bağlanır.',
      modeThreeTitle: 'Seçili siteler',
      modeThreeCopy: 'Yalnızca seçtiğin alan adları tünelden geçer, geri kalan trafik doğrudan çıkar.',
      modeFootnote: 'Koruma kapsamı işletim sistemine ve seçilen moda göre değişir.',
      desktopTitle: 'Windows 10 / 11',
      desktopCaption: 'Vaşağa tıkla, bağlan. Uygulamayı sürükleyip yolunu değiştir. Bütün ayarlar aynı pencerede; yönetici izni gerekir.',
      desktopAlt: 'OzeVPN Windows penceresi: vaşak bağlan düğmesi ve uygulamaların çıkış yolları',
      androidTitle: 'Android 10+',
      mobileCaption: 'Android’in yerleşik VPN izniyle çalışır; root gerekmez.',
      androidAlt: 'OzeVPN Android uygulamasında aktif bağlantı ve tünel modu',
      privacyCopy: 'OzeVPN’in kendi merkezi VPN sunucusu, kullanıcı hesabı veritabanı veya analitik SDK’sı yok. Uygulama açık kaynaklı; sürümler ve güvenlik yaklaşımı incelenebilir.',
      privacyLink: 'Gizlilik bildirimi',
      securityLink: 'Güvenlik politikası',
      verifyLink: 'Sürümleri doğrula',
      flowDevice: 'Cihazın',
      flowDeviceSub: 'Anahtar yerelde',
      flowTunnel: 'Şifreli tünel',
      flowExit: 'Çıkış sağlayıcısı',
      flowExitSub: 'WARP · Tor · Özel',
      flowDiagramAria: 'Trafik akışı: cihazından şifreli tünel üzerinden seçilen çıkış sağlayıcısına',
      trustNote: 'Tünel çıkışı seçilen sağlayıcıya bağlıdır. O sağlayıcının trafik ve gizlilik politikaları geçerlidir.',
      downloadCopy: 'Ücretsiz indir. Kaynak kodunu incele. Sana uygun bağlantı modunu seç.',
      allReleases: 'Tüm sürümler ve dosyalar',
      viewSource: 'GitHub’da kaynak kod',
      faqTitleText: 'Merak ettiklerin.',
      faqQ1: 'OzeVPN ücretsiz mi? Hesap açmam gerekiyor mu?',
      faqA1: 'Evet, ücretsiz ve GPL-3.0 lisansıyla açık kaynaklıdır. OzeVPN hesabı veya abonelik gerekmez.',
      faqQ2: 'Windows’ta her uygulamanın trafiği tünelden geçer mi?',
      faqA2: 'Seçilen moda bağlıdır. Tam Koruma ve Hibrit modunda sistemdeki uygulamalar tünelden geçer; bankalar ve e-Devlet her modda doğrudan bağlanır, bu yüzden gerçek IP adresini görür. Seçili Siteler ve Türk IP modunda trafiğin çoğu tünele girmez. OzeVPN Windows’ta yönetici izniyle çalışır.',
      faqQ3: 'OzeVPN tamamen anonim yapar mı?',
      faqA3: 'Hayır. Hiçbir VPN mutlak anonimlik garantisi veremez. Tünel çıkışında WARP, Tor veya seçtiğin özel sunucu gibi sağlayıcılar bulunur; bu sağlayıcıların politikaları geçerlidir.',
      faqQ4: 'Android’de root gerekli mi?',
      faqA4: 'Hayır. Android 10 ve üzeri sürümlerde Android’in yerleşik VPN izniyle çalışır.',
      faqQ5: 'Windows SmartScreen uyarısı neden görünüyor?',
      faqA5: 'Proje ücretli Microsoft Authenticode kod imzalama sertifikasına sahip olmadığından yeni sürümlerde uyarı görülebilir. İndirmeyi yalnızca resmi GitHub sürümlerinden yapın; dosyanın SHA-256 özetini README’deki “Güven ve doğrulama” bölümüyle karşılaştırın.',
      footerNote: 'Açık kaynak. Yerel kontrol. Seçim senin.',
      footerGitHub: 'GitHub',
      footerPrivacy: 'Gizlilik',
      footerSecurity: 'Güvenlik',
      footerRights: 'Açık kaynaklı topluluk projesi',
      backTop: 'Başa dön',
      languageAria: 'Switch language to English',
      modesTitle: 'Tek bir yol herkese uymaz.',
      modeOneShare: 'Trafiğin neredeyse tamamı tünelde',
      modeTwoShare: 'Trafiğin bir bölümü tünelde',
      modeThreeShare: 'Yalnız seçtiklerin tünelde',
      shareLegend: 'Şekiller tünele giren payı temsilî gösterir.',
      platformTitle: 'Bilgisayarında ve telefonunda.',
      desktopShot: 'screenshots/app-tr.png',
      privacyTitle: 'Söz değil, görülebilir kod.',
      downloadTitle: 'Hazırsan, vaşak burada.',
      routeDirect: 'Direkt',
      routeDpi: 'DPI kırıcı',
      routeTunnel: 'Hızlı tünel',
      routeEurope: 'Avrupa · Tor',
      exitLocal: 'Türk IP',
      exitAbroad: 'Yurt dışı',
      exitEurope: 'Avrupa',
      appBrowser: 'Tarayıcı',
      appBank: 'Banka',
      lynxAria: 'Örnek bağlantıyı başlat',
      mapOff: 'Vaşağa dokun, hatlar yansın.',
      mapOn: 'Örnek: bağlı. Her uygulama kendi hattından çıkıyor.',
      mapNote: 'Bu bir örnektir: sayfa gerçek bir bağlantı kurmaz. Bankalar ve e-Devlet uygulamada her modda doğrudan bağlanır.'
    },
    en: {
      title: 'OzeVPN — A more open internet, on your terms',
      description: 'Open-source VPN client for Windows and Android. No OzeVPN account or ads; choose how your traffic is routed.',
      skip: 'Skip to content',
      brandAria: 'OzeVPN home',
      navAria: 'Main navigation',
      navModes: 'Routing modes',
      navPrivacy: 'Trust & privacy',
      navFaq: 'FAQ',
      navDownload: 'Download',
      heroLineOne: 'Every app takes',
      heroLineTwo: 'its own route.',
      heroDeck: 'Discord gets past the block, games go through the tunnel, your bank connects directly. OzeVPN is an open-source VPN client for Windows and Android: no account, your preferences stay on your device.',
      windowsCta: 'Get it for Windows',
      windowsMeta: 'Windows 10 / 11 · 64-bit',
      androidCta: 'Get it for Android',
      androidMeta: 'Android 10+ · No root required',
      sourceLink: 'Explore the source',
      releaseLabel: 'Latest release',
      modesCopy: 'You choose how much of your traffic enters the tunnel. Each mode has a different scope.',
      architectureLink: 'Explore the architecture',
      modeOneTitle: 'Full tunnel',
      modeOneCopy: 'Route traffic at the system level. On Windows, Turkish banks and e-government still connect directly.',
      modeTwoTitle: 'Hybrid routing',
      modeTwoCopy: 'Send selected traffic through the tunnel while chosen local services connect directly.',
      modeThreeTitle: 'Selected sites',
      modeThreeCopy: 'Only the domains you choose use the tunnel; everything else goes out directly.',
      modeFootnote: 'Coverage depends on your operating system and the mode you choose.',
      desktopTitle: 'Windows 10 / 11',
      desktopCaption: 'Click the lynx to connect. Drag an app to change its route. Every setting is in the same window; administrator permission is required.',
      desktopAlt: 'OzeVPN Windows window: the lynx connect button and the route of each app',
      androidTitle: 'Android 10+',
      mobileCaption: 'Uses Android’s built-in VPN permission. No root required.',
      androidAlt: 'OzeVPN Android app showing an active connection and tunnel mode',
      privacyCopy: 'OzeVPN does not operate its own central VPN server, user-account database, or analytics SDK. The app is open source, and its releases and security approach can be reviewed.',
      privacyLink: 'Privacy notice',
      securityLink: 'Security policy',
      verifyLink: 'Verify releases',
      flowDevice: 'Your device',
      flowDeviceSub: 'Keys stay local',
      flowTunnel: 'Encrypted tunnel',
      flowExit: 'Exit provider',
      flowExitSub: 'WARP · Tor · Custom',
      flowDiagramAria: 'Traffic flow: from your device through an encrypted tunnel to the selected exit provider',
      trustNote: 'Your traffic exits through the provider you select. That provider’s traffic-handling and privacy policies apply.',
      downloadCopy: 'Download for free. Explore the source. Choose the routing mode that fits you.',
      allReleases: 'All releases and files',
      viewSource: 'Browse source on GitHub',
      faqTitleText: 'Good questions.',
      faqQ1: 'Is OzeVPN free? Do I need an account?',
      faqA1: 'Yes. It is free and open source under GPL-3.0. No OzeVPN account or subscription is required.',
      faqQ2: 'Does every Windows app go through the tunnel?',
      faqA2: 'It depends on the mode. In Full and Hybrid mode the apps on your PC use the tunnel; Turkish banks and e-government connect directly in every mode, so they see your real IP address. In Selected Sites and Local IP mode most traffic stays outside the tunnel. OzeVPN needs administrator permission on Windows.',
      faqQ3: 'Does OzeVPN make me completely anonymous?',
      faqA3: 'No VPN can guarantee absolute anonymity. Tunnel traffic exits through a provider such as WARP, Tor, or a custom server, and that provider’s policies apply.',
      faqQ4: 'Does Android require root?',
      faqA4: 'No. OzeVPN uses Android’s built-in VPN permission on Android 10 and later.',
      faqQ5: 'Why does Windows SmartScreen show a warning?',
      faqA5: 'New releases may show a warning because the project does not have a paid Microsoft Authenticode code-signing certificate. Download only from the official GitHub releases and compare the file’s SHA-256 with the “Trust and verification” section of the README.',
      footerNote: 'Open source. Local control. Your choice.',
      footerGitHub: 'GitHub',
      footerPrivacy: 'Privacy',
      footerSecurity: 'Security',
      footerRights: 'An open-source community project',
      backTop: 'Back to top',
      languageAria: 'Dili Türkçe yap',
      modesTitle: 'One route doesn’t fit all.',
      modeOneShare: 'Almost all traffic in the tunnel',
      modeTwoShare: 'Part of the traffic in the tunnel',
      modeThreeShare: 'Only what you choose in the tunnel',
      shareLegend: 'The blocks illustrate the share that enters the tunnel.',
      platformTitle: 'On your computer and your phone.',
      desktopShot: 'screenshots/app-en.png',
      privacyTitle: 'Not a promise. Inspectable code.',
      downloadTitle: 'Whenever you’re ready.',
      routeDirect: 'Direct',
      routeDpi: 'DPI bypass',
      routeTunnel: 'Fast tunnel',
      routeEurope: 'Europe · Tor',
      exitLocal: 'Local IP',
      exitAbroad: 'Abroad',
      exitEurope: 'Europe',
      appBrowser: 'Browser',
      appBank: 'Bank',
      lynxAria: 'Start the demo connection',
      mapOff: 'Tap the lynx to light the lines.',
      mapOn: 'Demo: connected. Each app leaves on its own line.',
      mapNote: 'This is a demo: the page does not make a real connection. In the app, Turkish banks and e-government connect directly in every mode.'
    }
  };

  var languageToggle = document.getElementById('languageToggle');
  var currentLanguage = 'tr';
  try {
    var savedLanguage = window.localStorage.getItem('ozevpn_site_language');
    if (savedLanguage === 'en' || savedLanguage === 'tr') currentLanguage = savedLanguage;
  } catch (error) {
    // The page works without persistent browser storage.
  }

  function setLanguage(language) {
    currentLanguage = language === 'en' ? 'en' : 'tr';
    var strings = copy[currentLanguage];
    document.documentElement.lang = currentLanguage;
    document.title = strings.title;
    var description = document.querySelector('meta[name="description"]');
    if (description) description.setAttribute('content', strings.description);
    var socialTitle = document.querySelector('meta[property="og:title"]');
    var socialDescription = document.querySelector('meta[property="og:description"]');
    if (socialTitle) socialTitle.setAttribute('content', strings.title);
    if (socialDescription) socialDescription.setAttribute('content', strings.description);
    document.querySelectorAll('[data-i18n]').forEach(function (element) {
      var key = element.getAttribute('data-i18n');
      if (Object.prototype.hasOwnProperty.call(strings, key)) element.textContent = strings[key];
    });
    document.querySelectorAll('[data-i18n-alt]').forEach(function (element) {
      var key = element.getAttribute('data-i18n-alt');
      if (Object.prototype.hasOwnProperty.call(strings, key)) element.setAttribute('alt', strings[key]);
    });
    document.querySelectorAll('[data-i18n-aria]').forEach(function (element) {
      var key = element.getAttribute('data-i18n-aria');
      if (Object.prototype.hasOwnProperty.call(strings, key)) element.setAttribute('aria-label', strings[key]);
    });
    document.querySelectorAll('[data-i18n-src]').forEach(function (element) {
      element.setAttribute('src', strings[element.getAttribute('data-i18n-src')]);
    });
    if (languageToggle) {
      languageToggle.textContent = currentLanguage === 'tr' ? 'EN' : 'TR';
      languageToggle.setAttribute('aria-label', strings.languageAria);
    }
    try { window.localStorage.setItem('ozevpn_site_language', currentLanguage); } catch (error) { /* Ignore unavailable storage. */ }
  }

  if (languageToggle) {
    languageToggle.addEventListener('click', function () {
      setLanguage(currentLanguage === 'tr' ? 'en' : 'tr');
    });
  }
  setLanguage(currentLanguage);

  var year = document.getElementById('year');
  if (year) year.textContent = String(new Date().getFullYear());

  // The route map is a demo: it moves the apps between lines and connects nothing.
  var map = document.getElementById('routeMap');
  var lynx = document.getElementById('lynx');
  var status = document.getElementById('mapStatus');
  lynx.addEventListener('click', function () {
    var on = map.getAttribute('data-on') !== 'true';
    map.setAttribute('data-on', String(on));
    lynx.setAttribute('aria-pressed', String(on));
    status.setAttribute('data-i18n', on ? 'mapOn' : 'mapOff');
    status.textContent = copy[currentLanguage][on ? 'mapOn' : 'mapOff'];
  });

  var still = window.matchMedia('(prefers-reduced-motion: reduce)');
  map.addEventListener('change', function (event) {
    var app = event.target.name.replace('route-', '');
    var station = map.querySelector('.station[data-app="' + app + '"]');
    var before = station.getBoundingClientRect();
    document.getElementById('lane-' + event.target.value).appendChild(station);
    var after = station.getBoundingClientRect();
    if (still.matches || !station.animate) return;
    station.animate(
      [{ transform: 'translate(' + (before.left - after.left) + 'px,' + (before.top - after.top) + 'px)' }, { transform: 'none' }],
      { duration: 420, easing: 'cubic-bezier(0.22, 1, 0.36, 1)' }
    );
  });

  function setReleaseLinks() {
    if (!('fetch' in window)) return;
    window.fetch('https://api.github.com/repos/KeremKalyoncu/ozevpn/releases/latest', {
      headers: { Accept: 'application/vnd.github+json' }
    }).then(function (response) {
      if (!response.ok) return null;
      return response.json();
    }).then(function (release) {
      if (!release || !release.tag_name) return;
      var version = document.getElementById('releaseVersion');
      if (version) version.textContent = release.tag_name;
      var assets = Array.isArray(release.assets) ? release.assets : [];
      var windowsAsset = assets.find(function (asset) {
        // Only the full build ships the embedded runtime; OzeVPN-core.exe alone cannot connect,
        // so if the full exe is not uploaded yet, send the user to the release page instead.
        return asset.name === 'OzeVPN.exe';
      });
      var androidAsset = assets.find(function (asset) { return asset.name === 'OzeVPN-Android-arm64.apk'; });
      document.querySelectorAll('[data-release="windows"]').forEach(function (link) {
        if (windowsAsset && /^https:\/\/github\.com\/KeremKalyoncu\/ozevpn\/releases\//.test(windowsAsset.browser_download_url)) {
          link.href = windowsAsset.browser_download_url;
        } else {
          link.href = release.html_url || releasePage;
        }
      });
      document.querySelectorAll('[data-release="android"]').forEach(function (link) {
        if (androidAsset && /^https:\/\/github\.com\/KeremKalyoncu\/ozevpn\/releases\//.test(androidAsset.browser_download_url)) {
          link.href = androidAsset.browser_download_url;
        } else {
          link.href = release.html_url || releasePage;
        }
      });
    }).catch(function () {
      // Keep the official latest-release page as a working fallback.
    });
  }
  setReleaseLinks();
})();
