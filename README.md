<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/banner-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="assets/banner-light.svg">
  <img alt="OzeVPN — Öz'den gelen saf tünel" src="assets/banner-dark.svg" width="100%">
</picture>

<br/>
<br/>

**🇹🇷 Türkçe · [🇬🇧 English](README.en.md)**

<p>
  <a href="https://www.bestpractices.dev/en/projects/17200"><img src="https://www.bestpractices.dev/projects/17200/badge" alt="OpenSSF Best Practices Passing"/></a>
  <a href="https://scorecard.dev/viewer/?uri=github.com/KeremKalyoncu/ozevpn"><img src="https://api.scorecard.dev/projects/github.com/KeremKalyoncu/ozevpn/badge" alt="OpenSSF Scorecard"/></a>
  <a href="https://sonarcloud.io/summary/new_code?id=KeremKalyoncu_ozevpn"><img src="https://sonarcloud.io/api/project_badges/measure?project=KeremKalyoncu_ozevpn&metric=alert_status" alt="SonarCloud Quality Gate"/></a>
  <a href="https://sonarcloud.io/summary/new_code?id=KeremKalyoncu_ozevpn"><img src="https://sonarcloud.io/api/project_badges/measure?project=KeremKalyoncu_ozevpn&metric=security_rating" alt="SonarCloud Security Rating"/></a>
</p>
<p>
  <a href="https://github.com/KeremKalyoncu/ozevpn/actions/workflows/ci.yml"><img src="https://github.com/KeremKalyoncu/ozevpn/actions/workflows/ci.yml/badge.svg" alt="CI"/></a>
  <a href="https://github.com/KeremKalyoncu/ozevpn/actions/workflows/android.yml"><img src="https://github.com/KeremKalyoncu/ozevpn/actions/workflows/android.yml/badge.svg" alt="Android CI"/></a>
  <a href="https://github.com/KeremKalyoncu/ozevpn/actions/workflows/codeql.yml"><img src="https://github.com/KeremKalyoncu/ozevpn/actions/workflows/codeql.yml/badge.svg" alt="CodeQL SAST"/></a>
  <a href="https://github.com/KeremKalyoncu/ozevpn/actions/workflows/release.yml"><img src="https://github.com/KeremKalyoncu/ozevpn/actions/workflows/release.yml/badge.svg" alt="SLSA Provenance"/></a>
  <a href="https://api.reuse.software/info/github.com/KeremKalyoncu/ozevpn"><img src="https://api.reuse.software/badge/github.com/KeremKalyoncu/ozevpn" alt="FSFE REUSE 3.3"/></a>
  <a href="https://github.com/KeremKalyoncu/ozevpn/releases"><img src="https://img.shields.io/github/v/release/KeremKalyoncu/ozevpn?color=0EA5E9" alt="Latest Release"/></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-GPL--3.0-22C55E" alt="License: GPL-3.0"/></a>
</p>

<h3>Sıfır üçüncü parti Go/npm bağımlılıklı, tek-dosya (<code>.exe</code>) Windows ve root'suz <b>Android (<code>.apk</code>)</b> Anadolu Vaşağı hibrit VPN uygulaması.</h3>

<p>
  <a href="https://ozevpn.tech/"><b>🌐 ozevpn.tech</b></a> ·
  <a href="#-sertifikalar--bağımsız-denetimler"><b>Sertifikalar</b></a> ·
  <a href="#-canlı-arayüz--windows--android"><b>Arayüz & Android</b></a> ·
  <a href="#-neden-ozevpn"><b>Karşılaştırma</b></a> ·
  <a href="#-mimari--sıfır-sızıntı-tasarımı"><b>Mimari</b></a> ·
  <a href="#-kurulum--hızlı-başlangıç"><b>Kurulum</b></a> ·
  <a href="#-bütünlük--tedarik-zinciri-doğrulama"><b>Doğrulama</b></a> ·
  <a href="CONTRIBUTING.md"><b>Katkı</b></a>
</p>

</div>

---

## 🧭 OzeVPN Nedir?

OzeVPN, sohbet, oyun ve sosyal medya gibi günlük servislere erişimi engellenen ya da yavaşlatılan kullanıcılar için ücretsiz ve açık kaynaklı bir VPN istemcisidir. Hesap, kendine ait bir sunucu ve telemetri yoktur. Uygulama cihazında çalışır ve Cloudflare WARP (WireGuard), Tor ya da kendi kurduğun bir sunucu üzerinden bağlanır. Hangi servislerin tünelden geçeceğini sen seçersin; banka, e-Devlet ve yerel ağ trafiği doğrudan gider.

