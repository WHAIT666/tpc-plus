package io.github.whait666.tpcplus.data.update

import io.github.whait666.tpcplus.data.api.AppRelease
import java.io.File
import java.io.IOException
import java.security.MessageDigest
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.withContext
import okhttp3.OkHttpClient
import okhttp3.Request

/** Fetches a release's APK; the update screen and test fakes both implement it. */
fun interface ApkSource {
    /** Downloads [release]'s APK and returns it only if its SHA-256 matches the server's. */
    suspend fun download(release: AppRelease, onProgress: (Float) -> Unit): File
}

/** The download did not match the SHA-256 the server published: it is deleted, never installed. */
class ChecksumMismatchException(message: String) : IOException(message)

/**
 * Downloads APKs into [dir], hashing while it writes (ADR-023). Android also
 * refuses an update signed by another key; the hash stops a truncated or
 * swapped file before it even reaches the installer.
 */
class ApkDownloader(
    private val http: OkHttpClient,
    private val dir: File,
    private val requireHttps: Boolean = true, // tests use a plain-HTTP fake server
) : ApkSource {
    override suspend fun download(release: AppRelease, onProgress: (Float) -> Unit): File =
        withContext(Dispatchers.IO) {
            if (requireHttps && !release.apkUrl.startsWith("https://")) throw IOException("not an https URL: ${release.apkUrl}")
            dir.mkdirs()
            dir.listFiles()?.forEach { it.delete() } // older downloads are useless now
            val file = File(dir, "tpcplus-${release.versionCode}.apk")
            val digest = MessageDigest.getInstance("SHA-256")

            http.newCall(Request.Builder().url(release.apkUrl).build()).execute().use { response ->
                if (!response.isSuccessful) throw IOException("download failed: HTTP ${response.code}")
                val total = response.body.contentLength()
                var done = 0L
                response.body.byteStream().use { input ->
                    file.outputStream().use { output ->
                        val buffer = ByteArray(64 * 1024)
                        while (true) {
                            ensureActive()
                            val read = input.read(buffer)
                            if (read < 0) break
                            digest.update(buffer, 0, read)
                            output.write(buffer, 0, read)
                            done += read
                            if (total > 0) onProgress(done.toFloat() / total)
                        }
                    }
                }
            }

            val actual = digest.digest().joinToString("") { "%02x".format(it) }
            if (actual != release.sha256.lowercase()) {
                file.delete()
                throw ChecksumMismatchException("SHA-256 $actual, expected ${release.sha256}")
            }
            file
        }
}
