package io.github.whait666.tpcplus.data.update

import io.github.whait666.tpcplus.data.api.AppRelease
import java.io.File
import java.io.IOException
import java.nio.file.Files
import java.security.MessageDigest
import kotlinx.coroutines.test.runTest
import mockwebserver3.MockResponse
import mockwebserver3.MockWebServer
import okhttp3.OkHttpClient
import okio.Buffer
import org.junit.After
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Before
import org.junit.Test

/** The downloader hands over an APK only when its bytes match the published SHA-256. */
class ApkDownloaderTest {
    private val server = MockWebServer()
    private lateinit var dir: File
    private val apk = ByteArray(200_000) { (it * 31).toByte() }

    @Before
    fun setUp() {
        server.start()
        dir = Files.createTempDirectory("updates").toFile()
    }

    @After
    fun tearDown() {
        server.close()
        dir.deleteRecursively()
    }

    private fun downloader(requireHttps: Boolean = false) = ApkDownloader(OkHttpClient(), dir, requireHttps)

    private fun release(sha256: String = sha256(apk)) =
        AppRelease(600, "0.6.0", server.url("/tpcplus-0.6.0.apk").toString(), sha256)

    private fun serveApk() {
        server.enqueue(MockResponse.Builder().code(200).body(Buffer().write(apk)).build())
    }

    private fun sha256(bytes: ByteArray) =
        MessageDigest.getInstance("SHA-256").digest(bytes).joinToString("") { "%02x".format(it) }

    @Test
    fun aMatchingDownloadIsReturned() = runTest {
        serveApk()
        val progress = mutableListOf<Float>()

        val file = downloader().download(release()) { progress += it }

        assertArrayEquals(apk, file.readBytes())
        assertEquals(1f, progress.last())
        assertEquals(listOf(file), dir.listFiles()!!.toList())
    }

    @Test
    fun theHashIsCaseInsensitive() = runTest {
        serveApk()
        val file = downloader().download(release(sha256(apk).uppercase())) {}
        assertArrayEquals(apk, file.readBytes())
    }

    @Test
    fun aMismatchIsDeletedAndRefused() = runTest {
        serveApk()
        try {
            downloader().download(release("0".repeat(64))) {}
            fail("expected a checksum mismatch")
        } catch (_: ChecksumMismatchException) {
        }
        assertTrue(dir.listFiles()!!.isEmpty())
    }

    @Test
    fun anHttpErrorFails() = runTest {
        server.enqueue(MockResponse.Builder().code(404).build())
        try {
            downloader().download(release()) {}
            fail("expected an IOException")
        } catch (_: IOException) {
        }
    }

    @Test
    fun plainHttpIsRefusedInTheApp() = runTest {
        try {
            downloader(requireHttps = true).download(release()) {}
            fail("expected an IOException")
        } catch (_: IOException) {
        }
        assertEquals(0, server.requestCount)
    }

    @Test
    fun olderDownloadsAreRemoved() = runTest {
        val old = File(dir, "tpcplus-500.apk").apply { writeText("old") }
        serveApk()
        downloader().download(release()) {}
        assertFalse(old.exists())
    }
}
