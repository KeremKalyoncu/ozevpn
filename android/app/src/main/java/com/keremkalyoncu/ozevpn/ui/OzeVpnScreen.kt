package com.keremkalyoncu.ozevpn.ui

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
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
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Bolt
import androidx.compose.material.icons.rounded.CheckCircle
import androidx.compose.material.icons.rounded.Download
import androidx.compose.material.icons.rounded.ErrorOutline
import androidx.compose.material.icons.rounded.LocationOn
import androidx.compose.material.icons.rounded.Public
import androidx.compose.material.icons.rounded.Shield
import androidx.compose.material.icons.rounded.Speed
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.RadioButton
import androidx.compose.material3.RadioButtonDefaults
import androidx.compose.material3.Surface
import androidx.compose.material3.Switch
import androidx.compose.material3.SwitchDefaults
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.scale
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.ColorFilter
import androidx.compose.ui.graphics.ColorMatrix
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.keremkalyoncu.ozevpn.BuildConfig
import com.keremkalyoncu.ozevpn.R
import com.keremkalyoncu.ozevpn.core.TorCountry
import com.keremkalyoncu.ozevpn.core.TorExit
import com.keremkalyoncu.ozevpn.data.ProbeItem
import com.keremkalyoncu.ozevpn.data.RoutingMode
import com.keremkalyoncu.ozevpn.data.TunnelPhase
import com.keremkalyoncu.ozevpn.data.TunnelSnapshot
import com.keremkalyoncu.ozevpn.ui.theme.LynxAmber
import com.keremkalyoncu.ozevpn.ui.theme.LynxAmberSoft
import com.keremkalyoncu.ozevpn.ui.theme.LynxDanger
import com.keremkalyoncu.ozevpn.ui.theme.LynxDangerSoft
import com.keremkalyoncu.ozevpn.ui.theme.LynxEmerald
import com.keremkalyoncu.ozevpn.ui.theme.LynxEmeraldBright
import com.keremkalyoncu.ozevpn.ui.theme.LynxEmeraldSoft
import com.keremkalyoncu.ozevpn.ui.theme.LynxSlate
import com.keremkalyoncu.ozevpn.ui.theme.ObsidianBorder
import com.keremkalyoncu.ozevpn.ui.theme.ObsidianCanvas
import com.keremkalyoncu.ozevpn.ui.theme.ObsidianSurface
import com.keremkalyoncu.ozevpn.ui.theme.ObsidianSurface2
import com.keremkalyoncu.ozevpn.ui.theme.TextPrimary
import com.keremkalyoncu.ozevpn.ui.theme.TextSecondary
import com.keremkalyoncu.ozevpn.ui.theme.TextTertiary

