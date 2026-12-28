# OzeVPN — Arayüz Tasarım Sistemi (`docs/DESIGN.md`)

OzeVPN'in yüzeyleri aynı görsel dili kullanır:

| Yüzey | Kod | İçerik |
| :--- | :--- | :--- |
| Yerel ana pencere | `internal/panel` (Direct2D/DirectWrite + Win32 denetimleri) | Bağlan/kes, durum, servis yolları |
| Web paneli ("Diğer ayarlar") | `web/` | Öteki bütün ayarlar, kurulum sihirbazı, güncelleme |
| Android uygulaması | `android/app/src/main/java/com/keremkalyoncu/ozevpn/ui` (Compose) | Sade ve Gelişmiş görünüm; renkler `web/app/app.css` ile aynı, `ui/theme/Theme.kt` içinde |

Renkte tek kaynak `web/style.css` dosyasıdır; `internal/panel/scene_windows.go` içindeki `darkPalette` ve `lightPalette` ondan alınır. Bir token değişirse iki dosya ve bu tablo birlikte güncellenir.

## Kimlik
- Koyu, sakin yüzeyler; tek vurgu rengi yeşil. Vaşak logosu aynı zamanda bağlan düğmesidir.
- Renk yalnız anlam taşır: durum ya da servisin yolu. Hiçbir bilgi yalnız renkle verilmez, yanında metni de vardır.
- Emoji ve süs amaçlı kart kullanılmaz.

## Renk token'ları
| Token | Koyu | Açık | Kullanım |
| :--- | :--- | :--- | :--- |
| `--bg-canvas` | `#070b0f` | `#f3f6f5` | Ana arka plan |
| `--bg-surface` | `#0e141c` | `#ffffff` | Kart yüzeyi |
| `--bg-surface-2` | `#141c27` | `#f6f9f8` | Kart içindeki kutu, kutucuk, düğme, açık menü |
| `--bg-surface-3` | `#1b2533` | `#ebf1ef` | Üzerine gelinen ya da menüde işaretli satır |
| `--bg-inset` | `#080c12` | `#eef3f1` | Basılı düğme, günlük alanı |
| `--border-subtle` | `rgba(148,163,184,0.14)` | `rgba(15,23,42,0.10)` | Kart ve kutu kenarı, ayırıcı çizgi |
| `--border-control` | `rgba(148,163,184,0.26)` | `rgba(15,23,42,0.22)` | Düğme ve açılır liste kenarı, "Otomatik" yolunun rengi |
| `--border-hover` | `rgba(16,185,129,0.55)` | `rgba(5,150,105,0.55)` | Üzerine gelinen denetimin kenarı |
| `--text-primary` | `#eef4f2` | `#0b1418` | Ana metin, veri |
| `--text-secondary` | `#98a8b8` | `#475569` | Etiket, açıklama, "Direkt" yolunun rengi |
| `--signal-accent` | `#10b981` | `#059669` | Seçili sekme, anahtar, birincil düğme |
| `--signal-text` | `#6ee7b7` | `#047857` | Sürüm ve süre rozetindeki metin |
| `--status-ok` | `#10b981` | `#047857` | Bağlı, açık uygulama noktası, "Tünel" yolu |
| `--status-warn` | `#f59e0b` | `#b45309` | Bağlanıyor, "Engelli" rozeti |
| `--status-danger` | `#fb7185` | `#be123c` | Hata |
| `--route-dpi` | `#38bdf8` | `#0369a1` | "DPI kırıcı" yolu |
| `--route-europe` | `#a78bfa` | `#6d28d9` | "Avrupa" yolu |
| `--focus-ring` | `#34d399` | `#059669` | Klavye odağı |

Yerel pencerede farklar:
- Açık temada küçük rozet metinleri koyulaştırılmıştır (`okText` `#065f46`, `warnText` `#92400e`). `TestTextContrast` metin kontrastını denetler.
- Windows'un yüksek karşıtlık temasında yalnız sistem renkleri kullanılır.

