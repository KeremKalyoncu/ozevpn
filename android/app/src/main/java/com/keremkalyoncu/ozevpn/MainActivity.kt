package com.keremkalyoncu.ozevpn

import android.Manifest
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.net.Uri
import android.net.VpnService
import android.os.Build
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.SystemBarStyle
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.core.content.ContextCompat
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.lifecycleScope
import com.keremkalyoncu.ozevpn.core.AppLocale
import com.keremkalyoncu.ozevpn.core.ConnectivityTester
import com.keremkalyoncu.ozevpn.core.TorExit
import com.keremkalyoncu.ozevpn.core.UpdateChecker
import com.keremkalyoncu.ozevpn.data.PreferencesStore
import com.keremkalyoncu.ozevpn.data.RoutingMode
import com.keremkalyoncu.ozevpn.data.ThemeChoice
import com.keremkalyoncu.ozevpn.data.TunnelPhase
import com.keremkalyoncu.ozevpn.data.TunnelStateHolder
import com.keremkalyoncu.ozevpn.ui.OzeActions
import com.keremkalyoncu.ozevpn.ui.OzeVpnScreen
import com.keremkalyoncu.ozevpn.ui.UiPrefs
import com.keremkalyoncu.ozevpn.ui.theme.OzeVpnTheme
import com.keremkalyoncu.ozevpn.vpn.OzeVpnService
import kotlinx.coroutines.launch

class MainActivity : ComponentActivity() {
    private lateinit var store: PreferencesStore
    private var uiPrefs by mutableStateOf(UiPrefs(false, ThemeChoice.SYSTEM, AppLocale.SYSTEM))

    private val actions = OzeActions(
        togglePower = ::toggleVpn,
        selectMode = ::updateMode,
        setAdBlock = ::updateAdBlock,
        selectExitCountry = ::updateExitCountry,
        runProbe = ::runLiveProbe,
        openUpdate = ::openUpdateUrl,
        setAdvanced = { advanced ->
            store.saveAdvancedView(advanced)
            uiPrefs = uiPrefs.copy(advanced = advanced)
        },
        setTheme = { theme ->
            store.saveTheme(theme)
            uiPrefs = uiPrefs.copy(theme = theme)
        },
        setLanguage = { tag ->
            if (tag != uiPrefs.language) {
                store.saveLanguage(tag)
                recreate() // attachBaseContext applies the new language
            }
        },
    )

    private val vpnConsentLauncher =
        registerForActivityResult(ActivityResultContracts.StartActivityForResult()) { result ->
            if (result.resultCode == RESULT_OK) {
                OzeVpnService.start(this)
            } else {
                TunnelStateHolder.update {
                    it.copy(
                        phase = TunnelPhase.DISCONNECTED,
                        statusDetail = getString(R.string.need_permission),
                    )
                }
            }
        }

    private val notifPermissionLauncher =
        registerForActivityResult(ActivityResultContracts.RequestPermission()) { /* optional */ }

    override fun attachBaseContext(newBase: Context) {
        super.attachBaseContext(AppLocale.wrap(newBase, PreferencesStore(newBase).loadLanguage()))
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        store = PreferencesStore(this)
        uiPrefs = UiPrefs(store.loadAdvancedView(), store.loadTheme(), store.loadLanguage())
        TunnelStateHolder.update {
            it.copy(
                mode = store.loadMode(),
                adBlockEnabled = store.loadAdBlock(),
                selectedExitCountry = store.loadExitCountry(),
            )
        }
        requestNotifPermissionIfNeeded()

        setContent {
            val dark = when (uiPrefs.theme) {
                ThemeChoice.SYSTEM -> isSystemInDarkTheme()
                ThemeChoice.DARK -> true
                ThemeChoice.LIGHT -> false
            }
            LaunchedEffect(dark) { styleSystemBars(dark) }
            OzeVpnTheme(dark) {
                val snapshot by TunnelStateHolder.state.collectAsStateWithLifecycle()
                OzeVpnScreen(snapshot, uiPrefs, actions)
            }
        }

        checkForReleaseUpdate()

        if (intent?.getBooleanExtra(EXTRA_AUTO_CONNECT, false) == true) {
            toggleVpn()
        }
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        if (intent.getBooleanExtra(EXTRA_AUTO_CONNECT, false)) {
            if (TunnelStateHolder.current().phase == TunnelPhase.DISCONNECTED) {
                toggleVpn()
            }
        }
    }