@Composable
fun OzeVpnScreen(
    snapshot: TunnelSnapshot,
    onTogglePower: () -> Unit,
    onSelectMode: (RoutingMode) -> Unit,
    onToggleAdBlock: (Boolean) -> Unit,
    onRunProbe: () -> Unit,
    onOpenUpdate: (String) -> Unit = {},
    onSelectExitCountry: (String) -> Unit = {},
) {
    val accentColor by animateColorAsState(
        targetValue = when (snapshot.phase) {
            TunnelPhase.CONNECTED -> LynxEmerald
            TunnelPhase.CONNECTING -> LynxAmber
            TunnelPhase.ERROR -> LynxDanger
            TunnelPhase.DISCONNECTED -> LynxSlate
        },
        animationSpec = tween(280),
        label = "accent",
    )

    val topGlow = when (snapshot.phase) {
        TunnelPhase.CONNECTED -> LynxEmeraldSoft
        TunnelPhase.CONNECTING -> LynxAmberSoft
        TunnelPhase.ERROR -> LynxDangerSoft
        TunnelPhase.DISCONNECTED -> Color(0x1410B981)
    }

    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(
                Brush.verticalGradient(
                    colors = listOf(topGlow, ObsidianCanvas, ObsidianCanvas),
                    startY = 0f,
                    endY = 820f,
                )
            )
            .statusBarsPadding()
            .navigationBarsPadding(),
    ) {
        Column(
            modifier = Modifier
                .fillMaxSize()
                .verticalScroll(rememberScrollState())
                .padding(horizontal = 16.dp, vertical = 12.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            TopBrandHeader(snapshot = snapshot, accentColor = accentColor)

            if (snapshot.updateVersion.isNotBlank() && snapshot.updateUrl.isNotBlank()) {
                UpdateAvailableBanner(
                    version = snapshot.updateVersion,
                    onClick = { onOpenUpdate(snapshot.updateUrl) },
                )
            }

            LynxHeroCard(
                snapshot = snapshot,
                accentColor = accentColor,
                onTogglePower = onTogglePower,
            )

            QuickControlsCard(
                snapshot = snapshot,
                onSelectMode = onSelectMode,
                onToggleAdBlock = onToggleAdBlock,
                onSelectExitCountry = onSelectExitCountry,
            )

            AccessCheckCard(
                snapshot = snapshot,
                onRunProbe = onRunProbe,
            )

            Text(
                text = "Sıfır telemetri · WireGuard (TCP+UDP) · Şifreli DoH DNS",
                color = TextTertiary,
                fontSize = 11.sp,
                textAlign = TextAlign.Center,
                modifier = Modifier.padding(top = 2.dp, bottom = 4.dp),
            )
        }
    }
}

@Composable
private fun TopBrandHeader(snapshot: TunnelSnapshot, accentColor: Color) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .padding(horizontal = 2.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.SpaceBetween,
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Box(
                modifier = Modifier
                    .size(38.dp)
                    .clip(CircleShape)
                    .background(ObsidianSurface2)
                    .border(1.5.dp, accentColor.copy(alpha = 0.65f), CircleShape),
                contentAlignment = Alignment.Center,
            ) {
                Image(
                    painter = painterResource(id = R.drawable.lynx_mascot),
                    contentDescription = null,
                    modifier = Modifier
                        .size(34.dp)
                        .clip(CircleShape),
                )
            }
            Spacer(modifier = Modifier.width(10.dp))
            Column {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Text(
                        text = "OzeVPN",
                        color = TextPrimary,
                        fontSize = 18.sp,
                        fontWeight = FontWeight.Bold,
                        letterSpacing = (-0.3).sp,
                    )
                    Spacer(modifier = Modifier.width(7.dp))
                    Surface(
                        color = LynxEmeraldSoft,
                        shape = CircleShape,
                        border = BorderStroke(1.dp, LynxEmerald.copy(alpha = 0.45f)),
                    ) {
                        Text(
                            text = "v${BuildConfig.VERSION_NAME}",
                            color = LynxEmeraldBright,
                            fontSize = 10.5.sp,
                            fontWeight = FontWeight.SemiBold,
                            fontFamily = FontFamily.Monospace,
                            modifier = Modifier.padding(horizontal = 7.dp, vertical = 1.dp),
                        )
                    }
                }
                Text(
                    text = "Anadolu Vaşağı",
                    color = TextTertiary,
                    fontSize = 11.5.sp,
                )
            }
        }

        Surface(
            color = ObsidianSurface,
            shape = CircleShape,
            border = BorderStroke(1.dp, ObsidianBorder),
        ) {
            Row(
                modifier = Modifier.padding(horizontal = 10.dp, vertical = 5.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Box(
                    modifier = Modifier
                        .size(7.dp)
                        .clip(CircleShape)
                        .background(accentColor),
                )
                Spacer(modifier = Modifier.width(6.dp))
                Text(
                    text = when (snapshot.phase) {
                        TunnelPhase.CONNECTED -> "Aktif"
                        TunnelPhase.CONNECTING -> "Kuruluyor"
                        TunnelPhase.ERROR -> "Hata"
                        TunnelPhase.DISCONNECTED -> "Hazır"
                    },
                    color = TextSecondary,
                    fontSize = 12.sp,
                    fontWeight = FontWeight.SemiBold,
                )
            }
        }
    }
}

