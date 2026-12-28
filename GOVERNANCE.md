# Proje Yönetimi (Governance)

OzeVPN tek kişinin yönettiği açık kaynak bir projedir. Bu belge kararların nasıl alındığını, kimin neye erişebildiğini ve anahtarların nasıl yönetildiğini yazar.

## Kararlar
- Son kararı proje sahibi verir. Öneriler [Issues](https://github.com/KeremKalyoncu/ozevpn/issues) ve [Discussions](https://github.com/KeremKalyoncu/ozevpn/discussions) üzerinden herkese açık tartışılır.
- Kalıcı mimari kararlar gerekçesiyle [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) içine yazılır. Yön ve sınırlar [docs/ROADMAP.md](docs/ROADMAP.md) belgesindedir.
- `main` dalına değişiklik yalnız pull request ile ve zorunlu kontroller geçince girer. Kural proje sahibini de bağlar.

## Roller ve sorumluluklar
| Rol | Kim | Görevi |
| :--- | :--- | :--- |
| Proje sahibi ve bakımcı | [@KeremKalyoncu](https://github.com/KeremKalyoncu) | Issue ve pull request'leri inceler, birleştirir, sürüm yayımlar, anahtarları ve alan adını yönetir |
| Güvenlik sorumlusu | [@KeremKalyoncu](https://github.com/KeremKalyoncu) | Özel güvenlik bildirimlerini [SECURITY.md](SECURITY.md) içindeki sürelere göre yanıtlar |
| Katkıcı | Pull request gönderen herkes | [CONTRIBUTING.md](CONTRIBUTING.md) kurallarına uyar; depoya yazma yetkisi yoktur |

## Hassas kaynaklara erişim
| Kaynak | Erişimi olan |
| :--- | :--- |
| GitHub deposu (yönetici), sürüm yayımlama, GitHub Secrets | @KeremKalyoncu |
| Android imza anahtarı, güncelleme ve katalog imza anahtarları | @KeremKalyoncu |
| `ozevpn.tech` alan adı | @KeremKalyoncu |

Yazma yetkisi yalnız projeye bir süre düzenli katkı vermiş kişilere, geçmiş katkıları incelendikten sonra verilir. Yetki önce işin gerektirdiği en düşük düzeyde açılır, iki adımlı giriş şarttır ve bu tablo aynı anda güncellenir.

## Gizli anahtarlar
- Sürüm anahtarları GitHub Secrets içinde durur ve yalnız sürüm iş akışında okunur. Pull request'ler bu anahtarları görmez. Katalog anahtarı CI'a hiç verilmez.
- Depoya anahtar yazılmaz; GitHub gizli anahtar taraması ve gönderim koruması açıktır, CI ayrıca tarar.
- Sızıntı şüphesinde anahtar hemen değiştirilir ve kullanıcılara duyurulur. Yöntem: [docs/OPERATIONS.md](docs/OPERATIONS.md).

## Süreklilik
Şu an ikinci bir bakımcı yoktur; proje sahibi devam edemezse yeni sürüm yayımlanamaz. Kaynak kod GPL-3.0-or-later olduğu için herkes projeyi çatallayıp sürdürebilir, fakat eski kurulumlar yeni bir imza anahtarını kabul etmez. Güvenilir bir ikinci bakımcı bulmak yol haritasındadır.
