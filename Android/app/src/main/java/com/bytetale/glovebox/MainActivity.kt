package com.bytetale.glovebox

import android.content.Intent
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import com.bytetale.glovebox.data.SampleShopRepository
import com.bytetale.glovebox.data.ShopRepository
import com.bytetale.glovebox.data.fetchShops
import com.bytetale.glovebox.data.qrCodeFrom
import com.bytetale.glovebox.ui.GloveBoxApp
import com.bytetale.glovebox.ui.GloveBoxTheme
import com.bytetale.glovebox.ui.LoadingScreen
import com.bytetale.glovebox.voice.unsupportedSender
import kotlin.concurrent.thread

private const val OPEN_CODE = "openCode"

class MainActivity : ComponentActivity() {
    /** Null while a live catalog is loading. */
    private var shops by mutableStateOf<ShopRepository?>(null)
    private var loadFailed by mutableStateOf(false)
    private var openCode by mutableStateOf<String?>(null)
    private var linkError by mutableStateOf(false)
    private var linkCount by mutableIntStateOf(0)

    /** A link that arrived before the shops did. */
    private var pendingLink: String? = null

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        if (savedInstanceState == null) handleLink(intent)
        else openCode = savedInstanceState.getString(OPEN_CODE)
        loadShops()
        setContent {
            GloveBoxTheme {
                val loaded = shops
                if (loaded == null) {
                    LoadingScreen(loadFailed, ::loadShops)
                } else {
                    // A new link rebuilds the screen, so an old error message cannot linger.
                    key(linkCount) {
                        GloveBoxApp(loaded, unsupportedSender, openCode, linkError) {
                            openCode = it
                            linkError = false
                        }
                    }
                }
            }
        }
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        handleLink(intent)
    }

    override fun onSaveInstanceState(outState: Bundle) {
        super.onSaveInstanceState(outState)
        outState.putString(OPEN_CODE, openCode)
    }

    private fun loadShops() {
        loadFailed = false
        if (BuildConfig.CATALOG_URL.isEmpty()) {
            ready(SampleShopRepository())
            return
        }
        thread {
            val result = runCatching { fetchShops(BuildConfig.CATALOG_URL) }
            runOnUiThread { result.fold(::ready) { loadFailed = true } }
        }
    }

    private fun ready(repository: ShopRepository) {
        shops = repository
        pendingLink?.let { openLink(repository, it) }
        pendingLink = null
    }

    private fun handleLink(intent: Intent) {
        if (intent.action != Intent.ACTION_VIEW) return
        val link = intent.dataString.orEmpty()
        val loaded = shops
        if (loaded == null) pendingLink = link else openLink(loaded, link)
    }

    private fun openLink(repository: ShopRepository, link: String) {
        val code = qrCodeFrom(link)?.takeIf { repository.byQrCode(it) != null }
        openCode = code
        linkError = code == null
        linkCount++
    }
}
