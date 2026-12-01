package com.keremkalyoncu.ozevpn

import com.keremkalyoncu.ozevpn.core.SingBoxConfigBuilder
import com.keremkalyoncu.ozevpn.core.TorExit
import com.keremkalyoncu.ozevpn.data.RoutingMode
import com.keremkalyoncu.ozevpn.data.WarpProfile
import org.json.JSONArray
import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Test

class TorExitTest {
    private val profile = WarpProfile(
        privateKey = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
        addressV4 = "172.16.0.2/32",
        addressV6 = "",
        peerPublicKey = "bmXOC+F1FxEMF9dyiK2H5/1SUtzH0JuVo51h2wPfgyo=",
        endpoint = "162.159.192.1",
        port = 2408,
        reserved = listOf(1, 2, 3),
    )

    @Test
    fun validatesCountryCodesAgainstInjection() {
        assertTrue(TorExit.isValid("de"))
        assertTrue(TorExit.isValid("nl"))
        for (bad in listOf("", "DE", "d", "deu", "tr", "d1", "de\n", "{de}", "de}\nExitNodes {us")) {
            assertFalse("accepted '$bad'", TorExit.isValid(bad))
        }
    }

    @Test
    fun torrcPinsExitCountryAndRejectsBadCodes() {
        val rc = TorExit.buildTorrc("/data/tor", "/data/tor/geoip", "at")
        assertTrue(rc.contains("ExitNodes {at}\n"))
        assertTrue(rc.contains("SocksPort 127.0.0.1:${TorExit.SOCKS_PORT}\n"))
        assertTrue(rc.contains("GeoIPFile /data/tor/geoip\n"))
        assertFalse(rc.contains("ControlPort"))
        try {
            TorExit.buildTorrc("/d", "/g", "de}\nControlPort 9051")
            fail("injected code accepted")
        } catch (_: IllegalArgumentException) {
        }
    }

    @Test
    fun noTorOutboundWithoutCountry() {
        val obj = JSONObject(SingBoxConfigBuilder.buildTunnelConfig(profile, RoutingMode.FULL, adBlockEnabled = false))
        assertFalse(obj.toString().contains(TorExit.OUTBOUND_TAG))
    }

    @Test
    fun countryRoutesOnlyWebTcpThroughTorAfterKeepRules() {
        for (mode in RoutingMode.entries) {
            val obj = JSONObject(
                SingBoxConfigBuilder.buildTunnelConfig(profile, mode, adBlockEnabled = true, torSocksPort = TorExit.SOCKS_PORT)
            )
            val outs = obj.getJSONArray("outbounds")
            val tor = (0 until outs.length()).map { outs.getJSONObject(it) }.single { it.getString("tag") == TorExit.OUTBOUND_TAG }
            assertEquals("socks", tor.getString("type"))
            assertEquals("127.0.0.1", tor.getString("server"))
            assertEquals(TorExit.SOCKS_PORT, tor.getInt("server_port"))

            val rules = obj.getJSONObject("route").getJSONArray("rules")
            val list = (0 until rules.length()).map { rules.getJSONObject(it) }
            val torIdx = list.indexOfFirst { it.optString("outbound") == TorExit.OUTBOUND_TAG }
            val keepIdx = list.indexOfFirst {
                it.optString("outbound") == "warp-fast" && it.has("domain_suffix") &&
                    (it.get("domain_suffix") as JSONArray).toString().contains("discord.com")
            }
            val cidrIdx = list.indexOfFirst { it.optString("outbound") == "warp-fast" && it.has("ip_cidr") }
            val quicIdx = list.indexOfFirst { it.optString("network") == "udp" && it.optString("action") == "reject" }
            val privIdx = list.indexOfFirst { it.optBoolean("ip_is_private") }
            assertTrue(torIdx > 0 && keepIdx in 0 until torIdx && cidrIdx in 0 until torIdx && quicIdx in 0 until torIdx)
            assertTrue(privIdx in 0 until keepIdx)
            val torRule = list[torIdx]
            assertEquals("tcp", torRule.getString("network"))
            assertEquals("[80,443]", torRule.getJSONArray("port").toString())
            if (mode == RoutingMode.HYBRID_TR) {
                val trIdx = list.indexOfFirst { it.optString("outbound") == "direct" && it.has("domain_suffix") }
                assertTrue("TR direct must win over Tor", trIdx in 0 until torIdx)
            }
            assertEquals("warp-fast", obj.getJSONObject("route").getString("final"))
        }
    }
}
