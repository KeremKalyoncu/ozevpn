package com.keremkalyoncu.ozevpn.ui.theme

import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.graphics.Color

/** Same tokens as the Windows window (web/app/app.css). Change both together. */
@Immutable
data class OzeColors(
    val dark: Boolean,
    val background: Color,
    val surface: Color,
    val raise: Color,
    val line: Color,
    val control: Color,
    val text: Color,
    val muted: Color,
    val accent: Color,
    val onAccent: Color,
    val warn: Color,
    val danger: Color,
    val tor: Color,
)

val DarkOzeColors = OzeColors(
    dark = true,
    background = Color(0xFF070A11),
    surface = Color(0xFF0F1522),
    raise = Color(0xFF18202F),
    line = Color(0xFF222C3F),
    control = Color(0xFF5B6B89),
    text = Color(0xFFEEF3FA),
    muted = Color(0xFF93A2BA),
    accent = Color(0xFF12C48B),
    onAccent = Color(0xFF03160F),
    warn = Color(0xFFF5A524),
    danger = Color(0xFFFB7185),
    tor = Color(0xFFA78BFA),
)

val LightOzeColors = OzeColors(
    dark = false,
    background = Color(0xFFEEF2F7),
    surface = Color(0xFFFFFFFF),
    raise = Color(0xFFE7ECF4),
    line = Color(0xFFD5DDEA),
    control = Color(0xFF7B889C),
    text = Color(0xFF0F172A),
    muted = Color(0xFF526078),
    accent = Color(0xFF047857),
    onAccent = Color(0xFFFFFFFF),
    warn = Color(0xFF92590A),
    danger = Color(0xFFBE123C),
    tor = Color(0xFF6D28D9),
)

private val LocalOzeColors = staticCompositionLocalOf { DarkOzeColors }

val oze: OzeColors
    @Composable get() = LocalOzeColors.current

@Composable
fun OzeVpnTheme(dark: Boolean, content: @Composable () -> Unit) {
    val c = if (dark) DarkOzeColors else LightOzeColors
    val base = if (dark) darkColorScheme() else lightColorScheme()
    CompositionLocalProvider(LocalOzeColors provides c) {
        MaterialTheme(
            colorScheme = base.copy(
                primary = c.accent,
                onPrimary = c.onAccent,
                background = c.background,
                onBackground = c.text,
                surface = c.surface,
                onSurface = c.text,
                surfaceVariant = c.raise,
                onSurfaceVariant = c.muted,
                error = c.danger,
                outline = c.control,
            ),
            content = content,
        )
    }
}
