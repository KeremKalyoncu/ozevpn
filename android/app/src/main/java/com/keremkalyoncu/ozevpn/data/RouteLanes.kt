package com.keremkalyoncu.ozevpn.data

enum class LaneRoute { TOR, TUNNEL, DIRECT }

enum class LaneItem { DISCORD, ROBLOX, OTHER_APPS, EVERYTHING, WEB, BANKS }

data class RouteLane(val route: LaneRoute, val items: List<LaneItem>)

/** What the simple view shows: must match the rules in core/SingBoxConfigBuilder.buildTunnelConfig. */
fun routeLanes(snapshot: TunnelSnapshot): List<RouteLane> {
    val connected = snapshot.phase == TunnelPhase.CONNECTED
    val torCountry = if (connected) snapshot.webExitCountry else snapshot.selectedExitCountry
    return buildList {
        if (torCountry.isNotEmpty()) add(RouteLane(LaneRoute.TOR, listOf(LaneItem.WEB)))
        val rest = if (torCountry.isNotEmpty()) LaneItem.OTHER_APPS else LaneItem.EVERYTHING
        add(RouteLane(LaneRoute.TUNNEL, listOf(LaneItem.DISCORD, LaneItem.ROBLOX, rest)))
        if (snapshot.mode == RoutingMode.HYBRID_TR) add(RouteLane(LaneRoute.DIRECT, listOf(LaneItem.BANKS)))
    }
}
