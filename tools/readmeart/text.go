package main

type lang struct {
	code                      string
	heroLine, heroSub         string
	chips                     []string
	featuresTitle             string
	features                  [6][3]string
	routesTitle, routesSub    string
	routes                    [5][2]string
	device, shield            string
	stepsTitle                string
	steps                     [3][3]string
	trustTitle, measured      string
	passed, failed, compliant string
	selfAssessed, tens        string
	securityGrade, reuseSub   string
	provenanceSub, ciSub      string
}

var langs = []lang{
	{
		code:          "tr",
		heroLine:      "Engelli servislere ücretsiz, açık kaynak VPN",
		heroSub:       "Hesap yok · OzeVPN sunucusu yok · telemetri yok",
		chips:         []string{"Windows", "Android", "GPL-3.0"},
		featuresTitle: "Neler yapar?",
		features: [6][3]string{
			{"Oyun ve ses", "Cloudflare WARP (WireGuard) ile", "Discord sesi ve Roblox için UDP"},
			{"Türk IP, tam hız", "Windows DPI kırıcı modu: engel,", "tünel kullanmadan aşılır"},
			{"Her servise ayrı yol", "Discord, YouTube, Wattpad ve daha", "fazlası, hepsi aynı anda"},
			{"Bankalar direkt", "Bankalar, e-Devlet ve yerel ağ", "tünelin dışında kalır"},
			{"Kill Switch", "Windows'ta bağlantı düşerse", "trafik açıktan çıkmaz"},
			{"Evdeki diğer cihazlar", "Telefon ve TV, aynı Wi-Fi'den", "Windows bilgisayarını kullanır"},
		},
		routesTitle: "Tek uygulama, birçok yol",
		routesSub:   "Windows'ta her servisin nereden çıkacağını sen seçersin",
		routes: [5][2]string{
			{"Direkt", "Bankalar, e-Devlet, yerel ağ"},
			{"DPI kırıcı", "Türk IP kalır, engelli site parçalanmış TLS ile açılır"},
			{"Hızlı tünel (WARP)", "TCP ve UDP: oyun, ses, genel trafik"},
			{"Avrupa (Tor + Snowflake)", "Avrupa konumu isteyen web siteleri"},
			{"Kendi sunucun", "VLESS veya WireGuard"},
		},
		device:     "senin cihazında",
		shield:     "IPv6 koruması · şifreli DNS · Windows'ta Kill Switch",
		stepsTitle: "Üç adımda hazır",
		steps: [3][3]string{
			{"İndir", "Releases sayfasından kurulum", "dosyasını ya da APK'yı al"},
			{"İzin ver", "Windows'ta yönetici onayı,", "Android'de VPN izni"},
			{"Bağlan", "Vaşağa dokun, servislerin", "açılıp açılmadığını gör"},
		},
		trustTitle:    "Denetim panosu",
		measured:      "ölçüm:",
		passed:        "Geçti",
		failed:        "Kaldı",
		compliant:     "Uyumlu",
		selfAssessed:  "öz değerlendirme",
		tens:          "%d / %d kontrol tam puan",
		securityGrade: "Güvenlik notu",
		reuseSub:      "her dosyanın lisansı belli",
		provenanceSub: "derleme kanıtı + SBOM",
		ciSub:         "her push'ta güvenlik taraması",
	},
	{
		code:          "en",
		heroLine:      "Free, open-source VPN for blocked services",
		heroSub:       "No account · no OzeVPN server · no telemetry",
		chips:         []string{"Windows", "Android", "GPL-3.0"},
		featuresTitle: "What it does",
		features: [6][3]string{
			{"Games and voice", "UDP for Discord voice and Roblox", "over Cloudflare WARP (WireGuard)"},
			{"Local IP, full speed", "Windows DPI-bypass mode opens", "blocked sites without a tunnel"},
			{"A route per service", "Discord, YouTube, Wattpad and", "more, all at the same time"},
			{"Banking stays direct", "Banks, e-government and your", "local network skip the tunnel"},
			{"Kill switch", "On Windows, traffic does not", "leak if the tunnel drops"},
			{"Other devices at home", "Phones and TVs on the same Wi-Fi", "can use your Windows PC"},
		},
		routesTitle: "One app, many routes",
		routesSub:   "On Windows you choose where each service goes out",
		routes: [5][2]string{
			{"Direct", "Banks, e-government, local network"},
			{"DPI bypass", "Keeps your IP, opens sites with fragmented TLS"},
			{"Fast tunnel (WARP)", "TCP and UDP: games, voice, everything else"},
			{"Europe (Tor + Snowflake)", "Websites that need a European location"},
			{"Your own server", "VLESS or WireGuard"},
		},
		device:     "on your device",
		shield:     "IPv6 protection · encrypted DNS · kill switch on Windows",
		stepsTitle: "Ready in three steps",
		steps: [3][3]string{
			{"Download", "Get the setup file or the APK", "from the Releases page"},
			{"Allow", "Administrator approval on", "Windows, VPN permission on Android"},
			{"Connect", "Tap the lynx and see which", "services are reachable"},
		},
		trustTitle:    "Audit board",
		measured:      "measured",
		passed:        "Passed",
		failed:        "Failed",
		compliant:     "Compliant",
		selfAssessed:  "self-assessed",
		tens:          "%d of %d checks at full score",
		securityGrade: "Security rating",
		reuseSub:      "every file has a license",
		provenanceSub: "build provenance + SBOM",
		ciSub:         "security scan on every push",
	},
}
