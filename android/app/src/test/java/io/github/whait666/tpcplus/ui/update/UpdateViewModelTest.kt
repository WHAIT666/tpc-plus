package io.github.whait666.tpcplus.ui.update

import io.github.whait666.tpcplus.FakeApi
import io.github.whait666.tpcplus.data.ApiResult
import io.github.whait666.tpcplus.data.api.AppRelease
import io.github.whait666.tpcplus.data.update.ApkInstaller
import io.github.whait666.tpcplus.data.update.ApkSource
import io.github.whait666.tpcplus.data.update.ChecksumMismatchException
import java.io.File
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.advanceUntilIdle
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.test.setMain
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Before
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class UpdateViewModelTest {
    private val dispatcher = StandardTestDispatcher()
    private val release = AppRelease(600, "0.6.0", "https://example.org/tpcplus-0.6.0.apk", "ab".repeat(32))
    private val apk = File("tpcplus-600.apk")

    private val api = FakeApi(latestResult = ApiResult.Success(release))
    private var downloadError: Exception? = null
    private var installError: Exception? = null
    private val downloads = mutableListOf<AppRelease>()
    private val installs = mutableListOf<File>()

    private val source = ApkSource { r, onProgress ->
        downloads += r
        downloadError?.let { throw it }
        onProgress(1f)
        apk
    }
    private val installer = ApkInstaller { file ->
        installError?.let { throw it }
        installs += file
    }

    @Before
    fun setUp() = Dispatchers.setMain(dispatcher)

    @After
    fun tearDown() = Dispatchers.resetMain()

    private fun checked(current: Int = 500) =
        UpdateViewModel(api, current, source, installer).also { it.check() }

    @Test
    fun aNewerReleaseIsOffered() = runTest(dispatcher) {
        val vm = checked()
        advanceUntilIdle()
        assertEquals(UpdateState.Available(release), vm.state.value)
    }

    @Test
    fun theSameOrAnOlderReleaseIsNot() = runTest(dispatcher) {
        for (current in listOf(600, 700)) {
            val vm = checked(current)
            advanceUntilIdle()
            assertEquals(UpdateState.None, vm.state.value)
        }
    }

    @Test
    fun noReleaseOrAFailedCheckStaysSilent() = runTest(dispatcher) {
        for (result in listOf(ApiResult.Success(null), ApiResult.Failure("Sem ligação.", ApiResult.Kind.Offline))) {
            api.latestResult = result
            val vm = checked()
            advanceUntilIdle()
            assertEquals(UpdateState.None, vm.state.value)
        }
    }

    @Test
    fun updatingDownloadsThenInstalls() = runTest(dispatcher) {
        val vm = checked()
        advanceUntilIdle()

        vm.update()
        assertEquals(UpdateState.Downloading(release, null), vm.state.value)
        advanceUntilIdle()

        assertEquals(listOf(release), downloads)
        assertEquals(listOf(apk), installs)
        assertEquals(UpdateState.Installing(release, apk), vm.state.value)
    }

    @Test
    fun tappingAgainReopensTheInstallWithoutDownloading() = runTest(dispatcher) {
        val vm = checked()
        advanceUntilIdle()
        vm.update()
        advanceUntilIdle()

        vm.update() // she closed Android's prompt
        advanceUntilIdle()

        assertEquals(1, downloads.size)
        assertEquals(listOf(apk, apk), installs)
    }

    @Test
    fun aBadDownloadFailsAndCanBeRetried() = runTest(dispatcher) {
        val vm = checked()
        advanceUntilIdle()
        downloadError = ChecksumMismatchException("tampered")
        vm.update()
        advanceUntilIdle()
        assertEquals(UpdateState.Failed(release), vm.state.value)
        assertEquals(emptyList<File>(), installs)

        downloadError = null
        vm.update()
        advanceUntilIdle()
        assertEquals(UpdateState.Installing(release, apk), vm.state.value)
    }

    @Test
    fun anInstallerErrorFails() = runTest(dispatcher) {
        val vm = checked()
        advanceUntilIdle()
        installError = SecurityException("not allowed")
        vm.update()
        advanceUntilIdle()
        assertEquals(UpdateState.Failed(release), vm.state.value)
    }

    @Test
    fun checkingTwiceAsksOnce() = runTest(dispatcher) {
        val vm = checked()
        advanceUntilIdle()
        vm.update()
        vm.check() // e.g. pairing again mid-download
        advanceUntilIdle()
        assertEquals(UpdateState.Installing(release, apk), vm.state.value)
    }
}
