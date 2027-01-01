# Değişiklik Günlüğü (Changelog)

Bu proje [Keep a Changelog](https://keepachangelog.com/tr/1.1.0/) ve [Semantic Versioning](https://semver.org/) ilkelerini izler.

## [Unreleased]

## [27.1.0] - Yayımlanmadı

> Sürüm numarası artık çıkış tarihini gösterir: `yıl.ay.sıra` (27.1.0 = 2027 Ocak, ilk sürüm). Önceki sürüm 6.6.0.

> Windows ve Android birlikte yenilendi. Eski sürümün üstüne kurulur, ayarlar korunur.

### Added
- **Android:** Uygulama Windows penceresinin tasarımına geçti: ortada bağlan düğmesi olan vaşak, Sade ve Gelişmiş görünüm, trafiğin hangi yoldan çıktığını gösteren kart, açık/koyu tema, Türkçe/İngilizce (varsayılan: telefonun dili ve teması). Bağlantı ayrıntılarında sunucu, gecikme, indirme, yükleme ve oturum toplamı yazar.
- **Yeni ana pencere:** Sade görünümde vaşağın kendisi bağlan düğmesidir; altında uygulamaları yollar arasında sürükleyebildiğin şeritler durur ve boş yollar tek satırda toplanır. Gelişmiş görünümde web panelindeki bütün ayarlar, soldaki menüde altı bölümde; uygulama listesinde arama vardır. Türkçe/İngilizce, açık/koyu tema, klavye kısayolları. Ayrı bir program (`ozevpn-ui.exe`) olarak yönetici izni olmadan çalışır; kapanınca bellekte hiçbir şey bırakmaz (açıkken yaklaşık 90 MB). Microsoft Edge WebView2 ister; yoksa ya da açılamazsa eski yerel pencere açılır.
- **Akışlar:** Site kurtarıcı, erişim ve hız testi, ölçülen yol ("neden bu yol?"), bağlantı sorunu tanısı ve güncelleme kartı.
- **Kurulum sihirbazı:** Altı adım; bilgisayardaki desteklenen uygulamaları bulur ve her iznin ne için olduğunu yazar.
- **Kendi bildirim kartı:** Sağ altta, tıklanınca pencereyi açar. Ses ve tam ekranda susturma ayarlardan kapatılabilir (`notify_sound`, `notify_mute_fullscreen`, ikisi de varsayılan açık). Kart oluşturulamazsa Windows bildirimi kullanılır.
- **Yeni uç:** `GET /api/apps/installed` yalnız katalog kimliklerini döndürür.

### Changed
- Windows penceresinde uygulamaların harfli kutuları yerine, her uygulamanın kendi renginde OzeVPN vaşağı var.
- README sadeleşti: eski çizim logo kaldırıldı, görsellerde gerçek maskot ve sitenin yazı tipi var; özellikler, adımlar ve denetim sonuçları artık görsel değil metin.
- Android: erişim testi sonuçları ekranın altında kalmıyor, kendi penceresinde açılır. Hata iletileri ne yapman gerektiğini söyler; teknik ayrıntı yalnız cihazın günlüğüne yazılır. Büyük yazı boyutunda kesilen metinler düzeltildi.
- İlk kurulum ve güncelleme bildirimi artık yeni pencerede açılır; web paneli ve eski yerel pencere yedek olarak durur.
- `OzeVPN.exe` yaklaşık 5 MB büyüdü (arayüz programı içine gömülü). Arayüz programı `ui/` altında ayrı bir Go modülüdür ve Wails v3.2.0 kullanır; çekirdek modülü bağımlılıksız kalır.

### Fixed
- **Bağlantı kapatıldığında eski hata mesajı ekranda kalabiliyordu (#35):** Bağlantı kesildiğinde son hata durumu artık temizlenir; çıkış motorları yanıt vermediğinde görünen mesaj ne yapılacağını söyleyecek şekilde sadeleştirildi ve vaşak düğmesine yanlışlıkla çift tıklamaya karşı koruma eklendi.
- **Kapanış temizliği ve dar pencere arayüzü:** Uygulama kapanırken sunucu önce kapandığı için tünel durdurma ve son günlük kayıtlarının yarım kalması önlendi; dar pencerede seçili sekme görünür alana kaydırılıyor ve yukarı açılan yol menüsü doğru köşeden büyüyor.

## [6.6.0] - 2026-12-24

> Windows ve Android birlikte yenilendi. Eski sürümün üstüne kurulur, ayarlar korunur.

### Added
- **Yerel ana pencere:** OzeVPN artık tarayıcı yerine kendi Windows penceresini açar: vaşaklı bağlan düğmesi, durum ve süre, çıkış ülkesi, kapsam, canlı trafik, web gecikmesi (oyun ya da ses pingi değildir) ve renkli servis yolu kutucukları. Türkçe/İngilizcedir; Windows'un açık/koyu ve yüksek karşıtlık temasını izler, %100-%200 ölçekte keskin kalır, klavyeyle kullanılır ve durum değişikliklerini ekran okuyucuya duyurur. Pencere açıkken yaklaşık 15 MB bellek ekler, Edge paneli açıkken yaklaşık 330 MB tutuyordu. Öteki bütün ayarlar yerinde duruyor: **Diğer ayarlar** düğmesi eski paneli Edge'de açar. Kurulum sihirbazı ve güncelleme bildirimi de o panelde açılır.
- **Uygulama günlüğü (`ozevpn.log`):** Bağlanma, kopma, sing-box/Tor kapanmaları (bilerek mi, kendiliğinden mi), yeniden başlatmalar, kural yenilemeleri, uyku/uyanma ve ağ değişimleri saatleriyle kaydedilir; kopmanın nedenini ayırt etmek içindir. Ayar dosyasının klasöründe durur, en fazla 2 × 1 MB'tır ve ziyaret edilen site adreslerini, IP adreslerini, kullanıcı adını, dosya yollarını ve anahtarları içermez. Açtığın katalog uygulamasının adı (ör. `discord`) yazılır; ayrıntı `PRIVACY.md` içinde.
- **Ses ve tünel kesintisi kaydı:** Discord sesinin başlaması, bitmesi ve yanıtsız kalması, tünelin tümünün yanıt vermemesi ve sing-box hata sayıları günlüğe yazılır. Böylece sing-box çalışırken tünelin ölmesi de görünür. Bilgi sing-box'ın bu bilgisayardaki bağlantı listesinden okunur, dışarıya istek gönderilmez; adresler ve uygulama yolları yazılmaz.

### Fixed
- **sing-box günlüğü yeniden başlatmada siliniyordu:** Çökme anındaki kayıt kayboluyordu. Önceki günlük artık `sing-box.log.1` (Tor için `tor.log.1`) olarak saklanır; iki dosyanın toplamı yine en fazla 2 MB'tır.
- **Ağ değişimi çoğu zaman fark edilmiyordu:** Her ağ kartının yalnız ilk adresine bakılıyor, ağ geçidi hiç hesaba katılmıyordu. Artık bütün adresler ve ağ geçidi izlenir; ağ yokken başlayan bağlantıda ağın geri gelişi de görülür. Aynı IPv6 ağında dönen geçici adresler değişiklik sayılmaz.
- **Ağ değişince tünel yaklaşık 15 saniye susuyordu:** WARP, bilgisayarın ağı değişince açık oturumu yok sayıyor ve bağlantı ancak WireGuard'ın 15 saniyelik zamanlayıcısıyla düzeliyordu. OzeVPN artık varsayılan ağ yolu değişince ya da ağ geri gelince sing-box'ı bir kez yeniden başlatır (gerçek WARP'ta, ağ değişimi taklit edilerek 3 denemede 3,7-6,3 sn). WSL, Docker gibi sanal kartlar ve ses takılması yeniden başlatma nedeni değildir; art arda değişimlerde en sık 15 saniyede bir yapılır. Yeniden başlarken açık bağlantılar kopar. Kill Switch kapalıysa trafik yaklaşık 1 saniye tünelsiz gidebilir; Kill Switch açıkken engeli yerinde kalır.
- **Geliştirici testleri çalışan OzeVPN'i kesiyordu:** `go test`, kurulu uygulamanın sing-box sürecini eski kalıntı sanıp kapatıyordu. Kalıntı temizliği artık yalnız uygulama açılırken çalışır.
- **LoL maçı Riot yoluna uymuyordu:** Riot satırında yalnız istemci süreçleri vardı; maçın çalıştığı `League of Legends.exe` ile `LeagueClientUx.exe` eklendi. Yerleşik katalog sürümü `2026122301` oldu.
- **Bankalar ve e-Devlet her modda direkt gidiyor:** Varsayılan "Tam" modda ve "Seçili siteler" modunda da tünele girmez, sabitlenen servislerin önüne geçer. Bu yüzden banka, "Tam" modda da gerçek IP adresini görür. Banka listesini kapatanlarda davranış değişmez.

### Changed
- **Yol önerisi zaten açık uygulamaları da denetliyor:** Bağlanırken açık olan ya da kapatılıp yeniden açılan uygulama da sınanır. Bildirim yağmuru olmaması için bağlantı başına en fazla bir toplu öneri, servis başına oturumda bir öneri gösterilir; aynı servis en sık 2 dakikada bir sınanır.
- **Tarayıcılar "Direkt" seçilince ne olacağı panelde yazıyor:** Bu seçimin varsayılan Avrupa sitelerinin ve "Avrupa'ya Al" ile eklenenlerin önüne geçtiği artık belirtilir.
- **Gömülü arşiv açılırken yol denetimi sıkılaştı:** Sürücü harfi, NTFS akışı, ağ yolu ve aygıt adı içeren kayıtlar da reddedilir.
- **Ekran görüntüleri ve web sitesi yenilendi:** README ve ozevpn.tech yeni pencereyi gösteriyor; sitede v6.3'te kaldırılan proxy modunu anlatan cümleler düzeltildi.

## [6.5.0] - 2026-12-22

### Added
- **Tepsi hatırlatması:** Panel penceresi ilk kez kapatıldığında OzeVPN'in tepside çalışmaya devam ettiği bir kez bildirilir.
- **Açılmayan servis için yol önerisi:** Bağlıyken bir katalog uygulaması açıldığında servis seçili yolda açılmıyor ama başka bir yolda açılıyorsa tepsiden o yol önerilir. Ayarlar kendiliğinden değişmez; yalnız web (TCP) erişimi denetlenir.
- **Site Kurtarıcı dört yolu ayrı ayrı test ediyor:** Direkt, DPI kırıcı, hızlı tünel ve Avrupa (Tor). Test, seçili ayarları değiştirmeden her yola özel, parola korumalı ve yalnız bu bilgisayara açık bir giriş kullanır. Öneri, açılan en ucuz yoldur. Yolun kendisi çalışmıyorsa site "engelli" yerine "bu yol şu an çalışmıyor" diye gösterilir.

### Fixed
- **Avrupa (Tor) yolu ilk bağlantıda çalışmıyordu:** `hybrid_eu` ve `warp_fast` profillerinde sing-box, uyuyan Tor'un bekleme portu yerine boş olan Tor portuna bağlanıyordu; bu yüzden Tor hiç uyanmıyor, Wattpad gibi siteler açılmıyordu.
- **Gereksiz bellek kullanımı:** Gömülü çalışma zamanı arşivi artık sürecin özel belleğine sayılmıyor (denemede yaklaşık 49 MB daha az).
- **Site Kurtarıcı'nın "direkt" sonucu yanıltıcıydı:** Bağlıyken test isteği uygulamanın kendisinden çıktığı için yönlendirme kurallarına (çoğunlukla tünele) giriyordu.

### Changed
- **Sürümlere derleme kanıtı dosyası eklenecek:** Bir sonraki sürümden itibaren `OzeVPN-Windows.intoto.jsonl` ve `OzeVPN-Android.intoto.jsonl` yayımlanır.
- **Windows ekran görüntüleri v6.4.1 arayüzüyle yenilendi** (README ve web sitesi). Görüntüler, `tools/screenshots` ile örnek verili panelden alınır.
- **README baştan yazıldı:** Görseller `tools/readmeart` ile üretiliyor (Türkçe/İngilizce, koyu/açık); denetim panosu canlı sonuçlardan yenileniyor. Güncel olmayan puanlar, SHA-256 özetleri ve reddedilen IzzyOnDroid başvurusu kaldırıldı.

## [6.4.1] - 2026-12-15

### Changed
- **İmzalı uzak servis kataloğu açıldı:** Katalog imzalama açık anahtarı (`internal/catalog/pubkey.txt`) eklendi ve ilk imzalı katalog (`catalog/catalog.json`, sürüm `2026121502`, yerleşik katalogla aynı 13 servis) yayımlandı. Uygulama kataloğu günde bir kez depodan çeker; v6.4.0 ve öncesi açık anahtar içermediği için katalog indirmez.

## [6.4.0] - 2026-12-15

### Added
- **Servis kutucukları:** *Servis Yolları* uzun satır listesi yerine kutucuk ızgarası oldu (masaüstünde 3, telefonda 1 sütun). Her kutucuğun sol şeridi seçili yolun rengini taşır; üstte "Direkt 1 · DPI kırıcı 2 · Tünel 1 · Avrupa 1 · Otomatik 8" özeti ve "Şu an açık: Discord → DPI kırıcı" satırı görünür. Açık uygulamalar yeşil noktayla işaretlenir (`GET /api/services/running`, yalnız ana sekme açıkken 5 sn'de bir); yolun açıklaması kutucuklar altındaki tek satırda gösterilir.
- **İmzalı uzak servis kataloğu:** Servis listesi uygulama güncellemesi beklemeden depodaki `catalog/catalog.json` ile güncellenebilir. Katalog, özel anahtarı yalnız bakımcının bilgisayarında duran bir Ed25519 anahtarıyla imzalanır; uygulama yalnız imzası geçerli ve sürümü çalışandan yüksek kataloğu kullanır, son geçerli kataloğu önbellekte tutup her açılışta yeniden doğrular. Kontrol günde bir kez yapılır ve *Güncelleme kontrolü* kapalıysa yapılmaz. Yeni katalogda artık bulunmayan servis yolları kayıttan düşer. Yayımlama için `cmd/catalog-sign` aracı eklendi (`-genkey`, `-export`, imzalama); adımlar `docs/OPERATIONS.md` içinde. Açık anahtar (`internal/catalog/pubkey.txt`) eklenene kadar özellik kapalıdır.
- **Türkiye servis kataloğu:** *Servis Yolları* 4 servisten 13'e çıktı: Telegram, X (Twitter), Instagram, YouTube, Twitch, Wattpad, Spotify, Riot (LoL, Valorant) ve Epic Games eklendi. Türkiye'de mahkeme kararıyla erişim engeli olan servisler (Discord, Wattpad) panelde "Türkiye'de engelli" rozetiyle işaretlenir; katalogda ülke kodları `blocked_in` alanında taşınır. Wattpad için önerilen yol DPI kırıcıdır.
- **Bildirimler panelin dilinde:** Panel dili yapılandırmada (`language`: `tr`/`en`) saklanır; uygulama açılış bildirimleri panel İngilizceyken İngilizce gelir.
- **Uygulama açılış bildirimi:** Bağlıyken Discord veya Roblox gibi katalogdaki bir uygulama açılınca tepsi ikonundan bildirim gelir: sabitlenmiş yol varsa "DPI kırıcı · Türk IP uygulanıyor", *Otomatik*'teyse bağlantı modu ve önerilen yol (Discord için DPI kırıcı, Roblox için hızlı tünel). Bildirime tıklayınca panel açılır. Süreç listesi yalnız bağlıyken ve 3 sn'de bir okunur; her servis bir bağlantıda en çok bir kez bildirilir, bağlanırken zaten açık olan uygulama bildirilmez. *Servis Yolları* altındaki anahtarla kapatılabilir (`disable_app_notify`); önerilen yol seçim kutusunda "(önerilen)" diye işaretlenir.
- **Servis Yolları:** Ana sayfadaki yeni panelden Discord, Roblox, Steam ve web tarayıcıları için ayrı ayrı yol seçilir: *Otomatik* (bağlantı modunu izler), *Direkt · Türk IP*, *DPI kırıcı · Türk IP*, *Hızlı tünel (WARP)* ve tarayıcılar için *Avrupa (Tor, web)*. Örneğin aynı anda Discord DPI kırıcıyla Türk IP'den, Roblox WARP'tan, web Avrupa'dan çıkabilir. Seçim bağlantı modunun önüne geçer; bankalar ve e-Devlet yine direkt kalır. Masaüstü uygulamaları süreç adıyla (yönetici/TUN modunda), web sürümleri alan adıyla eşlenir; tarayıcıda açılan Discord da Discord'un yolunu izler. DPI kırıcı seçilen servisin ses ve oyun UDP'si hızlı tünelden gider. Tor yoksa *Avrupa* hızlı tünele düşer; `warp_fast` profilinde Tor yalnız bu seçim varken ve ilk kullanımda uyanır. Katalog `GET /api/services` ile sunulur, ayar `service_routes` alanında saklanır.
- **Türk IP · Tam Hız modu (DPI kırıcı, `mode: "dpi"`):** GoodbyeDPI benzeri dördüncü bağlantı modu. Trafik tünele girmez; hattın tam hızı ve Türk IP'si korunur. Tünel ön ayarlarındaki ve özel tünel listesindeki siteler `sing-box` `tls_fragment` + `tls_record_fragment` ile (ClientHello TCP segmentlerine ve TLS kayıtlarına bölünerek) doğrudan açılır, bu sitelere QUIC reddedilir ki tarayıcı parçalamanın işlediği TCP'ye düşsün. Bankalar ve e-Devlet hiç dokunulmadan direkt çıkar; oyun süreçleri (yönetici modunda) yine UDP tüneline gider. DNS, şifreli DoH ile yerel hattan çözülür.
- **Otomatik yoklama ve tünele düşme:** DPI modunda bağlandıktan ~1,5 sn sonra her site grubu (ön ayar ya da özel alan adı) yerel `mixed` girişi üzerinden iki kez denenir; açılmayan gruplar kesintisiz yeniden yüklemeyle WARP tüneline alınır. Kontrol sitesi de açılmıyorsa hat kapalı sayılır ve hiçbir şey taşınmaz. Sonuç panelde *Bağlantı Sağlığı → DPI kırıcı* satırında görünür; GoodbyeDPI açıkken bağlantı günlüğü bunu not eder.
- **Şifreli DNS filtresi seçimi:** *Ağ & Gelişmiş* altında Cloudflare `1.1.1.1` (filtresiz), `1.1.1.2` (zararlı yazılım) ve `1.1.1.3` (aile) DoH sunucuları seçilebilir.

### Fixed
- **Sabitlenmiş servis yolu varsayılan direkt listelere yeniliyordu:** *Hibrit TR* ve *Türk IP · Tam Hız* modlarında video ve oyun indirme listeleri (YouTube, Twitch, Spotify, Steam/Epic/Riot indirmeleri) servis yollarından önce uygulandığı için, örneğin hızlı tünele sabitlenen YouTube yine direkt çıkıyordu. Sıra artık: bankalar ve e-Devlet, sabitlenmiş servisler, diğer direkt listeler, sonra tarayıcılar gibi tüm uygulamayı kapsayan seçimler.
- **`dns_families` ayarı etkisizdi:** Yapılandırmada saklanıyor ama motora hiç geçmiyordu; DoH sunucusu her zaman `1.1.1.1` idi. Artık seçilen filtre her iki DoH sunucusuna uygulanır.
- **Reklam Kalkanı DNS katmanında da çalışır:** Reklam/izleyici alan adları yalnız bağlantıda reddediliyordu; artık DNS sorgusu da anında `NXDOMAIN` ile yanıtlanır, uygulamalar zaman aşımı beklemez.
- **Kurulum sihirbazı modu doğrulamıyordu:** `/api/install/setup` bilinmeyen bir mod dizesini de kaydediyordu; artık `ValidateConfig` ile `400` döner ve kurulum tamamlandı sayılmaz.
- **Bağlıyken DNS satırı yanıltıcıydı:** *Ağ Bilgisi* bağlantı açıkken bile adaptörün DNS sunucularını gösteriyordu; artık kullanılan DoH sunucusunu gösterir.
- **EXE sürüm bilgisi:** v6.3.0 `OzeVPN.exe` dosyası Windows *Özellikler → Ayrıntılar* bölümünde `6.2.5.0` görünüyordu; çünkü `assets/ozevpn.rc` güncellenmiş ama `cmd/ozevpn/rsrc_windows_amd64.syso` yeniden üretilmemişti. Kaynak `6.3.0.0` / `OzeVPN v6.3` olarak düzeltildi; `cmd/ozevpn/versionres_test.go` artık `.rc`, `.syso` ve `server.AppVersion` uyumsuzluğunda CI'ı kırar.
- **Windows dışı derleme (CodeQL):** `internal/killswitch` Windows dışı yer tutucusunda `EngineMode()` eksik olduğu için `internal/engine` Linux'ta derlenmiyordu; Ubuntu'da çalışan CodeQL Go taraması bu yüzden motoru göremiyordu. Yer tutucu eklendi; yalnız Windows'ta anlamlı olan `killswitch` ve `procutil` testleri `//go:build windows` ile sınırlandı, `GOOS=linux go vet ./...` artık temiz.

### Security
- **Go 1.27.5:** Go 1.27.4 standart kütüphanesindeki `net/http` (HTTP/2) ve `encoding/json` açıkları (GO-2026-7038, GO-2026-7049, GO-2026-7051, GO-2026-7052) için derleme araç zinciri `go.mod` içinde `toolchain go1.27.5` ile sabitlendi; CI ve sürüm iş akışları artık her zaman en yeni yama sürümünü kurar (`check-latest: true`).

## [6.3.0] - 2026-12-08

### Added
- **Lazy / On-Demand Tor (`internal/engine/lazy_tor.go`):** Standart `hybrid_eu` modunda (ülke seçili değilken) `tor.exe` bağlantı anında başlatılmaz; ilk AB-kilitli site isteğinde otomatik uyanır ve 15 dk kullanılmazsa kapanarak ~45–90 MB RAM tasarrufu sağlar.
- **Modern Taşıma Katmanı (`Hysteria2`, `TUIC`, VLESS `mux`/`tfo`, Ayarlanabilir MTU):** Özel sunucu ayrıştırıcısı artık `hysteria2://` (Salamander obfs dahil), `tuic://` (BBR/CUBIC tıkanıklık kontrolü) ve VLESS için opsiyonel `?mux=1|h2mux|smux` + `?tfo=1` destekler; *Ağ & Gelişmiş* altında WireGuard/TUN MTU (`1280/1360/1400/1420`) seçilebilir.
- **Uygulama bazlı tünel hariç tutma (Per-App Split Tunneling):** *Siteler & Test → Uygulamalar (.exe)* sekmesinden belirtilen Windows uygulamaları (`obs64.exe`, `steam.exe`, `epicgameslauncher.exe`, `qbittorrent.exe` hızlı ekle düğmeleri dahil) `sing-box` `process_name` kuralıyla doğrudan yerel hattan çıkar; ekleme/silme anında hot-reload ile uygulanır.
- **Tam Türkçe / İngilizce (TR/EN) arayüz:** Üst çubuktaki `TR / EN` anahtarıyla tüm panel anında çevrilir ve tercih `localStorage`'da saklanır (`i18n.js`, `i18n_tr.js`, `i18n_en.js`).
- **Otomatik Web UI, Motor & Kontrol Düzlemi Testleri:** Sıfır npm bağımlılıklı `node --test tools/webtest/web.test.mjs` paketi (`.github/workflows/ci.yml` kapısına bağlı), `FuzzCleanAppName`, `internal/engine/manager_unit_test.go` (`WarpController` / `KillSwitchController` fail-closed testleri) ve `internal/server/server_unit_test.go` + `web_assets_test.go`.

### Changed
- **Bellek Tavanları (`GOMEMLIMIT` + `GOGC`) & Android Pil Tasarrufu:** `OzeVPN.exe` (`32 MiB` soft cap), Windows alt süreci `sing-box.exe` (`GOMEMLIMIT=48MiB`, `GOGC=50`) ve Android `libsingbox.so` (`GOMEMLIMIT=24MiB`, `GOGC=50`) düşük bellek ayak iziyle çalışacak şekilde sınırlandı. Android'de canlı hız bildirimi artık boşta/değişmediğinde SystemUI'yı her 3 saniyede bir uyandırmaz (`>= 6 sn` ve yalnız içerik değiştiğinde güncellenir). Yönetici modunda gereksiz "Tüm sistem açık" üst çubuk düğmesi gizlenir.
- **Yazılım Mimarisi & SOLID İyileştirmeleri (Sıfır Bağımlılık Korunarak):**
  - `internal/engine/manager.go` tek sorumluluk ilkesine göre `manager.go`, `exits.go`, `tor.go`, `watchdog.go` ve `domains.go` olarak bölündü; dış WARP/Kill Switch bağımlılıkları `WarpController` ve `KillSwitchController` (`internal/engine/interfaces.go`) arkasına alındı.
  - `internal/server` paketi `ConfigStore` ve `TunnelEngine` arayüzleri (`interfaces.go`) üzerinden soyutlandı.
  - Monolitik `web/app.js` (1.845 satır), derleme aracı gerektirmeyen yerel ES modüllerine (`web/js/*.js`) ayrıldı; `/js/*.js` dosyaları `ETag` + `Cache-Control: no-cache` ile sunulur.
- **Windows uygulaması artık yalnız yönetici olarak çalışır; onay bir kez sorulur.** Proxy (tarayıcı) modu kalktı: OzeVPN her zaman tüm sistemi (oyun UDP, Discord, Kill Switch) TUN ile korur. Yönetici olmadan açılan `OzeVPN.exe` önce çalışan örneği gösterir. Yoksa yeni `\OzeVPN Launch` Görev Zamanlayıcı görevini çalıştırır. Görev de yoksa bir kez UAC sorar; *Hayır* denirse uyarı gösterip kapanır. `OzeVPN-Setup.exe` bu görevi kurulum sırasında kurar, bu yüzden Setup kullanıcılarına hiç soru sorulmaz. Eski sürümlerin `HKCU\...\Run` başlangıç kaydı kendiliğinden açılış görevine taşınır.
- **Kurulum sihirbazı:** "Standart Aç / Kapa (İzinsiz, proxy modu)" seçeneği yerine *Sadece ben açınca* seçeneği geldi: Windows açılışında başlamaz, açıldığında yine sormadan tüm sistem modunda çalışır.
- **Arka plan işlemleri tek çatı altında:** sing-box ve Tor (WARP yoklaması dahil) bir Windows *Job Object*'e bağlanır; OzeVPN kapanır, çöker ya da Görev Yöneticisi'nden sonlandırılırsa onlar da anında kapanır, sahipsiz işlem kalmaz. Yönetici kontrolü (`net session`), sistem proxy'si (`reg.exe`), DNS temizleme (`ipconfig`), dosya izinleri (`icacls`), UAC (`PowerShell Start-Process`) ve açılıştaki eski işlem temizliği (4× PowerShell `Get-CimInstance`) artık doğrudan Windows API ile yapılır. Arka planda gizli işlem açılmadığı için açılış hızlanır ve antivirüslerin "gizli PowerShell" alarmları azalır.
- Görevler normal işlem önceliğiyle çalışır (eski `schtasks` görevi VPN'i *normalin altı* önceliğinde başlatıyordu); pilde başlamama ve 72 saat sonra durdurulma ayarları PowerShell yerine görev tanımında.
- Güvenlik duvarı kural taramaları (engelleme kuralı kaldırma ve eski sürüm kurallarının temizliği) her bağlantıda ya da her açılışta değil, her motor sürümü için bir kez yapılır.
- **Ağ bilgisi (modem, ağ geçidi, DNS, IPv6) ~5 sn süren PowerShell `Get-NetIPConfiguration` yerine Windows API ile okunur (~20 ms).** Panelin ilk açılışında bu kutu artık beklemez. OzeVPN'in kendi TUN bağdaştırıcısı atlanır, aynı DNS sunucusu iki kez listelenmez.
- **Panel daha hafif:** Panel penceresi senkronizasyon, çeviri, bileşen güncellemesi, arka plan ağ trafiği, ping ve "geri yükle" balonu kapalı olarak açılır.
- Kurulum durumu (Görev Zamanlayıcı sorgusu) bir dakika önbelleğe alınır; panel her baktığında `schtasks.exe` başlatılmaz. Görev eklenince ya da silinince önbellek hemen temizlenir.

### Fixed
- **Setup ile kurulumdan sonra ilk bağlantının "sing-box bulunamadı" hatası vermesi:** Kurulum sonunda açılan OzeVPN yönetici değildi ve motor dosyalarını `Program Files\OzeVPN\runtime` altına açamıyordu. Setup artık motoru kurulum sırasında açar; uygulama da hep yönetici çalışır.
- **7777 portu başka bir programdaysa (ör. Terraria sunucusu) OzeVPN'in hiç açılmaması:** Tek kopya kontrolü portun açık olmasına bakıyordu; OzeVPN oturum anahtarlı adresi o programa açıp kapanıyordu. Artık tek kopya bir *named mutex* ile, porttaki programın OzeVPN olup olmadığı `/api/healthz` ile doğrulanır. Port başka bir programdaysa 7778–7799 arasında boş bir porta geçilir ve kaydedilir.
- **Yönetici algılamanın "Sunucu" (LanmanServer) servisi kapalı sistemlerde yanılması:** `net session` yerine işlem belirtecinin yükseltilmiş olup olmadığına bakılır.
- **Tepsiden "Paneli aç" her seferinde yeni pencere açıyordu:** Panel zaten açıksa artık yeni pencere açılmaz; mevcut pencere (simge durumundaysa geri getirilerek) öne alınır. Pencere henüz açılırken gelen ikinci tık da yeni pencere açmaz. İkinci kez çalıştırılan `OzeVPN.exe`, kısayol ve görev de aynı pencereyi öne getirir.
- **Tepsi simgesine çift tıklayınca iki panel açılması:** Çift tık hem *bırakma* hem *çift tık* olayı üretiyordu ve ikisi de panel açıyordu. Artık yalnız tek tık (bırakma) paneli açar.
- **Çıkış yapınca panel penceresinin ölü halde açık kalması:** *Çıkış* (tepsi ya da panel) panel penceresini de kapatır.
- **Sistem proxy değişikliğini açık tarayıcıların geç görmesi:** Proxy değişince WinINET'e `INTERNET_OPTION_SETTINGS_CHANGED` / `REFRESH` bildirimi gönderilir.

### Security
- **Panel penceresi yöneticisiz açılır:** OzeVPN yönetici olarak çalışsa da Edge/Chrome panel penceresi Explorer'ın belirteciyle normal kullanıcı yetkisinde başlatılır. Kullanıcı başına kurulu Chrome (`%LOCALAPPDATA%`) hiçbir zaman yönetici olarak çalıştırılmaz.
- **Çalışma klasöründen `.\bin\sing-box.exe` aranmaz:** Motor dosyaları yalnız doğrulanmış çalışma zamanı klasöründe aranır; yönetici süreç başlatıldığı klasördeki bir exe'yi çalıştırmaz.
- **Yönetici süreç kullanıcı klasöründen ikili çalıştırmaz:** Yönetici olarak çalışan taşınabilir exe motoru `%LOCALAPPDATA%` yerine `Program Files\OzeVPN\runtime` altına açar. Görevler yalnız Program Files'taki exe'yi başlatır. Görev XML'i `%TEMP%` yerine bu korumalı klasöre yazılır; böylece okunmadan önce yetkisiz bir süreç tarafından değiştirilemez. Windows dışı DLL'ler System32'den mutlak yolla yüklenir.
- Açılıştaki eski işlem temizliği yalnız aynı Windows oturumundaki işlemlere dokunur (hızlı kullanıcı değiştirmede başka kullanıcının OzeVPN'i etkilenmez).

### CI
- Release iş akışına **gerçek kurulum testi** eklendi: `OzeVPN-Setup.exe` sessiz kurulur. Test, motorun `{app}\runtime` altına SHA-256 doğrulamalı açıldığını, iki zamanlanmış görevin oluştuğunu, kurulu exe'nin motoru bulduğunu (`healthz.ready`) ve kaldırmanın exe ile görevleri sildiğini doğrular.

## [6.2.5] - 2026-12-02

### Fixed
- **Kaldırınca panel profilinin kalması:** Panel penceresi açıkken kaldırılırsa pencerenin tarayıcı profili (`%LOCALAPPDATA%\OzeVPN\ui-profile`, geçmiş ve çerezlerle) kilitli kalıp silinmiyordu, pencere de ölü halde açık kalıyordu. Kaldırıcı artık yalnız OzeVPN profilini kullanan panel penceresini kapatıp klasörü siler.
- **Tek tık güncellemeden sonra *Uygulamalar*'da eski sürüm numarası ve `OzeVPN.exe.old` kalması:** Yeni sürüm devralarak başladığında bu iki adım atlanıyordu (bir sonraki açılışa kalıyordu). Sürüm numarası artık hemen yenilenir, `.old` geri alma penceresi kapandıktan sonra silinir.
- **Panelde hep "v6.2" yazması:** Başlık, üstteki sürüm rozeti ve kurulum ekranı sabit "v6.2" gösteriyordu. Artık çalışan sürümü (ör. v6.2.4) gösterir.
- **Kurulu exe'nin `go.mod` bulunan bir klasörden çalıştırılınca geliştirici moduna geçmesi:** Bu durumda `-quit` gibi komutlar yanlış oturum anahtarını okuyup HTTP 401 alıyordu. Geliştirici yolu artık yalnız geliştirici derlemesinde kullanılır.

## [6.2.4] - 2026-12-02

### Added
- **Kurulum programı (`OzeVPN-Setup.exe`):** Klasik Windows kurulum sihirbazı (Inno Setup 6.7.4, CI'da SHA-256 ve Authenticode doğrulanarak indirilir). Klasör seçimi, masaüstü ve Başlat menüsü kısayolu, *Windows açılınca başlat* seçeneği ve *Ayarlar → Uygulamalar*'dan kaldırma. Kurulum, çalışan OzeVPN'i yeni `-quit` komutuyla güvenli kapatır (proxy ve Kill Switch temizlenir); kaldırıcı `-uninstall` ile başlangıç görevini, proxy'yi, Kill Switch'i ve yerel verileri de siler. Setup CI'da Sigstore ile imzalanır, `OzeVPN-Setup.exe.sha256` ile yayımlanır. Tek tık güncelleme kurulu sürümde de çalışır; *Uygulamalar*'daki sürüm numarası güncellemeden sonra kendiliğinden yenilenir. Tek dosyalık `OzeVPN.exe` de yayımlanmaya devam eder.
- **Ana ekranda durum özeti:** "Her şey yolunda — korunuyorsun" ya da tam olarak neyin sorunlu olduğunu söyleyen tek satır, altında sade dille Bağlantı, Sitelerin gördüğü konum, Kill Switch ve Kapsam. Seçilen çıkış ülkesi gerçekten o ülkeden çıkıyorsa "doğrulandı" yazar, çıkmıyorsa uyarır.

### Changed
- Yönetici modu metinleri sadeleşti: "Oyun TUN" yerine *Tüm sisteme aç / Tüm sistem modu*, "Otomatik Yönetici (UAC'siz)" yerine *Açılışta otomatik başlat*, Kill Switch başlığından "(Oyun TUN)" kalktı.
- **Görev çubuğunda Edge logosu yerine OzeVPN:** Panel penceresi artık kendi uygulama kimliğini (`KeremKalyoncu.OzeVPN`) ve exe'nin yüksek çözünürlüklü ikonunu taşır; bulanık favicon ve Edge gruplaması kalktı, sabitlenince Edge değil OzeVPN açılır.
- Panel metinleri sadeleşti: "Bağlı — Tam Sistem TUN (UDP)" yerine "Bağlı / Tüm trafiğin şifreli tünelden geçiyor"; Çıkış kutusu ülke adını gösterir; "Katman: ozevpn0 TUN" yerine "Kapsam: Tüm sistem / Tarayıcı". Teknik ayrıntılar *Günlük* sekmesinde kalır.

### Fixed
- **Tor bağlantı anında yetişmezse hiç açılmaması:** Hibrit modda WARP hazır olunca Tor birkaç saniye sonra kesiliyor ve bir daha denenmiyordu; Avrupa siteleri WARP'tan çıkıyordu. Artık Tor arka planda (10 sn, 2 dk, 10 dk sonra) yeniden denenir, açılınca yönlendirme bağlantı kopmadan yenilenir. Tor ve köprüsü tünelin dışından çıkar, böylece yeniden başlayan Tor kendi üzerinden bağlanmaya çalışmaz.
- **Açılışta ağ geç gelince bağlantısız kalma:** Windows açılırken otomatik bağlanma tek denemeydi. Artık 15 sn, 30 sn, 1 dk ve 2 dk sonra yeniden denenir; kullanıcı arada bağlanır ya da keserse durur. WARP kurulamazsa tek çıkış olan Tor'a 25 yerine 60 sn tanınır.
- **"sing-box ağ erişimi istiyor" güvenlik duvarı sorusu:** Her sürümde yeni klasöre açılan sing-box için Windows soru soruyor, "İptal" denirse yazdığı engelleme kuralı tam sistem modunda TCP'yi bozuyordu. Uygulama artık izin kuralını ilk dinlemeden önce kendisi ekler, varsa engelleme kurallarını kaldırır.
- **Eski çalışma zamanı klasörlerinin birikmesi:** Her sürüm `runtime\<özet>` altına ~150 MB açıyor ve silinmiyordu. Kullanılmayan eski klasörler ve onlara ait güvenlik duvarı kuralları açılışta temizlenir; kaldırıcı da kuralları siler.
- **GitHub API sınırına takılan güncelleme kontrolü:** Ortak Tor/WARP çıkış IP'lerinde API 403 dönünce kontrol ve tek tık güncelleme başarısız oluyordu. Artık `releases/latest` yönlendirmesinden etiket okunur; imzalı manifest doğrulaması aynen geçerlidir.
- **Otomatik bağlanınca çıkış konumunun hiç ölçülmemesi:** Görev/tepsi ile bağlanıldığında panelde *Çıkış* "—" olarak kalıyordu; artık her bağlanışta ve çıkış ülkesi değişince ölçülür.

## [6.2.3] - 2026-12-01

### Added
- **Tek Tık Güncelleme (Windows):** *Araçlar → Yeni sürüm* yeni sürümü indirir, Ed25519 imzalı sürüm manifestini (`OzeVPN-release.txt` + `.sig`, açık anahtar exe'ye gömülü) ve exe'nin SHA-256'sını doğrular, çalışan exe'yi `.old` olarak yedekleyip yenisini yerleştirir ve `-takeover` ile aynı port ve oturumla yeniden başlatır. Eski süreç izleyici olarak bekler: yeni sürüm sağlıklı yanıt vermezse (ve bağlıysa yeniden bağlanamazsa) 75 sn içinde onu kapatır, önceki exe'yi geri yükleyip yeniden başlatır. İmza, etiket–sürüm eşleşmesi ve geri sürüm (downgrade) kontrolü başarısız olursa hiçbir dosyaya dokunulmaz. Kurulum klasörü yazılamıyorsa kurulum komutuna yönlendirir. Bu özellik v6.2.3'ten sonraki sürümlere geçişte çalışır; v6.2.3'e geçiş için kurulum komutu kullanılmalıdır.
- **Çıkış Konumu (Windows):** Bağlantı kartındaki yeni seçiciyle web sitelerinin seni hangi ülkeden göreceği seçilebilir (Tor `ExitNodes`). Liste, Tor'un diskteki konsensüs ve GeoIP dosyalarından canlı hesaplanır; en az 5 çıkış rölesi olan ülkeler hız göstergesiyle (●●●) sunulur. Ülke seçiliyken yalnız web (TCP) trafiği Tor'dan çıkar; oyunlar, Discord/Steam/WhatsApp gibi servisler ve UDP hızlı WARP tünelinde kalır, QUIC reddedilip TCP'ye düşürülür. Değişiklik bağlantı kopmadan uygulanır, Tor başlamazsa önceki ayara dönülür. Çıkış IP'si Cloudflare'in `T1` etiketi yerine Tor GeoIP'sinden gerçek ülkeyle gösterilir. Ülke kodu `[a-z]{2}` ile doğrulanır (torrc enjeksiyonuna kapalı).

- **Android: Çıkış Konumu:** Bağlantı Modu kartındaki *Çıkış Konumu* ile web trafiği seçilen ülkeden Tor ile çıkar (resmi Tor Expert Bundle Android 16.0.3, SHA-256 sabitli; `libtor.so` + GeoIP). Yalnız TCP 80/443 Tor'a gider; oyun, Discord, WhatsApp/Telegram, Cloudflare DNS/izleme ve UDP WARP'ta kalır, QUIC reddedilir. Tor 45 sn içinde hazır olmazsa bağlantı ülkesiz kurulur ve durum satırında belirtilir. APK ~6 MB büyüdü.
### Fixed
- **Güncellemeden sonra panelin eski JS ile açılması:** `app.js`/`style.css`/`theme.js` bir saat önbellekleniyordu; yeni `index.html` eski betikle eşleşip yeni öğeler çalışmıyordu. Panel artık bu dosyalara içerik özetli `?v=` sürümüyle bağlanıyor.

### Security
- **Güncellemede Kill Switch kesintisiz:** Native WFP Kill Switch açıkken eski süreç kendi WFP oturumunu, yeni sürüm kendi Kill Switch'ini etkinleştirene kadar açık tutar; böylece geçişte korumasız an olmaz. Bunun için her WFP oturumu artık kendi rastgele SubLayer anahtarını kullanır (sabit anahtar ikinci oturumu `netsh` yedeğine düşürüyordu). `netsh` yedek modunda (paylaşılamayan genel güvenlik duvarı politikası) eski davranış korunur.
- **Sürüm ↔ exe sürümü kontrolü:** Etiketli yayında exe'nin bildirdiği sürüm etiketle eşleşmezse CI yayını durdurur; imza anahtarı secret'ı (`OZEVPN_UPDATE_SIGNING_KEY`) yoksa veya exe'deki açık anahtarla eşleşmezse yayın durur.
- **Tam `OzeVPN.exe` artık CI'da derleniyor ve imzalanıyor (`.github/workflows/release.yml`):** Gömülü sing-box + Tor çalışma zamanı, yeni `scripts/fetch-runtime.ps1` ile resmi kaynaklardan (sing-box GitHub sürümü, GPG imzalı Tor Expert Bundle 16.0.3) sabit arşiv SHA-256'larıyla indirilir, `BINARY_CHECKSUMS.txt` ile dosya dosya yeniden doğrulanır; exe duman testinden (healthz, commit eşleşmesi, çıkarılan runtime özeti) geçtikten sonra Sigstore Cosign ile imzalanıp GitHub Artifact Attestation ile yayımlanır. Elle derleme/yükleme adımı kalktı.
- **Kurulum betiği imza kimliği sıkılaştırıldı (`scripts/install.ps1`):** Cosign doğrulaması yalnız bu deponun `release.yml` iş akışının bir sürüm etiketinden ürettiği imzayı kabul eder.

## [6.2.2] - 2026-12-01

> **Önemli:** v6.2.1'de Windows Yönetici (Oyun TUN) modunda Kill Switch açıkken bağlantı kurulamıyordu: Kill Switch hiç etkinleşmiyor, uygulama da güvenli tarafta kalıp bağlantıyı iptal ediyordu (açık bir sızıntı yoktu, ama koruma da çalışmıyordu). Kill Switch kullanan herkesin güncellemesi önerilir.

### Added
- **Otomatik Güncelleme Kontrolü (Windows):** Açılıştan ~2 dk sonra ve günde bir kez GitHub'daki son sürüm etiketine bakılır; yeni sürüm varsa tepside bir kez bildirim gösterilir, panel açılınca ayrıntı ve kurulum komutu sunulur. Varsayılan açık; *Gelişmiş Ağ Ayarları → Otomatik Güncelleme Kontrolü* ile kapatılabilir (`disable_update_check`). Gizlilik bildirimi güncellendi.

### Security
- **WFP Kill Switch Düzeltmesi (`internal/killswitch/wfp_windows.go`):** Yanlış `FWP_DATA_TYPE` / `FWP_MATCH_TYPE` sabitleri (`FWP_V4_ADDR_MASK`/`FWP_V6_ADDR_MASK` `0x100`/`0x101`, `FWP_BYTE_BLOB_TYPE` `12`, `FWP_MATCH_FLAGS_ALL_SET` `6`) ve 8 bayt kısa `FWPM_FILTER0` düzeni (`200` bayt) düzeltildi. Önceden `FwpmFilterAdd0` `0x6f7` (`RPC_X_BAD_STUB_DATA`) ile başarısız olup `netsh` yedeğine düşüyor, o da `::1` kuralında hata verdiği için Kill Switch etkinleşemiyor ve bağlantı fail-closed iptal ediliyordu. Sabitler ve alan ofsetleri birim testiyle sabitlendi.
- **Kill Switch Tanılanabilirliği:** Native WFP hatası artık loglanır ve hata mesajına eklenir; `netsh` hata çıktısı (stdout) korunur; `netsh` yolunda geçersiz `::1` loopback kuralı atlanır.
- **Opt-in Kill Switch Sızıntı Testi (`internal/killswitch/killswitch_e2e_windows_test.go`):** Tünel düşükken IPv4/IPv6 TCP ve düz DNS sızıntısını, loopback ve izinli program geçişini ve temiz geri dönüşü doğrular (`-tags integration`, `OZEVPN_E2E=1`, Yönetici).
- **Panic Ayrıntısı İfşası Kapatıldı (`internal/server/middleware.go`):** Kurtarılan panic metni artık HTTP yanıtına eklenmez, yalnızca yerel loga yazılır (regresyon testi eklendi).

### Changed
- `go.mod` minimum Go sürümü `1.26.11` yapıldı (CI/yayın derlemeleriyle eşit; Go 1.22 desteği sona ermişti).

## [6.2.1] - 2026-11-29

### Security
- **Native WFP (`fwpuclnt.dll`) Fail-Closed Kill Switch (`internal/killswitch/wfp_windows.go`):** Yüksek ağırlıklı (`0xFFFF`) ayrı `OzeVPN Kill Switch SubLayer` ile önceden var olan Windows Firewall `Allow` kurallarını bile ezer; Kill Switch etkinleşemezse bağlantı fail-closed iptal edilir (`internal/engine/manager.go`); yedek `netsh` modunda profil yedekleme hatası fail-closed işlenir.
- **Yönetici Çalışma Zamanı İzolasyonu & Her Açılışta SHA-256 Doğrulama (`internal/embedded/`):** `%ProgramFiles%\OzeVPN` altından çalışırken gömülü ikililer admin-yazma-korumalı `%ProgramFiles%\OzeVPN\runtime\<hash>\` dizinine çıkarılır ve her açılışta bayt-bayt SHA-256 doğrulaması yapılır (1-bayt bozulma tespit birim testi eklendi).
- **AndroidKeyStore AES-256-GCM (`PreferencesStore.kt`):** Android WireGuard özel anahtarı donanım destekli `AndroidKeyStore` ile şifrelenerek saklanır.
- **Sıkı Kurulum Kriptografik Doğrulaması (`scripts/install.ps1`):** SLSA/Cosign kanıtının bulunmaması ile kriptografik doğrulama hatası kesin ayrılır; bozuk/sahte imzada kurulum sertçe durdurulur.
- **Android WireGuard UDP DNS Düzeltmesi (`SingBoxConfigBuilder.kt`, `EndpointRacer.kt`):** `auto_detect_interface: false` altında çift-TLS MTU taşmasından kaynaklanan Roblox zaman aşımları giderildi.
- **Şeffaflık & Dokümantasyon (`SECURITY.md`):** Desteklenen sürümler `6.2.x` olarak güncellendi; dinamik WFP oturumunun çökme sınırı açıkça belgelendi.

## [6.2.0] - 2026-11-28

### Added
- **Yeni: OzeVPN Android Uygulaması (`android/`, Root Gerektirmez):** Kotlin + Jetpack Compose ve resmi SHA-256 doğrulamalı `sing-box 1.14.6` + `hev-socks5-tunnel 2.20.0` çekirdeğiyle yerel Android `VpnService` uygulaması; tek dokunuş Anadolu Vaşağı butonu, dual-stack IPv4+IPv6 TUN, otomatik Wi-Fi ↔ 4.5G/5G geçişi, `sing-box` Watchdog, Tam Koruma / Hibrit TR modları, 28 ağlı Reklam Kalkanı, Hızlı Ayarlar kutucuğu, 4/4 canlı erişim testi, sessiz güncelleme kontrolü ve kalıcı 4096-bit RSA release imzalaması.
- **Otomatik Windows + Android Tek-Tag Sürüm Hattı (`.github/workflows/release.yml`):** Her `v*.*.*` etiketinde Windows `.exe` ile birlikte kalıcı imzalı `OzeVPN-Android-arm64.apk`, `OzeVPN-Android-universal.apk`, Sigstore Cosign ve SLSA Build Provenance otomatik yayınlanır.
- **Anadolu Vaşağı İndirme Sayfası (`docs/index.html` — GitHub Pages):** Teknik olmayan kullanıcılar için OS algılamalı, tek tık Windows `.exe` ve Android `.apk` indirme vitrini.
- **Anadolu Vaşağı ("Orman Hayaleti") Marka Kimliği & 3 Durumlu Canlı Sistem Tepsisi:** Çok çözünürlüklü Anadolu Vaşağı `.exe` ikonu (`assets/ozevpn.ico`) ve Windows saat/takvim yanında canlı renk değiştiren 3 durumlu sistem tepsisi ikonları (`ozevpn-idle.ico` gri beklemede, `ozevpn-connecting.ico` kehribar bağlanıyor, `ozevpn-connected.ico` zümrüt bağlı).
- **4 Sekmeli Sade & Odaklı UI/UX (`web/index.html`, `web/style.css`, `web/app.js`):** Kalabalık tek ekran kokpit yerine `Bağlantı`, `Siteler & Test`, `Ağ & Gelişmiş` ve `Günlük` sekmeli modern masaüstü tasarımı; etkileşimli Anadolu Vaşağı güç butonu ve `≤ 120 KB` gömülü web bütçesi (`117.2 KB`).
- **Tek Seferlik Yönetici İzni (UAC'siz Otomatik Oyun TUN — `internal/installer/installer.go`):** 1 kez Yönetici (UAC) onayıyla `OzeVPN.exe` uygulamasını yönetici korumalı `%ProgramFiles%\OzeVPN` klasörüne kurar ve pil/süre uyumlu resmi Windows Task Scheduler (`\OzeVPN`, `/RL HIGHEST`) başlangıç görevi ekler; sonraki açılışlarda UAC sormadan tam Oyun TUN + Kill Switch ile başlar.
- **Avrupa POP Öncelikli 8-Endpoint WARP RTT Yarışçısı (`internal/warp/wg_native.go`, `EndpointRacer.kt`):** 8 resmi Cloudflare WARP Anycast uç noktasını tek geçici `sing-box` örneği içinde paralel yarıştırır; Roblox erişimini engellememek için İstanbul (`IST`) yerine en hızlı Avrupa POP'unu (`188.114.x.x`) önceliklendirir.
- **Sıfır Telemetri Manuel Sürüm Denetleyicisi (`GET /api/update/check`):** Kullanıcı tetiklemedikçe hiçbir harici sürüm sorgusu göndermez.
- **Canlı Windows Doğrulama Betiği (`tools/verify-live.ps1` + `docs/VERIFICATION.md`):** Salt-okunur, IP/MAC maskeli canlı sistem/sızıntı doğrulama paketi.

### Changed
- **2–4× Daha Yüksek TUN TCP Hızı (`internal/engine/singbox_builder.go`):** `tun-in` ağ yığını `"gvisor"` yerine `"mixed"` (Windows çekirdek TCP + gVisor UDP) moduna geçirildi.
- **Fail-Closed Güvenlik & Kill Switch Yedekleme:** `internal/config/config.go:Save()` DPAPI hatasında düz metne düşmez (fail-closed); `internal/killswitch/killswitch_windows.go` profil bazlı (`Domain`/`Private`/`Public`) Windows Firewall politikalarını JSON yedekleyip birebir geri yükler; CI'da `staticcheck@v0.8.2` ve `govulncheck@v1.10.0` sürüm pinlendi.

## [6.1.2] - 2026-11-27

### Security
- **Windows `%PATH%` Binary-Planting Hardening (`internal/procutil/sysbin.go`):** Pinned all system command invocations (`netsh.exe`, `icacls.exe`, `reg.exe`, `ipconfig.exe`, `net.exe`, `rundll32.exe`, `powershell.exe`) to absolute `%SystemRoot%\System32` paths.
- **Secure Session Cookie (`internal/server/server.go`):** Enabled `Secure: true` alongside `HttpOnly; SameSite=Strict` on `ozevpn_session` (closing GitHub CodeQL alert `#6`; **0 open CodeQL alerts**).
- **SonarCloud Triple-A (`A / A / A`) & Quality Gate `PASSED`:** Resolved all 31 SonarCloud bugs/security items (`0` bugs, `0` vulnerabilities, `0` security hotspots) and added `.sonarcloud.properties`.
- **SLSA Level 3 Signed Releases & Packaging:** Added `.goreleaser.yaml` + SHA-pinned `goreleaser/goreleaser-action` (`Packaging: 10/10`) and `slsa-framework/slsa-github-generator` v2.1.0 to attach cryptographically verifiable `multiple.intoto.jsonl` provenance to every release.

### Changed
- **Canonical GNU GPL-3.0 `LICENSE`:** Replaced root `LICENSE` and `LICENSES/GPL-3.0-or-later.txt` with verbatim 674-line FSF GNU GPL v3.0 text (`License: 10/10`).
- **Flagship Showcase README & Code Signing Policy:** Added dark/light vector certification & architecture cards (`assets/certifications-*.svg`, `assets/architecture-*.svg`), `CODE_SIGNING_POLICY.md` (SignPath Foundation), and Winget `1.10` (`en-US` + `tr-TR`) manifests.

## [6.1.1] - 2026-11-27

### Added
- **Ev Ağıyla Paylaşım (`LAN Proxy`) & Canlı Trafik Sayacı:** Tek tıkla yerel Wi-Fi'deki telefon/TV'leri tünele çıkarma (`share_lan_proxy`, varsayılan kapalı) ve `sing-box` yerel akışından canlı hız/oturum veri sayacı (`internal/engine/traffic.go`).
- **Tek Satır Kurulum & Paketleme:** SHA-256 doğrulamalı `scripts/install.ps1` ve WinGet v1.6 manifestleri (`packaging/winget/`).
- **Araçlar → Tanılama Kopyala:** IP/MAC/anahtarları otomatik maskelenmiş tek tıkla bug raporu çıktısı.
- **Marka & Global Vitrin:** Koyu/açık tema duyarlı Hero bannerlar (`assets/banner-*.svg`), `assets/logo.svg`, `assets/social-preview.png`, `README.en.md` ve canlı arayüz `docs/screenshots/demo.gif`.
- **Tedarik Zinciri & Güvenlik Otomasyonu:** Tam SHA-pinli GitHub Actions, `staticcheck`, canlı Windows `ozevpn.exe` HTTP/güvenlik duman testi, **FSFE REUSE 3.3**, **CodeQL SAST**, Linux Foundation **OpenSSF Scorecard**, Sigstore **SLSA Build Provenance** (`release.yml`), **SonarCloud** ve **Dependabot**.
- **Açık Kaynak Standartları:** Resmi `GPL-3.0` `LICENSE`, `REUSE.toml`, `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, `.gitattributes` ve GitHub Issue form şablonları.

### Changed
- **Standart Go Proje Düzeni:** `cmd/ozevpn`, `internal/server`, `assets/embed.go`, `web/embed.go` ve `scripts/build-single-exe.ps1` yapısına geçildi; çift ikon kopyaları tek kaynağa (`assets/`) indirildi.
- **Clean Code Refaktörü & `sing-box 1.16` Uyumu:** `buildHandlerWithAuth`, `Manager.Start` ve `BuildSingBoxConfig` modüler parçalara ayrıldı (tepe cyclomatic complexity `76 → 26`); deprecated `dns.independent_cache` kaldırıldı.
- **CI Biçim & Statik Analiz Kapısı:** `gofmt -l .`, `staticcheck ./...` ve `fsfe/reuse-action` zorunlu CI kapısına eklendi.

## [6.1.0] - 2026-11-27

### Added
- **Yerleşik Saf-Go Cloudflare WARP WireGuard (`internal/warp/wg_native.go`):** Harici `warp-cli` gerektirmeden tam Layer-3 TCP+UDP tüneli (`MTU 1280`, `25s` keepalive, DPAPI + NTFS DACL anahtar saklama); Roblox Error 279 ve Discord Voice UDP sorunu çözüldü.
- **Signal Cockpit Arayüzü (`docs/DESIGN.md`):** Canlı Tünel Rota Şeması (`Cihaz → Katman → Tünel → Çıkış`), bağlanınca otomatik `/api/trace` çıkış konumu tespiti, inline SVG ikon seti, erişilebilir CSS switch'ler, 3'lü `aria-live` bildirim yığını ve `<= 120 KB` toplam web bütçesi.
- **Güvenlik Sertleştirme:** 256-bit `X-OzeVPN-Token` + `HttpOnly; SameSite=Strict`, `Host`/`Origin`/`Sec-Fetch-Site` CSRF koruması, Windows Firewall fail-closed Kill Switch, dual-stack IPv6 TUN, şifreli DoH detour, 5/5 SHA-256 doğrulamalı tek-dosya EXE ve CycloneDX 1.5 SBOM.
