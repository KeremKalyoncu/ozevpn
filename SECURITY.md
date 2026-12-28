# Güvenlik Politikası, Tehdit Modeli ve Acil Kurtarma Runbook'u

## 1. Tehdit Modeli ve Savunma Katmanları
OzeVPN yalnızca yerel cihazda (`127.0.0.1:7777`) çalışan, bulut sunucusu ve telemetrisi olmayan bir masaüstü uygulamasıdır (yerel ana pencere ve yerel web paneli). Detaylı STRIDE analizi için bkz. [docs/THREAT-MODEL.md](docs/THREAT-MODEL.md) ve [PRIVACY.md](PRIVACY.md).

| Tehdit | Uygulanan Savunma |
| :--- | :--- |
| **Yerel Yetkisiz IPC / Admin LPE** | 256-bit `crypto/rand` oturum tokeni (`/auth` → `HttpOnly; SameSite=Strict` + tüm mutasyonlarda zorunlu `X-OzeVPN-Token` + `subtle.ConstantTimeCompare`) + `withRateLimit`. |
| **Harici Web Sitesinden CSRF / DNS Rebinding** | `r.Host` yalnız loopback (`127.0.0.1`/`localhost`/`::1`), `Origin` & `Sec-Fetch-Site` doğrulaması (`403`) + `slog` güvenlik kaydı. |
| **Özel Sunucu & WARP Anahtar Sızıntısı** | Windows **DPAPI** (`CryptProtectData`) + NTFS DACL, Android **AndroidKeyStore AES-256-GCM** donanım destekli şifreleme; yönetici modunda `%ProgramFiles%\OzeVPN\runtime` izolasyonu ve her açılışta bayt-bayt SHA-256 doğrulaması. |
| **Protokol Downgrade & Zayıf TLS** | Plaintext `vless://`, uzak düz metin `socks5://`, `allowInsecure=1` ve ham JSON `tls.insecure:true` reddedilir; WireGuard Post-Quantum `PresharedKey` desteklenir. |
| **Sızıntı Koruması** | Dual-stack IPv4+IPv6 TUN (`fdfe:dcba:9876::1/126`, WireGuard ile `MTU 1280` / diğerleri `MTU 1400`), tünel içi şifreli DNS, `ipconfig /flushdns`, UI WebRTC non-proxied UDP engeli. |
| **Kill Switch & Süreç Çökme Sınırları** | `fwpuclnt.dll` üzerinden yüksek ağırlıklı (`0xFFFF`) **Native WFP SubLayer** Kill Switch (mevcut Windows `Allow` kurallarını ezer; başarısız olursa fail-closed bağlantı iptal edilir). Bilinçli tasarım tercihi olarak `FWPM_SESSION_FLAG_DYNAMIC` kullanılır: tünel düşerse çıkış yalıtılır, ancak ana `OzeVPN.exe` süreci aniden çökerse kullanıcının internetsiz kilitlenmemesi için Windows BFE dinamik oturumu otomatik kapatır (ana süreç çökmesinde kalıcı sızıntı kilidi garanti edilmez). |
| **Yerel SSRF (`/api/rescue`) & DOM XSS** | Loopback/RFC1918/link-local/`.local`/`.internal` engeli; DOM'da `textContent`/`createElement` + sıkı `CSP` (`default-src 'self'`). |
| **Tedarik Zinciri & İkili Bütünlük** | `BINARY_CHECKSUMS.txt` (5 dosya: `sing-box.exe`, `tor.exe`, `lyrebird.exe`, `geoip`, `geoip6`), CI `govulncheck`, fuzzing, CycloneDX SBOM ve commit provenance (`-ldflags`). |

## 2. Acil Kurtarma Runbook'u (İnternet / Proxy / Kill Switch Takılı Kalırsa)
1. OzeVPN penceresinde **Gelişmiş → Günlük** sekmesindeki acil proxy sıfırlamaya tıkla (veya uygulamayı yeniden aç; `CleanupStaleOnBoot` otomatik temizler).
2. Uygulama hiç açılmıyorsa **Yönetici PowerShell**'de şu komutları çalıştır:
   ```powershell
   reg add "HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings" /v ProxyEnable /t REG_DWORD /d 0 /f
   netsh advfirewall set allprofiles firewallpolicy blockinbound,allowoutbound
   Get-NetFirewallRule -DisplayName 'OzeVPN-KS-*' -ErrorAction SilentlyContinue | Remove-NetFirewallRule
   ipconfig /flushdns
   ```
3. Tam kaldırma için: `OzeVPN.exe -uninstall` (veya manuel: `schtasks /Delete /TN "OzeVPN" /F`, `schtasks /Delete /TN "OzeVPN Launch" /F` ve eski sürümler için `reg delete "HKCU\Software\Microsoft\Windows\CurrentVersion\Run" /v OzeVPN /f`).

## 3. İkili Güncelleme & Rollback Koruma Prosedürü
1. Yeni resmi sürümleri yalnızca `SagerNet/sing-box` veya `dist.torproject.org` üzerinden GPG/SHA256 doğrulayarak indir.
2. Tüm 5 dosya (`sing-box.exe`, `tor.exe`, `lyrebird.exe`, `geoip`, `geoip6`) için `Get-FileHash -Algorithm SHA256` özetlerini `BINARY_CHECKSUMS.txt` ve `THIRD_PARTY_LICENSES.md` dosyalarına işle.
3. Bilinen kritik zafiyet içeren eski sürümlere geri dönüş (rollback) yasaktır; her yayın öncesi `gofmt -l .`, `go vet ./...`, `go test -race ./...`, `govulncheck ./...` ve `.\scripts\build-single-exe.ps1` zorunlu yayın kapısıdır.
4. Dağıtılan `dist\OzeVPN.exe` dosyası `dist\OzeVPN.exe.sha256`, `dist\sbom.cdx.json` ve Sigstore SLSA Build Provenance ile yayımlanır; kod imzalama politikası için bkz. [CODE_SIGNING_POLICY.md](CODE_SIGNING_POLICY.md).

## 4. Güvenlik Bildirimi & Koordineli Açıklama Politikası (Reporting & Disclosure Policy)

### Desteklenen Sürümler (Supported Versions)
| Sürüm | Güvenlik Güncellemesi |
| :--- | :--- |
| [En son yayımlanan sürüm](https://github.com/KeremKalyoncu/ozevpn/releases/latest) | Aktif olarak desteklenir |
| Daha eski sürümler | Desteklenmez (güncelleyin) |

### Güvenlik Açığı Bildirimi (Vulnerability Reporting)
Güvenlik açıklarını herkese açık Issue olarak açmayın. Lütfen GitHub'ın şifreli **Private Vulnerability Reporting** kanalını kullanın:
- **Bildirim Kanalı:** https://github.com/KeremKalyoncu/ozevpn/security/advisories/new
- **İlk Yanıt Süresi:** En geç **48 saat** içinde bildirim teyidi yapılır.
- **Koordineli Açıklama (Coordinated Disclosure):** Kritik (P0/P1) sızıntı, Kill Switch, IPC ve kriptografi açıkları öncelikli yamanır; yama yayımlanana kadar (en fazla **90 gün**) sorumlu gizlilik uygulanır.
- **Yayımlama:** Doğrulanan açıklar yama çıkınca [Security Advisories](https://github.com/KeremKalyoncu/ozevpn/security/advisories) sayfasında etkilenen sürümler ve çözümle birlikte duyurulur, `CHANGELOG.md` içinde de yazılır. Bildiren kişinin adı, kendisi aksini istemedikçe duyuruda yer alır.