    private fun styleSystemBars(dark: Boolean) {
        val clear = android.graphics.Color.TRANSPARENT
        val style = if (dark) SystemBarStyle.dark(clear) else SystemBarStyle.light(clear, clear)
        enableEdgeToEdge(statusBarStyle = style, navigationBarStyle = style)
    }

    private fun toggleVpn() {
        val phase = TunnelStateHolder.current().phase
        if (phase == TunnelPhase.CONNECTED || phase == TunnelPhase.CONNECTING) {
            OzeVpnService.stop(this)
            return
        }
        val consent = VpnService.prepare(this)
        if (consent != null) {
            vpnConsentLauncher.launch(consent)
        } else {
            OzeVpnService.start(this)
        }
    }

    private fun updateMode(mode: RoutingMode) {
        if (store.loadMode() == mode) return
        store.saveMode(mode)
        TunnelStateHolder.update { it.copy(mode = mode) }
        OzeVpnService.reloadIfConnected(this)
    }

    private fun updateAdBlock(enabled: Boolean) {
        if (store.loadAdBlock() == enabled) return
        store.saveAdBlock(enabled)
        TunnelStateHolder.update { it.copy(adBlockEnabled = enabled) }
        OzeVpnService.reloadIfConnected(this)
    }

    private fun updateExitCountry(code: String) {
        if (code.isNotEmpty() && !TorExit.isValid(code)) return
        if (store.loadExitCountry() == code) return
        store.saveExitCountry(code)
        TunnelStateHolder.update { it.copy(selectedExitCountry = code) }
        OzeVpnService.reloadIfConnected(this)
    }

    private fun runLiveProbe() {
        if (TunnelStateHolder.current().probing) return
        TunnelStateHolder.update { it.copy(probing = true) }
        lifecycleScope.launch {
            try {
                val viaTunnel = TunnelStateHolder.current().phase == TunnelPhase.CONNECTED
                val (items, trace) = ConnectivityTester.runAll(viaTunnel)
                TunnelStateHolder.update { snap ->
                    snap.copy(
                        probes = items,
                        probing = false,
                        exitColo = trace?.colo?.ifBlank { snap.exitColo } ?: snap.exitColo,
                        exitCountry = trace?.country?.ifBlank { snap.exitCountry } ?: snap.exitCountry,
                    )
                }
            } catch (_: Throwable) {
                TunnelStateHolder.update { it.copy(probing = false) }
            }
        }
    }

    private fun checkForReleaseUpdate() {
        lifecycleScope.launch {
            val update = UpdateChecker.checkLatest(BuildConfig.VERSION_NAME) ?: return@launch
            TunnelStateHolder.update {
                it.copy(
                    updateVersion = update.version,
                    updateUrl = update.downloadUrl,
                )
            }
        }
    }

    private fun openUpdateUrl(url: String) {
        if (!url.startsWith("https://")) return
        runCatching {
            startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(url)))
        }
    }

    private fun requestNotifPermissionIfNeeded() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            val granted = ContextCompat.checkSelfPermission(
                this,
                Manifest.permission.POST_NOTIFICATIONS,
            ) == PackageManager.PERMISSION_GRANTED
            if (!granted) {
                notifPermissionLauncher.launch(Manifest.permission.POST_NOTIFICATIONS)
            }
        }
    }

    companion object {
        const val EXTRA_AUTO_CONNECT = "extra_auto_connect"
    }
}
