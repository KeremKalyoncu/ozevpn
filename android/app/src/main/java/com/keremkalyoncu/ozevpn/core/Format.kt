package com.keremkalyoncu.ozevpn.core

import java.util.Locale

object Format {
    fun duration(sec: Long): String {
        val s = sec.coerceAtLeast(0L)
        val h = s / 3600
        return if (h > 0) {
            String.format(Locale.ROOT, "%d:%02d:%02d", h, s % 3600 / 60, s % 60)
        } else {
            String.format(Locale.ROOT, "%d:%02d", s / 60, s % 60)
        }
    }

    fun rate(bytesPerSec: Long, locale: Locale = Locale.getDefault()): String = "${bytes(bytesPerSec, locale)}/s"

    fun bytes(value: Long, locale: Locale = Locale.getDefault()): String {
        if (value < 1024L) return "$value B"
        var v = value.toDouble()
        var unit = 0
        while (v >= 1024.0 && unit < UNITS.lastIndex) {
            v /= 1024.0
            unit++
        }
        return String.format(locale, if (unit == 1) "%.0f %s" else "%.1f %s", v, UNITS[unit])
    }

    private val UNITS = listOf("B", "KB", "MB", "GB", "TB")
}
