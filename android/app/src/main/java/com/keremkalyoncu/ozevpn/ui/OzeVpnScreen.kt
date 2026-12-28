package com.keremkalyoncu.ozevpn.ui

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.LinearOutSlowInEasing
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.tween
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Settings
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.keremkalyoncu.ozevpn.R
import com.keremkalyoncu.ozevpn.core.Format
import com.keremkalyoncu.ozevpn.core.TorCountry
import com.keremkalyoncu.ozevpn.data.RoutingMode
import com.keremkalyoncu.ozevpn.data.ThemeChoice
import com.keremkalyoncu.ozevpn.data.TunnelPhase
import com.keremkalyoncu.ozevpn.data.TunnelSnapshot
import com.keremkalyoncu.ozevpn.ui.theme.oze
import java.util.Locale

/** Interface choices kept on the device; [language] "" follows the system. */
data class UiPrefs(val advanced: Boolean, val theme: ThemeChoice, val language: String)

class OzeActions(
    val togglePower: () -> Unit,
    val selectMode: (RoutingMode) -> Unit,
    val setAdBlock: (Boolean) -> Unit,
    val selectExitCountry: (String) -> Unit,
    val runProbe: () -> Unit,
    val openUpdate: (String) -> Unit,
    val setAdvanced: (Boolean) -> Unit,
    val setTheme: (ThemeChoice) -> Unit,
    val setLanguage: (String) -> Unit,
)

@Composable
fun OzeVpnScreen(snapshot: TunnelSnapshot, prefs: UiPrefs, actions: OzeActions) {
    var settingsOpen by rememberSaveable { mutableStateOf(false) }
    var testOpen by rememberSaveable { mutableStateOf(false) }

    if (settingsOpen) SettingsDialog(prefs, actions, onDismiss = { settingsOpen = false })
    if (testOpen) AccessTestDialog(snapshot, actions.runProbe, onDismiss = { testOpen = false })

    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(oze.background)
            .safeDrawingPadding(),
        contentAlignment = Alignment.TopCenter,
    ) {
        Column(
            modifier = Modifier
                .widthIn(max = 600.dp)
                .fillMaxSize()
                .verticalScroll(rememberScrollState())
                .padding(horizontal = 16.dp, vertical = 8.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            Header(onOpenSettings = { settingsOpen = true })
            Segmented(
                label = stringResource(R.string.view_mode),
                options = listOf(
                    false to stringResource(R.string.view_simple),
                    true to stringResource(R.string.view_advanced),
                ),
                selected = prefs.advanced,
                onSelect = actions.setAdvanced,
            )
            if (snapshot.updateVersion.isNotBlank() && snapshot.updateUrl.isNotBlank()) {
                UpdateCard(snapshot.updateVersion) { actions.openUpdate(snapshot.updateUrl) }
            }
            if (prefs.advanced) {
                CompactHero(snapshot, actions.togglePower)
                AdvancedView(snapshot, actions, onOpenTest = { testOpen = true })
            } else {
                Hero(snapshot, actions.togglePower)
                SimpleView(snapshot, onOpenTest = { testOpen = true })
            }
        }
    }
}

@Composable
private fun Header(onOpenSettings: () -> Unit) {
    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
        Image(
            painter = painterResource(R.drawable.lynx_mascot),
            contentDescription = null,
            modifier = Modifier
                .size(34.dp)
                .clip(RoundedCornerShape(10.dp))
                .background(LynxBackdrop),
        )
        Text(
            text = stringResource(R.string.app_name),
            color = oze.text,
            fontSize = 18.sp,
            fontWeight = FontWeight.SemiBold,
            modifier = Modifier.weight(1f),
        )
        IconButton(onClick = onOpenSettings) {
            Icon(Icons.Rounded.Settings, contentDescription = stringResource(R.string.settings), tint = oze.muted)
        }
    }
}

@Composable
private fun UpdateCard(version: String, onClick: () -> Unit) {
    Surface(
        color = oze.surface,
        shape = RoundedCornerShape(16.dp),
        border = BorderStroke(1.dp, oze.accent),
        modifier = Modifier.fillMaxWidth(),
    ) {
        Row(
            modifier = Modifier.padding(start = 14.dp, top = 8.dp, bottom = 8.dp, end = 8.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            Column(modifier = Modifier.weight(1f)) {
                Text(
                    text = stringResource(R.string.update_ready, version),
                    color = oze.text,
                    fontSize = 14.sp,
                    fontWeight = FontWeight.SemiBold,
                )
                Muted(stringResource(R.string.update_note))
            }
            OzeButton(stringResource(R.string.update_get), onClick, primary = true)
        }
    }
}

@Composable
private fun Hero(snapshot: TunnelSnapshot, onToggle: () -> Unit) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .padding(top = 20.dp, bottom = 12.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        LynxButton(snapshot.phase, onToggle, size = 172.dp, corner = 52.dp, ring = 3.dp, gap = 8.dp)
        StatusText(snapshot, centered = true)
    }
}

@Composable
private fun CompactHero(snapshot: TunnelSnapshot, onToggle: () -> Unit) {
    Card {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            LynxButton(snapshot.phase, onToggle, size = 60.dp, corner = 18.dp, ring = 2.dp, gap = 4.dp)
            Box(modifier = Modifier.weight(1f)) { StatusText(snapshot, centered = false) }
        }
    }
}

