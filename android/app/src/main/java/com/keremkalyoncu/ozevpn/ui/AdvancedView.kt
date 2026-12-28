package com.keremkalyoncu.ozevpn.ui

import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Switch
import androidx.compose.material3.SwitchDefaults
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.keremkalyoncu.ozevpn.R
import com.keremkalyoncu.ozevpn.core.Format
import com.keremkalyoncu.ozevpn.core.SingBoxConfigBuilder
import com.keremkalyoncu.ozevpn.data.RoutingMode
import com.keremkalyoncu.ozevpn.data.TunnelPhase
import com.keremkalyoncu.ozevpn.data.TunnelSnapshot
import com.keremkalyoncu.ozevpn.ui.theme.oze

@Composable
internal fun AdvancedView(snapshot: TunnelSnapshot, actions: OzeActions, onOpenTest: () -> Unit) {
    var pickerOpen by rememberSaveable { mutableStateOf(false) }
    if (pickerOpen) {
        ExitCountryDialog(
            selected = snapshot.selectedExitCountry,
            onPick = {
                pickerOpen = false
                actions.selectExitCountry(it)
            },
            onDismiss = { pickerOpen = false },
        )
    }

    Card(title = stringResource(R.string.mode_title)) {
        Column(modifier = Modifier.selectableGroup(), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            ModeOption(R.string.mode_full, R.string.mode_full_desc, snapshot.mode == RoutingMode.FULL) {
                actions.selectMode(RoutingMode.FULL)
            }
            ModeOption(R.string.mode_hybrid, R.string.mode_hybrid_desc, snapshot.mode == RoutingMode.HYBRID_TR) {
                actions.selectMode(RoutingMode.HYBRID_TR)
            }
        }
    }

    Card(title = stringResource(R.string.exit_title)) {
        val shape = RoundedCornerShape(12.dp)
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .heightIn(min = 48.dp)
                .clip(shape)
                .border(1.dp, oze.control, shape)
                .clickable(role = Role.Button) { pickerOpen = true }
                .padding(horizontal = 12.dp, vertical = 8.dp),
        ) {
            Muted(stringResource(R.string.exit_label))
            Text(
                text = snapshot.selectedExitCountry.let {
                    if (it.isEmpty()) stringResource(R.string.exit_auto) else countryName(it)
                },
                color = oze.text,
                fontSize = 15.sp,
                fontWeight = FontWeight.SemiBold,
            )
        }
    }

    Card(title = stringResource(R.string.protect_title)) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .toggleable(value = snapshot.adBlockEnabled, role = Role.Switch, onValueChange = actions.setAdBlock),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            Column(modifier = Modifier.weight(1f)) {
                Text(stringResource(R.string.adblock_title), color = oze.text, fontSize = 15.sp)
                Muted(stringResource(R.string.adblock_desc, SingBoxConfigBuilder.adTrackerDomains.size))
            }
            Switch(
                checked = snapshot.adBlockEnabled,
                onCheckedChange = null,
                colors = SwitchDefaults.colors(
                    checkedThumbColor = oze.onAccent,
                    checkedTrackColor = oze.accent,
                    uncheckedThumbColor = oze.control,
                    uncheckedTrackColor = oze.raise,
                    uncheckedBorderColor = oze.control,
                ),
            )
        }
    }

    Card(title = stringResource(R.string.status_title)) {
        val on = snapshot.phase == TunnelPhase.CONNECTED
        val none = stringResource(R.string.status_none)
        val locale = uiLocale()
        Detail(R.string.status_server, if (on) snapshot.exitColo.ifBlank { none } else none)
        Divider()
        Detail(R.string.status_ping, if (on && snapshot.rttMs > 0) "${snapshot.rttMs} ms" else none)
        Divider()
        Detail(R.string.status_down, if (on) Format.rate(snapshot.rxBytesPerSec, locale) else none)
        Divider()
        Detail(R.string.status_up, if (on) Format.rate(snapshot.txBytesPerSec, locale) else none)
        Divider()
        Detail(R.string.status_total, if (on) Format.bytes(snapshot.rxBytes + snapshot.txBytes, locale) else none)
    }

    OzeButton(stringResource(R.string.test_title), onOpenTest, modifier = Modifier.fillMaxWidth())
}

@Composable
private fun ModeOption(title: Int, desc: Int, selected: Boolean, onClick: () -> Unit) {
    val shape = RoundedCornerShape(12.dp)
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .clip(shape)
            .border(if (selected) 2.dp else 1.dp, if (selected) oze.accent else oze.line, shape)
            .selectable(selected = selected, role = Role.RadioButton, onClick = onClick)
            .padding(horizontal = 12.dp, vertical = 10.dp),
    ) {
        Text(stringResource(title), color = oze.text, fontSize = 15.sp, fontWeight = FontWeight.SemiBold)
        Muted(stringResource(desc))
    }
}

@Composable
private fun Detail(label: Int, value: String) {
    Row(
        modifier = Modifier.fillMaxWidth().semantics(mergeDescendants = true) {},
        horizontalArrangement = Arrangement.spacedBy(12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Muted(stringResource(label), modifier = Modifier.weight(1f))
        Text(value, color = oze.text, fontSize = 14.sp, fontWeight = FontWeight.Medium, textAlign = TextAlign.End)
    }
}
