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
import com.bytetale.glovebox.data.qrCodeFrom
import com.bytetale.glovebox.ui.GloveBoxApp
import com.bytetale.glovebox.ui.GloveBoxTheme
import com.bytetale.glovebox.voice.unsupportedSender

private const val OPEN_CODE = "openCode"

class MainActivity : ComponentActivity() {
    private val shops = SampleShopRepository()
    private var openCode by mutableStateOf<String?>(null)
    private var linkError by mutableStateOf(false)
    private var linkCount by mutableIntStateOf(0)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        if (savedInstanceState == null) handleLink(intent)
        else openCode = savedInstanceState.getString(OPEN_CODE)
        setContent {
            GloveBoxTheme {
                // A new link rebuilds the screen, so an old error message cannot linger.
                key(linkCount) {
                    GloveBoxApp(shops, unsupportedSender, openCode, linkError) {
                        openCode = it
                        linkError = false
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

    private fun handleLink(intent: Intent) {
        if (intent.action != Intent.ACTION_VIEW) return
        val code = intent.dataString?.let(::qrCodeFrom)?.takeIf { shops.byQrCode(it) != null }
        openCode = code
        linkError = code == null
        linkCount++
    }
}
