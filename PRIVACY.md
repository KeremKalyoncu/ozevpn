# OzeVPN v6 — Gizlilik Bildirimi ve Veri Akışı Şeffaflığı

## 1. Yerel Çalışma & Sıfır Telemetri
- OzeVPN'in **kendi merkezi sunucusu, kullanıcı hesabı veritabanı, analitik SDK'sı veya reklam/izleyici kütüphanesi yoktur.**
- Ana pencere ve web paneli yalnızca yerel makinede (`127.0.0.1:7777`) çalışan yerel API'yi kullanır; çekirdeğin `go.mod` dosyası sıfır üçüncü parti Go modülü içerir. Ayrı arayüz programı (`ui/`) Wails kullanır ve Microsoft Edge WebView2 ile çizilir; WebView2 bir Microsoft bileşenidir, kendi tanılama verisini Windows ayarlarına göre gönderebilir ([Microsoft açıklaması](https://learn.microsoft.com/microsoft-edge/webview2/concepts/data-privacy)).
- Web arayüzü harici CDN, font veya script yüklemez (`Content-Security-Policy: default-src 'self'`).

## 2. Harici Ağ Çağrıları ve Güven Sınırları
| Bileşen / Özellik | Kime Bağlanır? | Ne Zaman Çalışır? | Kapatılabilir mi? |
| :--- | :--- | :--- | :--- |
| **Başlangıç Ağ/Ülke Tespiti** | `https://cloudflare.com/cdn-cgi/trace` | Uygulama açılışında 1 kez (60 sn önbellekli) | **Evet** — *Gelişmiş → Ağ ve gizlilik* sekmesinde açılış sorgusu anahtarı (`disable_startup_net_probe: true`) |
| **Güncelleme Kontrolü** | `https://api.github.com/repos/KeremKalyoncu/ozevpn/releases/latest` (yalnız son sürüm etiketi okunur; giden tek bilgi `User-Agent: OzeVPN-UpdateCheck/<sürüm>` ve IP adresin) | Açılıştan ~2 dk sonra, ardından günde 1 kez; ayrıca *Gelişmiş → Günlük* ile elle | **Evet** — *Gelişmiş → Ağ ve gizlilik* sekmesinde güncelleme denetimi anahtarı (`disable_update_check: true`); elle kontrol her zaman kullanılabilir |
| **Cloudflare WARP Çıkışı** | Cloudflare Edge (Yerleşik WireGuard UDP / yedek `warp-cli`) | Yalnız kullanıcı `Bağlan` dediğinde (`hybrid_eu` veya `warp_fast`) | **Evet** — `tor_eu` veya `custom` profili seçilebilir |
| **Tor Avrupa Çıkışı** | Tor ağı (+ isteğe bağlı Snowflake WebRTC köprüsü) | Yalnız kullanıcı `Bağlan` dediğinde (`hybrid_eu` veya `tor_eu`) | **Evet** — `warp_fast` veya `custom` profili seçilebilir |
| **Şifreli DNS (DoH)** | `https://1.1.1.1` (aktif tünel outbound `detour` üzerinden) | Yalnız tünel aktifken | Özel sunucu/router yapılandırmasıyla değiştirilebilir |
| **Yol Önerisi Denetimi** | Açık olan katalog uygulamasının kendi sitesi (ör. `discord.com`), mevcut yoldan; açılmazsa servisin öteki yollarından da | Bağlıyken bir katalog uygulaması açıldığında veya bağlanırken zaten açıksa; aynı servis için en sık 2 dakikada bir | **Evet** — *Gelişmiş → Bağlantı* sekmesinde ya da *Ayarlar* altında uygulama bildirimi anahtarı (`disable_app_notify: true`) |
| **Canlı Test & Hız Ölçümü** | Discord, Roblox, Pastebin, Google, e-Devlet, Cloudflare Speed | Yalnız kullanıcı site kurtarıcıyı, erişim ya da hız testini başlattığında (ve bağlanınca tek seferlik `/api/trace` çıkış konumu kontrolü) | Manuel tetiklenir (`disable_startup_net_probe` ile otomatik trace de kapatılır) |

