package com.keremkalyoncu.ozevpn.ui

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.CheckCircle
import androidx.compose.material.icons.rounded.ErrorOutline
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Icon
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.RadioButton
import androidx.compose.material3.RadioButtonDefaults
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.keremkalyoncu.ozevpn.BuildConfig
import com.keremkalyoncu.ozevpn.R
import com.keremkalyoncu.ozevpn.core.AppLocale
import com.keremkalyoncu.ozevpn.core.TorCountry
import com.keremkalyoncu.ozevpn.core.TorExit
import com.keremkalyoncu.ozevpn.data.ProbeItem
import com.keremkalyoncu.ozevpn.data.ThemeChoice
import com.keremkalyoncu.ozevpn.data.TunnelPhase
import com.keremkalyoncu.ozevpn.data.TunnelSnapshot
import com.keremkalyoncu.ozevpn.ui.theme.oze
import java.text.Collator

@Composable
private fun OzeDialog(
    title: String,
    onDismiss: () -> Unit,
    extraButton: (@Composable () -> Unit)? = null,
    content: @Composable () -> Unit,
) {
    AlertDialog(
        onDismissRequest = onDismiss,
        containerColor = oze.surface,
        title = { Text(title, color = oze.text, fontSize = 20.sp, fontWeight = FontWeight.SemiBold) },
        text = {
            Column(
                modifier = Modifier.fillMaxWidth().verticalScroll(rememberScrollState()),
                verticalArrangement = Arrangement.spacedBy(10.dp),
            ) { content() }
        },
        dismissButton = extraButton,
        confirmButton = {
            TextButton(onClick = onDismiss, modifier = Modifier.heightIn(min = 48.dp)) {
                Text(stringResource(R.string.close), color = oze.accent, fontWeight = FontWeight.SemiBold)
            }
        },
    )
}

@Composable
internal fun SettingsDialog(prefs: UiPrefs, actions: OzeActions, onDismiss: () -> Unit) {
    OzeDialog(stringResource(R.string.settings), onDismiss) {
        Muted(stringResource(R.string.theme))
        Segmented(
            label = stringResource(R.string.theme),
            options = listOf(
                ThemeChoice.SYSTEM to stringResource(R.string.system),
                ThemeChoice.DARK to stringResource(R.string.theme_dark),
                ThemeChoice.LIGHT to stringResource(R.string.theme_light),
            ),
            selected = prefs.theme,
            onSelect = actions.setTheme,
        )
        Muted(stringResource(R.string.language))
        Segmented(
            label = stringResource(R.string.language),
            options = listOf(
                AppLocale.SYSTEM to stringResource(R.string.system),
                "tr" to stringResource(R.string.lang_tr),
                "en" to stringResource(R.string.lang_en),
            ),
            selected = prefs.language,
            onSelect = actions.setLanguage,
        )
        Divider()
        Muted(stringResource(R.string.version_line, BuildConfig.VERSION_NAME))
        Muted(stringResource(R.string.no_telemetry))
    }
}

@Composable
internal fun AccessTestDialog(snapshot: TunnelSnapshot, onRun: () -> Unit, onDismiss: () -> Unit) {
    LaunchedEffect(Unit) { onRun() }
    val connected = snapshot.phase == TunnelPhase.CONNECTED
    OzeDialog(
        title = stringResource(R.string.test_title),
        onDismiss = onDismiss,
        extraButton = {
            TextButton(onClick = onRun, enabled = !snapshot.probing, modifier = Modifier.heightIn(min = 48.dp)) {
                Text(
                    stringResource(R.string.test_again),
                    color = if (snapshot.probing) oze.muted else oze.accent,
                    fontWeight = FontWeight.SemiBold,
                )
            }
        },
    ) {
        when {
            snapshot.probing -> {
                Text(stringResource(R.string.test_running), color = oze.text, fontSize = 15.sp)
                LinearProgressIndicator(
                    color = oze.accent,
                    trackColor = oze.raise,
                    modifier = Modifier.fillMaxWidth(),
                )
            }
            snapshot.probes.isEmpty() -> Muted(stringResource(R.string.test_empty))
            else -> {
                val open = snapshot.probes.count { it.reachable }
                Text(
                    stringResource(R.string.test_summary, open, snapshot.probes.size),
                    color = oze.text,
                    fontSize = 15.sp,
                    fontWeight = FontWeight.SemiBold,
                )
                snapshot.probes.forEach { ProbeRow(it) }
            }
        }
        Muted(stringResource(if (connected) R.string.test_via_tunnel else R.string.test_via_direct))
    }
}

@Composable
private fun ProbeRow(item: ProbeItem) {
    Row(
        modifier = Modifier.fillMaxWidth().semantics(mergeDescendants = true) {},
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        Icon(
            imageVector = if (item.reachable) Icons.Rounded.CheckCircle else Icons.Rounded.ErrorOutline,
            contentDescription = null,
            tint = if (item.reachable) oze.accent else oze.danger,
            modifier = Modifier.size(18.dp),
        )
        Text(item.name, color = oze.text, fontSize = 15.sp, modifier = Modifier.weight(1f))
        Text(
            text = if (item.reachable) {
                stringResource(R.string.test_ok, item.latencyMs.toInt())
            } else {
                stringResource(R.string.test_fail)
            },
            color = if (item.reachable) oze.muted else oze.danger,
            fontSize = 14.sp,
        )
    }
}

@Composable
internal fun ExitCountryDialog(selected: String, onPick: (String) -> Unit, onDismiss: () -> Unit) {
    val locale = uiLocale()
    val byName = Collator.getInstance(locale)
    val sorted = TorExit.countries.sortedWith { a, b -> byName.compare(a.displayName(locale), b.displayName(locale)) }
    OzeDialog(stringResource(R.string.exit_title), onDismiss) {
        Muted(stringResource(R.string.exit_explain))
        Column(modifier = Modifier.selectableGroup()) {
            CountryOption(stringResource(R.string.exit_auto), selected.isEmpty()) { onPick("") }
            CountryGroup(R.string.exit_fast, sorted.filter { it.suggested }, selected, onPick)
            CountryGroup(R.string.exit_slow, sorted.filterNot { it.suggested }, selected, onPick)
        }
    }
}

@Composable
private fun CountryGroup(title: Int, countries: List<TorCountry>, selected: String, onPick: (String) -> Unit) {
    Muted(stringResource(title), modifier = Modifier.padding(top = 10.dp, bottom = 2.dp))
    countries.forEach { c -> CountryOption(c.displayName(uiLocale()), selected == c.code) { onPick(c.code) } }
}

@Composable
private fun CountryOption(name: String, selected: Boolean, onClick: () -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .heightIn(min = 48.dp)
            .selectable(selected = selected, role = Role.RadioButton, onClick = onClick),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        RadioButton(
            selected = selected,
            onClick = null,
            colors = RadioButtonDefaults.colors(selectedColor = oze.accent, unselectedColor = oze.control),
        )
        Text(name, color = oze.text, fontSize = 15.sp)
    }
}
