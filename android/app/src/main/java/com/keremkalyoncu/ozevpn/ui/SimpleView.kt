package com.keremkalyoncu.ozevpn.ui

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.keremkalyoncu.ozevpn.R
import com.keremkalyoncu.ozevpn.data.LaneItem
import com.keremkalyoncu.ozevpn.data.LaneRoute
import com.keremkalyoncu.ozevpn.data.RouteLane
import com.keremkalyoncu.ozevpn.data.TunnelPhase
import com.keremkalyoncu.ozevpn.data.TunnelSnapshot
import com.keremkalyoncu.ozevpn.data.routeLanes
import com.keremkalyoncu.ozevpn.ui.theme.oze

@Composable
internal fun SimpleView(snapshot: TunnelSnapshot, onOpenTest: () -> Unit) {
    val connected = snapshot.phase == TunnelPhase.CONNECTED
    Card(title = stringResource(R.string.map_title)) {
        val torCountry = if (connected) snapshot.webExitCountry else snapshot.selectedExitCountry
        routeLanes(snapshot).forEach { lane ->
            Divider()
            Lane(lane, exit = if (lane.route == LaneRoute.TOR) countryName(torCountry) else null)
        }
        if (!connected) {
            Divider()
            Muted(stringResource(R.string.map_hint_off))
        }
    }
    Column(
        modifier = Modifier.fillMaxWidth().padding(vertical = 4.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        Muted(stringResource(R.string.help_title))
        OzeButton(stringResource(R.string.test_title), onOpenTest, modifier = Modifier.fillMaxWidth())
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun Lane(lane: RouteLane, exit: String?) {
    val (name, desc, color) = when (lane.route) {
        LaneRoute.TOR -> Triple(R.string.lane_tor, R.string.lane_tor_desc, oze.tor)
        LaneRoute.TUNNEL -> Triple(R.string.lane_tunnel, R.string.lane_tunnel_desc, oze.accent)
        LaneRoute.DIRECT -> Triple(R.string.lane_direct, R.string.lane_direct_desc, oze.muted)
    }
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Box(modifier = Modifier.size(10.dp).clip(RoundedCornerShape(3.dp)).background(color))
            Text(stringResource(name), color = oze.text, fontSize = 14.sp, fontWeight = FontWeight.SemiBold)
            Muted(exit ?: stringResource(desc), modifier = Modifier.weight(1f))
        }
        FlowRow(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
            lane.items.forEach { Chip(stringResource(it.label)) }
        }
    }
}

private val LaneItem.label: Int
    get() = when (this) {
        LaneItem.DISCORD -> R.string.item_discord
        LaneItem.ROBLOX -> R.string.item_roblox
        LaneItem.OTHER_APPS -> R.string.item_other_apps
        LaneItem.EVERYTHING -> R.string.item_everything
        LaneItem.WEB -> R.string.item_web
        LaneItem.BANKS -> R.string.item_banks
    }

@Composable
private fun Chip(text: String) {
    Surface(color = oze.raise, shape = RoundedCornerShape(10.dp), border = BorderStroke(1.dp, oze.line)) {
        Text(
            text = text,
            color = oze.text,
            fontSize = 13.sp,
            fontWeight = FontWeight.Medium,
            modifier = Modifier.padding(horizontal = 10.dp, vertical = 6.dp),
        )
    }
}
