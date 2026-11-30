package com.bytetale.glovebox.ui

import android.Manifest
import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.os.SystemClock
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.core.content.ContextCompat
import androidx.core.net.toUri
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.lifecycle.compose.LocalLifecycleOwner
import com.bytetale.glovebox.R
import com.bytetale.glovebox.data.Shop
import com.bytetale.glovebox.data.telUri
import com.bytetale.glovebox.voice.SendResult
import com.bytetale.glovebox.voice.VoiceMessageSender
import com.bytetale.glovebox.voice.VoiceRecorder
import java.io.File

@Composable
fun ShopScreen(shop: Shop, sender: VoiceMessageSender, onBack: () -> Unit) {
    Column(
        Modifier.fillMaxWidth().verticalScroll(rememberScrollState()).padding(20.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        TextButton(onClick = onBack) { Text(stringResource(R.string.back)) }
        Text(shop.name, style = MaterialTheme.typography.headlineMedium)
        Text("${shop.category} · ${shop.locality}", style = MaterialTheme.typography.titleMedium)
        Text(ratingText(shop))
        CallSection(shop)
        HorizontalDivider()
        VoiceSection(shop, sender)
    }
}

@Composable
private fun CallSection(shop: Shop) {
    val context = LocalContext.current
    val uri = telUri(shop)
    var failed by remember { mutableStateOf(false) }
    Button(
        onClick = { uri?.let { failed = !openDialer(context, it) } },
        enabled = uri != null,
        modifier = Modifier.fillMaxWidth(),
    ) { Text(stringResource(R.string.call_button)) }
    if (uri == null) Text(stringResource(R.string.call_unavailable))
    if (failed) Text(stringResource(R.string.call_failed), color = MaterialTheme.colorScheme.error)
    Text(stringResource(R.string.call_notice), style = MaterialTheme.typography.bodySmall)
}

/** ACTION_DIAL shows the number and lets the user place the call, so no permission is needed. */
private fun openDialer(context: Context, uri: String): Boolean =
    try {
        context.startActivity(Intent(Intent.ACTION_DIAL, uri.toUri()))
        true
    } catch (_: ActivityNotFoundException) {
        false
    }

private data class Recording(val file: File, val seconds: Int)

@Composable
private fun VoiceSection(shop: Shop, sender: VoiceMessageSender) {
    val context = LocalContext.current
    val recorder = remember(shop.slug) { VoiceRecorder(context.applicationContext) }
    var startedAt by remember(shop.slug) { mutableStateOf<Long?>(null) }
    var recording by remember(shop.slug) { mutableStateOf<Recording?>(null) }
    var message by remember(shop.slug) { mutableStateOf<Int?>(null) }

    fun finish() {
        val since = startedAt ?: return
        startedAt = null
        val file = recorder.stop()
        val seconds = ((SystemClock.elapsedRealtime() - since) / 1000).toInt()
        recording = file?.let { Recording(it, seconds) }
        if (file == null) message = R.string.voice_error
    }

    fun start() {
        recording = null
        message = null
        runCatching { recorder.start(onLimit = ::finish) }
            .onSuccess { startedAt = SystemClock.elapsedRealtime() }
            .onFailure { message = R.string.voice_error }
    }

    val permission = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { granted ->
        if (granted) start() else message = R.string.voice_denied
    }

    // Never keep the microphone open in the background, or the audio after leaving the shop.
    val owner = LocalLifecycleOwner.current
    DisposableEffect(owner, recorder) {
        val observer = LifecycleEventObserver { _, event ->
            if (event == Lifecycle.Event.ON_STOP) finish()
        }
        owner.lifecycle.addObserver(observer)
        onDispose {
            owner.lifecycle.removeObserver(observer)
            recorder.cancel()
        }
    }

    Text(stringResource(R.string.voice_title), style = MaterialTheme.typography.titleMedium)
    Text(stringResource(R.string.voice_notice), style = MaterialTheme.typography.bodySmall)
    if (startedAt != null) {
        Button(onClick = ::finish, modifier = Modifier.fillMaxWidth()) {
            Text(stringResource(R.string.voice_stop))
        }
    } else {
        OutlinedButton(
            onClick = {
                val granted = ContextCompat.checkSelfPermission(context, Manifest.permission.RECORD_AUDIO) ==
                    PackageManager.PERMISSION_GRANTED
                if (granted) start() else permission.launch(Manifest.permission.RECORD_AUDIO)
            },
            modifier = Modifier.fillMaxWidth(),
        ) { Text(stringResource(R.string.voice_record)) }
    }
    recording?.let { done ->
        Text(stringResource(R.string.voice_recorded, done.seconds))
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Button(onClick = {
                if (sender.send(shop.slug, done.file) == SendResult.NOT_SUPPORTED) {
                    message = R.string.voice_not_sent
                }
            }) { Text(stringResource(R.string.voice_send)) }
            TextButton(onClick = {
                recorder.cancel()
                recording = null
                message = null
            }) { Text(stringResource(R.string.voice_delete)) }
        }
    }
    message?.let { Text(stringResource(it), color = MaterialTheme.colorScheme.error) }
}