@Composable
private fun UpdateAvailableBanner(
    version: String,
    onClick: () -> Unit,
) {
    Surface(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(14.dp))
            .clickable(role = Role.Button, onClick = onClick),
        color = LynxEmeraldSoft,
        shape = RoundedCornerShape(14.dp),
        border = BorderStroke(1.dp, LynxEmerald.copy(alpha = 0.5f)),
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 12.dp, vertical = 9.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.SpaceBetween,
        ) {
            Row(
                verticalAlignment = Alignment.CenterVertically,
                modifier = Modifier.weight(1f),
            ) {
                Icon(
                    imageVector = Icons.Rounded.Download,
                    contentDescription = null,
                    tint = LynxEmeraldBright,
                    modifier = Modifier.size(16.dp),
                )
                Spacer(modifier = Modifier.width(8.dp))
                Text(
                    text = "Yeni sürüm v$version hazır",
                    color = TextPrimary,
                    fontSize = 12.5.sp,
                    fontWeight = FontWeight.SemiBold,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
            Text(
                text = "İndir →",
                color = LynxEmeraldBright,
                fontSize = 12.sp,
                fontWeight = FontWeight.Bold,
            )
        }
    }
}

@Composable
private fun LynxHeroCard(
    snapshot: TunnelSnapshot,
    accentColor: Color,
    onTogglePower: () -> Unit,
) {
    val isConnected = snapshot.phase == TunnelPhase.CONNECTED
    val isConnecting = snapshot.phase == TunnelPhase.CONNECTING

    val infiniteTransition = rememberInfiniteTransition(label = "lynxPulse")
    val pulseScale by infiniteTransition.animateFloat(
        initialValue = 1.0f,
        targetValue = if (isConnecting) 1.08f else if (isConnected) 1.035f else 1.0f,
        animationSpec = infiniteRepeatable(
            animation = tween(durationMillis = if (isConnecting) 780 else 2200, easing = FastOutSlowInEasing),
            repeatMode = RepeatMode.Reverse,
        ),
        label = "pulseScale",
    )

    val mascotFilter = if (snapshot.phase == TunnelPhase.DISCONNECTED) {
        ColorFilter.colorMatrix(ColorMatrix().apply { setToSaturation(0.28f) })
    } else {
        null
    }

    Surface(
        modifier = Modifier.fillMaxWidth(),
        color = ObsidianSurface,
        shape = RoundedCornerShape(24.dp),
        border = BorderStroke(
            width = if (isConnected || isConnecting) 1.4.dp else 1.dp,
            color = if (isConnected || isConnecting) accentColor.copy(alpha = 0.55f) else ObsidianBorder,
        ),
    ) {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 16.dp, vertical = 18.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            // Seamless Circular Anatolian Lynx Power Button (no clunky spinner)
            Box(
                modifier = Modifier.size(164.dp),
                contentAlignment = Alignment.Center,
            ) {
                Box(
                    modifier = Modifier
                        .size(156.dp)
                        .scale(pulseScale)
                        .clip(CircleShape)
                        .background(accentColor.copy(alpha = if (isConnected || isConnecting) 0.16f else 0.05f))
                        .border(
                            width = 2.dp,
                            color = accentColor.copy(alpha = if (isConnected || isConnecting) 0.62f else 0.24f),
                            shape = CircleShape,
                        ),
                )

                val ctaDesc = if (isConnected) "Bağlantıyı kes" else if (isConnecting) "Bağlanıyor" else "Bağlan"
                Box(
                    modifier = Modifier
                        .size(138.dp)
                        .clip(CircleShape)
                        .background(ObsidianSurface2)
                        .border(
                            width = 2.5.dp,
                            color = accentColor.copy(alpha = if (isConnected || isConnecting) 0.92f else 0.38f),
                            shape = CircleShape,
                        )
                        .semantics { contentDescription = ctaDesc }
                        .clickable(
                            role = Role.Button,
                            onClick = onTogglePower,
                        ),
                    contentAlignment = Alignment.Center,
                ) {
                    Image(
                        painter = painterResource(id = R.drawable.lynx_mascot),
                        contentDescription = null,
                        colorFilter = mascotFilter,
                        modifier = Modifier
                            .size(126.dp)
                            .clip(CircleShape),
                    )
                }
            }

            Spacer(modifier = Modifier.height(12.dp))

            Row(
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.Center,
            ) {
                Text(
                    text = when (snapshot.phase) {
                        TunnelPhase.CONNECTED -> "Bağlı · Korunuyor"
                        TunnelPhase.CONNECTING -> "Bağlanıyor..."
                        TunnelPhase.ERROR -> "Bağlantı Hatası"
                        TunnelPhase.DISCONNECTED -> "Bağlı Değil"
                    },
                    color = TextPrimary,
                    fontSize = 21.sp,
                    fontWeight = FontWeight.Bold,
                    letterSpacing = (-0.4).sp,
                )
                if (isConnected && snapshot.uptimeSec > 0) {
                    Spacer(modifier = Modifier.width(8.dp))
                    Surface(
                        color = LynxEmeraldSoft,
                        shape = CircleShape,
                        border = BorderStroke(1.dp, LynxEmerald.copy(alpha = 0.45f)),
                    ) {
                        Text(
                            text = formatDuration(snapshot.uptimeSec),
                            color = LynxEmeraldBright,
                            fontSize = 11.5.sp,
                            fontWeight = FontWeight.SemiBold,
                            fontFamily = FontFamily.Monospace,
                            modifier = Modifier.padding(horizontal = 8.dp, vertical = 2.dp),
                        )
                    }
                }
            }

            Spacer(modifier = Modifier.height(4.dp))

            Text(
                text = when {
                    snapshot.phase == TunnelPhase.ERROR && snapshot.lastError.isNotBlank() -> snapshot.lastError
                    snapshot.phase == TunnelPhase.DISCONNECTED -> "Vaşağa dokun, Discord ve Roblox'a bağlan"
                    else -> snapshot.statusDetail
                },
                color = if (snapshot.phase == TunnelPhase.ERROR) LynxDanger else TextSecondary,
                fontSize = 12.5.sp,
                textAlign = TextAlign.Center,
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
            )

            Spacer(modifier = Modifier.height(14.dp))

            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                val exitText = when {
                    isConnected && snapshot.webExitCountry.isNotBlank() ->
                        "Tor · ${snapshot.webExitCountry.uppercase()}"
                    snapshot.exitColo.isNotBlank() && snapshot.exitCountry.isNotBlank() ->
                        "${snapshot.exitColo} · ${snapshot.exitCountry}"
                    snapshot.exitColo.isNotBlank() -> snapshot.exitColo
                    else -> "—"
                }
                val rttColor = when {
                    !isConnected || snapshot.rttMs <= 0 -> TextPrimary
                    snapshot.rttMs < 110 -> LynxEmeraldBright
                    snapshot.rttMs < 240 -> LynxAmber
                    else -> TextPrimary
                }
                MetricPill(
                    label = "Çıkış",
                    value = exitText,
                    valueColor = TextPrimary,
                    modifier = Modifier.weight(1f),
                )
                MetricPill(
                    label = "Ping",
                    value = if (snapshot.rttMs > 0 && isConnected) "${snapshot.rttMs} ms" else "—",
                    valueColor = rttColor,
                    modifier = Modifier.weight(0.85f),
                )
                MetricPill(
                    label = "Canlı Hız",
                    value = if (isConnected) "↓ ${formatRateCompact(snapshot.rxBytesPerSec)}" else "—",
                    valueColor = TextPrimary,
                    modifier = Modifier.weight(1.15f),
                )
            }
        }
    }
}

