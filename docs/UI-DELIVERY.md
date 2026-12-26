# Yeni arayüz: uygulama planı

Tasarım ve API sözleşmesi [UI-PLAN.md](UI-PLAN.md) belgesindedir; bu belge neyin, hangi sırayla yapılacağını ve ne
zaman bitmiş sayılacağını söyler. Görsel hedef: `dist/taslak/arayuz.html` (git dışında).

## 1. Genel hedef

`OzeVPN.exe` tek dosya olarak derlenir; açıldığında yeni arayüzü gösterir; bugünkü her işlev yeni arayüzde vardır;
pencere kapanınca arayüz süreci biter; her şey Türkçe ve İngilizcedir; testler geçer.

## 2. Her aşamada geçerli kurallar

| Konu | Kural |
|---|---|
| Canlı VPN | Kurulu OzeVPN'e, TUN'a, proxy'ye, güvenlik duvarına dokunulmaz. `OZEVPN_LIVE` / `OZEVPN_E2E` testi çalıştırılmaz. Geliştirme `tools/uidev` iledir. |
| Git | Dal `ozellik/yeni-arayuz`. Her aşama en az bir commit (Conventional Commits). `--force`, `--no-verify` yok. |
| Bağımlılık | Kök `go.mod` bağımlılıksız kalır; yeni bağımlılık yalnız `ui/`'de Wails v3.2.0. Başkası gerekirse durulur. |
| API | Mevcut uçlar değişmez. Yeni uç ya da alan yalnız bölüm 5'te onaylananlar. |
| Metin | Her yazı TR ve EN; anahtar eşitliği testle korunur. Teknik hata metni kullanıcıya başlık olarak gösterilmez. |
| Erişilebilirlik | Her iş klavyeyle yapılır; sürükleme için düğme karşılığı; odak görünür; `prefers-reduced-motion`. |
| Güvenlik | UI-PLAN bölüm 2. Vekil izin listesi yalnız kullanılan ucu içerir; her eklemenin testi vardır. |
| Bellek | Animasyon yalnız `transform`/`opacity`; web yazı tipi, CDN, çatı yok; `web/app` en çok 150 KB. |
| Test | Yeni davranışın testi aynı aşamada yazılır; test zayıflatılmaz. |
| Takılma | Aynı soruna 3 farklı yol başarısızsa iş park edilir, rapora yazılır, bağımsız işe geçilir. |
| Kayıt | Her aşama sonunda `PROGRESS.md` güncellenir ve bu belgedeki kutu işaretlenir. |

### Her aşamanın kapanış denetimi

```
gofmt -l .                      # boş
go vet ./...  && go test ./...
node --test tools/webtest/web.test.mjs tools/webtest/app.test.mjs
cd ui && go vet ./... && go test ./... && go vet -tags uidebug ./...
uçtan uca: tools/uidev + gerçek WebView2 penceresi, TR ve EN, hata günlüğü boş
ekran görüntüleri 900px ve 420px; kendi farkımı okuma
```

`go test ./...` içindeki bazı testler Windows proxy ayarını kapatıyor (TODO.md). VPN bağlıyken yalnız etkilenmeyen
paketler çalıştırılır; hangileri atlandıysa rapora yazılır.

## 3. Aşamalar

### A0. Hazırlık
- [x] Başlangıç test durumu kaydedilir (önceden kırık olan ayrı tutulur).
- [x] Uçtan uca sürücü depoya alınır (`tools/webtest/ui-e2e.mjs`), tek komutla çalışır.
- Bitti: tek komut 15/15 geçiyor.

### A1. Kabuk ve gezinme
- [x] Sade / Gelişmiş geçişi, ayarların pencere içinde yakınlaşarak açılması, bildirim kartları, onay penceresi.
- [x] Tema (sistem, koyu, açık), dil, klavye kısayolları (Alt+C, Alt+T, `/`, Escape).
- Bitti: klavyeyle her ekrana gidilip dönülüyor; odak doğru yere dönüyor.

### A2. Gelişmiş sekmeler (eşitlik tablosu, bölüm 4)
- [x] Bağlantı, Uygulamalar, Siteler, Ağ ve gizlilik, Motor ve router, Günlük.
- Bitti: tablodaki her satır yeni ekranda var, sahte çekirdekte yazdığı değer `GET /api/config` ile doğrulanıyor.

