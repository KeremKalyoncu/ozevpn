# OzeVPN v6 — Operasyon, SLO ve Kurtarma Rehberi

## 1. İstemci Hizmet Düzeyi Hedefleri (SLO)

| Metrik | Hedef (SLO) | Ölçüm Yöntemi |
| :--- | :--- | :--- |
| **Hot-Reload Süresi (`/api/reload`)** | `< 1.0 sn` (p95) | `tools/bench` / `ReloadRouting` |
| **Güncellemede `-takeover` Geçişi** | `< 2.5 sn` | Canlı E2E handoff ölçümü |
| **`sing-box` Çökme Toparlanması (Watchdog)** | `≤ 10 sn` (ilk yeniden başlatma 5 sn) | `GET /api/metrics` → `watchdog_restarts` |
| **`Tor` Çökme Toparlanması (Watchdog)** | `≤ 35 sn` (bootstrap dahil) | `GET /api/metrics` → `tor_restarts` |
| **Boşta Bellek Kullanımı (`OzeVPN.exe`, özel bellek)** | `< 60 MB`; ana pencere açıkken `< 80 MB` | Görev Yöneticisi / `Get-Process` → `PrivateMemorySize64` (ölçülen: 58,6 MB v6.5.0; pencere yaklaşık 15 MB ekler) |
| **Ağ Değişiminden Sonra Toparlanma** | `≤ 10 sn` | `ozevpn.log`: `net_change` → `tunnel_restart reason=net_change` (taklit değişimle ölçülen: 3,7-6,3 sn) |
| **Acil Kurtarma Süresi (RTO — Proxy + Kill Switch)** | `< 3 sn` | `POST /api/emergency-reset` veya tek satır PowerShell |
| **Ayar Kurtarma (RPO — Bozuk `ozevpn.json`)** | Sıfır veri kaybı (`.corrupt.bak` yedek) | `config.NewStore` otomatik yedekleme |

## 2. Yerel Gözlemlenebilirlik Uç Noktaları
- `GET /api/healthz` — Kimlik gerektirmeyen hafif liveness/readiness yanıtı (`ok`, `ready`, `running`, `singbox_alive`, `tor_alive`, `build_commit`, `build_date`).
- `GET /api/metrics` *(oturum tokeni gerekir)* — Atomik sayaçlar (`connects`, `disconnects`, `reloads`, `config_updates`, `security_blocks`, `watchdog_restarts`, `tor_restarts`, `uptime_sec`).

- `%LOCALAPPDATA%\OzeVPN\ozevpn.log` — Olay günlüğü (bağlanma, kopma, sing-box/Tor kapanmaları, ağ değişimi). `child_exit cause=unexpected` çökmeyi, `net_change` olmadan görülen `tunnel_recovered` ise modem ya da operatör tarafındaki kesintiyi düşündürür. İçeriği: [PRIVACY.md](../PRIVACY.md).

## 3. Anahtar Rotasyonu & Olay Müdahalesi (Runbook)
1. **Özel Sunucu Anahtar İhlali (VLESS / WireGuard):**
   - Diğer ayarlar → Ağ & Gelişmiş → Özel Sunucu Bağlantısı → kayıtlı anahtarı sil (`clear_custom_server: true`).
   - VPS üzerinde eski peer'ı hemen iptal et: `wg set wg0 peer <ESKI_PUBKEY> remove`.
   - Yeni anahtar çifti (`wg genkey` + `wg genpsk`) üretip yeniden kaydet.
2. **Kill Switch Kilitli Kalırsa (Uygulama Çökmesi Sonrası Acil İnternet Kurtarma):**
   - Uygulamayı açıp **Diğer ayarlar → Araçlar → Proxy Sıfırla (Acil)** seçeneğine tıkla (veya `OzeVPN.exe -uninstall`).
   - Uygulama hiç açılmıyorsa Yönetici PowerShell'de şu iki komutu çalıştır:
     ```powershell
     netsh advfirewall set allprofiles firewallpolicy blockinbound,allowoutbound
     Get-NetFirewallRule -DisplayName 'OzeVPN-KS-*' -ErrorAction SilentlyContinue | Remove-NetFirewallRule
     ```
3. **Tam Temiz Kaldırma (Uninstall):**
   - `OzeVPN.exe -uninstall` — Görev Zamanlayıcı görevlerini (`\OzeVPN`, `\OzeVPN Launch`), eski başlangıç kaydını (`HKCU\...\Run\OzeVPN`), Masaüstü kısayolunu, Windows Sistem Proxy'yi, Kill Switch kurallarını ve `%LOCALAPPDATA%\OzeVPN` çalışma verilerini temizler.
4. **Servis kataloğunu yayımlama (imzalı uzak katalog):**
   - Özel anahtar yalnız bakımcının bilgisayarında durur (`%USERPROFILE%\.ozevpn-keys\catalog-signing.key`); CI'a ve depoya girmez. Açık anahtar `internal/catalog/pubkey.txt` ile uygulamaya derlenir; dosya boşken uygulama hiç katalog indirmez.
   - İlk kurulum (bir kez): `go run ./cmd/catalog-sign -genkey`, ardından `pubkey.txt` commit edilip yeni sürüm yayımlanır. Özel anahtarı yedekle: kaybolursa yeni anahtar ancak yeni bir uygulama sürümüyle dağıtılabilir.
   - Her güncelleme: `go run ./cmd/catalog-sign -export catalog/catalog.json` (ilk kez ya da yerleşik katalogdan başlamak için), dosyayı düzenle, `version` değerini artır (`yyyymmddNN`), `go run ./cmd/catalog-sign catalog/catalog.json` ile imzala, `catalog/catalog.json` ve `.sig` dosyasını `main` dalına gönder. Uygulamalar günde bir kez `raw.githubusercontent.com` üzerinden çeker.
   - Uygulama yalnız imzası geçerli, `ValidateCatalog` denetiminden geçen ve sürümü çalışandan yüksek kataloğu kullanır; reddedilen katalog `catalog_update_failed` (WARN) olarak loglanır, son geçerli katalog kalır.
   - Özel anahtar sızarsa: `pubkey.txt` boşaltılıp yeni `-genkey` ile yeni sürüm yayımlanır; eski sürümler sızan anahtara güvenmeye devam eder, bu yüzden kullanıcılara güncelleme duyurulur.
