(function () {
  'use strict';

  var repository = 'https://github.com/KeremKalyoncu/ozevpn';
  var releasePage = repository + '/releases/latest';
  var copy = {
    tr: {
      title: 'OzeVPN — Daha açık internet, daha çok kontrol',
      description: 'Windows ve Android için açık kaynak VPN istemcisi. Hesap yok, reklam yok; ağ trafiğinin nasıl yönleneceğini sen seç.',
      skip: 'Ana içeriğe geç', brandAria: 'OzeVPN ana sayfa', navAria: 'Ana menü', navModes: 'Bağlantı modları', navPrivacy: 'Güven ve gizlilik', navFaq: 'SSS', navDownload: 'İndir',
      eyebrow: 'Açık kaynak · Windows + Android', heroLineOne: 'Daha açık', heroLineTwo: 'bir internet.',
      heroDeck: 'Bağlantın üzerinde daha fazla kontrol. OzeVPN, Windows ve Android için açık kaynaklı bir VPN istemcisidir — hesap açmadan, tercihlerini cihazında tutarak.',
      windowsCta: 'Windows için indir', windowsMeta: 'Windows 10 / 11 · 64-bit', androidCta: 'Android için indir', androidMeta: 'Android 10+ · Root gerekmez',
      sourceLink: 'Kaynak kodu incele', releaseLabel: 'En son sürüm', visualTag: 'GERÇEK ÜRÜN ARAYÜZÜ', visualCaption: 'OzeVPN Windows ana penceresinin örnek verili ekran görüntüsü.', visualImageAlt: 'OzeVPN Windows ana penceresinde bağlantı durumu ve servis yolları', visualFoot: 'Windows ana penceresi',
      statusTitle: 'Kontrol sende', statusSub: 'Modunu sen seç', heroBottomLead: 'Gereksiz hesap yok. Gizli abonelik yok.', proofOpen: 'Açık kaynak', proofLocal: 'Yerel kontrol',
      modesIndex: 'BAĞLANTI TERCİHLERİ', modesTitleA: 'Tek bir yol', modesTitleB: 'herkese uymaz.', modesCopy: 'OzeVPN’de trafiğinin nasıl yönleneceğini seçebilirsin. Her modun kapsamı farklıdır; hangi uygulamaların tünele girdiğini arayüzden gör.', architectureLink: 'Mimarinin ayrıntıları',
      modeOneTitle: 'Tam koruma', modeOneCopy: 'Trafiği sistem düzeyinde tünele yönlendir. Windows’ta bankalar ve e-Devlet yine doğrudan bağlanır.', modeOneTag: 'TUNNEL',
      modeTwoTitle: 'Hibrit yönlendirme', modeTwoCopy: 'Seçili trafik tünelden geçerken, belirlediğin yerel servisler doğrudan bağlanır.', modeTwoTag: 'SMART ROUTING',
      modeThreeTitle: 'Seçili siteler', modeThreeCopy: 'Yalnızca seçtiğin alan adları tünelden geçer, geri kalan trafik doğrudan çıkar.', modeThreeTag: 'SELECTIVE',
      modeFootnote: 'Koruma kapsamı işletim sistemine ve seçilen moda göre değişir.',
      platformIndex: 'BİLGİSAYARINDAN TELEFONUNA', platformTitleA: 'Aynı yaklaşım.', platformTitleB: 'İki platform.', platformLead: 'Sade bir kontrol paneli, açıkça görünen bağlantı durumu ve ihtiyaç duyduğun kontroller — fazlası değil.',
      desktopKicker: 'WINDOWS 10 / 11', desktopTitle: 'Kendi penceresinde', desktopCaption: 'Kendi Windows penceresinde açılır. Diğer ayarlar tek düğmeyle tarayıcı penceresinde. Yönetici izni gerekir.', desktopAlt: 'OzeVPN Windows ana penceresinde bağlantı durumu ve servis yolları',
      androidKicker: 'ANDROID 10+', androidTitle: 'Cebinde, root’suz', mobileChip: 'Bağlantı durumu · canlı', mobileCaption: 'Android’in yerleşik VPN izniyle çalışır; root gerekmez.', androidAlt: 'OzeVPN Android uygulamasında aktif bağlantı ve tünel modu',
      privacyIndex: 'GÜVENİLİR OLMAK, AÇIK OLMAKTIR', privacyTitleA: 'Söz değil.', privacyTitleB: 'Görülebilir kod.',
      privacyCopy: 'OzeVPN’in kendi merkezi VPN sunucusu, kullanıcı hesabı veritabanı veya analitik SDK’sı yok. Uygulama açık kaynaklı; sürümler ve güvenlik yaklaşımı incelenebilir.',
      privacyLink: 'Gizlilik bildirimi', securityLink: 'Güvenlik politikası', verifyLink: 'Sürümleri doğrula', trustPanelTitle: 'TRAFİK AKIŞI', trustPanelLabel: 'ŞEFFAF',
      flowDevice: 'Cihazın', flowDeviceSub: 'Anahtar yerelde', flowTunnel: 'Şifreli tünel', flowExit: 'Çıkış sağlayıcısı', flowExitSub: 'WARP · Tor · Özel', flowDiagramAria: 'Trafik akışı: cihazından şifreli tünel üzerinden seçilen çıkış sağlayıcısına',
      trustNote: 'Tünel çıkışı seçilen sağlayıcıya bağlıdır. O sağlayıcının trafik ve gizlilik politikaları geçerlidir.',
      downloadIndex: 'İLK ADIM SANA AİT', downloadTitleA: 'Hazırsan,', downloadTitleB: 'vaşak burada.', downloadCopy: 'Ücretsiz indir. Kaynak kodunu incele. Sana uygun bağlantı modunu seç.',
      downloadWindowsAction: 'Windows sürümünü indir', downloadAndroidAction: 'Android sürümünü indir', allReleases: 'Tüm sürümler ve dosyalar', viewSource: 'GitHub’da kaynak kod',
      faqIndex: 'KISA VE AÇIK CEVAPLAR', faqTitleText: 'Merak ettiklerin.', faqLead: 'Bir VPN seçerken sorman gerekenleri saklamıyoruz.',
      faqQ1: 'OzeVPN ücretsiz mi? Hesap açmam gerekiyor mu?', faqA1: 'Evet, ücretsiz ve GPL-3.0 lisansıyla açık kaynaklıdır. OzeVPN hesabı veya abonelik gerekmez.',
      faqQ2: 'Windows’ta her uygulamanın trafiği tünelden geçer mi?', faqA2: 'Seçilen moda bağlıdır. Tam Koruma ve Hibrit modunda sistemdeki uygulamalar tünelden geçer; bankalar ve e-Devlet her modda doğrudan bağlanır, bu yüzden gerçek IP adresini görür. Seçili Siteler ve Türk IP modunda trafiğin çoğu tünele girmez. OzeVPN Windows’ta yönetici izniyle çalışır.',
      faqQ3: 'OzeVPN tamamen anonim yapar mı?', faqA3: 'Hayır. Hiçbir VPN mutlak anonimlik garantisi veremez. Tünel çıkışında WARP, Tor veya seçtiğin özel sunucu gibi sağlayıcılar bulunur; bu sağlayıcıların politikaları geçerlidir.',
      faqQ4: 'Android’de root gerekli mi?', faqA4: 'Hayır. Android 10 ve üzeri sürümlerde Android’in yerleşik VPN izniyle çalışır.',
      faqQ5: 'Windows SmartScreen uyarısı neden görünüyor?', faqA5: 'Proje ücretli Microsoft Authenticode kod imzalama sertifikasına sahip olmadığından yeni sürümlerde uyarı görülebilir. İndirmeyi yalnızca resmi GitHub sürümlerinden yapın; dosyanın SHA-256 özetini README’deki “Güven ve doğrulama” bölümüyle karşılaştırın.',
      footerNote: 'Açık kaynak. Yerel kontrol. Seçim senin.', footerGitHub: 'GitHub', footerPrivacy: 'Gizlilik', footerSecurity: 'Güvenlik', footerRights: 'Açık kaynaklı topluluk projesi', backTop: 'Başa dön ↑',
      languageAria: 'Switch language to English'
    },
    en: {
      title: 'OzeVPN — A more open internet, on your terms',
      description: 'Open-source VPN client for Windows and Android. No OzeVPN account or ads; choose how your traffic is routed.',
      skip: 'Skip to content', brandAria: 'OzeVPN home', navAria: 'Main navigation', navModes: 'Routing modes', navPrivacy: 'Trust & privacy', navFaq: 'FAQ', navDownload: 'Download',
      eyebrow: 'Open source · Windows + Android', heroLineOne: 'A more open', heroLineTwo: 'internet.',
      heroDeck: 'More control over your connection. OzeVPN is an open-source VPN client for Windows and Android — no account required, with your preferences kept on your device.',
      windowsCta: 'Get it for Windows', windowsMeta: 'Windows 10 / 11 · 64-bit', androidCta: 'Get it for Android', androidMeta: 'Android 10+ · No root required',
      sourceLink: 'Explore the source', releaseLabel: 'Latest release', visualTag: 'THE REAL PRODUCT UI', visualCaption: 'A screenshot of the OzeVPN main window on Windows, with example data.', visualImageAlt: 'OzeVPN main window on Windows showing connection status and per-service routes', visualFoot: 'Windows main window',
      statusTitle: 'Your connection, your call', statusSub: 'Choose a routing mode', heroBottomLead: 'No unnecessary accounts. No hidden subscription.', proofOpen: 'Open source', proofLocal: 'Local control',
      modesIndex: 'ROUTING OPTIONS', modesTitleA: 'One route', modesTitleB: 'doesn’t fit all.', modesCopy: 'Choose how OzeVPN routes traffic. Each mode has a different scope, and the interface makes it clear which apps are sent through the tunnel.', architectureLink: 'Explore the architecture',
      modeOneTitle: 'Full tunnel', modeOneCopy: 'Route traffic at the system level. On Windows, Turkish banks and e-government still connect directly.', modeOneTag: 'TUNNEL',
      modeTwoTitle: 'Hybrid routing', modeTwoCopy: 'Send selected traffic through the tunnel while chosen local services connect directly.', modeTwoTag: 'SMART ROUTING',
      modeThreeTitle: 'Selected sites', modeThreeCopy: 'Only the domains you choose use the tunnel; everything else goes out directly.', modeThreeTag: 'SELECTIVE',
      modeFootnote: 'Coverage depends on your operating system and the mode you choose.',
      platformIndex: 'FROM DESKTOP TO PHONE', platformTitleA: 'One approach.', platformTitleB: 'Two platforms.', platformLead: 'A focused control panel, a clear connection status, and the controls you need — nothing more.',
      desktopKicker: 'WINDOWS 10 / 11', desktopTitle: 'In its own window', desktopCaption: 'Opens in its own Windows window. The other settings are one button away in a browser window. Needs administrator permission.', desktopAlt: 'OzeVPN main window on Windows showing connection status and per-service routes',
      androidKicker: 'ANDROID 10+', androidTitle: 'In your pocket, no root', mobileChip: 'Connection status · live', mobileCaption: 'Uses Android’s built-in VPN permission. No root required.', androidAlt: 'OzeVPN Android app showing an active connection and tunnel mode',
      privacyIndex: 'TRUST STARTS WITH TRANSPARENCY', privacyTitleA: 'Not a promise.', privacyTitleB: 'Inspectable code.',
      privacyCopy: 'OzeVPN does not operate its own central VPN server, user-account database, or analytics SDK. The app is open source, and its releases and security approach can be reviewed.',
      privacyLink: 'Privacy notice', securityLink: 'Security policy', verifyLink: 'Verify releases', trustPanelTitle: 'TRAFFIC FLOW', trustPanelLabel: 'TRANSPARENT',
      flowDevice: 'Your device', flowDeviceSub: 'Keys stay local', flowTunnel: 'Encrypted tunnel', flowExit: 'Exit provider', flowExitSub: 'WARP · Tor · Custom', flowDiagramAria: 'Traffic flow: from your device through an encrypted tunnel to the selected exit provider',
      trustNote: 'Your traffic exits through the provider you select. That provider’s traffic-handling and privacy policies apply.',
      downloadIndex: 'YOUR NEXT STEP', downloadTitleA: 'Whenever you’re', downloadTitleB: 'ready.', downloadCopy: 'Download for free. Explore the source. Choose the routing mode that fits you.',
      downloadWindowsAction: 'Download for Windows', downloadAndroidAction: 'Download for Android', allReleases: 'All releases and files', viewSource: 'Browse source on GitHub',
      faqIndex: 'CLEAR ANSWERS', faqTitleText: 'Good questions.', faqLead: 'The details worth knowing before choosing a VPN.',
      faqQ1: 'Is OzeVPN free? Do I need an account?', faqA1: 'Yes. It is free and open source under GPL-3.0. No OzeVPN account or subscription is required.',
      faqQ2: 'Does every Windows app go through the tunnel?', faqA2: 'It depends on the mode. In Full and Hybrid mode the apps on your PC use the tunnel; Turkish banks and e-government connect directly in every mode, so they see your real IP address. In Selected Sites and Local IP mode most traffic stays outside the tunnel. OzeVPN needs administrator permission on Windows.',
      faqQ3: 'Does OzeVPN make me completely anonymous?', faqA3: 'No VPN can guarantee absolute anonymity. Tunnel traffic exits through a provider such as WARP, Tor, or a custom server, and that provider’s policies apply.',
      faqQ4: 'Does Android require root?', faqA4: 'No. OzeVPN uses Android’s built-in VPN permission on Android 10 and later.',
      faqQ5: 'Why does Windows SmartScreen show a warning?', faqA5: 'New releases may show a warning because the project does not have a paid Microsoft Authenticode code-signing certificate. Download only from the official GitHub releases and compare the file’s SHA-256 with the “Trust and verification” section of the README.',
      footerNote: 'Open source. Local control. Your choice.', footerGitHub: 'GitHub', footerPrivacy: 'Privacy', footerSecurity: 'Security', footerRights: 'An open-source community project', backTop: 'Back to top ↑',
      languageAria: 'Dili Türkçe yap'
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

  function revealContent() {
    var targets = document.querySelectorAll('.reveal');
    if (!targets.length) return;
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches || !('IntersectionObserver' in window)) {
      targets.forEach(function (target) { target.classList.add('is-visible'); });
      return;
    }
    document.documentElement.classList.add('has-js');
    var observer = new IntersectionObserver(function (entries, currentObserver) {
      entries.forEach(function (entry) {
        if (entry.isIntersecting) {
          entry.target.classList.add('is-visible');
          currentObserver.unobserve(entry.target);
        }
      });
    }, { threshold: 0.12, rootMargin: '0px 0px -36px 0px' });
    targets.forEach(function (target) { observer.observe(target); });
  }
  revealContent();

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
      var topbarVersion = document.getElementById('topbarVersion');
      if (version) version.textContent = release.tag_name;
      if (topbarVersion) topbarVersion.textContent = release.tag_name;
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
