package com.keremkalyoncu.ozevpn.data

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import com.keremkalyoncu.ozevpn.core.TorExit
import org.json.JSONArray
import org.json.JSONObject
import java.security.KeyStore
import java.util.Base64
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

data class WarpProfile(
    val privateKey: String,
    val addressV4: String,
    val addressV6: String,
    val peerPublicKey: String,
    val endpoint: String,
    val port: Int,
    val reserved: List<Int>,
    val lastRttMs: Int = 0,
    val lastColo: String = "",
    val lastProbedEpochSec: Long = 0L,
)

enum class ThemeChoice(val key: String) {
    SYSTEM("system"),
    DARK("dark"),
    LIGHT("light");

    companion object {
        fun fromKey(k: String?): ThemeChoice = entries.firstOrNull { it.key == k } ?: SYSTEM
    }
}

class PreferencesStore(context: Context) {
    private val prefs = context.applicationContext.getSharedPreferences(PREF_NAME, Context.MODE_PRIVATE)

    fun loadMode(): RoutingMode = RoutingMode.fromKey(prefs.getString(KEY_MODE, RoutingMode.FULL.key))

    fun saveMode(mode: RoutingMode) {
        prefs.edit().putString(KEY_MODE, mode.key).apply()
    }

    fun loadAdBlock(): Boolean = prefs.getBoolean(KEY_ADBLOCK, true)

    fun saveAdBlock(enabled: Boolean) {
        prefs.edit().putBoolean(KEY_ADBLOCK, enabled).apply()
    }

    /** Tor exit country ("" = automatic, the fast WARP exit). Invalid stored values read as "". */
    fun loadExitCountry(): String =
        prefs.getString(KEY_EXIT_COUNTRY, "").orEmpty().takeIf { TorExit.isValid(it) }.orEmpty()

    fun saveExitCountry(code: String) {
        prefs.edit().putString(KEY_EXIT_COUNTRY, code.takeIf { TorExit.isValid(it) }.orEmpty()).apply()
    }

    /** "" follows the system. */
    fun loadLanguage(): String = prefs.getString(KEY_LANGUAGE, "").orEmpty()

    fun saveLanguage(tag: String) {
        prefs.edit().putString(KEY_LANGUAGE, tag).apply()
    }

    fun loadTheme(): ThemeChoice = ThemeChoice.fromKey(prefs.getString(KEY_THEME, null))

    fun saveTheme(theme: ThemeChoice) {
        prefs.edit().putString(KEY_THEME, theme.key).apply()
    }

    fun loadAdvancedView(): Boolean = prefs.getBoolean(KEY_ADVANCED_VIEW, false)

    fun saveAdvancedView(advanced: Boolean) {
        prefs.edit().putBoolean(KEY_ADVANCED_VIEW, advanced).apply()
    }

    fun loadWarpProfile(): WarpProfile? {
        val raw = prefs.getString(KEY_WARP_PROFILE, null) ?: return null
        return runCatching {
            val o = JSONObject(raw)
            val storedPriv = o.optString("private_key", "")
            val priv = decryptPrivateKey(storedPriv) ?: return null
            val v4 = o.optString("address_v4", "")
            val pub = o.optString("peer_public_key", "")
            if (priv.isBlank() || v4.isBlank() || pub.isBlank()) return null
            val resArr = o.optJSONArray("reserved")
            val reserved = buildList {
                if (resArr != null) {
                    for (i in 0 until resArr.length()) add(resArr.optInt(i))
                }
            }
            val profile = WarpProfile(
                privateKey = priv,
                addressV4 = v4,
                addressV6 = o.optString("address_v6", ""),
                peerPublicKey = pub,
                endpoint = o.optString("endpoint", "188.114.97.1").ifBlank { "188.114.97.1" },
                port = o.optInt("port", 2408).takeIf { it in 1..65535 } ?: 2408,
                reserved = reserved,
                lastRttMs = o.optInt("last_rtt_ms", 0),
                lastColo = o.optString("last_colo", ""),
                lastProbedEpochSec = o.optLong("last_probed_sec", 0L),
            )
            // Transparently upgrade legacy plaintext private key to AndroidKeyStore AES-256-GCM on load
            if (!storedPriv.startsWith(ENC_PREFIX)) {
                runCatching { saveWarpProfile(profile) }
            }
            profile
        }.getOrNull()
    }

