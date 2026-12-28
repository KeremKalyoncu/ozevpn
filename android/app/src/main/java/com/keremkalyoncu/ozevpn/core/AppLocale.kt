package com.keremkalyoncu.ozevpn.core

import android.content.Context
import android.content.res.Configuration
import java.util.Locale

/** The in-app language choice. minSdk 29 has no per-app language setting, so contexts are wrapped. */
object AppLocale {
    const val SYSTEM = ""
    val choices: List<String> = listOf(SYSTEM, "tr", "en")

    fun wrap(context: Context, tag: String): Context {
        if (tag == SYSTEM || tag !in choices) return context
        val config = Configuration(context.resources.configuration)
        config.setLocale(Locale.forLanguageTag(tag))
        return context.createConfigurationContext(config)
    }
}
