# OzeVPN — Mimari Karar Kaydı (ADR)

## ADR-001: Tek Binary Go Monoliti + Gömülü Vanilla Web UI
- **Karar:** Electron/Chromium yerine Go standart kütüphanesi + `//go:embed web/*` kullanıldı.
- **Gerekçe:** Düşük RAM kullanımı, `<200 ms` başlangıç süresi, `0` üçüncü parti Go/npm bağımlılığı (sıfır tedarik zinciri şişkinliği).

## ADR-002: `sing-box` 1.14+ Hibrit Yönlendirme (Yerleşik WARP WireGuard + Avrupa Tor + Direkt TR/4K Bypass)
- **Karar:** Tüm trafik yerel `sing-box 1.14+` çekirdeğinden geçer; TR resmi (`.gov.tr`/`.edu.tr`), bankalar ve engelsiz 4K video/indirme CDN'leri `direct` çıkar; Roblox, Discord ve genel internet yerleşik Cloudflare WARP WireGuard (`warp-fast`, tam TCP+UDP) üzerinden; AB konumu gerektiren siteler (`paypal.com`, `booking.com`, `wattpad.com`, özel kullanıcı listesi) yalnızca TCP olarak `tor-eu` (`DE/NL/BG/RO/AT`) üzerinden akar.
- **Gerekçe:** Hem oyun/ses UDP uyumluluğu ve yüksek hız korunur hem de bölgesel/engelli siteler tek tıkla açılır.

## ADR-003: Her Zaman Yönetici (TUN) — Bir Kez Onay, Görev Zamanlayıcı ile Başlatma
- **Karar (v6.3):** Windows uygulaması yalnız yönetici olarak çalışır; `sing-box` her zaman çift yığınlı (`IPv4+IPv6`) TUN sanal ağ kartı (`ozevpn0`, WireGuard ile `MTU 1280`, diğer profillerde `MTU 1400`) açar. Yönetici olmadan başlatılan `OzeVPN.exe` bir *başlatıcıdır*: çalışan örneği gösterir, yoksa `\OzeVPN Launch` görevini (`HighestAvailable`, tetikleyicisiz) çalıştırır, görev yoksa bir kez UAC sorar; reddedilirse uyarıp çıkar. Görevler yalnız Program Files altındaki (yönetici korumalı) exe'yi başlatır; görev XML'i de oraya yazılır. `OzeVPN-Setup.exe` görevi ve motor dosyalarını kurulum sırasında (zaten yönetici iken) hazırlar. Panel penceresi Explorer'ın belirteciyle **yöneticisiz** açılır.
- **Gerekçe:** Önceki "proxy modu / tüm sistem modu" ikiliği ilk kullanıcıyı karıştırıyor, Program Files kurulumunda motoru açamıyor ve güncellemeyi engelliyordu. Tek mod: her zaman tam koruma, ilk onaydan sonra sıfır soru.
- **Takas:** Yönetici izni olmayan bilgisayarlarda (ör. iş bilgisayarı) Windows sürümü çalışmaz; Android etkilenmez. Geliştirici derlemesi (`go run`) bu kapıdan muaftır.

## ADR-004: Tek Kaynaklı `BuildSingBoxConfig` + Ön Doğrulamalı Hot-Reload
- **Karar:** `Start()` ve `ReloadRouting()` aynı `BuildSingBoxConfig()` fonksiyonunu kullanır, başlatmadan önce resmi `sing-box check` ile doğrular ve `engine_test.go` içinde 36 kombinasyonluk matrisle sürekli test edilir.
- **Gerekçe:** Yapılandırma sapmasını (drift) ve bozuk config başlatmayı önler.

## ADR-005: Dual-Stack IPv6 TUN + DoH Tünel Detour + OS DNS Önbellek Temizliği
- **Karar:** `tun-in` içine IPv6 CIDR (`fdfe:dcba:9876::1/126`) + dinamik MTU (`1280` WireGuard / `1400` diğerleri) eklendi; `dns-doh` aktif tünel outbound'una `detour` edildi; `dns-direct` düz UDP yerine şifreli HTTPS (`1.1.1.1`) yapıldı; bağlantı geçişlerinde `ipconfig /flushdns` çalıştırılır ve UI penceresinde `--force-webrtc-ip-handling-policy=disable_non_proxied_udp` uygulanır.
- **Gerekçe:** Çift yığınlı Windows hostlarda native IPv6 sızıntısını ve ISP DNS/WebRTC sızıntılarını kapatır.

## ADR-006: 256-Bit Oturum IPC Tokeni + Windows DPAPI + NTFS DACL
- **Karar:** `127.0.0.1:7777` kontrol API'si her başlangıçta üretilen 256-bit `crypto/rand` tokeni (`HttpOnly; SameSite=Strict` + `X-OzeVPN-Token`) ile korunur (`-takeover` geçişinde DACL-korumalı `.ozevpn_token` ile devralınır). `custom_server` ve yerleşik WARP WireGuard özel anahtarları Windows DPAPI ile şifrelenir; config, runtime ve log dosyaları `secfs` ile yalnızca sahip + `SYSTEM` + `Administrators` erişimine kısıtlanır.
- **Gerekçe:** Ayrı Windows Servisi karmaşıklığına girmeden çok kullanıcılı Windows makinelerde yerel IPC/LPE ve özel anahtar okuma risklerini kapatır.

