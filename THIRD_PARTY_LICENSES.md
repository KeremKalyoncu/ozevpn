# Üçüncü Parti Bileşenler ve Lisans Bildirimi (SBOM)

OzeVPN çekirdeği **sıfır üçüncü parti Go modülü** kullanır (kök `go.mod` yalnızca Go standart kütüphanesi). Windows arayüz programı (`ui/`, `ozevpn-ui.exe`) ayrı bir modüldür ve aşağıdaki Go modüllerini içerir; pencere, Windows’un kendi WebView2 bileşeniyle çizilir (paketlenmez).
Tek-dosya masaüstü derlemesi (`scripts/build-single-exe.ps1`) tüm gömülü ikilileri `BINARY_CHECKSUMS.txt` üzerinden SHA256 ile doğrular ve makine-okunur CycloneDX 1.5 SBOM (`dist/sbom.cdx.json`) üretir.

| Bileşen | Sürüm | Kaynak | Lisans | Bütünlük |
| :--- | :--- | :--- | :--- | :--- |
| **Wails** (`bin/ozevpn-ui.exe` içinde) | `v3.2.0` | https://github.com/wailsapp/wails | MIT License | `ui/go.sum` |
| **go-ole** (`bin/ozevpn-ui.exe` içinde) | `v1.3.0` | https://github.com/go-ole/go-ole | MIT License | `ui/go.sum` |
| **golang.org/x/sys, x/term** (`bin/ozevpn-ui.exe` içinde) | `v0.48.0`, `v0.46.0` | https://go.googlesource.com/sys, /term | 3-Clause BSD License | `ui/go.sum` |
| **sing-box** (`bin/sing-box.exe`) | `v1.14.4` (`go1.26.10`) | https://github.com/SagerNet/sing-box | GNU General Public License v3.0 (GPL-3.0) | `BINARY_CHECKSUMS.txt` (SHA256) |
| **Wintun** (`bin/sing-box.exe` içinde, sing-box ile gelir) | sing-box `v1.14.4` ile gelen sürüm | https://www.wintun.net | WireGuard LLC Prebuilt Binaries License (hazır `wintun.dll` için; özgür yazılım lisansı değildir, izin verilen API üzerinden birlikte dağıtıma izin verir) | sing-box ikilisinin parçası |
| **Tor** (`bin/tor/tor/tor.exe`) | `0.4.9.17` (`OpenSSL 3.5.9`) | https://dist.torproject.org/torbrowser/ | 3-Clause BSD License | `BINARY_CHECKSUMS.txt` (SHA256) |
| **lyrebird (Snowflake PT)** (`bin/tor/tor/pluggable_transports/lyrebird.exe`) | Tor Bundle `16.0.3` | https://dist.torproject.org/torbrowser/ | 3-Clause BSD License | `BINARY_CHECKSUMS.txt` (SHA256) |
| **Tor GeoIP / GeoIPv6** (`bin/tor/data/geoip*`) | Tor Bundle `16.0.3` | https://dist.torproject.org/torbrowser/ | 3-Clause BSD / CC | `BINARY_CHECKSUMS.txt` (SHA256) |
| **sing-box (Android)** (`lib/*/libsingbox.so`) | `v1.14.6` | https://github.com/SagerNet/sing-box | GNU General Public License v3.0 (GPL-3.0) | `android/ANDROID_CHECKSUMS.txt` (SHA256) |
| **hev-socks5-tunnel (Android)** (`hev-socks5-tunnel.aar`) | `2.20.0` | https://github.com/heiher/hev-socks5-tunnel | MIT License | `android/ANDROID_CHECKSUMS.txt` (SHA256) |
| **Tor (Android)** (`lib/*/libtor.so`) + **Tor GeoIP** (`assets/tor/geoip`) | Tor Expert Bundle Android `16.0.3` | https://archive.torproject.org/tor-package-archive/torbrowser/16.0.3/ | 3-Clause BSD License | `android/ANDROID_CHECKSUMS.txt` (SHA256) |
| **Cloudflare WARP CLI** *(isteğe bağlı sistem aracı)* | Sistem kurulu sürüm | https://developers.cloudflare.com/warp-client/ | Cloudflare Terms (paketlenmez) | Sistem kurulumu |
| **React, React DOM** (site, `docs/app/`) | `19.3.1` | https://github.com/facebook/react | MIT License | `site/package-lock.json` |
| **GSAP, ScrollTrigger, @gsap/react** (site, `docs/app/`) | `3.15.1` | https://gsap.com | GSAP Standard “No Charge” License (özgür yazılım lisansı değildir; metin: https://gsap.com/standard-license) | `site/package-lock.json` |
| **Lenis** (site, `docs/app/`) | `1.3.32` | https://github.com/darkroomengineering/lenis | MIT License | `site/package-lock.json` |
| **COBE** (site, `docs/app/`) | `2.2.1` | https://github.com/shuding/cobe | MIT License | `site/package-lock.json` |
| **Space Grotesk** (site, `docs/app/`; README görselleri, `assets/readme/`) | `5.3.1` | https://github.com/floriankarsten/space-grotesk | SIL Open Font License 1.1 | `site/package-lock.json` |
| **JetBrains Mono** (site, `docs/app/`) | `5.3.1` | https://github.com/JetBrains/JetBrainsMono | SIL Open Font License 1.1 | `site/package-lock.json` |
| **Instrument Serif** (site, `docs/app/`) | `5.3.1` | https://github.com/Instrument/instrument-serif | SIL Open Font License 1.1 | `site/package-lock.json` |
