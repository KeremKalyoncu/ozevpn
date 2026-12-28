# OzeVPN'e Katkı Rehberi (Contributing Guide)

OzeVPN'e katkıda bulunmak istediğin için teşekkürler! Bu proje **sıfır harici Go/npm bağımlılığı**, sade okunabilir kod ve doğrulanabilir güvenlik ilkeleri üzerine kuruludur.

## Geliştirme İlkeleri
1. **Sıfır Harici Bağımlılık:** `go.mod` yalnızca Go standart kütüphanesini kullanır; `web/` dizini derleyici/bundler olmadan saf HTML5 + CSS3 + Vanilla JS (`<= 220 KB`, `TestWebUIBudgetAndAccessibilityContract` denetler) olarak kalır. Ana pencere ayrı bir modüldür (`ui/`, Wails; arayüz dosyaları `web/app/`, en çok 150 KB). Yedek pencere ve bildirim kartı `internal/panel` içinde yalnız Windows API ile çizilir.
2. **Standart Go Düzeni:** Giriş noktası `cmd/ozevpn`, iç paketler `internal/<domain>`, statik gömme kaynakları `assets/` ve `web/` altındadır.
3. **Güvenlik Önce Gelir:** Yeni bir API uç noktası, özel sunucu ayrıştırıcısı veya ağ kuralı ekliyorsan mutlaka negatif güvenlik testlerini (`internal/server/server_test.go`, `internal/engine/engine_test.go`) birlikte ekle.

## Sürüm Numarası ve Commit Mesajları
- Sürüm numarası çıkış tarihini gösterir: `yıl.ay.sıra`. 2027 Ocak'ın ilk sürümü `27.1.0`, ikincisi `27.1.1`, Şubat'ın ilki `27.2.0`. Android `versionCode` aynı bilgiyi ikişer haneyle yazar (`270100`), yoksa 28.1 sayıca 27.12'nin altında kalır.
- Commit mesajında ve PR başlığında sürüm numarası yazılmaz; numara yalnız etikette, GitHub Releases'ta ve `CHANGELOG.md` içinde durur. Örnek: `chore(release): prepare the next release`. Bunu denetleyen kancayı bir kez kur: `cp scripts/commit-msg.sh .git/hooks/commit-msg`.
- Her commit `Signed-off-by: Adın <e-postan>` satırı taşır. Bu satırla [Developer Certificate of Origin](https://developercertificate.org/) metnini kabul eder, kodu bu lisansla paylaşma hakkın olduğunu beyan edersin. `git commit -s` satırı kendisi ekler; unuttuysan `git rebase --signoff origin/main` dalındaki commit'leri tamamlar. CI, satırı eksik olan pull request'i geçirmez.

## Katkı Gönderme Adımları
1. Hata ya da öneri için [Issue](https://github.com/KeremKalyoncu/ozevpn/issues/new/choose) aç; soru ve fikirler için [Discussions](https://github.com/KeremKalyoncu/ozevpn/discussions) kullanılır. Büyük bir değişikliğe başlamadan önce orada konuş.
2. Depoyu çatalla (fork), `main` üzerinden yeni bir dal aç ve değişikliği orada yap.
3. Commit'leri `git commit -s` ile at, aşağıdaki kontrolleri çalıştır, sonra `main` dalına bir pull request aç; neyi neden değiştirdiğini yaz.
4. Zorunlu CI kontrolleri geçince proje sahibi inceler ve birleştirir. Gönderdiğin kod GPL-3.0-or-later ile yayımlanır.

## Pull Request Öncesi Zorunlu Kontroller
```powershell
gofmt -l .
go vet ./...
go test -race -cover ./...
node --check web/theme.js
Get-ChildItem web/js/*.js | ForEach-Object { node --check $_.FullName }
node --test tools/webtest/web.test.mjs
```

`-race` bir C derleyicisi (gcc) ister; yoksa `go test ./...` çalıştır, yarış denetimini CI yapar. `internal/panel` testleri ekranda kısa süre gerçek pencere açar.

Aynı kontroller her pull request'te ve `main` dalına her birleştirmede GitHub Actions üzerinde yeniden çalışır.

## Kabul Koşulları
- Yeni özellik testiyle, hata düzeltmesi hatayı yakalayan bir testle gelir. Test yazılamıyorsa nedeni pull request'e yazılır.
- Testler, `staticcheck`, `govulncheck` ve REUSE lisans kontrolü geçer.
- Kod mevcut biçimi izler; istenmeyen yeniden düzenleme içermez. Yeni bağımlılık önce Issue'da konuşulur ([docs/DEPENDENCIES.md](docs/DEPENDENCIES.md)).
- Kullanıcının göreceği değişiklik `CHANGELOG.md` içine yazılır; arayüz metni Türkçe ve İngilizce eklenir.

## Güvenlik Açığı Bildirimi
Güvenlik açıklarını herkese açık Issue olarak açmayın; lütfen [SECURITY.md](SECURITY.md) dosyasındaki yönergeyi izleyin.
