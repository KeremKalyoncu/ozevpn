# Yeni arayüz planı

Durum: 2026-12-26, onaylandı (ayrı arayüz programı, Wails v3.2.0). Ana amaç: **her uygulama, çalışan en kolay
yoldan çıksın; neyin nereden çıktığı tek bakışta görülsün.** Yol yalnız önerilir, sorulmadan değiştirilmez.

## 1. Mimari

```
OzeVPN.exe (yönetici)                         OzeVPN-UI.exe (yöneticisiz, yalnız pencere açıkken)
  tepsi, sing-box, Tor, Kill Switch             WebView2 penceresi
  127.0.0.1:<port> yerel API   <──── HTTP ────  süreç içi vekil (proxy): oturum anahtarını ekler
  arayüz dosyaları (web/app)                    sayfa dosyalarını da çekirdekten alır
```

| Karar | Neden |
|---|---|
| Arayüz ayrı program | Pencere kapanınca süreç biter, RAM bugünküne döner. VPN arayüzden etkilenmez. |
| `OzeVPN.exe` dış modül almaz | Wails yalnız `ui/go.mod` içinde. |
| Sayfa dosyaları çekirdeğin içinde (`web/app`) | Ekran ile API her zaman aynı derlemeden gelir; sürüm uyuşmazlığı olamaz. |
| Arayüz programı çekirdeğe gömülü | Tek dosyalık güncelleme ikisini birlikte değiştirir. |

## 2. Güvenlik

| Risk | Önlem |
|---|---|
| Oturum anahtarının komut satırında görünmesi | Anahtar parametre olarak verilmez; arayüz `%LOCALAPPDATA%\OzeVPN\.ozevpn_token` dosyasını okur (yalnız kullanıcı, SYSTEM, Administrators). |
| Anahtarın sayfa koduna geçmesi | Anahtar Go tarafında kalır; vekil her `/api/` isteğine `X-OzeVPN-Token` ekler. |
| Portu başka programın tutması | Anahtar gönderilmeden önce `/api/healthz` sorulur, `app` alanı `ozevpn` olmalı. |
| Sayfanın tehlikeli uç çağırması | Vekil yalnız bölüm 4'te "Aşama" sütunu açılmış uçları geçirir (izin listesi); gerisi 403. |
| Web içeriğinin yönetici olarak çalışması | Arayüz `winapi.StartUnelevated` ile masaüstü kullanıcısının yetkisiyle açılır. |
| Arayüz exe'sinin değiştirilmesi | Çekirdek onu `Program Files\OzeVPN\runtime\<özet>` altına çıkarır ve SHA-256 ile doğrular (mevcut `internal/embedded`). |
| Dışarıdan içerik yüklenmesi | Çekirdeğin CSP başlığı vekilden aynen geçer (`default-src 'self'`); dış bağlantı, CDN, web yazı tipi yok. |
| Geçersiz Host / CSRF | Çekirdek kuralları değişmez. Vekil `Host`'u çekirdek adresi yapar, `Origin`, `Sec-Fetch-Site`, `Referer`, `Cookie` başlıklarını siler. Vekil ağ portu açmaz; yalnız kendi penceresinden ulaşılır. |

Değişmeyen sınır (bugün de böyle): aynı Windows kullanıcısıyla çalışan zararlı bir program anahtar dosyasını okuyup
yerel API'yi kullanabilir. Bu plan bunu ne açar ne kapatır.

Açık nokta: UAC'de **başka** bir yönetici hesabı girilirse `StartUnelevated` çalışmaz. O durumda bugünkü yerel
pencere açılır.

## 3. Bağlantı ve yaşam döngüsü

