package com.keremkalyoncu.ozevpn.vpn

import android.content.Context
import com.keremkalyoncu.ozevpn.core.TorExit
import java.io.File
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicInteger

/**
 * Runs the official Tor binary (libtor.so, a PIE executable shipped in nativeLibraryDir) as a
 * local SOCKS5 proxy for the chosen exit country. Our own UID is excluded from the VPN, so Tor's
 * traffic leaves over the physical network without looping through the tunnel.
 */
class TorRunner(private val context: Context) {
    private val lock = Any()
    private var process: Process? = null
    // Bumped by stop(); a start() that raced with a teardown sees the change and kills its own process.
    private var generation = 0
    private val progress = AtomicInteger(0)

    val isAlive: Boolean get() = process?.isAlive == true
    val bootstrapPercent: Int get() = progress.get()

    /** Starts Tor and blocks until it reports "Bootstrapped 100%" or [timeoutMs] elapses. */
    fun start(code: String, timeoutMs: Long, onProgress: (Int) -> Unit = {}): Boolean {
        stop()
        val myGen = synchronized(lock) { generation }
        val bin = File(context.applicationInfo.nativeLibraryDir, "libtor.so")
        if (!bin.exists()) throw IllegalStateException("Tor motoru (libtor.so) pakette yok")
        val dataDir = File(context.filesDir, "tor").apply { mkdirs() }
        val geoip = ensureGeoIp(dataDir)
        val torrc = File(dataDir, "torrc")
        torrc.writeText(TorExit.buildTorrc(dataDir.absolutePath, geoip.absolutePath, code), Charsets.UTF_8)

        progress.set(0)
        val done = CountDownLatch(1)
        val proc = ProcessBuilder(bin.absolutePath, "-f", torrc.absolutePath)
            .directory(dataDir)
            .redirectErrorStream(true)
            .start()
        synchronized(lock) {
            if (generation != myGen) {
                proc.destroyForcibly()
                return false
            }
            process = proc
        }
        Thread({
            runCatching {
                proc.inputStream.bufferedReader().useLines { lines ->
                    lines.forEach { line ->
                        val pct = BOOTSTRAP_RE.find(line)?.groupValues?.get(1)?.toIntOrNull()
                        if (pct != null) {
                            progress.set(pct)
                            onProgress(pct)
                            if (pct >= 100) done.countDown()
                        }
                    }
                }
            }
            done.countDown()
        }, "tor-log").apply { isDaemon = true }.start()

        val ok = done.await(timeoutMs, TimeUnit.MILLISECONDS) && progress.get() >= 100 && proc.isAlive
        if (!ok) synchronized(lock) { if (process === proc) stop() else proc.destroyForcibly() }
        return ok
    }

    fun stop() {
        synchronized(lock) {
            generation++
            runCatching { process?.destroyForcibly() }
            process = null
        }
        progress.set(0)
    }

    /** Copies Tor's IPv4 GeoIP database out of the APK once per app version. */
    private fun ensureGeoIp(dataDir: File): File {
        val dst = File(dataDir, "geoip")
        val stamp = File(dataDir, "geoip.version")
        val ver = runCatching {
            context.packageManager.getPackageInfo(context.packageName, 0).longVersionCode.toString()
        }.getOrDefault("0")
        if (dst.exists() && stamp.exists() && stamp.readText() == ver) return dst
        val tmp = File(dataDir, "geoip.tmp")
        runCatching {
            context.assets.open("tor/geoip").use { input -> tmp.outputStream().use { input.copyTo(it) } }
        }.getOrElse { throw IllegalStateException("Tor ülke verisi (geoip) pakette yok") }
        if (!tmp.renameTo(dst)) {
            tmp.copyTo(dst, overwrite = true)
            tmp.delete()
        }
        stamp.writeText(ver)
        return dst
    }

    private companion object {
        val BOOTSTRAP_RE = Regex("""Bootstrapped (\d{1,3})%""")
    }
}
