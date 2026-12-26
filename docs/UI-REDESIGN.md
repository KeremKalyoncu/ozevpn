# Arayüz yenileme: "Vaşak merkezde"

Durum: sahibi taslağı onayladı ve R1-R6 uygulandı (2026-12-26).
Taslak: `dist/taslak/a-vasak-merkezde.html` (git'e girmez; kaynağı yanındaki `a-kaynak.html`).

Taslaktan ayrılan yerler:

- Gelişmiş görünümde durum çubuğu menünün sağında değil, pencerenin tamamında.
- "Siteyi kurtar" Siteler bölümünde, "Erişim ve hız testi" Bağlantı bölümünde de var; ana ekrandaki kart yalnız Sade görünümde.
- "Şu an" kutularında web gecikmesi yerine toplam trafik var (gecikme için yeni uç gerekirdi).

## Amaç

İşlevler yerinde; şıklık ve okunurluk geride. Durum ve bağlanma ekranın en belirgin yeri olur, gerisi sakin kalır.

## Sınırlar (bugünkü kurallar geçerli)

- Yeni bağımlılık, yeni uç, yeni ayar alanı yok. Yalnız `web/app`, `tools/webtest` ve gerekiyorsa `tools/uidev`.
- Hiçbir denetim kaybolmaz (`UI-DELIVERY.md` eşitlik tablosu).
- Animasyon yalnız `transform` ve `opacity`; `prefers-reduced-motion`; `web/app` en çok 150 KB.
- Her metin TR ve EN; her iş klavyeyle; sürüklemenin düğme karşılığı var.
- Canlı VPN'e dokunulmaz; geliştirme sahte çekirdekle.

## Aşamalar

Her aşama ayrı commit'tir ve `node --test`, `ui-e2e.mjs`, 900 px ve 420 px ekran görüntüsüyle kapanır.

| Aşama | İçerik | Bitti sayılır |
|---|---|---|
| R1 Temel | Renk, yazı ölçeği, düğme, yan yana seçim, anahtar, gruplu satır | Bütün ekranlar yeni parçalarla, davranış aynı |
| R2 Vaşak | Büyük vaşak düğmesi (bağlan, iptal, kes, yeniden dene), durum halkası, büyük durum yazısı | Dört durum + "OzeVPN'e ulaşılamıyor"; ekran okuyucu etiketi duruma göre |
| R3 Sade | Uygulama karoları (harf rozeti), boş yollar tek satırda, sürüklerken açılır, öneri şeridi | Sürükle-bırak ve menüyle yol değişir; 900x720'de kaydırma yok |
| R4 Gelişmiş | Solda simgeli menü, üstte ince durum çubuğu, altı bölüm, uygulama araması | Eşitlik tablosundaki her denetim yerinde; 420 px'te menü yatay |
| R5 Pencereler | Ayarlar, sihirbaz, site kurtarıcı, testler, güncelleme kartı, bildirimler (en çok iki) | Bildirim hiçbir düğmeyi kalıcı kapatmaz; sihirbazda ilerleme noktaları |
| R6 Kapanış | `review-animations`, `break-ui`, `web-design-guidelines`; açık tema; İngilizce; RAM ölçümü; ekran görüntüleri ve belgeler | Kritik ve önemli bulgu yok; `dist/OzeVPN.exe` yeniden derlendi |

Bu koşuda düzelecek bilinen kusurlar: İngilizce ekranda Türkçe hazır grup adları (çeviri arayüzde yapılır),
klavyeyle açılan pencerelerin canlanması, bildirimlerin çıkış animasyonu.

## Testler

Uçtan uca senaryolar ekran öğelerine bağlıdır. Düzen değiştiği için seçiciler güncellenir; kontrol edilen
davranışlar azaltılmaz. Yeni davranışlar (vaşağa tıklama, arama, boş yol satırı) için kontrol eklenir.

## Açık kararlar

| Karar | Öneri |
|---|---|
| Uygulama karolarında gerçek uygulama simgesi | Şimdilik harf rozeti. Gerçek simge yeni bir uç ister; sonraya |
| Eski yerel pencere (WebView2 yoksa açılan) | Dokunulmaz |

## Geri alma

Her aşama ayrı commit olduğu için `git revert` ile tek tek geri alınır.
