package com.keremkalyoncu.ozevpn

import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.luminance
import com.keremkalyoncu.ozevpn.core.Format
import com.keremkalyoncu.ozevpn.data.LaneItem
import com.keremkalyoncu.ozevpn.data.LaneRoute
import com.keremkalyoncu.ozevpn.data.RoutingMode
import com.keremkalyoncu.ozevpn.data.ThemeChoice
import com.keremkalyoncu.ozevpn.data.TunnelPhase
import com.keremkalyoncu.ozevpn.data.TunnelSnapshot
import com.keremkalyoncu.ozevpn.data.routeLanes
import com.keremkalyoncu.ozevpn.ui.theme.DarkOzeColors
import com.keremkalyoncu.ozevpn.ui.theme.LightOzeColors
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.File
import java.util.Locale
import javax.xml.parsers.DocumentBuilderFactory

class InterfaceTest {
    private fun strings(dir: String): Map<String, String> {
        val doc = DocumentBuilderFactory.newInstance().newDocumentBuilder()
            .parse(File("src/main/res/$dir/strings.xml"))
        val nodes = doc.getElementsByTagName("string")
        return (0 until nodes.length).map { nodes.item(it) as org.w3c.dom.Element }
            .filter { it.getAttribute("translatable") != "false" }
            .associate { it.getAttribute("name") to it.textContent }
    }

    @Test
    fun turkishAndEnglishTextsMatch() {
        val en = strings("values")
        val tr = strings("values-tr")
        assertEquals(en.keys, tr.keys)
        val arg = Regex("""%\d\$[ds]""")
        for (key in en.keys) {
            assertEquals(key, arg.findAll(en.getValue(key)).map { it.value }.toSet(), arg.findAll(tr.getValue(key)).map { it.value }.toSet())
        }
    }

    @Test
    fun lanesFollowModeAndExitCountry() {
        val off = TunnelSnapshot()
        assertEquals(listOf(LaneRoute.TUNNEL), routeLanes(off).map { it.route })
        assertTrue(LaneItem.EVERYTHING in routeLanes(off).single().items)

        val all = off.copy(mode = RoutingMode.HYBRID_TR, selectedExitCountry = "de")
        assertEquals(listOf(LaneRoute.TOR, LaneRoute.TUNNEL, LaneRoute.DIRECT), routeLanes(all).map { it.route })

        // Connected but the Tor exit failed: web is really on the tunnel, so no Tor lane.
        val failed = all.copy(phase = TunnelPhase.CONNECTED, webExitCountry = "")
        assertEquals(listOf(LaneRoute.TUNNEL, LaneRoute.DIRECT), routeLanes(failed).map { it.route })
        assertTrue(LaneItem.EVERYTHING in routeLanes(failed).first().items)
    }

    @Test
    fun textColoursAreReadable() {
        fun contrast(a: Color, b: Color): Float {
            val (hi, lo) = listOf(a.luminance(), b.luminance()).sortedDescending()
            return (hi + 0.05f) / (lo + 0.05f)
        }
        for (c in listOf(DarkOzeColors, LightOzeColors)) {
            for (back in listOf(c.background, c.surface)) {
                for (text in listOf(c.text, c.muted, c.accent, c.danger)) {
                    assertTrue("dark=${c.dark} $text on $back", contrast(text, back) >= 4.5f)
                }
            }
            assertTrue(contrast(c.muted, c.raise) >= 4.5f)
            assertTrue(contrast(c.onAccent, c.accent) >= 4.5f)
            assertTrue(contrast(c.control, c.surface) >= 3f)
        }
    }

    @Test
    fun formatsTimeAndTraffic() {
        assertEquals("0:09", Format.duration(9))
        assertEquals("59:59", Format.duration(3599))
        assertEquals("1:00:01", Format.duration(3601))
        assertEquals("0:00", Format.duration(-5))
        assertEquals("512 B/s", Format.rate(512, Locale.ROOT))
        assertEquals("2 KB", Format.bytes(2048, Locale.ROOT))
        assertEquals("1.5 MB", Format.bytes(1536 * 1024, Locale.ROOT))
        assertEquals("16.0 TB", Format.bytes(1L shl 44, Locale.ROOT))
    }

    @Test
    fun unknownThemeFallsBackToSystem() {
        assertEquals(ThemeChoice.SYSTEM, ThemeChoice.fromKey(null))
        assertEquals(ThemeChoice.SYSTEM, ThemeChoice.fromKey("neon"))
        assertEquals(ThemeChoice.LIGHT, ThemeChoice.fromKey("light"))
    }
}