@Composable
private fun MetricPill(
    label: String,
    value: String,
    valueColor: Color,
    modifier: Modifier = Modifier,
) {
    Surface(
        modifier = modifier,
        color = ObsidianSurface2,
        shape = RoundedCornerShape(12.dp),
        border = BorderStroke(1.dp, ObsidianBorder),
    ) {
        Column(
            modifier = Modifier.padding(horizontal = 10.dp, vertical = 7.dp),
        ) {
            Text(text = label, color = TextTertiary, fontSize = 10.5.sp)
            Spacer(modifier = Modifier.height(2.dp))
            Text(
                text = value,
                color = valueColor,
                fontSize = 12.5.sp,
                fontWeight = FontWeight.SemiBold,
                fontFamily = FontFamily.Monospace,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
        }
    }
}

@Composable
private fun QuickControlsCard(
    snapshot: TunnelSnapshot,
    onSelectMode: (RoutingMode) -> Unit,
    onToggleAdBlock: (Boolean) -> Unit,
    onSelectExitCountry: (String) -> Unit,
) {
    var pickerOpen by rememberSaveable { mutableStateOf(false) }
    if (pickerOpen) {
        ExitCountryDialog(
            selected = snapshot.selectedExitCountry,
            onPick = { code ->
                pickerOpen = false
                onSelectExitCountry(code)
            },
            onDismiss = { pickerOpen = false },
        )
    }
    Surface(
        modifier = Modifier.fillMaxWidth(),
        color = ObsidianSurface,
        shape = RoundedCornerShape(20.dp),
        border = BorderStroke(1.dp, ObsidianBorder),
    ) {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 14.dp, vertical = 13.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text(
                    text = "Bağlantı Modu",
                    color = TextPrimary,
                    fontSize = 14.sp,
                    fontWeight = FontWeight.Bold,
                )
                Text(
                    text = "Anlık geçiş",
                    color = TextTertiary,
                    fontSize = 11.5.sp,
                )
            }

            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .clip(RoundedCornerShape(12.dp))
                    .background(ObsidianCanvas)
                    .border(1.dp, ObsidianBorder, RoundedCornerShape(12.dp))
                    .padding(4.dp),
                horizontalArrangement = Arrangement.spacedBy(6.dp),
            ) {
                ModeSegmentButton(
                    title = "Tam Koruma",
                    selected = snapshot.mode == RoutingMode.FULL,
                    icon = Icons.Rounded.Public,
                    onClick = { onSelectMode(RoutingMode.FULL) },
                    modifier = Modifier.weight(1f),
                )
                ModeSegmentButton(
                    title = "Hibrit TR",
                    selected = snapshot.mode == RoutingMode.HYBRID_TR,
                    icon = Icons.Rounded.Bolt,
                    onClick = { onSelectMode(RoutingMode.HYBRID_TR) },
                    modifier = Modifier.weight(1f),
                )
            }

            Text(
                text = if (snapshot.mode == RoutingMode.FULL) {
                    "Roblox, Discord ve tüm internet şifreli tünelden açılır."
                } else {
                    "e-Devlet & TR bankaları direkt; Discord, Roblox tünelden akar."
                },
                color = TextSecondary,
                fontSize = 12.sp,
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
            )

            Box(
                modifier = Modifier
                    .fillMaxWidth()
                    .height(1.dp)
                    .background(ObsidianBorder),
            )

            Row(
                modifier = Modifier.fillMaxWidth(),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.SpaceBetween,
            ) {
                Row(
                    modifier = Modifier
                        .weight(1f)
                        .padding(end = 10.dp),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    Icon(
                        imageVector = Icons.Rounded.Shield,
                        contentDescription = null,
                        tint = LynxEmeraldBright,
                        modifier = Modifier.size(19.dp),
                    )
                    Spacer(modifier = Modifier.width(9.dp))
                    Column {
                        Text(
                            text = "Reklam & Takipçi Kalkanı",
                            color = TextPrimary,
                            fontSize = 13.5.sp,
                            fontWeight = FontWeight.SemiBold,
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis,
                        )
                        Text(
                            text = "28 reklam/izleyici ağını DNS'te engeller",
                            color = TextSecondary,
                            fontSize = 11.5.sp,
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis,
                        )
                    }
                }
                Switch(
                    checked = snapshot.adBlockEnabled,
                    onCheckedChange = onToggleAdBlock,
                    colors = SwitchDefaults.colors(
                        checkedThumbColor = Color.White,
                        checkedTrackColor = LynxEmerald,
                        uncheckedThumbColor = TextSecondary,
                        uncheckedTrackColor = ObsidianSurface2,
                    ),
                )
            }

            Box(
                modifier = Modifier
                    .fillMaxWidth()
                    .height(1.dp)
                    .background(ObsidianBorder),
            )

            val selectedCode = snapshot.selectedExitCountry
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .clip(RoundedCornerShape(10.dp))
                    .clickable(role = Role.Button, onClickLabel = "Çıkış konumunu değiştir") { pickerOpen = true }
                    .padding(vertical = 2.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Icon(
                    imageVector = Icons.Rounded.LocationOn,
                    contentDescription = null,
                    tint = if (selectedCode.isEmpty()) TextSecondary else LynxEmeraldBright,
                    modifier = Modifier.size(19.dp),
                )
                Spacer(modifier = Modifier.width(9.dp))
                Column(modifier = Modifier.weight(1f)) {
                    Text(
                        text = "Çıkış Konumu",
                        color = TextPrimary,
                        fontSize = 13.5.sp,
                        fontWeight = FontWeight.SemiBold,
                        maxLines = 1,
                    )
                    Text(
                        text = if (selectedCode.isEmpty()) {
                            "Otomatik — en hızlı çıkış"
                        } else {
                            "Web: ${TorCountry(selectedCode, 0).displayName()} (Tor) · oyunlar hızlı tünelde"
                        },
                        color = TextSecondary,
                        fontSize = 11.5.sp,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                    )
                }
                Text(
                    text = if (selectedCode.isEmpty()) "Otomatik" else selectedCode.uppercase(),
                    color = if (selectedCode.isEmpty()) TextSecondary else LynxEmeraldBright,
                    fontSize = 12.5.sp,
                    fontWeight = FontWeight.SemiBold,
                    modifier = Modifier.padding(start = 8.dp),
                )
            }
        }
    }
}

