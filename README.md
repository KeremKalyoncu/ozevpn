<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/readme/hero-tr-dark.svg">
  <img alt="OzeVPN: engelli servislere ücretsiz, açık kaynak VPN" src="assets/readme/hero-tr-light.svg" width="100%">
</picture>

**Türkçe** · [English](README.en.md)

<p>
  <a href="https://github.com/KeremKalyoncu/ozevpn/releases/latest"><img src="https://img.shields.io/github/v/release/KeremKalyoncu/ozevpn?color=0EA5E9" alt="Latest release"></a>
  <a href="https://github.com/KeremKalyoncu/ozevpn/actions/workflows/ci.yml"><img src="https://github.com/KeremKalyoncu/ozevpn/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/KeremKalyoncu/ozevpn/actions/workflows/android.yml"><img src="https://github.com/KeremKalyoncu/ozevpn/actions/workflows/android.yml/badge.svg" alt="Android CI"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-GPL--3.0-22C55E" alt="License: GPL-3.0"></a>
</p>

[Özellikler](#neler-yapar) · [Kurulum](#kurulum) · [Yollar](#yollar) · [Güven](#güven-ve-doğrulama) · [Belgeler](#belgeler) · [ozevpn.tech](https://ozevpn.tech/)

</div>

OzeVPN, sohbet, oyun ve sosyal medya gibi günlük servisleri engellenen ya da yavaşlatılan kullanıcılar için bir VPN istemcisidir. Cihazında çalışır; Cloudflare WARP (WireGuard), Tor ya da kendi sunucun üzerinden bağlanır. Adı Türkçe **"Öz"** (saf, aracısız) ve doğal geçit anlamındaki **Oze** sözcüklerinden gelir, maskotu Anadolu vaşağıdır.

## Neler yapar

<picture>
  <source media="(max-width: 600px) and (prefers-color-scheme: dark)" srcset="assets/readme/features-narrow-tr-dark.svg">
  <source media="(max-width: 600px)" srcset="assets/readme/features-narrow-tr-light.svg">
  <source media="(prefers-color-scheme: dark)" srcset="assets/readme/features-tr-dark.svg">
  <img alt="Özellikler: oyun ve ses için UDP, DPI kırıcı, servis başına yol, bankalar direkt, Kill Switch, ev ağı paylaşımı" src="assets/readme/features-tr-light.svg" width="100%">
</picture>

<details>
<summary><b>Tüm özellikler, platforma göre</b></summary>

<br>

| Özellik | Windows | Android |
| :--- | :---: | :---: |
| Cloudflare WARP (WireGuard, TCP+UDP) | Var | Var |
| Bankalar ve e-Devlet direkt | Var (her modda) | Var (Hibrit TR modu) |
| Tor ile Avrupa çıkışı (yalnız web) | Var (Snowflake köprüsüyle) | Var (ülke seçmeli) |
| Reklam ve izleyici engeli (DNS) | Var | Var |
| DPI kırıcı (Türk IP, tam hız) | Var | Yok |
| Servis başına yol (Discord, Roblox, YouTube, Wattpad…) | Var | Yok |
| Kill Switch (WFP) | Var | Yok |
| Ev ağıyla paylaşım (varsayılan kapalı) | Var | Yok |
| Kendi sunucun (VLESS, WireGuard) | Var | Yok |
| Canlı hız göstergesi | Var | Var |
| Hızlı Ayarlar kutucuğu | Yok | Var |

</details>

## Ekran görüntüleri

<div align="center">
  <img src="docs/screenshots/app-tr.png" alt="OzeVPN Windows ana penceresi: bağlantı durumu ve uygulamaların çıkış yolları" width="88%">
  <br><br>
  <img src="docs/screenshots/android-tr-simple.png" alt="OzeVPN Android, Sade görünüm: bağlı" width="270">
  <img src="docs/screenshots/android-tr-advanced.png" alt="OzeVPN Android, Gelişmiş görünüm" width="270">
</div>

## Yollar

<picture>
  <source media="(max-width: 600px) and (prefers-color-scheme: dark)" srcset="assets/readme/routes-narrow-tr-dark.svg">
  <source media="(max-width: 600px)" srcset="assets/readme/routes-narrow-tr-light.svg">
  <source media="(prefers-color-scheme: dark)" srcset="assets/readme/routes-tr-dark.svg">
  <img alt="Yollar: direkt, DPI kırıcı, hızlı tünel, Avrupa (Tor), kendi sunucun" src="assets/readme/routes-tr-light.svg" width="100%">
</picture>

DPI kırıcı (engelleme için yapılan paket incelemesini şaşırtma) modunda açılmayan site grubu kendiliğinden WARP tüneline alınır. Ayrıntılar: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Kurulum

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/readme/steps-tr-dark.svg">
  <img alt="Kurulum üç adım: indir, izin ver, bağlan" src="assets/readme/steps-tr-light.svg" width="100%">
</picture>

**Windows:** [son sürümden](https://github.com/KeremKalyoncu/ozevpn/releases/latest) `OzeVPN-Setup.exe` dosyasını indirip çalıştır. Tek dosya isteyen `OzeVPN.exe` alabilir. İstersen PowerShell ile de kurabilirsin (SHA-256 özetini kendisi doğrular):

```powershell
irm https://raw.githubusercontent.com/KeremKalyoncu/ozevpn/main/scripts/install.ps1 | iex
```

OzeVPN yalnız yönetici izniyle çalışır; izin verilmezse başlamaz. Kaldırmak için *Ayarlar → Uygulamalar → OzeVPN* ya da `.\OzeVPN.exe -uninstall`.

Açılan pencerede bağlanır ve uygulamaları sürükleyerek yollarını seçersin. Mod, DNS, Kill Switch ve diğer her şey aynı pencerenin **Gelişmiş** görünümündedir. Pencere Microsoft Edge WebView2 ile çizilir (Windows 11'de yüklü gelir); yoksa eski küçük pencere açılır.

**Android 10+ (root gerekmez):** aynı sayfadan `OzeVPN-Android-arm64.apk` dosyasını indir (emin değilsen `OzeVPN-Android-universal.apk`). Telefon ilk kurulumda "bilinmeyen kaynak" izni ister.

**Güncelleme:** yeni sürümü eskisinin üstüne kur; ayarların kalır, eski sürümü kaldırman gerekmez. Windows'ta uygulamadaki güncelleme kartı da aynı işi yapar.

**Winget:** başvuru [incelemede](https://github.com/microsoft/winget-pkgs/pull/491333), henüz yayında değil.

<details>
<summary><b>Kaynaktan derleme, router ve VPS</b></summary>

<br>

```powershell
# Gereksinimler: Go 1.26.11+ (Windows amd64; 1.27.5 araç zincirini Go kendisi indirir) ve BINARY_CHECKSUMS.txt ile eşleşen bin/ ikilileri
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

- **Tüm Ev (OpenWrt Router — `sing-box 1.14+` + SQM/CAKE):** *Gelişmiş → Motor ve router* sekmesinden `sing-box-openwrt.json` dışa aktarın ve [router/openwrt-setup.sh](router/openwrt-setup.sh) ile [router/README.md](router/README.md) adımlarını izleyin.
- **Kendi Avrupa VPS'in (WireGuard + PQ PSK + BBR + UFW):** Ubuntu/Debian sunucuda [vps/setup-vps.sh](vps/setup-vps.sh) betiğini çalıştırın — default-deny UFW, SSH sertleştirme, Cloud Metadata (`169.254.0.0/16`) engeli, `chrony` ve `unattended-upgrades` otomatik kurulur.

> **Üretilmiş kaynak notu:** `cmd/ozevpn/rsrc_windows_amd64.syso` dosyası Windows EXE ikonu ve sürüm kaynağı için `assets/ozevpn.rc` dosyasından (`windres`) üretilir; elle düzenlenmez. Sürüm yükseltirken `.rc` ile birlikte `.syso` da yeniden üretilmelidir: `cmd/ozevpn/versionres_test.go` ikisinin de `server.AppVersion` ile aynı olduğunu denetler ve unutulursa CI'ı kırar. İkonlar `go run ./tools/genicon` ile `assets/` içine yenilenebilir.

</details>

## Güven ve doğrulama

<picture>
  <source media="(max-width: 600px) and (prefers-color-scheme: dark)" srcset="assets/readme/trust-narrow-tr-dark.svg">
  <source media="(max-width: 600px)" srcset="assets/readme/trust-narrow-tr-light.svg">
  <source media="(prefers-color-scheme: dark)" srcset="assets/readme/trust-tr-dark.svg">
  <img alt="Denetim panosu: OpenSSF Best Practices, Scorecard, SonarCloud, REUSE, SLSA, CodeQL" src="assets/readme/trust-tr-light.svg" width="100%">
</picture>

<div align="center">

<p>
  <a href="https://www.bestpractices.dev/projects/17200"><img src="https://www.bestpractices.dev/projects/17200/badge" alt="OpenSSF Best Practices"></a>
  <a href="https://www.bestpractices.dev/projects/17200/baseline-1"><img src="https://www.bestpractices.dev/projects/17200/baseline" alt="OpenSSF Baseline"></a>
  <a href="https://scorecard.dev/viewer/?uri=github.com/KeremKalyoncu/ozevpn"><img src="https://api.scorecard.dev/projects/github.com/KeremKalyoncu/ozevpn/badge" alt="OpenSSF Scorecard"></a>
  <a href="https://sonarcloud.io/summary/new_code?id=KeremKalyoncu_ozevpn"><img src="https://sonarcloud.io/api/project_badges/measure?project=KeremKalyoncu_ozevpn&metric=alert_status" alt="SonarCloud Quality Gate"></a>
  <a href="https://github.com/KeremKalyoncu/ozevpn/actions/workflows/codeql.yml"><img src="https://github.com/KeremKalyoncu/ozevpn/actions/workflows/codeql.yml/badge.svg" alt="CodeQL"></a>
  <a href="https://github.com/KeremKalyoncu/ozevpn/actions/workflows/release.yml"><img src="https://github.com/KeremKalyoncu/ozevpn/actions/workflows/release.yml/badge.svg" alt="Release provenance"></a>
  <a href="https://api.reuse.software/info/github.com/KeremKalyoncu/ozevpn"><img src="https://api.reuse.software/badge/github.com/KeremKalyoncu/ozevpn" alt="FSFE REUSE"></a>
</p>

</div>

> [!NOTE]
> Pano ölçüm günündeki değerleri gösterir; güncel sonuç için rozetlere tıkla. Best Practices ve Baseline öz değerlendirmedir, diğerleri otomatik araçlardır. **Bağımsız bir sızma testi yapılmadı**; OTF Security Lab ve OSTIF’e başvuruldu. Windows dosyaları Authenticode ile imzalı değil, bu yüzden SmartScreen uyarı verebilir ([kod imzalama politikası](CODE_SIGNING_POLICY.md)).

İndirdiğin dosyayı kendin doğrula:

```powershell
# SHA-256: çıkan özet, sürümdeki OzeVPN.exe.sha256 ile aynı olmalı
(Get-FileHash .\OzeVPN.exe -Algorithm SHA256).Hash

# Derleme kanıtı (GitHub CLI): dosyanın bu depodan derlendiğini gösterir
gh attestation verify OzeVPN.exe -R KeremKalyoncu/ozevpn
gh attestation verify OzeVPN-Android-arm64.apk -R KeremKalyoncu/ozevpn
```

Android imza sertifikası (SHA-256): `05:F7:B3:D9:28:4F:B0:2B:7D:FD:E8:4A:34:5B:78:46:67:5E:93:81:6E:DD:0C:3B:17:98:44:B1:90:D7:4C:45`

Her sürümde yazılım malzeme listesi (`sbom.cdx.json`) bulunur.

<details>
<summary><b>Güvenlik önlemlerinin ayrıntısı</b></summary>

<br>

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

## Belgeler

| Belge | İçerik |
| :--- | :--- |
| [CHANGELOG.md](CHANGELOG.md) | Sürüm geçmişi |
| [CONTRIBUTING.md](CONTRIBUTING.md) | Katkı kuralları |
| [SECURITY.md](SECURITY.md) | Güvenlik açığı bildirimi ve acil kurtarma |
| [PRIVACY.md](PRIVACY.md) | Veri akışları ve anonimlik sınırları |
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | Mimari kararlar |
| [docs/THREAT-MODEL.md](docs/THREAT-MODEL.md) | Tehdit modeli |
| [docs/VERIFICATION.md](docs/VERIFICATION.md) | Windows saha doğrulama raporu |
| [docs/OPERATIONS.md](docs/OPERATIONS.md) | İşletim ve anahtar yenileme |
| [docs/INTERFACES.md](docs/INTERFACES.md) | Yerel API, komut satırı ve öteki dış arayüzler |
| [docs/DEPENDENCIES.md](docs/DEPENDENCIES.md) | Bağımlılıkların seçimi ve izlenmesi |
| [docs/DESIGN.md](docs/DESIGN.md) | Arayüz tasarım sistemi |
| [docs/ROADMAP.md](docs/ROADMAP.md) | Yol haritası |
| [GOVERNANCE.md](GOVERNANCE.md) | Roller, kararlar ve erişim |
| [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) | Topluluk kuralları |
| [THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.md) | Üçüncü parti lisansları |

<details>
<summary><b>README görsellerini güncelleme</b></summary>

<br>

Görseller elle çizilmez, [tools/readmeart](tools/readmeart) üretir. Metinler `text.go`, çizimler `art.go` içindedir. Windows ekran görüntüleri örnek veriyle alınır: ana pencere `internal/panel` içindeki `TestLook` ile, diğer ayarlar `go run ./tools/screenshots` ile (`http://127.0.0.1:7788/`) açılır.

```powershell
# metin ya da çizim değiştiyse yeniden üret
go run ./tools/readmeart

# denetim panosunu canlı sonuçlarla yenile
go run ./tools/readmeart -refresh
```

</details>

Hata ya da istek için [GitHub Issues](https://github.com/KeremKalyoncu/ozevpn/issues/new/choose). Lisans: [GPL-3.0-or-later](LICENSE).