### A3. Akışlar
- [x] Site kurtarıcı, erişim ve hız testi, ölçülmüş yol önerisi, bağlanamadı ekranı (adım adım: mevcut uçlarla),
      acil proxy sıfırlama, güncelleme.
- Bitti: her akışın yükleniyor, boş, hata ve başarı durumu testli.

### A4. İlk açılış sihirbazı
- [x] Hoş geldin, izinler (gerekçeli), uygulamaları bulma, panel seçimi, yol önerisi, hazır.
- Bitti: temiz ayar klasöründe sihirbaz açılıyor, bitince bir daha açılmıyor, her adım atlanabiliyor.

### A5. Bildirimler
- [x] Sağ altta kendi bildirim penceremiz (çekirdekte yerel Win32, arayüz kapalıyken de), ses ve tam ekranda
      susturma ayarları, ilk kapatmada tepsi ipucu.
- Bitti: sahte olaylarla gösterilip ekran görüntüsü alınıyor; Windows bildirimi yedek olarak kalıyor.

### A6. Tek dosya ve entegrasyon
- [x] `build-single-exe.ps1` arayüz exe'sini derleyip çalışma zamanı arşivine koyar (SHA-256 doğrulamalı).
- [x] Çekirdek arayüzü yöneticisiz açar; açıksa öne getirir; açılamazsa yerel pencereye düşer.
- [x] Güncelleme devrinde eski arayüz kapanır; `-quit`, kaldırma ve Çıkış arayüzü de kapatır.
- [x] Simge durumunda 5 dakika kapanma (süren testte bekler).
- [x] CI ve release iş akışı, SBOM, `THIRD_PARTY_LICENSES.md`, REUSE, Inno kurulumu.
- Bitti: `dist\OzeVPN.exe` derleniyor, boyutu raporlanıyor, gömülü arşivde arayüz exe'si doğrulanıyor.

### A7. Cila
- [x] Geçişler ve animasyonlar (`review-animations` ölçütleri), en kötü veri (`break-ui`), erişilebilirlik
      denetimi (`web-design-guidelines`), güvenlik incelemesi (`security-review`).
- [x] RAM ölçümü: pencere açık / kapalı, bütün süreç ağacı.
- Bitti: bulgular tablosu ve ölçümler raporda; kritik ve önemli bulgu kalmadı.

A7 bulguları (2026-12-26):

| Kaynak | Bulgu | Önem | Durum |
|---|---|---|---|
| Erişilebilirlik | Bildirim kartı ekran okuyucuya okunmuyordu | Önemli | Düzeldi |
| Erişilebilirlik | Canlı bölge bağlantı süresini de her saniye okutuyordu | Önemli | Düzeldi |
| Kötü veri | 420 px'te hata durumunda metin sütunu sıkışıyordu | Önemli | Düzeldi |
| Erişilebilirlik | Sayılar dile göre biçimlenmiyordu | Küçük | Düzeldi |
| Erişilebilirlik | Üzerine gelme durumu, dokunma ve kaydırma davranışı, görsel boyutları eksikti | Küçük | Düzeldi |
| Animasyon | Kenarlık rengi geçişi kurala aykırıydı; pencere 0,92'den büyüyordu | Küçük | Düzeldi |
| Animasyon | Klavyeyle açılan pencere de canlanıyor; bildirimin çıkış animasyonu yok; yukarı açılan menünün çıkış noktası | Küçük | Açık |
| Güvenlik | Yüksek ya da orta düzey açık bulunmadı | - | - |

RAM (yayın ayarlı `ozevpn-ui.exe`, sahte çekirdek, 3 tekrar, özel çalışma kümesi): pencere açıkken 7 süreçte
87-88 MB, kapanınca 0 süreç. Karşılaştırma için kurulu 6.6.0: `OzeVPN.exe` 10 MB, `sing-box.exe` 43 MB.
`web/app` 112 KB (sınır 150 KB).

### A8. Belgeler ve sürüm hazırlığı
- [x] README (TR, EN), CHANGELOG, ARCHITECTURE (yeni ADR), THREAT-MODEL, PRIVACY (gerekiyorsa), sürüm 6.7.0.
- Bitti: belgeler davranışla uyuşuyor; PR açıklaması hazır.

## 4. Eşitlik tablosu (bugünkü panel → yeni ekran)