@Composable
private fun ExitCountryDialog(
    selected: String,
    onPick: (String) -> Unit,
    onDismiss: () -> Unit,
) {
    val byName = compareBy<TorCountry> { it.displayName() }
    val fast = TorExit.countries.filter { it.suggested }.sortedWith(byName)
    val other = TorExit.countries.filterNot { it.suggested }.sortedWith(byName)
    AlertDialog(
        onDismissRequest = onDismiss,
        containerColor = ObsidianSurface,
        title = { Text("Çıkış Konumu", color = TextPrimary, fontWeight = FontWeight.Bold) },
        text = {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .heightIn(max = 420.dp)
                    .verticalScroll(rememberScrollState()),
            ) {
                Text(
                    text = "Ülke seçince web siteleri seni o ülkeden görür (Tor üzerinden). " +
                        "Sayfalar yavaşlar, bazı servisler captcha isteyebilir. Oyun, Discord ve UDP hızlı tünelde kalır.",
                    color = TextSecondary,
                    fontSize = 12.sp,
                    modifier = Modifier.padding(bottom = 8.dp),
                )
                CountryOption("Otomatik (Önerilen)", 0, selected.isEmpty()) { onPick("") }
                CountryGroupLabel("Hızlı")
                fast.forEach { c -> CountryOption(c.displayName(), c.speed, selected == c.code) { onPick(c.code) } }
                CountryGroupLabel("Diğer (daha yavaş)")
                other.forEach { c -> CountryOption(c.displayName(), c.speed, selected == c.code) { onPick(c.code) } }
            }
        },
        confirmButton = {
            TextButton(onClick = onDismiss) { Text("Kapat", color = LynxEmeraldBright) }
        },
    )
}