- **Kimin için:** Ücretli bir VPN'e para vermeden, gerçek zamanlı ses ve oyun trafiği (UDP) dahil engelli servisleri kullanmak isteyen Windows ve Android 10+ kullanıcıları.
- **Neyin yerine geçer:** Ayrı ayrı kurulan DPI aşma aracı, DNS değiştirici ve VPN uygulaması üçlüsünün. OzeVPN her servise ayrı yol atar; DPI aşma modunda doğrudan açılmayan siteyi kendiliğinden WARP tüneline alır.
- **Proje durumu:** Aktif olarak geliştiriliyor, bir-iki haftada bir yeni sürüm çıkıyor; tüm değişiklikler [CHANGELOG.md](CHANGELOG.md) dosyasında. Hata bildirmek ya da özellik istemek için [GitHub Issues](https://github.com/KeremKalyoncu/ozevpn/issues/new/choose), kod katkısı için [CONTRIBUTING.md](CONTRIBUTING.md).

---

## 🏆 Sertifikalar & Bağımsız Denetimler

OzeVPN, yalnızca kod yazıp bırakılmış bir araç değil; **Linux Foundation OpenSSF**, **GitHub CodeQL**, **SonarCloud**, **Sigstore SLSA** ve **FSFE REUSE** standartlarıyla her commit'te otomatik olarak denetlenen, şeffaf ve doğrulanabilir bir güvenlik projesidir.

<div align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/certifications-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="assets/certifications-light.svg">
  <img alt="OzeVPN Bağımsız Sertifikalar ve Tedarik Zinciri Özeti" src="assets/certifications-dark.svg" width="100%">
</picture>
</div>

<br/>

| Bağımsız Denetim / Standart | Canlı Sertifika & Rozet | Doğrulanan Kapsam | Denetim Kaydı |
| :--- | :---: | :--- | :--- |
| **Linux Foundation OpenSSF Best Practices** | [![OpenSSF Best Practices](https://www.bestpractices.dev/projects/17200/badge)](https://www.bestpractices.dev/en/projects/17200) | **%115 Passing · Silver %65** (`67/67` Passing + `36/55` Silver kriteri) | [Proje #17200](https://www.bestpractices.dev/en/projects/17200) |
| **OpenSSF Scorecard** | [![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/KeremKalyoncu/ozevpn/badge)](https://scorecard.dev/viewer/?uri=github.com/KeremKalyoncu/ozevpn) | **`8.2 / 10` (Grade A)** — **13 kategoride tam `10/10`** | [Canlı Rapor](https://scorecard.dev/viewer/?uri=github.com/KeremKalyoncu/ozevpn) |
| **SonarCloud Quality & Security** | [![Quality Gate](https://sonarcloud.io/api/project_badges/measure?project=KeremKalyoncu_ozevpn&metric=alert_status)](https://sonarcloud.io/summary/new_code?id=KeremKalyoncu_ozevpn) [![Security](https://sonarcloud.io/api/project_badges/measure?project=KeremKalyoncu_ozevpn&metric=security_rating)](https://sonarcloud.io/summary/new_code?id=KeremKalyoncu_ozevpn) | Sürekli statik kalite kapısı ve **Grade A** güvenlik derecesi | [SonarCloud Paneli](https://sonarcloud.io/summary/new_code?id=KeremKalyoncu_ozevpn) |
| **GitHub CodeQL SAST** | [![CodeQL](https://github.com/KeremKalyoncu/ozevpn/actions/workflows/codeql.yml/badge.svg)](https://github.com/KeremKalyoncu/ozevpn/actions/workflows/codeql.yml) | Her push, PR ve haftalık planda **Go + JavaScript** güvenlik taraması | [CodeQL Akışı](https://github.com/KeremKalyoncu/ozevpn/actions/workflows/codeql.yml) |
| **Sigstore SLSA Build Provenance** | [![SLSA](https://github.com/KeremKalyoncu/ozevpn/actions/workflows/release.yml/badge.svg)](https://github.com/KeremKalyoncu/ozevpn/actions/workflows/release.yml) | Kriptografik derleme kanıtı (`gh attestation verify`) + CycloneDX 1.5 SBOM | [Release Akışı](https://github.com/KeremKalyoncu/ozevpn/actions/workflows/release.yml) |
| **FSFE REUSE 3.3 Lisans Uyumu** | [![REUSE](https://api.reuse.software/badge/github.com/KeremKalyoncu/ozevpn)](https://api.reuse.software/info/github.com/KeremKalyoncu/ozevpn) | Tüm kaynak ve varlıklarda makine-okunur `SPDX: GPL-3.0-or-later` uyumu | [REUSE Raporu](https://api.reuse.software/info/github.com/KeremKalyoncu/ozevpn) |
| **OzeVPN CI (Windows + Android)** | [![CI](https://github.com/KeremKalyoncu/ozevpn/actions/workflows/ci.yml/badge.svg)](https://github.com/KeremKalyoncu/ozevpn/actions/workflows/ci.yml) [![Android CI](https://github.com/KeremKalyoncu/ozevpn/actions/workflows/android.yml/badge.svg)](https://github.com/KeremKalyoncu/ozevpn/actions/workflows/android.yml) | `go test -race`, fuzzing, `staticcheck`, `govulncheck`, Android Kotlin birim testleri & release APK | [Windows CI](https://github.com/KeremKalyoncu/ozevpn/actions/workflows/ci.yml) · [Android CI](https://github.com/KeremKalyoncu/ozevpn/actions/workflows/android.yml) |
| **Sürüm, Mağaza & Dağıtım** | [![Release](https://img.shields.io/github/v/release/KeremKalyoncu/ozevpn?color=0EA5E9)](https://github.com/KeremKalyoncu/ozevpn/releases/latest) | Windows `.exe` + imzalı Android `.apk` · Winget PR · IzzyOnDroid başvurusu | [Son Sürüm](https://github.com/KeremKalyoncu/ozevpn/releases/latest) · [Winget PR](https://github.com/microsoft/winget-pkgs/pull/491333) · [IzzyOnDroid](https://codeberg.org/IzzyOnDroid/repodata/issues/982) |

> [!IMPORTANT]
> **Denetim Kapsamı Şeffaflığı:** **OpenSSF Best Practices** gönüllü proje öz-değerlendirme programıdır; **CodeQL**, **SonarCloud**, **OpenSSF Scorecard** ve **Sigstore SLSA** otomatik statik/tedarik zinciri doğrulaması sağlar. Bu araçlar bağımsız üçüncü parti sızma testi (pentest) yerine geçmez *(bağımsız denetim için OTF Security Lab & OSTIF başvuruları yapılmıştır)*. Windows sürümleri şu anda `SHA-256`, **Sigstore Cosign** ve **GitHub Artifact Attestations** (Sigstore imzalı SLSA provenance) ile doğrulanır. `v6.2.3`'ten itibaren gömülü çalışma zamanlı tam `OzeVPN.exe` de GitHub Actions'ta resmi, SHA-256 sabitli sing-box/Tor arşivlerinden derlenir, cosign ile imzalanır ve attest edilir (`v6.2.2` ve öncesinde tam exe yerelde derlenmişti; onlar yalnız `SHA-256` + SBOM ile doğrulanabilir). [SignPath Foundation](CODE_SIGNING_POLICY.md) ücretsiz Authenticode programı için topluluk görünürlüğü arttıkça yeniden başvurulacaktır.

<details>
<summary><b>📊 OpenSSF Scorecard Detay Dökümü — 13 Kategoride Tam <code>10/10</code> (<code>8.2 / 10</code> · Grade A)</b></summary>

<br/>

| Scorecard Kontrolü | Puan | Kanıt / Uygulama |
| :--- | :---: | :--- |
| **Signed-Releases** | `10 / 10` | GitHub Artifact Attestations (SLSA provenance) + Sigstore Cosign imzalı `OzeVPN-core.exe` ve APK'lar |
| **Packaging** | `10 / 10` | Otomatik GoReleaser v2 paketleme ve sürüm yayımlama hattı |
| **License** | `10 / 10` | Tam kanonik 674 satırlık FSF GNU [LICENSE](LICENSE) (`GPL-3.0`) + [REUSE.toml](REUSE.toml) |
| **SAST** | `10 / 10` | CodeQL (Go + JS · `0` uyarı) + `staticcheck@v0.8.2` + `go vet` + SonarCloud (`A/A/A`) |
| **Fuzzing** | `10 / 10` | Go native fuzzing (`FuzzCleanDomain`, `FuzzParseCustomOutbound`) |
| **Vulnerabilities** | `10 / 10` | 0 bilinen güvenlik açığı (`govulncheck@v1.10.0` + `0` harici bağımlılık) |
| **Security-Policy** | `10 / 10` | [SECURITY.md](SECURITY.md) — desteklenen sürümler, 48s yanıt, 90g koordineli açıklama |
| **Pinned-Dependencies** | `10 / 10` | Tüm GitHub Actions adımları tam 40-karakter commit SHA ile sabitli |
| **Token-Permissions** | `10 / 10` | En az ayrıcalık ilkesi (`permissions: contents: read` üst düzey) |
| **CI-Tests** | `10 / 10` | Her PR ve push'ta yarış algılayıcı (`-race`) + canlı Windows `.exe` testi |
| **Binary-Artifacts** | `10 / 10` | Repoda çalıştırılabilir ikili yok (yalnız ikon/görsel ve Windows kaynak `.syso`); runtime'lar `5/5` SHA-256 pinli |
| **Dangerous-Workflow** | `10 / 10` | Tehlikeli workflow kalıbı (script injection / `pull_request_target`) yok |
| **Dependency-Update-Tool** | `10 / 10` | Otomatik haftalık `Dependabot` (`.github/dependabot.yml`) aktif |
| **CII-Best-Practices** | `5 / 10` | OpenSSF Best Practices **Passing (%115)** sertifikası doğrulandı |

</details>

---

## 🖥️ Canlı Arayüz — Windows & Android

### 🪟 Windows Masaüstü (`v6.2` — Anadolu Vaşağı Kokpiti)
Electron şişkinliği olmadan **saf HTML/CSS/Vanilla JS (`< 120 KB` toplam gömülü paket)** ile yazılmış, 4 sekmeli sade tasarım, 3 durumlu canlı tepsi ikonu ve tek seferlik yönetici kurulumu:

<div align="center">
  <img src="docs/screenshots/desktop-v62-lynx.png" alt="OzeVPN v6.2 Windows Anadolu Vaşağı Arayüzü" width="88%" />
</div>

### 📱 Android (`v6.2` — Root'suz Tek Dokunuş Vaşak)
Şişkinlik olmadan **Kotlin + Jetpack Compose** ve resmi SHA-256 pinli `sing-box` + `hev-socks5-tunnel` çekirdeğiyle çalışan yerel Android `VpnService` uygulaması: vaşağa dokun, **Discord (sesli/UDP) + Roblox + tüm internete** dual-stack IPv4/IPv6 koruması ve otomatik Wi-Fi ↔ 4.5G/5G geçişiyle bağlan.

| 🐾 Hazır Ekranı | ✅ Bağlı & 4/4 Canlı Erişim Doğrulaması |
| :---: | :---: |
| <img src="docs/screenshots/android-v62-idle.png" alt="OzeVPN Android Hazır" width="270" /> | <img src="docs/screenshots/android-v62-connected.png" alt="OzeVPN Android Bağlı 4/4 Yeşil" width="270" /> |

<details>
<summary><b>🌑 Eski Koyu / Açık Tema & Canlı Demo GIF Önizlemesi</b></summary>

<br/>

<div align="center">
  <img src="docs/screenshots/demo.gif" alt="OzeVPN Signal Cockpit Canlı Demosu" width="88%" />
</div>

| 🌑 Obsidian Cockpit (Koyu Tema) | ☀️ Cool Porcelain (Açık Tema) |
| :---: | :---: |
| ![OzeVPN Koyu Tema](docs/screenshots/signal-cockpit-dark.png) | ![OzeVPN Açık Tema](docs/screenshots/signal-cockpit-light.png) |

</details>

### Öne Çıkan Yetenekler

<table>
  <tr>
    <td width="50%" valign="top">
      <b>🎮 Yerleşik WARP WireGuard (Tam Layer-3 TCP+UDP)</b><br/>
      Harici kurulum olmadan <code>sing-box 1.14+</code> içinde saf-Go X25519 kaydıyla çalışır. <b>Roblox (Error 279 koruması)</b>, <b>Discord Ses (UDP)</b> ve çevrimiçi oyunlar için <code>MTU 1280</code> + <code>25 sn</code> CGNAT keepalive sağlar; UDP engellenirse otomatik yedek hatta geçer.
    </td>
    <td width="50%" valign="top">
      <b>🇪🇺 Paralel Avrupa Tor + Snowflake Köprüsü</b><br/>
      Bölge kilitli siteler (<code>paypal.com</code>, <code>booking.com</code>, <code>wattpad.com</code> ve kendi listen) için ayrı TCP tüneli; sansürlü ağlarda yerleşik <code>lyrebird</code> Snowflake WebRTC köprüsü ve çift Watchdog kurtarma.
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <b>📡 Ev Ağıyla Paylaşım (LAN Proxy — Telefon / TV)</b><br/>
      Varsayılan <b>kapalı</b> tek bir anahtarla aynı Wi-Fi'deki telefon, tablet ve akıllı TV'leri router flashlamadan bu PC üzerinden engelsiz çıkarır (<code>192.168.x.x:10808</code>).
    </td>
    <td width="50%" valign="top">
      <b>📈 Canlı Hız & Oturum Veri Sayacı</b><br/>
      Oturuma özel rastgele gizli anahtarla korunan yerel <code>sing-box</code> Clash akışından anlık <code>↓/↑ B/s</code> indirme/yükleme hızını ve toplam veri tüketimini canlı gösterir.
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <b>⚡ Akıllı Hibrit Split & Oyun TUN</b><br/>
      <code>.gov.tr</code>, bankalar ve Steam/4K CDN'leri tam fiber hızında direkt akar. Uygulama her zaman tüm sistem (yönetici) modunda çalışır: dual-stack <code>IPv4+IPv6</code> TUN + <b>WFP Kill Switch</b>. Yönetici onayı yalnız ilk açılışta bir kez sorulur (<code>OzeVPN-Setup.exe</code> ile kurulumda hiç sorulmaz).
    </td>
    <td width="50%" valign="top">
      <b>🛠️ Özel Sunucu (BYO VPS) & Tek Tık Tanılama</b><br/>
      <code>VLESS+TLS/Reality</code> ve Post-Quantum <code>PresharedKey</code> destekli WireGuard <code>.conf</code> içe aktarımı (Windows DPAPI şifreli) + maskelenmiş <b>Araçlar → Tanılama Kopyala</b> hata raporu aracı.
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <b>🪄 Türk IP · Tam Hız (DPI Kırıcı)</b><br/>
      GoodbyeDPI gibi: trafik tünele girmez, hattın tam hızı ve Türk IP'n kalır. Engelli siteler TLS ClientHello parçalama + şifreli DoH ile doğrudan açılır; bağlanırken yapılan yoklamada yine açılmayan site grubu otomatik WARP tüneline alınır.
    </td>
    <td width="50%" valign="top">
      <b>🧭 Servis Yolları</b><br/>
      Discord, Roblox, Telegram, X, Instagram, YouTube, Twitch, Wattpad, Spotify, Riot, Epic, Steam ve web tarayıcıları için ayrı yol (Türkiye'de erişim engeli olanlar işaretli): örneğin Discord DPI kırıcıyla Türk IP'den, Roblox WARP'tan, web Avrupa'dan, hepsi aynı anda. Bankalar ve e-Devlet her durumda direkt kalır. Uygulama açılınca tepside hangi yoldan çıktığı ya da önerilen yol bildirilir.<br/><br/>
      <b>🧹 Şifreli DNS Filtresi</b><br/>
      <i>Ağ & Gelişmiş</i> altından Cloudflare <code>1.1.1.1</code> (filtresiz), <code>1.1.1.2</code> (zararlı yazılım) veya <code>1.1.1.3</code> (aile) DoH sunucusu seçilir; Reklam Kalkanı açıkken reklam/izleyici alan adları DNS katmanında <code>NXDOMAIN</code> ile anında yanıtlanır.
    </td>
  </tr>
</table>

---

## ⚡ Neden OzeVPN?

Türkçe **"Öz"** *(çekirdek, saf, aracısız)* ve el değmemiş doğal geçit **Oze** kavramlarından adını alan **OzeVPN**, abonelik satmayan, telemetri toplamayan ve tek yürütülebilir dosyada tam şeffaflık sunan saf bir yerel tünel denetleyicisidir.

| Özellik | Klasik Ücretsiz / Electron VPN'ler | OzeVPN |
| :--- | :--- | :--- |
| **Platform Desteği** | Tek platform veya şişkin Electron + reklamlı mobil | **Windows (`.exe`) + Root'suz Yerel Android (`.apk`)**, aynı Anadolu Vaşağı motoru |
| **Harici Kod Bağımlılığı** | Yüzlerce npm / Electron / üçüncü parti SDK | **`0` harici Go/npm bağımlılığı** (saf Go stdlib + `<120 KB` Vanilla UI) |
| **Oyun UDP (Roblox / Discord Ses)** | Çoğu ücretsiz proxy yalnız TCP veya TR çıkışında Roblox engelli | **Avrupa POP öncelikli WARP WireGuard (Tam L3 TCP+UDP, `MTU 1280`, `25s` keepalive)** |
| **TR Bankalar & 4K İndirme Hızı** | Tüm trafik tünele girer, gecikme artar | **Akıllı Hibrit Split:** `.gov.tr`, bankalar ve 4K/Steam CDN'leri direkt fiber hızında |
| **AB Konum Gerektiren Siteler** | Bölge kilitli veya ücretli sunucu | **Paralel Avrupa Tor + Snowflake WebRTC köprüsü** (sıfır harici kurulum) |
| **Ev İçi Telefon / TV Paylaşımı** | Router ayarı veya ek uygulama | **Tek tıkla LAN Proxy Paylaşımı** (`192.168.x.x:10808`, opt-in) |
| **Sızıntı & Çökme Koruması** | Çökünce gerçek IP / DNS sızar | **Dual-stack IPv6 TUN + DoH Detour + Windows Firewall WFP Fail-Closed Kill Switch** |
| **Gizlilik & Hesap** | Hesap, e-posta, log, analitik | **Sıfır hesap, sıfır sunucu, sıfır telemetri**, DPAPI + NTFS DACL izolasyonu |

---

## 🧩 Mimari & Sıfır Sızıntı Tasarımı

<div align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/architecture-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="assets/architecture-light.svg">
  <img alt="OzeVPN Hibrit Tünel ve Sıfır Sızıntı Mimarisi" src="assets/architecture-dark.svg" width="100%">
</picture>
</div>

<br/>

> [!NOTE]
> **Kapsam Şeffaflığı:** Standart (yönetici olmayan) mod yalnızca Windows WinINET proxy kullanan tarayıcı/uygulamaları korur; tüm sistem (`IPv4+IPv6+UDP`), oyun trafiği ve **WFP Kill Switch** koruması için paneldeki **Oyun TUN** (Yönetici) modunu kullanın. Ayrıntılar için bkz. [PRIVACY.md](PRIVACY.md).

<details>
<summary><b>🛡️ Derinlemesine Savunma (Defense-in-Depth) Güvenlik Matrisi — 8 Katman</b></summary>

<br/>

| Savunma Katmanı | Uygulanan Gerçek Güvenlik Kontrolü |
| :--- | :--- |
| **1. Yerel IPC & Kimlik** | Her oturumda `crypto/rand` 256-bit token (`/auth?t=...` → `HttpOnly; SameSite=Strict` + tüm mutasyonlarda zorunlu `X-OzeVPN-Token` + `subtle.ConstantTimeCompare`), rate & concurrency limit. |
| **2. Anti-CSRF & DNS Rebinding** | `r.Host` yalnız loopback (`127.0.0.1`/`localhost`/`::1`), sıkı `Origin` & `Sec-Fetch-Site` doğrulaması (`403`) + yapısal `slog` güvenlik kaydı. |
| **3. Anahtar & Dosya İzolasyonu** | `custom_server` ve yerleşik WARP WireGuard özel anahtarları Windows **DPAPI** (`CryptProtectData`) ile şifrelenir; tüm durum/log dosyalarına yalnız mevcut kullanıcıya özel **NTFS DACL** uygulanır. Çıkışta `sing-box-active.json` silinir. |
| **4. Protokol Sertleştirme** | Şifresiz `vless://`, uzak düz metin `socks5://`, `allowInsecure=1` ve ham JSON `tls.insecure:true` reddedilir; WireGuard Post-Quantum `PresharedKey` desteklenir; loglarda sırlar maskelenir (`RedactSecrets`). |
| **5. Sızıntı Koruması** | Dual-stack `IPv4 + IPv6` TUN (`fdfe:dcba:9876::1/126`), tünel `detour`'lu şifreli DoH DNS (`1.1.1.1`), bağlantı geçişlerinde `ipconfig /flushdns`, UI WebRTC non-proxied UDP engeli ve opsiyonel LAN izolasyonu. |
| **6. Kill Switch & Watchdog** | Yönetici TUN modunda yerel **WFP** (Windows Filtering Platform) alt katmanıyla fail-closed Kill Switch — dinamik oturum, süreç çökerse filtreler Windows tarafından otomatik kaldırılır; WFP yoksa Windows Firewall `OzeVPN-KS-*` yedeği; sızıntı davranışı yönetici e2e testiyle doğrulanır ([VERIFICATION.md](docs/VERIFICATION.md)) — çift `sing-box`+`tor` Watchdog (`5s → 60s` backoff) ve `WM_POWERBROADCAST` uyanış kurtarması. |
| **7. Anti-SSRF & DOM XSS** | `/api/rescue` endpoint'inde RFC1918/loopback/link-local/`.local`/`.internal` engeli; arayüzde yalnızca `textContent`/`createElement` + sıkı `CSP` (`default-src 'self'`). |
| **8. İkili & Tedarik Zinciri Bütünlüğü** | `5/5` gömülü çalışma zamanı SHA-256 pinlemesi (`BINARY_CHECKSUMS.txt`), Sigstore SLSA Provenance, CycloneDX 1.5 SBOM ve [CODE_SIGNING_POLICY.md](CODE_SIGNING_POLICY.md). |

</details>

---

## 🚀 Kurulum & Hızlı Başlangıç

### En Kolay Yol — Kurulum Programı (`OzeVPN-Setup.exe`)

1. [GitHub Releases (son sürüm)](https://github.com/KeremKalyoncu/ozevpn/releases/latest) sayfasından `OzeVPN-Setup.exe` dosyasını indirip çalıştırın.
2. Kurulum klasörünü seçin (varsayılan `C:\Program Files\OzeVPN`), masaüstü kısayolu ve *Windows açılınca başlat* seçeneklerini işaretleyin. Kurulum bitince OzeVPN yönetici izni sormadan açılır; sonraki açılışlarda da sormaz.
3. Kaldırmak için: *Ayarlar → Uygulamalar → OzeVPN → Kaldır*. Kaldırıcı sistem proxy'sini, Kill Switch'i, başlangıç görevini ve yerel verileri de temizler.

> Kurulum programı CI'da derlenir, Sigstore ile imzalanır ve `OzeVPN-Setup.exe.sha256` ile yayımlanır. Kurulu sürüm, sonraki güncellemeleri panelden tek tıkla alır.

### Seçenek 1 — Tek Satır PowerShell Kurulumu *(SHA-256 Doğrulamalı)*

```powershell
irm https://raw.githubusercontent.com/KeremKalyoncu/ozevpn/main/scripts/install.ps1 | iex
```

> Kurulum betiği en son sürümü GitHub Releases'tan indirir, `OzeVPN.exe.sha256` ile **SHA-256 özetini otomatik doğrular**, `%LOCALAPPDATA%\OzeVPN\` içine kurar ve masaüstü kısayolu oluşturur.

### Seçenek 2 — Windows Tek Dosya (`.exe`) veya Winget

1. [GitHub Releases (son sürüm)](https://github.com/KeremKalyoncu/ozevpn/releases/latest) sayfasından `OzeVPN.exe` dosyasını indirip çift tıklayın.
2. İlk açılışta Windows bir kez yönetici izni sorar (*Evet*). OzeVPN tüm sistemi (oyun UDP, Kill Switch) koruyabilmek için yalnız yönetici izniyle çalışır; izin verilmezse başlamaz. Onaydan sonra bir Görev Zamanlayıcı görevi kurulur ve bir daha sorulmaz.
3. Aynı Wi-Fi'deki TV/cihazlar için **Ev Ağıyla Paylaş** anahtarını açın.
4. **Tam Temiz Kaldırma:** `.\OzeVPN.exe -uninstall`
5. **Winget:** Paket manifestleri [microsoft/winget-pkgs#491333](https://github.com/microsoft/winget-pkgs/pull/491333) üzerinde incelemede (`winget install KeremKalyoncu.OzeVPN`).

### Seçenek 3 — Android Uygulaması (`.apk`, Android 10+ / Root Gerektirmez)

1. Telefonundan [GitHub Releases (son sürüm)](https://github.com/KeremKalyoncu/ozevpn/releases/latest) sayfasına girip **`OzeVPN-Android-arm64.apk`** (`26.5 MB` — neredeyse tüm modern Android telefonlar için) dosyasını indirip kurun *(veya tüm mimariler için `OzeVPN-Android-universal.apk`)*.
2. Uygulamayı açıp ortadaki **Anadolu Vaşağı** butonuna dokunun ve tek seferlik Android VPN iznini onaylayın.
3. **Neler Dahil?** Avrupa POP öncelikli Cloudflare WARP WireGuard (`Discord UDP + Roblox + tüm internet`), dual-stack **IPv4 + IPv6 TUN** (4.5G/5G sızıntı koruması), otomatik **Wi-Fi ↔ 4.5G/5G geçişi**, `sing-box` Watchdog, **Tam Koruma / Hibrit TR** modları, 28 ağlı Reklam Kalkanı, Hızlı Ayarlar kutucuğu ve tek tık canlı erişim testi.

### Seçenek 4 — Kaynaktan Derleme, OpenWrt Router & Kendi VPS'in

<details>
<summary><b>💻 Geliştirici Derleme, Test, OpenWrt ve VPS Komutlarını Göster</b></summary>

<br/>

```powershell
# Gereksinimler: Go 1.26.11+ (Windows amd64) ve BINARY_CHECKSUMS.txt ile eşleşen bin/ ikilileri
go run ./cmd/ozevpn

# Biçim, statik analiz, yarış algılayıcı ve tüm testler
gofmt -l .
go vet ./...
go test -race -cover ./...

# Canlı Baseline vs Tünel performans & p50/p95/p99 benchmark
go run ./tools/bench -samples 10 -bytes 3000000

# Resmi sing-box + Tor Expert Bundle arşivlerini sabit SHA-256 ile indirip bin\ altına kur
.\scripts\fetch-runtime.ps1
# 5/5 SHA-256 doğrulamalı tek-dosya EXE + CycloneDX SBOM derlemesi
.\scripts\build-single-exe.ps1
```

- **Tüm Ev (OpenWrt Router — `sing-box 1.14+` + SQM/CAKE):** Panelden `sing-box-openwrt.json` dışa aktarın ve [router/openwrt-setup.sh](router/openwrt-setup.sh) ile [router/README.md](router/README.md) adımlarını izleyin.
- **Kendi Avrupa VPS'in (WireGuard + PQ PSK + BBR + UFW):** Ubuntu/Debian sunucuda [vps/setup-vps.sh](vps/setup-vps.sh) betiğini çalıştırın — default-deny UFW, SSH sertleştirme, Cloud Metadata (`169.254.0.0/16`) engeli, `chrony` ve `unattended-upgrades` otomatik kurulur.

> **Üretilmiş kaynak notu:** `cmd/ozevpn/rsrc_windows_amd64.syso` dosyası Windows EXE ikonu ve sürüm kaynağı için `assets/ozevpn.rc` dosyasından (`windres`) üretilir; elle düzenlenmez. Sürüm yükseltirken `.rc` ile birlikte `.syso` da yeniden üretilmelidir: `cmd/ozevpn/versionres_test.go` ikisinin de `server.AppVersion` ile aynı olduğunu denetler ve unutulursa CI'ı kırar. İkonlar `go run ./tools/genicon` ile `assets/` içine yenilenebilir.

</details>

---

## 🔐 Bütünlük & Tedarik Zinciri Doğrulama

İndirdiğiniz her sürümü bağımsız olarak doğrulayabilirsiniz:

```powershell
# 1. İndirilen OzeVPN.exe için SHA-256 doğrulaması (v6.2.3 beklenen özet)
(Get-FileHash .\OzeVPN.exe -Algorithm SHA256).Hash
# Beklenen: 61A35A94EB5012EECCAE39B1D8433C96E7965A81B9010C6D8B1BA7FAFDD5A59D

# 2. Android APK SHA-256 doğrulaması (v6.2.3)
(Get-FileHash .\OzeVPN-Android-arm64.apk -Algorithm SHA256).Hash
# Beklenen: 56C65A5ED9035DB8606ED2F272CDEA423EAFCFE4234D5786D044860E622F84BC

# 3. Sigstore build provenance doğrulaması (GitHub CLI ile)
#    Not: Tam OzeVPN.exe için attestation v6.2.3 ve sonrasında vardır.
gh attestation verify OzeVPN.exe -R KeremKalyoncu/ozevpn
gh attestation verify OzeVPN-core.exe -R KeremKalyoncu/ozevpn
gh attestation verify OzeVPN-Android-arm64.apk -R KeremKalyoncu/ozevpn
```

- **Android Kalıcı İmza Sertifikası (SHA-256):** `05:F7:B3:D9:28:4F:B0:2B:7D:FD:E8:4A:34:5B:78:46:67:5E:93:81:6E:DD:0C:3B:17:98:44:B1:90:D7:4C:45` (`CN=OzeVPN Release, O=OzeVPN, C=TR`)
- **VirusTotal:** [Güncel `OzeVPN.exe` SHA-256 araması](https://www.virustotal.com/gui/file/61a35a94eb5012eeccae39b1d8433c96e7965a81b9010c6d8b1ba7fafdd5a59d)
- **Yazılım Malzeme Listesi (SBOM):** Her sürümde `sbom.cdx.json` (CycloneDX 1.5)
- **Kod İmzalama Politikası:** [CODE_SIGNING_POLICY.md](CODE_SIGNING_POLICY.md) *(Android kalıcı 4096-bit RSA imzalı; Windows `OzeVPN-core.exe` için Sigstore Cosign + build provenance aktif, tam exe için CI imzası planlı, [SignPath Foundation](https://signpath.org/) için topluluk büyüdükçe yeniden başvuru planlı)*

---

## 📁 Proje Yapısı & Dokümantasyon

<details>
<summary><b>🗂️ Standart Go Depo Düzenini Göster</b></summary>

```text
ozevpn/
├── cmd/ozevpn/            # Ana giriş noktası, Win32 sistem tepsisi ve sürüm kaynağı (.syso)
├── internal/
│   ├── config/            # DPAPI şifreli yapılandırma, profil/domain doğrulama ve NTFS DACL
│   ├── engine/            # sing-box 1.14+ builder, canlı throughput telemetrisi, Kill Switch, Watchdog
│   ├── server/            # Loopback HTTP API, 256-bit token/CSRF/rate-limit middleware ve testler
│   ├── warp/              # Saf-Go Cloudflare WARP WireGuard kaydı ve anahtar yönetimi
│   └── ...                # Tor/Snowflake, WinINET proxy, OpenWrt dışa aktarım, sağlık/tanılama
├── web/                   # Gömülü 4-sekmeli Anadolu Vaşağı UI (<= 120 KB bütçe, sıfır framework)
├── android/               # Yerel Kotlin + Jetpack Compose root'suz Android VPN uygulaması (APK)
├── assets/                # Koyu/açık vektör banner, Anadolu Vaşağı ikonları ve SVG kartlar
├── packaging/winget/      # Windows Package Manager (Winget 1.10 en-US + tr-TR) manifestleri
├── scripts/               # Tek satır install.ps1 ve 5/5 SHA-256 doğrulamalı build-single-exe.ps1
├── router/ & vps/         # OpenWrt router ve Ubuntu WireGuard + PQ PSK VPS otomasyonu
└── docs/                  # ADR'ler, DESIGN.md, THREAT-MODEL.md, OPERATIONS.md, ekran görüntüleri
```

</details>

| Belge | İçerik |
| :--- | :--- |
| [LICENSE](LICENSE) | GNU General Public License v3.0 (`GPL-3.0-or-later`) |
| [CHANGELOG.md](CHANGELOG.md) | Sürüm geçmişi ve önemli değişiklikler |
| [SECURITY.md](SECURITY.md) | Güvenlik politikası, 48s/90g bildirim süreci ve acil Proxy/Kill Switch kurtarma |
| [CODE_SIGNING_POLICY.md](CODE_SIGNING_POLICY.md) | Kod imzalama politikası (SignPath.io / SignPath Foundation + Sigstore SLSA) |
| [PRIVACY.md](PRIVACY.md) | Veri akışları, harici çağrılar, anonimlik sınırları ve saklama politikası |
| [CONTRIBUTING.md](CONTRIBUTING.md) | Geliştirme ilkeleri, PR kontrol listesi ve katkı kuralları |
| [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) | Topluluk davranış kuralları (Contributor Covenant v2.1) |
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | Mimari Karar Kayıtları (`ADR-001` – `ADR-008`) |
| [docs/DESIGN.md](docs/DESIGN.md) | Signal Cockpit arayüz tasarım sistemi ve erişilebilirlik kuralları |
| [docs/THREAT-MODEL.md](docs/THREAT-MODEL.md) | Varlık envanteri, güven sınırları ve tam STRIDE matrisi |
| [docs/OPERATIONS.md](docs/OPERATIONS.md) | İstemci SLO hedefleri, `/api/healthz`, `/api/metrics` ve anahtar rotasyon runbook'u |
| [docs/VERIFICATION.md](docs/VERIFICATION.md) | Canlı Windows saha doğrulama raporu ve tekrarlanabilir `tools/verify-live.ps1` betiği |