## ADR-007: Opsiyonel Windows Firewall/WFP Fail-Closed Kill Switch + Çift Watchdog
- **Karar:** Yönetici (`Oyun TUN`) modunda isteğe bağlı olarak `OzeVPN-KS-*` allowlist + `blockoutbound` (WFP tabanlı Windows Güvenlik Duvarı) kilidi kurulur; `watchdogLoop` hem `sing-box` hem `tor` süreçlerini üstel backoff ile izler ve `WM_POWERBROADCAST` uyku/uyanma olaylarını yakalar.
- **Gerekçe:** `CGO=0` tek-ikili sadeliğini koruyarak tünel kopması, çökme ve Hot-Reload anlarında fail-closed koruma ve tek komutluk acil kurtarma sağlar.

## ADR-008: Yerleşik Saf-Go Cloudflare WARP WireGuard (`internal/warp/wg_native.go`)
- **Karar:** Harici `warp-cli` zorunluluğu ve SOCKS5 UDP eksikliğini (Roblox Error 279 / Discord Voice UDP) aşmak için Go `crypto/ecdh` (X25519) ile doğrudan Cloudflare WARP cihaz kaydı yapılır, UDP uç noktaları gerçek `sing-box` tünelleme ile doğrulanır ve `MTU 1280` + `25s` keepalive ile bağlanır.
- **Gerekçe:** Harici istemci kurmadan tam Layer-3 TCP+UDP oyun tüneli sağlar; UDP engellenen ağlarda `warp-cli` veya Tor yedeğine düşer.

## ADR-009: Modüler Mimari (SRP + DIP), Yerel ES Modül Web Paneli (TR/EN) ve Uygulama Bazlı Split-Tunneling
- **Karar:** `internal/engine/manager.go` tek sorumluluk ilkesiyle `manager.go`, `exits.go`, `tor.go`, `watchdog.go` ve `domains.go` dosyalarına ayrıldı; `internal/server` katmanı `ConfigStore` ve `TunnelEngine` consumer-side arayüzlerine bağlandı (`internal/server/interfaces.go`). Web arayüzü (`web/app.js`) harici derleyici/npm eklemeden tarayıcının yerel ES modüllerine (`web/js/*.js`) bölündü, tam TR/EN dil desteği (`i18n.js`) ve Windows uygulama bazlı split-tunneling (`custom_bypass_apps` → `process_name: direct`) eklendi.
- **Gerekçe:** Sıfır dış bağımlılık ve tek-binary sadeliği korunurken kod tabanının test edilebilirliği (bellek içi fake store/engine testleri + `node --test` UI testleri) ve uluslararası/oyuncu kullanılabilirliği artırıldı.

## ADR-010: Bellek Tasarrufu (Lazy Tor + `GOMEMLIMIT`/`GOGC`) ve Modern QUIC/Mux Taşıma Katmanı
- **Karar:** `hybrid_eu` modunda ülke seçili değilken `tor.exe` başlangıçta çalıştırılmaz; `lazyTorProxy` ilk AB-kilitli domain isteğinde Tor'u uyandırır ve 15 dk boşta kalınca kapatır. `OzeVPN.exe` (`32 MiB`) ve alt süreç `sing-box.exe` (`GOMEMLIMIT=48MiB`, `GOGC=50`) yumuşak bellek tavanlarıyla çalışır. Özel sunucularda `hysteria2://`, `tuic://` (QUIC BBR/Brutal), VLESS için opsiyonel `?mux=1`/`?tfo=1` ve yapılandırılabilir WireGuard/TUN MTU (`1280/1360/1400/1420`) eklendi.
- **Gerekçe:** Boşta RAM tüketimini önemli ölçüde düşürür ve kayıplı/sansürlü hatlarda `ssthresh` düşüşüne karşı modern QUIC/BBR taşıma seçenekleri sunar.

## ADR-011: Yerel Ana Pencere (Saf Go + Win32), Gelişmiş Ayarlar Web Panelinde
- **Karar:** `internal/panel`, uygulama sürecinin içinde standart Win32 denetimleriyle ana pencereyi açar ve web paneliyle aynı yerel API'yi kullanır. Kurulum sihirbazı, güncelleme bildirimi ve diğer ayarlar web panelinde kalır; pencere açılamazsa da web paneli açılır. İkinci kez başlatılan `OzeVPN.exe`, çalışan örneğe tepsi penceresi üzerinden "paneli aç" iletisi gönderir (`tray.AskOpenPanel`); eski sürüm yanıt vermezse web panelini açar.
- **Gerekçe:** Aynı ekran Edge'de 11 süreç ve yaklaşık 332 MB özel bellek tutuyordu; yerel pencere açıkken sürece yaklaşık 15 MB ekler (2026-12-24 ölçümü; ilk, stok denetimli sürüm yaklaşık 2 MB ekliyordu, fark Direct2D/DirectWrite ve pencere resminden gelir). Dış modül gerekmez.
- **Ayrıntı:** Her yol değişikliği sing-box'ı yeniden başlattığı için seçim 0,7 saniye bekledikten sonra uygulanır; ok tuşlarıyla listede gezmek bağlantıyı tekrar tekrar kesmez.
- **Çizim:** Pencerenin tek resmi Direct2D/DirectWrite ile bellekte çizilir, gerçek Win32 denetimleri (düğme, açılır liste, metin) kendi parçasını oradan kopyalar. Böylece klavye, odak ve ekran okuyucu desteği Windows'tan gelir, titreme olmaz, yazı her ölçekte keskindir. Çizim yazılımla yapılır; ekran kartı sürücüsü sürece yüklenmez.
