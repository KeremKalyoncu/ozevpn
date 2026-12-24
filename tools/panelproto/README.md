# Yerel panel denemesi

Edge penceresi yerine saf Go + Win32 ile çizilen küçük bir panel. Uygulamaya dahil değildir; bellek, erişilebilirlik ve emek karşılaştırması için durur. Yönetici izni istemez, ağ ayarı değiştirmez.

```powershell
go run ./tools/panelproto -fake      # 1. pencere: gerçek API, sahte tünel
go run ./tools/panelproto            # 2. pencere: panel (-light, -lang en)
```

## Ölçüm (2026-12-24, Windows 11, aynı sahte API)

| | Yerel panel | Edge paneli |
| :--- | :--- | :--- |
| Süreç sayısı | 1 | 11 |
| Özel bellek | 48,8 MB | 332,2 MB |

Aynı program penceresiz 46,9 MB tutuyor; yani pencere uygulamanın içinde açılırsa eklediği bellek yaklaşık 2 MB'tır.

## Ne hazır geliyor, ne emek istiyor

- **Hazır:** Tab, Enter ve Alt+harf ile kullanım; ekran okuyucu için düğme ve liste adları; açık tema; ekran ölçeği (DPI).
- **Emek ister:** Koyu temada açılır listeler belgelenmemiş bir Windows çağrısına dayanıyor. "Bağlandı" gibi değişikliklerin sesli duyurulması ve yüksek karşıtlık teması eklenmedi. Metinler web panelinden ayrı tutulduğu için TR/EN çevirisi ortak bir kaynağa taşınmalı.
- **Denenmedi:** Narrator/NVDA ile gerçek kullanım, farklı ölçekli iki ekran arasında taşıma, yönetici izniyle çalışan süreç içinde açma.
- **Kapsam dışı:** Site Kurtarıcı, kurulum sihirbazı, günlük, Tor ülkesi, özel sunucu ve diğer ayarlar.
