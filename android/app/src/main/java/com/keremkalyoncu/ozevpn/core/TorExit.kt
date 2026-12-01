package com.keremkalyoncu.ozevpn.core

import java.util.Locale

/** One selectable Tor exit country. [speed]: 3 strong, 2 medium, 1 weak exit capacity. */
data class TorCountry(val code: String, val speed: Int) {
    val suggested: Boolean get() = speed == 3

    /** Localized country name ("Almanya"), falling back to the upper-case code. */
    fun displayName(locale: Locale = Locale.forLanguageTag("tr")): String =
        Locale.Builder().setRegion(code.uppercase(Locale.ROOT)).build()
            .getDisplayCountry(locale).ifBlank { code.uppercase(Locale.ROOT) }
}

/**
 * Exit-country selection, shared rules with the Windows build (internal/server/countries.go,
 * internal/engine/singbox_builder.go). Only web traffic leaves through Tor; games, voice and UDP
 * stay on the fast WARP tunnel.
 */
object TorExit {
    const val SOCKS_PORT = 19050
    const val OUTBOUND_TAG = "tor-exit"

    private val codeRe = Regex("^[a-z]{2}$")

    /** Countries with a healthy number of Tor exits (same list as the Windows fallback). */
    val countries: List<TorCountry> = listOf(
        TorCountry("nl", 3), TorCountry("de", 3), TorCountry("us", 3),
        TorCountry("at", 3), TorCountry("se", 3), TorCountry("fr", 3),
        TorCountry("ch", 2), TorCountry("fi", 2), TorCountry("ca", 2),
        TorCountry("pl", 2), TorCountry("ro", 2), TorCountry("lu", 2),
        TorCountry("gb", 1),
    )

    /** Guard against torrc injection: only [a-z]{2} codes from the offered list are accepted. */
    fun isValid(code: String): Boolean = codeRe.matches(code) && countries.any { it.code == code }

    /** Services that break or get flagged behind Tor exits; they stay on WARP. */
    val keepOnWarpDomains: List<String> = listOf(
        "discord.com", "discord.gg", "discordapp.com", "discordapp.net", "discord.media",
        "roblox.com", "rbxcdn.com", "rbx.com", "robloxlabs.com",
        "steampowered.com", "steamcommunity.com", "steamserver.net", "steamcontent.com",
        "epicgames.com", "riotgames.com", "ea.com", "playstation.net", "xboxlive.com",
        "whatsapp.com", "whatsapp.net", "telegram.org", "t.me", "signal.org",
    )

    /** Cloudflare DNS/trace IPs stay on WARP so status, ping and DNS never go through Tor. */
    val keepOnWarpCidrs: List<String> = listOf("1.1.1.1/32", "1.0.0.1/32")

    fun buildTorrc(dataDir: String, geoipPath: String, code: String, socksPort: Int = SOCKS_PORT): String {
        require(isValid(code)) { "geçersiz ülke kodu" }
        return buildString {
            append("SocksPort 127.0.0.1:").append(socksPort).append('\n')
            append("DataDirectory ").append(dataDir).append('\n')
            append("GeoIPFile ").append(geoipPath).append('\n')
            append("ClientOnly 1\n")
            append("ClientUseIPv6 0\n")
            append("AvoidDiskWrites 1\n")
            append("ExitNodes {").append(code).append("}\n")
            append("StrictNodes 0\n")
            append("Log notice stdout\n")
        }
    }
}