@Composable
private fun StatusText(snapshot: TunnelSnapshot, centered: Boolean) {
    val align = if (centered) TextAlign.Center else TextAlign.Start
    Column(
        horizontalAlignment = if (centered) Alignment.CenterHorizontally else Alignment.Start,
        verticalArrangement = Arrangement.spacedBy(2.dp),
    ) {
        Text(
            text = stringResource(
                when (snapshot.phase) {
                    TunnelPhase.CONNECTED -> R.string.state_on
                    TunnelPhase.CONNECTING -> R.string.state_wait
                    TunnelPhase.ERROR -> R.string.state_error
                    TunnelPhase.DISCONNECTED -> R.string.state_off
                }
            ),
            color = oze.text,
            fontSize = if (centered) 28.sp else 17.sp,
            fontWeight = FontWeight.SemiBold,
            textAlign = align,
            modifier = Modifier.semantics { liveRegion = LiveRegionMode.Polite },
        )
        Text(
            text = detailText(snapshot),
            color = if (snapshot.phase == TunnelPhase.ERROR) oze.danger else oze.muted,
            fontSize = 14.sp,
            lineHeight = 20.sp,
            textAlign = align,
        )
    }
}

@Composable
private fun detailText(s: TunnelSnapshot): String = when (s.phase) {
    TunnelPhase.ERROR -> s.lastError
    TunnelPhase.CONNECTING -> s.statusDetail
    TunnelPhase.DISCONNECTED -> s.statusDetail.ifBlank { stringResource(R.string.hint_off) }
    TunnelPhase.CONNECTED -> {
        val seen = s.webExitCountry.ifBlank { s.exitCountry }
        when {
            s.statusDetail.isNotBlank() -> s.statusDetail
            s.selectedExitCountry.isNotBlank() && s.webExitCountry.isBlank() ->
                stringResource(R.string.exit_failed, countryName(s.selectedExitCountry))
            seen.isNotBlank() -> stringResource(R.string.via_country, countryName(seen), Format.duration(s.uptimeSec))
            else -> stringResource(R.string.connected_for, Format.duration(s.uptimeSec))
        }
    }
}

@Composable
internal fun countryName(code: String): String = TorCountry(code.lowercase(Locale.ROOT), 0).displayName(uiLocale())

@Composable
internal fun uiLocale(): Locale = LocalConfiguration.current.locales[0]

/** The lynx is the connect button, as in the Windows window. */
@Composable
private fun LynxButton(phase: TunnelPhase, onClick: () -> Unit, size: Dp, corner: Dp, ring: Dp, gap: Dp) {
    val connected = phase == TunnelPhase.CONNECTED
    val connecting = phase == TunnelPhase.CONNECTING
    val color = when (phase) {
        TunnelPhase.CONNECTED -> oze.accent
        TunnelPhase.CONNECTING -> oze.warn
        TunnelPhase.ERROR -> oze.danger
        TunnelPhase.DISCONNECTED -> oze.control
    }
    val label = stringResource(
        when (phase) {
            TunnelPhase.CONNECTED -> R.string.disconnect
            TunnelPhase.CONNECTING -> R.string.cancel_connect
            else -> R.string.connect
        }
    )
    val ripple = remember { Animatable(1f) }
    LaunchedEffect(phase) {
        ripple.snapTo(if (connected || connecting) 0f else 1f)
        when {
            connecting -> ripple.animateTo(1f, infiniteRepeatable(tween(1300, easing = FastOutSlowInEasing), RepeatMode.Restart))
            connected -> ripple.animateTo(1f, tween(900, easing = LinearOutSlowInEasing))
        }
    }
    val shape = RoundedCornerShape(corner)
    Box(modifier = Modifier.size(size), contentAlignment = Alignment.Center) {
        if (connected) {
            Box(
                modifier = Modifier
                    .fillMaxSize()
                    .graphicsLayer {
                        scaleX = 1.5f
                        scaleY = 1.5f
                    }
                    .background(Brush.radialGradient(listOf(color.copy(alpha = 0.28f), Color.Transparent))),
            )
        }
        Box(
            modifier = Modifier
                .fillMaxSize()
                .graphicsLayer {
                    val p = ripple.value
                    scaleX = 1f + 0.18f * p
                    scaleY = 1f + 0.18f * p
                    alpha = 0.8f * (1f - p)
                }
                .border(ring, color, shape),
        )
        Box(
            modifier = Modifier
                .fillMaxSize()
                .clip(shape)
                .background(oze.background)
                .border(ring, color, shape)
                .clickable(role = Role.Button, onClick = onClick)
                .semantics { contentDescription = label }
                .padding(gap),
        ) {
            Image(
                painter = painterResource(R.drawable.lynx_mascot),
                contentDescription = null,
                modifier = Modifier
                    .fillMaxSize()
                    .clip(RoundedCornerShape(corner - gap))
                    .background(LynxBackdrop)
                    .alpha(if (phase == TunnelPhase.DISCONNECTED) 0.55f else 1f),
            )
        }
    }
}

private val LynxBackdrop = Color(0xFF090D18)
