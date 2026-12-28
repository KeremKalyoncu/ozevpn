# Dış Arayüzler

Yayımlanan programların dışarıyla konuştuğu bütün noktalar. Uzak servislere giden bağlantılar [PRIVACY.md](../PRIVACY.md) içindedir.

## Windows: yerel API (`http://127.0.0.1:7777`)
Yalnız bu bilgisayardan erişilir. Kararlı bir genel API değildir; sürümler arasında değişebilir.

- Yerel olmayan `Host` başlığı reddedilir (DNS rebinding koruması).
- `/api/healthz` dışındaki `/api/` uçları oturum anahtarı ister. Okuma istekleri `X-OzeVPN-Token` başlığını ya da HttpOnly çerezi, yazma istekleri yalnız başlığı kabul eder.
- Yazma isteklerinde yabancı `Origin` ve `Sec-Fetch-Site` reddedilir, gövde en çok 1 MB olabilir.
- Hatalar `{"error": "..."}` biçiminde döner. Sık istek `429` alır.

| Uç | İşi |
| :--- | :--- |
| `/api/healthz`, `/api/status`, `/api/metrics`, `/api/netinfo` | Durum, sayaçlar, ağ bilgisi |
| `/api/connect`, `/api/disconnect`, `/api/reload`, `/api/new-identity` | Tüneli yönetir |
| `/api/config` | Ayarları okur (GET) ve yazar (POST) |
| `/api/services`, `/api/services/running`, `/api/apps/installed` | Servis kataloğu ve algılanan uygulamalar |
| `/api/probe`, `/api/trace`, `/api/speedtest`, `/api/rescue` | Erişim testi, çıkış konumu, hız, site kurtarma |
| `/api/tor/countries` | Tor çıkış ülkeleri |
| `/api/install/status`, `/api/install/setup`, `/api/relaunch-admin` | Kurulum ve yönetici geçişi |
| `/api/update/status`, `/api/update/check`, `/api/update/apply` | Güncelleme |
| `/api/export/openwrt` | Router için sing-box yapılandırması |
| `/api/emergency-reset`, `/api/shutdown` | Ağ ayarlarını geri alma, kapatma |
| `/`, `/app/`, `/auth`, `/proxy.pac`, `/favicon.ico`, `/brand.png` | Arayüz dosyaları, oturum açma, proxy betiği |

## Windows: yerel proxy
Bağlıyken `proxy_port` ayarındaki kapıda HTTP ve SOCKS5 kabul edilir. Varsayılan olarak yalnız bu bilgisayara açıktır; `share_lan_proxy` açılırsa yerel ağdaki cihazlar da kullanabilir.

## Windows: komut satırı
`-addr`, `-autoconnect`, `-no-browser`, `-no-tray`, `-silent`, `-takeover`, `-install-admin-task`, `-register-startup`, `-unregister-startup`, `-quit`, `-uninstall`. Açıklamalar için: `OzeVPN.exe -h`.

## Android
- `VpnService` ile sistemin VPN arayüzü; dışarıya açık değildir.
- Hızlı Ayarlar kutucuğu; yalnız sistem bağlanabilir.
- `127.0.0.1` üzerindeki yerel sing-box kapısı; yalnız cihazın içinden erişilir.