    fun saveWarpProfile(profile: WarpProfile) {
        val protectedPriv = encryptPrivateKey(profile.privateKey)
        val o = JSONObject().apply {
            put("private_key", protectedPriv)
            put("address_v4", profile.addressV4)
            put("address_v6", profile.addressV6)
            put("peer_public_key", profile.peerPublicKey)
            put("endpoint", profile.endpoint)
            put("port", profile.port)
            put("reserved", JSONArray(profile.reserved))
            put("last_rtt_ms", profile.lastRttMs)
            put("last_colo", profile.lastColo)
            put("last_probed_sec", profile.lastProbedEpochSec)
        }
        prefs.edit().putString(KEY_WARP_PROFILE, o.toString()).apply()
    }

    private fun getOrCreateKeystoreKey(): SecretKey {
        val ks = KeyStore.getInstance(KEYSTORE_PROVIDER).apply { load(null) }
        (ks.getKey(KEYSTORE_ALIAS, null) as? SecretKey)?.let { return it }
        val gen = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, KEYSTORE_PROVIDER)
        val spec = KeyGenParameterSpec.Builder(
            KEYSTORE_ALIAS,
            KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT,
        )
            .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
            .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
            .setKeySize(256)
            .build()
        gen.init(spec)
        return gen.generateKey()
    }

    private fun encryptPrivateKey(plaintext: String): String {
        val key = getOrCreateKeystoreKey()
        val cipher = Cipher.getInstance(AES_GCM_TRANSFORMATION)
        cipher.init(Cipher.ENCRYPT_MODE, key)
        val iv = cipher.iv
        val ct = cipher.doFinal(plaintext.toByteArray(Charsets.UTF_8))
        val packed = ByteArray(iv.size + ct.size)
        System.arraycopy(iv, 0, packed, 0, iv.size)
        System.arraycopy(ct, 0, packed, iv.size, ct.size)
        return ENC_PREFIX + Base64.getEncoder().encodeToString(packed)
    }

    private fun decryptPrivateKey(stored: String): String? {
        if (stored.isBlank()) return null
        if (!stored.startsWith(ENC_PREFIX)) return stored
        return runCatching {
            val packed = Base64.getDecoder().decode(stored.removePrefix(ENC_PREFIX))
            if (packed.size <= GCM_IV_BYTES) return null
            val iv = packed.copyOfRange(0, GCM_IV_BYTES)
            val ct = packed.copyOfRange(GCM_IV_BYTES, packed.size)
            val key = getOrCreateKeystoreKey()
            val cipher = Cipher.getInstance(AES_GCM_TRANSFORMATION)
            cipher.init(Cipher.DECRYPT_MODE, key, GCMParameterSpec(GCM_TAG_BITS, iv))
            String(cipher.doFinal(ct), Charsets.UTF_8)
        }.getOrNull()
    }

    companion object {
        private const val PREF_NAME = "ozevpn_prefs"
        private const val KEY_MODE = "routing_mode"
        private const val KEY_ADBLOCK = "ad_block_enabled"
        private const val KEY_EXIT_COUNTRY = "tor_exit_country"
        private const val KEY_LANGUAGE = "ui_language"
        private const val KEY_THEME = "ui_theme"
        private const val KEY_ADVANCED_VIEW = "ui_advanced_view"
        private const val KEY_WARP_PROFILE = "warp_wg_profile_v1"
        private const val KEYSTORE_PROVIDER = "AndroidKeyStore"
        private const val KEYSTORE_ALIAS = "ozevpn_warp_wg_key_v1"
        private const val AES_GCM_TRANSFORMATION = "AES/GCM/NoPadding"
        private const val ENC_PREFIX = "enc:v1:"
        private const val GCM_IV_BYTES = 12
        private const val GCM_TAG_BITS = 128
    }
}