| Bugünkü denetim | Yeni yeri | Uç / alan |
|---|---|---|
| Güç düğmesi, tekrar dene | Durum kartı | `connect`, `disconnect` |
| Mod: tam, akıllı, seçili site, DPI | Gelişmiş > Bağlantı | `config.mode` |
| Çıkış ülkesi, yeni IP, IP göster/gizle | Gelişmiş > Bağlantı | `tor/countries`, `new-identity`, `trace` |
| Reklam engeli, Kill Switch, uygulama bildirimi | Gelişmiş > Bağlantı | `config` |
| Servis yolları | Sade şeritler; Gelişmiş > Uygulamalar | `services`, `config.service_routes`, `reload` |
| Direkt / tünel site listeleri, hazır gruplar, direkt uygulamalar | Gelişmiş > Siteler | `config.custom_*`, `*_presets` |
| Site kurtarıcı, erişim testi, hız testi | Akışlar | `rescue`, `probe`, `speedtest` |
| Açılışta başlat, ağ paylaşımı ve adres kopyala, Tor köprüsü, LAN yalıtımı, açılış sorgusu, güncelleme denetimi | Gelişmiş > Ağ ve gizlilik | `install/*`, `config`, `status.lan_share_addr` |
| Motor profili, protokol, MTU, DNS filtresi, özel sunucu | Gelişmiş > Motor ve router | `config` |
| OpenWrt ve PAC indirme | Gelişmiş > Motor ve router | `export/openwrt`, `/proxy.pac` |
| Tanılama kopyala, güncelleme denetle, acil sıfırlama | Gelişmiş > Günlük | `metrics`, `netinfo`, `update/*`, `emergency-reset` |
| Uygulamayı kapat | Ayarlar | `shutdown` (izin listesine eklenir, onay sorulur) |
| Dil, tema, kurulum sihirbazı | Ayarlar | `config.language`, yerel, `install/setup` |
| Canlı trafik ve durum listesi | Gelişmiş > Bağlantı ("Şu an") | `status` |
| IP ve modem bilgisini gizle | Gelişmiş > Bağlantı | `trace`, yerel |
| Hızlı ekle (obs64, steam, epic, qbittorrent) | Gelişmiş > Siteler | `config.custom_bypass_apps` |
| Yönetici olarak yeniden başlat / görev kur | Uygulama artık hep yönetici; kodda hâlâ erişilebildiği doğrulanır, erişilemiyorsa raporlanıp bırakılır | `relaunch-admin` |

A2 başında `web/index.html` ve `web/js` tek tek yeniden taranır; tabloda olmayan denetim çıkarsa tabloya eklenir.
İndirme ve panoya kopyalama WebView2 içinde ayrıca denenir.

## 5. Onaylanan eklemeler

| Ekleme | Sözleşme |
|---|---|
| Yüklü uygulamaları bulma | `GET /api/apps/installed` → `{"installed":["discord","steam"]}`; yalnız katalog kimlikleri, yol ve dosya adı dönmez |
| Bildirim ayarları | `config.notify_sound`, `config.notify_mute_fullscreen` (mantıksal; eski ayar dosyasında yoksa varsayılan) |
| Bildirim penceresi | çekirdekte yerel Win32; dış modül yok |

Üçü de 2026-12-26 tarihinde onaylandı. Aynı gün: A0-A8 tek koşuda yapılır, commit'ler yalnız yerelde kalır (push yok).

## 6. Bu koşuda yapılamayacaklar (insana kalır)

| İş | Neden |
|---|---|
| Gerçek motorla, yönetici olarak, kurulu sistemde deneme | UAC onayı insan ister; çalışan VPN kesilir |
| Sürükle-bırakın ve animasyon hissinin elle denenmesi | Otomatik test his ölçmez |
| Kod imzalama | Sertifika bu makinede yok |
| Push, PR birleştirme, etiket, sürüm, winget | Ayrı izin |
| Eski yerel pencere ve web panelinin silinmesi | En az bir sorunsuz sürümden sonra |
| Test kullanıcısı geri bildirimi | Kullanıcı |

Bu yüzden koşu "yayınlandı" ile değil, **"denemeye hazır"** ile biter. Teslimde elle deneme listesi verilir.

## 7. Teslim raporu

Aşama tablosu (bitti / kısmi / park), çalıştırılan komutlar ve sonuçları, çalıştırılamayanlar, ölçümler, bilinen
kusurlar, elle deneme adımları (PowerShell), geri alma: dalı birleştirmemek yeterlidir.
