package com.bytetale.glovebox.ui

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Button
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.bytetale.glovebox.R
import com.bytetale.glovebox.data.ShopRepository
import com.bytetale.glovebox.data.qrCodeFrom
import com.bytetale.glovebox.voice.VoiceMessageSender
import com.google.mlkit.vision.barcode.common.Barcode
import com.google.mlkit.vision.codescanner.GmsBarcodeScannerOptions
import com.google.mlkit.vision.codescanner.GmsBarcodeScanning

private enum class Tab(val label: Int, val symbol: String) {
    SCAN(R.string.tab_scan, "▣"),
    SHOPS(R.string.tab_nearby, "★"),
}

/**
 * @param openCode the QR code of the shop on screen, or null when no shop is open.
 * @param linkError true when the app was opened by a link that matches no shop.
 */
@Composable
fun GloveBoxApp(
    shops: ShopRepository,
    sender: VoiceMessageSender,
    openCode: String?,
    linkError: Boolean,
    onOpenCode: (String?) -> Unit,
) {
    var tab by rememberSaveable { mutableStateOf(Tab.SCAN) }
    val shop = openCode?.let(shops::byQrCode)
    BackHandler(enabled = shop != null) { onOpenCode(null) }

    Scaffold(
        bottomBar = {
            NavigationBar {
                Tab.entries.forEach {
                    NavigationBarItem(
                        selected = tab == it,
                        onClick = {
                            tab = it
                            onOpenCode(null)
                        },
                        icon = { Text(it.symbol) },
                        label = { Text(stringResource(it.label)) },
                    )
                }
            }
        },
    ) { padding ->
        Column(Modifier.fillMaxSize().padding(padding)) {
            if (shops.isSample) {
                Text(
                    stringResource(R.string.sample_notice),
                    Modifier.padding(horizontal = 20.dp, vertical = 8.dp),
                    color = MaterialTheme.colorScheme.secondary,
                )
            }
            when {
                shop != null -> ShopScreen(shop, sender) { onOpenCode(null) }
                tab == Tab.SCAN -> ScanScreen(shops, linkError, onOpenCode)
                else -> NearbyScreen(shops) { onOpenCode(it.qrCode) }
            }
        }
    }
}

/** Shown until the live catalog has loaded. */
@Composable
fun LoadingScreen(failed: Boolean, onRetry: () -> Unit) {
    Scaffold { padding ->
        Column(Modifier.fillMaxSize().padding(padding).padding(20.dp), verticalArrangement = Arrangement.spacedBy(16.dp)) {
            Text(stringResource(if (failed) R.string.shops_failed else R.string.shops_loading))
            if (failed) Button(onClick = onRetry) { Text(stringResource(R.string.retry)) }
        }
    }
}

@Composable
private fun ScanScreen(shops: ShopRepository, linkError: Boolean, onOpenCode: (String) -> Unit) {
    val context = LocalContext.current
    var message by remember { mutableStateOf(if (linkError) R.string.scan_unknown else null) }

    fun scan() {
        message = null
        val options = GmsBarcodeScannerOptions.Builder().setBarcodeFormats(Barcode.FORMAT_QR_CODE).build()
        GmsBarcodeScanning.getClient(context, options).startScan()
            .addOnSuccessListener { barcode ->
                val code = barcode.rawValue?.let(::qrCodeFrom)
                if (code != null && shops.byQrCode(code) != null) onOpenCode(code)
                else message = R.string.scan_unknown
            }
            .addOnFailureListener { message = R.string.scan_failed }
    }

    Column(Modifier.fillMaxWidth().padding(20.dp), verticalArrangement = Arrangement.spacedBy(16.dp)) {
        Text(stringResource(R.string.scan_title), style = MaterialTheme.typography.headlineSmall)
        Button(onClick = ::scan, modifier = Modifier.fillMaxWidth()) {
            Text(stringResource(R.string.scan_button))
        }
        message?.let { Text(stringResource(it), color = MaterialTheme.colorScheme.error) }
    }
}
