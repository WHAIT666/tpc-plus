package io.github.whait666.tpcplus.ui.session

import android.content.Context
import android.media.MediaPlayer
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import io.github.whait666.tpcplus.data.ApiResult
import io.github.whait666.tpcplus.data.api.DeviceApi
import java.io.File
import java.io.IOException
import kotlin.coroutines.resume
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.launch
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlinx.coroutines.withContext

/**
 * Keeps recordings on the tablet (ADR-028). A recording never changes, so
 * each one is downloaded once, and the next time it plays without waiting.
 */
class ClipCache(private val dir: File, private val api: DeviceApi) {
    /** The file with [clip], or null when it cannot be had now. */
    suspend fun file(clip: String): File? = withContext(Dispatchers.IO) {
        // The name comes from the server: nothing but a clip ID becomes a path.
        if (!ClipId.matches(clip)) return@withContext null
        val file = File(dir, "$clip.mp3")
        if (file.length() > 0) return@withContext file
        val audio = (api.voice(clip) as? ApiResult.Success)?.value ?: return@withContext null
        try {
            dir.mkdirs()
            // Written aside and renamed, so a cut download never looks complete.
            val part = File.createTempFile(clip, ".part", dir)
            part.writeBytes(audio)
            file.takeIf { part.renameTo(it) }
        } catch (_: IOException) {
            null // no room: she can still read it
        }
    }

    private companion object {
        val ClipId = Regex("[0-9a-f]{16}")
    }
}

/** Recordings on their way, or that could not be had. */
data class Reading(val clips: List<String>, val failed: Boolean = false)

/** Plays recordings one after another. A new text cuts off the one before. */
class Voice(context: Context, api: DeviceApi, private val scope: CoroutineScope) {
    private val cache = ClipCache(File(context.applicationContext.cacheDir, "voice"), api)
    private var playing: Job? = null

    /** What is being fetched, or failed; null while playing and when silent. */
    var reading: Reading? by mutableStateOf(null)
        private set

    fun play(clips: List<String>) {
        stop()
        reading = Reading(clips)
        playing = scope.launch {
            // All of them first: no gaps, and never half an explanation.
            val files = clips.map { clip ->
                cache.file(clip) ?: run {
                    reading = Reading(clips, failed = true)
                    return@launch
                }
            }
            reading = null
            files.forEach { playToEnd(it) }
        }
    }

    fun stop() {
        playing?.cancel()
        playing = null
        reading = null
    }

    private suspend fun playToEnd(file: File) {
        val player = MediaPlayer()
        try {
            suspendCancellableCoroutine<Unit> { done ->
                player.setOnCompletionListener { if (done.isActive) done.resume(Unit) }
                player.setOnErrorListener { _, _, _ ->
                    if (done.isActive) done.resume(Unit)
                    true
                }
                player.setDataSource(file.path)
                player.prepare() // a short local file
                player.start()
            }
        } catch (_: IOException) {
            file.delete() // unreadable: fetched again next time
        } finally {
            player.release()
        }
    }
}
