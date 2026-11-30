package com.bytetale.glovebox.voice

import android.content.Context
import android.media.MediaRecorder
import android.os.Build
import java.io.File

const val MAX_VOICE_SECONDS = 60

enum class SendResult { SENT, NOT_SUPPORTED }

/** Delivers a recording to a shop. */
fun interface VoiceMessageSender {
    fun send(shopSlug: String, recording: File): SendResult
}

/** The server has no upload endpoint yet, so nothing leaves the phone. */
val unsupportedSender = VoiceMessageSender { _, _ -> SendResult.NOT_SUPPORTED }

/** Records AAC audio into the app's private cache. */
class VoiceRecorder(private val context: Context) {
    private var recorder: MediaRecorder? = null
    private var file: File? = null

    /** Throws if the microphone cannot be opened. [onLimit] runs when the time limit is hit. */
    fun start(onLimit: () -> Unit) {
        cancel()
        val target = File.createTempFile("voice-", ".m4a", context.cacheDir)
        @Suppress("DEPRECATION")
        val next = if (Build.VERSION.SDK_INT >= 31) MediaRecorder(context) else MediaRecorder()
        try {
            next.setAudioSource(MediaRecorder.AudioSource.MIC)
            next.setOutputFormat(MediaRecorder.OutputFormat.MPEG_4)
            next.setAudioEncoder(MediaRecorder.AudioEncoder.AAC)
            next.setAudioSamplingRate(16_000)
            next.setAudioEncodingBitRate(32_000)
            next.setMaxDuration(MAX_VOICE_SECONDS * 1000)
            next.setOnInfoListener { _, what, _ ->
                if (what == MediaRecorder.MEDIA_RECORDER_INFO_MAX_DURATION_REACHED) onLimit()
            }
            next.setOutputFile(target.absolutePath)
            next.prepare()
            next.start()
        } catch (e: Exception) {
            next.release()
            target.delete()
            throw e
        }
        recorder = next
        file = target
    }

    /** The finished recording, or null if it was too short to keep. */
    fun stop(): File? {
        val active = recorder ?: return null
        recorder = null
        val ok = runCatching { active.stop() }.isSuccess
        active.release()
        if (!ok) discard()
        return file
    }

    /** Stops any recording and deletes the audio. */
    fun cancel() {
        stop()
        discard()
    }

    private fun discard() {
        file?.delete()
        file = null
    }
}