@Composable
private fun CountryGroupLabel(text: String) {
    Text(
        text = text,
        color = TextTertiary,
        fontSize = 11.sp,
        fontWeight = FontWeight.SemiBold,
        modifier = Modifier.padding(top = 10.dp, bottom = 2.dp),
    )
}

@Composable
private fun CountryOption(name: String, speed: Int, selected: Boolean, onClick: () -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(8.dp))
            .clickable(role = Role.RadioButton, onClick = onClick)
            .padding(vertical = 2.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        RadioButton(
            selected = selected,
            onClick = null,
            colors = RadioButtonDefaults.colors(selectedColor = LynxEmeraldBright, unselectedColor = TextSecondary),
        )
        Spacer(modifier = Modifier.width(6.dp))
        Text(text = name, color = TextPrimary, fontSize = 14.sp, modifier = Modifier.weight(1f))
        if (speed > 0) {
            Text(
                text = "●".repeat(speed) + "○".repeat(3 - speed),
                color = if (speed == 3) LynxEmeraldBright else TextTertiary,
                fontSize = 11.sp,
                modifier = Modifier.semantics { contentDescription = "Hız $speed / 3" },
            )
        }
    }
}

@Composable
private fun ModeSegmentButton(
    title: String,
    selected: Boolean,
    icon: androidx.compose.ui.graphics.vector.ImageVector,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
) {
    Surface(
        modifier = modifier
            .clip(RoundedCornerShape(9.dp))
            .clickable(role = Role.RadioButton, onClick = onClick),
        color = if (selected) LynxEmeraldSoft else Color.Transparent,
        shape = RoundedCornerShape(9.dp),
        border = if (selected) BorderStroke(1.dp, LynxEmerald.copy(alpha = 0.55f)) else null,
    ) {
        Row(
            modifier = Modifier.padding(vertical = 9.dp, horizontal = 8.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.Center,
        ) {
            Icon(
                imageVector = icon,
                contentDescription = null,
                tint = if (selected) LynxEmeraldBright else TextSecondary,
                modifier = Modifier.size(16.dp),
            )
            Spacer(modifier = Modifier.width(6.dp))
            Text(
                text = title,
                color = if (selected) LynxEmeraldBright else TextSecondary,
                fontSize = 13.sp,
                fontWeight = FontWeight.SemiBold,
                maxLines = 1,
            )
        }
    }
}

@Composable
private fun AccessCheckCard(
    snapshot: TunnelSnapshot,
    onRunProbe: () -> Unit,
) {
    Surface(
        modifier = Modifier.fillMaxWidth(),
        color = ObsidianSurface,
        shape = RoundedCornerShape(20.dp),
        border = BorderStroke(1.dp, ObsidianBorder),
    ) {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 14.dp, vertical = 13.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.SpaceBetween,
            ) {
                Column(modifier = Modifier.weight(1f)) {
                    Text(
                        text = "Canlı Erişim Testi",
                        color = TextPrimary,
                        fontSize = 14.sp,
                        fontWeight = FontWeight.Bold,
                    )
                    Text(
                        text = "Discord, Roblox & interneti doğrula",
                        color = TextSecondary,
                        fontSize = 11.5.sp,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                    )
                }
                Spacer(modifier = Modifier.width(8.dp))
                Surface(
                    modifier = Modifier
                        .clip(RoundedCornerShape(10.dp))
                        .clickable(enabled = !snapshot.probing, role = Role.Button, onClick = onRunProbe),
                    color = LynxEmeraldSoft,
                    shape = RoundedCornerShape(10.dp),
                    border = BorderStroke(1.dp, LynxEmerald.copy(alpha = 0.5f)),
                ) {
                    Row(
                        modifier = Modifier.padding(horizontal = 12.dp, vertical = 8.dp),
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        if (snapshot.probing) {
                            CircularProgressIndicator(
                                color = LynxEmeraldBright,
                                strokeWidth = 2.dp,
                                modifier = Modifier.size(14.dp),
                            )
                        } else {
                            Icon(
                                imageVector = Icons.Rounded.Speed,
                                contentDescription = null,
                                tint = LynxEmeraldBright,
                                modifier = Modifier.size(15.dp),
                            )
                        }
                        Spacer(modifier = Modifier.width(6.dp))
                        Text(
                            text = if (snapshot.probing) "Ölçülüyor" else "Test Et",
                            color = LynxEmeraldBright,
                            fontSize = 12.5.sp,
                            fontWeight = FontWeight.SemiBold,
                        )
                    }
                }
            }

            if (snapshot.probes.isNotEmpty()) {
                val rows = snapshot.probes.chunked(2)
                Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    rows.forEach { pair ->
                        Row(
                            modifier = Modifier.fillMaxWidth(),
                            horizontalArrangement = Arrangement.spacedBy(8.dp),
                        ) {
                            pair.forEach { item ->
                                ProbeChip(item = item, modifier = Modifier.weight(1f))
                            }
                            if (pair.size == 1) Spacer(modifier = Modifier.weight(1f))
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun ProbeChip(item: ProbeItem, modifier: Modifier = Modifier) {
    val borderColor = if (item.reachable) LynxEmerald.copy(alpha = 0.45f) else LynxDanger.copy(alpha = 0.45f)
    Surface(
        modifier = modifier,
        color = ObsidianSurface2,
        shape = RoundedCornerShape(12.dp),
        border = BorderStroke(1.dp, borderColor),
    ) {
        Row(
            modifier = Modifier.padding(horizontal = 10.dp, vertical = 8.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.SpaceBetween,
        ) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Icon(
                    imageVector = if (item.reachable) Icons.Rounded.CheckCircle else Icons.Rounded.ErrorOutline,
                    contentDescription = null,
                    tint = if (item.reachable) LynxEmeraldBright else LynxDanger,
                    modifier = Modifier.size(15.dp),
                )
                Spacer(modifier = Modifier.width(6.dp))
                Text(
                    text = item.name,
                    color = TextPrimary,
                    fontSize = 12.5.sp,
                    fontWeight = FontWeight.SemiBold,
                )
            }
            Text(
                text = if (item.reachable) "${item.latencyMs} ms" else "Engelli",
                color = if (item.reachable) LynxEmeraldBright else LynxDanger,
                fontSize = 11.5.sp,
                fontFamily = FontFamily.Monospace,
                fontWeight = FontWeight.SemiBold,
            )
        }
    }
}

private fun formatDuration(sec: Long): String {
    val s = sec.coerceAtLeast(0L)
    val h = s / 3600
    val m = (s % 3600) / 60
    val r = s % 60
    return if (h > 0) String.format("%02d:%02d:%02d", h, m, r) else String.format("%02d:%02d", m, r)
}

private fun formatRateCompact(bps: Long): String = when {
    bps < 1024L -> "$bps B/s"
    bps < 1024L * 1024L -> String.format("%.0f KB/s", bps / 1024.0)
    else -> String.format("%.1f MB/s", bps / (1024.0 * 1024.0))
}