| Olay | Davranış |
|---|---|
| Adres | `ozevpn.json` içindeki `listen_addr` (varsayılan `127.0.0.1:7777`, yedek port seçilmiş olabilir). |
| Açılış | Tepsi ya da ikinci `OzeVPN.exe` → çekirdek arayüzü başlatır. Açıksa yeni süreç öne getirip çıkar (tek örnek). |
| Sorgulama | `status` 2 sn, `services/running` 5 sn, `trace` yalnız durum değişince. Pencere görünmezken sorgu durur. |
| Çekirdek yanıt vermiyor | Ekranda "OzeVPN'e ulaşılamıyor"; 3 başarısız denemeden sonra arayüz kapanır. |
| Güncelleme | `healthz.version` arayüzün sürümünden farklıysa arayüz kapanır; yeni çekirdek kendi arayüzünü açar. |
| Simge durumunda 5 dakika | Arayüz sessizce kapanır; süren test varsa bitmesini bekler. |
| İlk kapatma | Bir kez: "OzeVPN arka planda çalışıyor. Bağlantın açık." (mevcut `tray_hint_shown`). |
| WebView2 yok ya da açılamıyor | Bugünkü yerel pencere açılır. |

## 4. API sözleşmesi

Uçların tamamı **zaten var**; bu plan hiçbirinin adını, isteğini ya da yanıtını değiştirmez. Kaynak:
`internal/server/server.go`. Kimlik: `/api/healthz` dışında her uç oturum anahtarı ister; değiştiren istekler
(POST) yalnız başlıktaki anahtarı kabul eder. Gövde sınırı 1 MB. Hata biçimi: `{"error": "..."}`.

| Uç | Ne için | Sınır | Aşama |
|---|---|---|---|
| `GET /api/healthz` | Kimlik ve sürüm: `ok, app, version, running` | — | 1 |
| `GET /api/status` | `state` (`Disconnected`/`Connecting`/`Connected`), `uptime_sec, down_bps, up_bps, last_error, exit_country, kill_switch_active, lan_share_addr` | — | 1 |
| `POST /api/connect` | Bağlan; yanıt `logs, status` (3 dakikaya kadar sürebilir) | 10 / 10 sn | 1 |
| `POST /api/disconnect` | Kes | — | 1 |
| `GET /api/services` | `id, name, routes, suggested, blocked_in` | — | 1 |
| `GET /api/services/running` | `running: [id]` | aynı anda 2 | 1 |
| `GET /api/config` | Ayarlar (özel sunucu gizlenmiş) | — | 1 |
| `POST /api/config` | **Tüm nesne** yazılır; bilinmeyen alan reddedilir | — | 1 |
| `POST /api/reload` | Yol değişikliğini çalışan tünele uygula | — | 1 |
| `GET /api/trace` | Sitelerin gördüğü ülke ve IP: `loc, ip, via_tor` | aynı anda 2 | 1 |
| `POST /api/rescue` | `{domain, add_to_eu}` → `recommended, paths[]` | aynı anda 2 | 2 |
| `GET /api/probe` | Erişim ve web gecikmesi | aynı anda 2 | 2 |
| `GET /api/speedtest` | İndirme, ping, titreme | aynı anda 1 | 2 |
| `GET /api/tor/countries` | Çıkış ülkeleri | — | 2 |
| `POST /api/new-identity` | Yeni Avrupa IP (bağlıyken) | — | 2 |
| `POST /api/emergency-reset` | Proxy sıfırla (onay sorulur) | — | 2 |
| `GET /api/export/openwrt`, `GET /proxy.pac` | Router ve PAC dosyaları | — | 2 |
| `GET /api/update/status`, `GET /api/update/check`, `POST /api/update/apply` | Güncelleme | check 6 / dk, apply 1 | 3 |
| `GET /api/install/status`, `POST /api/install/setup` | Kurulum sihirbazı, açılışta başlatma | — | 3 |
| `GET /api/netinfo`, `GET /api/metrics` | Ağ bilgisi, tanılama | — | 2 |
| `GET /api/apps/installed` (yeni) | Kurulu katalog uygulamaları; yalnız kimlikler, yol ya da dosya adı yok | aynı anda 2 | 4 |
| `POST /api/shutdown` | Ayarlardan uygulamayı kapat (onay sorulur) | — | 2 |
| `POST /api/relaunch-admin` | Arayüz kullanmaz | — | hiç |

### Uyum kuralları