## 3. Anonimlik ve Sızıntı Sınırları (Dürüst Beyan)
- OzeVPN bir **sansür aşma ve trafik şifreleme aracıdır**; devlet düzeyi küresel trafik korelasyonuna karşı mutlak anonimlik garantisi vermez.
- **Tam Sistem TUN Modu (v6.3+):** Windows uygulaması artık yalnızca yönetici izniyle çift yığınlı (`IPv4 + IPv6`) sanal ağ kartı (`ozevpn0`) açarak tüm sistem trafiğini (tarayıcı, oyun UDP, uygulamalar) yakalar ve seçili moda göre yönlendirir; e-Devlet ve TR bankalar her modda tünele girmeden direkt çıkar, bu yüzden gerçek IP adresini görürler (banka listesi kapatılmadıkça). **Kill Switch** etkinleştirildiğinde WFP/Windows Güvenlik Duvarı üzerinden fail-closed koruma uygular. (Ayrı proxy-only modu v6.3'te kaldırılmıştır; yalnızca geliştirici derlemelerinde fallback olarak bulunabilir.)
- **Çıkış Sağlayıcıları:** Cloudflare WARP veya üçüncü parti özel sunucu kullanıldığında çıkış trafiği o sağlayıcının politikasına tabidir.

## 4. Yerel Veri ve Log Saklama (Retention)
- `ozevpn.json` içindeki `custom_server` alanı Windows **DPAPI** (`CryptProtectData`) ile kullanıcıya özel şifrelenir ve NTFS DACL ile yalnızca mevcut kullanıcı + `SYSTEM` + `Administrators` erişimine kısıtlanır.
- `bin/sing-box.log` ve `bin/tor.log` yeniden başlatmada silinmez, bir önceki günlük `.1` uzantısıyla saklanır; her günlük, `.1` kopyasıyla birlikte **en fazla 2 MB** tutar. `sing-box` yalnızca `warn` düzeyinde log tutar (ziyaret edilen site listesi saklanmaz) ve dosya izinleri sahibiyle kısıtlanır.
- `ozevpn.log` ve `ozevpn.log.1` (ayar dosyasının klasörü, kurulu sürümde `%LOCALAPPDATA%\OzeVPN`; her biri **en fazla 1 MB**, yalnız sahibi, `SYSTEM` ve `Administrators` okuyabilir) uygulamanın olay günlüğüdür ve hiçbir yere gönderilmez.
  - **İçerir:** saat; uygulama açılış/kapanış ve sürümü; bağlanma, bağlantı kesme ve hata türü (ör. `timeout`); bağlantı modu ve profil; seçilen WARP ucunun gecikmesi ve veri merkezi kodu (ör. `IST`, yaklaşık bölgeni gösterebilir); sing-box/Tor kapanma ve yeniden başlatmaları; uyku, uyanma ve ağ değişimi; açtığın katalog uygulamasının veya yol önerisi verilen servisin adı (ör. `discord`); Discord sesli görüşmesinin ne zaman başladığı, bittiği, yanıt alamaz hale geldiği ve düzeldiği, süresi ve gittiği yol (tünel, Tor, direkt); tünelin tümünde yanıt kesilmesi; sing-box'ın hata sayıları (tür ve adet, ör. `dns` 3).
  - **Nasıl anlaşılır:** bağlıyken sing-box'ın yalnız bu bilgisayardan erişilen (`127.0.0.1`) bağlantı listesi 2 saniyede bir okunur; dışarıya ek istek gönderilmez. Liste adres ve uygulama yolu da içerir, ancak bunlar günlüğe yazılmaz.
  - **Asla içermez:** ziyaret edilen alan adları, IP adresleri, kullanıcı adı, dosya yolları, anahtarlar ve serbest metin. Günlüğe yalnız izin verilen alanlar yazılır.
- Kurulum sihirbazı, desteklenen uygulamaların yüklü olup olmadığını bilinen klasörlere ve açık süreçlere bakarak bulur. Yalnız katalog adı (ör. `steam`) döner; yol ve dosya adı tutulmaz, hiçbir yere gönderilmez.
- Yeni pencerenin WebView2 verisi `%LOCALAPPDATA%\OzeVPN\webview` klasöründedir; görünüm tercihleri (tema, sade/gelişmiş) burada saklanır.
- `bin/sing-box-active.json` bağlantı kesildiğinde diskten otomatik silinir.
- Tüm yerel verileri tek komutla kaldırmak için: `OzeVPN.exe -uninstall`.
