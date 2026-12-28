# Bağımlılıklar

## Nasıl seçilir
- Çekirdek (`go.mod`) yalnız Go standart kütüphanesini kullanır; yeni modül eklenmez.
- Başka bir parçaya bağımlılık ancak kendimiz yazmak daha riskliyse eklenir. Lisansı GPL-3.0 ile birlikte dağıtıma uygun, bakımı süren ve kararlı sürümü olan projeler seçilir.
- Eklenen her bileşen [THIRD_PARTY_LICENSES.md](../THIRD_PARTY_LICENSES.md) içine yazılır.

## Nereden alınır ve nasıl sabitlenir
| Parça | Liste | Araç | Bütünlük |
| :--- | :--- | :--- | :--- |
| Çekirdek | `go.mod` | Go modülleri | Dış modül yok |
| Arayüz programı | `ui/go.mod` | Go modülleri | `ui/go.sum` |
| Android | `android/app/build.gradle.kts` | Gradle | Resmi Google ve Maven Central depoları |
| Site | `site/package.json` | npm (`npm ci`) | `site/package-lock.json` |
| sing-box ve Tor (Windows) | `scripts/fetch-runtime.ps1` | Resmi arşivler | `BINARY_CHECKSUMS.txt` (SHA-256) |
| sing-box, Tor ve hev-socks5-tunnel (Android) | `android/ANDROID_CHECKSUMS.txt` | Resmi arşivler | SHA-256 |
| CI eylemleri | `.github/workflows/` | GitHub Actions | Commit özetine sabitli |

## Nasıl izlenir
- `govulncheck` her pull request'te Go kodunu bilinen açıklara karşı tarar; bulgu çıkarsa kontrol kırılır.
- Dependabot güvenlik uyarıları açıktır; CI eylemleri için haftalık güncelleme pull request'i açar. Öteki parçaların sürümü elle izlenir.
- Kritik ve yüksek önemdeki, bizi etkileyen açıklar yeni sürümden önce kapatılır. Etkilemiyorsa gerekçesi pull request'e yazılır.
- Yayımlanan her sürüme CycloneDX biçiminde bir bileşen listesi (`sbom.cdx.json`) eklenir.