1. Ayar yazarken: `GET /api/config` → yalnız ilgili alanı değiştir → nesnenin **tamamını** `POST` et. Eksik alan
   gönderilirse o ayar sıfırlanır.
2. Yol değişiminde sıra: `config` yaz, sonra `reload`. Her `reload` sing-box'ı yeniden başlatır; seçim 0,7 sn
   bekledikten sonra uygulanır.
3. Ekran yalnız `routes` içinde dönen yolları gösterir; liste koda yazılmaz (katalog güncellenebilir).
4. Bilinmeyen `state` ya da alan hata sayılmaz.
5. Aynı anda web paneli ya da tepsi de ayar yazarsa son yazan kazanır (bugün de böyle).

6. Seçim zaten kayıtlı yolla aynıysa hiçbir şey yazılmaz ve `reload` çağrılmaz.

Otomatikteki uygulamalar ayrı bir **Otomatik** şeridinde gösterilir: nereden çıkacakları bağlantı moduna ve siteye
göre değiştiği için belirli bir şeride konmaz.

### Sade ekranın yerel tercihi

Panelde hangi uygulamaların görüneceği yalnız arayüzün `localStorage` alanında tutulur. Ayar şeması değişmez.

## 5. Ekran → veri

| Ekran öğesi | Kaynak | Durumu |
|---|---|---|
| Bağlantı durumu, süre, ülke | `status`, `trace` | hazır |
| Şeritler ve uygulamalar | `services`, `config.service_routes` | hazır |
| Yeşil "açık" noktası | `services/running` | hazır |
| "Engelli" etiketi | `services.blocked_in` | hazır |
| Yol önerisi | `services.suggested` (ms değeri gösterilmez) | hazır |
| Ölçülmüş yol önerisi (ms) | `rescue`, servisin alan adıyla | aşama 2 |
| Gelişmiş: bağlantı, siteler, ağ, motor | `config` alanları + yukarıdaki uçlar | hazır |
| Dil | `config.language` | hazır |

### Yeni uç ya da alan isteyenler (her biri ayrı onay ister, henüz yapılmayacak)

| İstek | Gereken |
|---|---|
| Sihirbazda yüklü uygulamaları bulma | yeni uç |
| "Sorunu kendisi arasın" adım adım tanı | yeni uç |
| Günlük sekmesinde kalıcı günlük | yeni uç (kişisel veri ayıklanmalı) |
| Bildirim sesi, tam ekranda susturma | yeni ayar alanları |
| Kendi bildirim penceremiz | çekirdekte yerel Win32 pencere (arayüz kapalıyken de çıkmalı); yeni bağımlılık yok |

## 6. Aşamalar

| # | İş | Biter sayılır | Geri alma |
|---|---|---|---|
| 1 | Sade ekran, sahte çekirdekle; `ui/` programı | Testler geçer, ekran TR/EN çalışır | Dal silinir; ürün değişmez |
| 2 | Gelişmiş sekmeler, ayarlar, site kurtarıcı | Web panelindeki her ayar karşılanır | Web paneli yerinde |
| 3 | Sihirbaz, güncelleme; çekirdek arayüzü açar, exe gömülür | Kurulum ve tek tık güncelleme denenmiş | Yerel pencere yedek kalır |
| 4 | Kendi bildirimleri; eski pencere ve panel kaldırılır | Bir sürüm sorunsuz | Önceki sürüm |

Aşama 3'te ayrıca: `build-single-exe.ps1`, SBOM, `THIRD_PARTY_LICENSES.md`, kod imzalama, `README`.

## 7. Test

- Çekirdek: `/app/` dosyaları, bütçe (`web/app` en çok 150 KB), mevcut testler.
- Vekil: izin listesi, anahtar ekleme, silinen başlıklar, yabancı program portta iken anahtar gitmemesi.
- Sayfa mantığı: `node --test` (yol hesaplama, ayar nesnesinin korunması, TR/EN anahtar eşitliği).
- Elle: sürükle-bırak, WebView2 olmayan makine, simge durumunda kapanma.
- Geliştirme her zaman `tools/uidev` sahte çekirdeğiyle yapılır; çalışan VPN'e dokunulmaz.
