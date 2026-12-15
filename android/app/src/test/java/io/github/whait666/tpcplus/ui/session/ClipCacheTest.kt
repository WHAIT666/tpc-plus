package io.github.whait666.tpcplus.ui.session

import io.github.whait666.tpcplus.FakeApi
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder

class ClipCacheTest {
    @get:Rule
    val folder = TemporaryFolder()

    private val clip = "3f9a01bc5d2e7788"

    @Test
    fun aRecordingIsDownloadedOnce() = runTest {
        val api = FakeApi().apply { recordings[clip] = byteArrayOf(1, 2, 3) }
        val cache = ClipCache(folder.root, api)
        assertArrayEquals(byteArrayOf(1, 2, 3), cache.file(clip)?.readBytes())
        api.recordings.clear() // and then works offline
        assertArrayEquals(byteArrayOf(1, 2, 3), cache.file(clip)?.readBytes())
        assertEquals(listOf(clip), api.downloads)
    }

    @Test
    fun aFailedDownloadIsTriedAgain() = runTest {
        val api = FakeApi()
        val cache = ClipCache(folder.root, api)
        assertNull(cache.file(clip))
        api.recordings[clip] = byteArrayOf(1)
        assertArrayEquals(byteArrayOf(1), cache.file(clip)?.readBytes())
    }

    @Test
    fun onlyAClipIdBecomesAFile() = runTest {
        val api = FakeApi().apply { recordings["../tokens"] = byteArrayOf(1) }
        assertNull(ClipCache(folder.root, api).file("../tokens"))
        assertEquals(emptyList<String>(), api.downloads)
    }
}