## Tipografi
| Aile | Yazı tipi | Kullanım |
| :--- | :--- | :--- |
| Arayüz | Segoe UI Variable, yoksa Segoe UI | Bütün metin |
| Veri | Cascadia Mono, yoksa Consolas | Süre, hız, gecikme, sürüm, IP |
| Simge | Yerel pencere: Segoe Fluent Icons, yoksa Segoe MDL2 Assets. Web: `web/index.html` içindeki `24×24` SVG sprite | Düğme simgeleri |

Yerel pencerede boyutlar (96 DPI): durum başlığı 20, uygulama adı 17, kart başlığı 15, gövde ve düğme 13, veri 12, etiket 11,5, "Engelli" rozeti 11. Harici yazı tipi ya da CDN isteği yoktur.

## Biçim
- **Köşe:** küçük kutu ve düğme 8, kutucuk 12, kart 18, rozet tam yuvarlak; bağlan düğmesi 32.
- **Bağlan düğmesi:** 122 × 122, içinde 86'lık vaşak. Bağlıyken çevresinde ikinci bir halka, bağlanırken yavaşça genişleyip solan sarı halka vardır.

## Yerel ana pencere
- **Yerleşim (`geometry.go`):** üstte logo, ad, sürüm ve **Diğer ayarlar**; solda bağlantı kartı (düğme, durum ve süre, açıklama, Çıkış, Kapsam, Canlı trafik, Web gecikmesi, **Ölç**); sağda **Servis yolları** kartı (açıklama, yol özeti, "Şu an açık" satırı, üç sütun kutucuk). Katalog büyürse sütun eklenir.
- **Ölçek:** monitörün ölçeğini izler; pencere ekrana sığmazsa küçülür. `TestTextsFit` iki dilde sığmayan sabit metni yakalar.
- **Kutucuk:** kutucuğun tamamı bir açılır listedir. Sol kenar yolun rengidir; "Engelli" rozeti ve açık uygulamanın yeşil noktası üst satırdadır. Yolun açıklaması, üzerine gelince ya da klavye odağında kartın üstündeki açıklama satırında çıkar.
- **Yol menüsü:** her satırda yolun renk karesi ve adı vardır; kataloğun önerdiği yol "(önerilen)" yazar. İşaretli satırın zemini açılır ve solunda yeşil çizgi görünür. Kapalı kutucukta "(önerilen)" yazmaz.
- **Yol özeti:** sayılar ve "Şu an açık" satırı kayıtlı ayardan değil, kutucukların gösterdiği yollardan hesaplanır (`TestSummaryMatchesTheTiles`).
- **Hareket:** üzerine gelme geçişi 140 ms'dir. Windows animasyonları kapalıysa hareket yoktur.
- **Klavye ve ekran okuyucu:** denetimler gerçek Win32 denetimidir. Tab ve ok tuşları, Enter, Alt+harf ve `Alt+C` (bağlan/kes) çalışır. Odak halkası yalnız klavye kullanılırken görünür. Durum, açıklama ve gecikme değişince duyurulur; süre ve hız duyurulmaz.
- **Tema:** Windows'un temasını izler; ayrı tema düğmesi yoktur.

## Web paneli
- **Yerleşim:** en fazla 860 px genişlikte tek sütun; üst çubuk (dil, tema, **Araçlar** menüsü) ve dört sekme (Bağlantı, Siteler & Test, Ağ & Gelişmiş, Günlük). 720 px altında sekmeler iki sütuna, kutucuklar tek sütuna iner; yol listeleri en az 44 px yüksekliktedir.
- **Hareket:** geçişler 180 ms'dir; `prefers-reduced-motion: reduce` altında kapanır.
- **Klavye ve erişilebilirlik:** `Alt+C` bağlan/kes, `Alt+T` siteleri test et, `/` Site Kurtarıcı, `Escape` kapat. Aynı anda en fazla 3 bildirim görünür; pencere kapanınca odak geri döner.
- **Bütçe:** gömülü `web/*` toplamı en fazla 220 KB'tır (`TestWebUIBudgetAndAccessibilityContract`).
