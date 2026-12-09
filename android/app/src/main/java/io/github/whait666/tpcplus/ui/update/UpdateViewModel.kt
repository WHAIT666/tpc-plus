package io.github.whait666.tpcplus.ui.update

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import io.github.whait666.tpcplus.data.ApiResult
import io.github.whait666.tpcplus.data.api.AppRelease
import io.github.whait666.tpcplus.data.api.DeviceApi
import io.github.whait666.tpcplus.data.update.ApkInstaller
import io.github.whait666.tpcplus.data.update.ApkSource
import java.io.File
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

sealed interface UpdateState {
    /** Up to date, not checked yet, or the check failed: nothing to show. */
    data object None : UpdateState

    data class Available(val release: AppRelease) : UpdateState

    /** [progress] is 0..1, or null while the size is unknown. */
    data class Downloading(val release: AppRelease, val progress: Float?) : UpdateState

    /** Verified and handed to Android; tapping again reopens Android's prompt. */
    data class Installing(val release: AppRelease, val apk: File) : UpdateState

    data class Failed(val release: AppRelease) : UpdateState
}

/**
 * The in-app update (ADR-023): asks the server for the newest release and,
 * when it is newer than [currentVersionCode], offers it on the home screen.
 * A failed check stays silent: the app works the same on the old version.
 */
class UpdateViewModel(
    private val api: DeviceApi,
    private val currentVersionCode: Int,
    private val source: ApkSource,
    private val installer: ApkInstaller,
) : ViewModel() {
    private val _state = MutableStateFlow<UpdateState>(UpdateState.None)
    val state: StateFlow<UpdateState> = _state.asStateFlow()

    fun check() {
        if (_state.value != UpdateState.None) return
        viewModelScope.launch {
            val release = (api.latestApp() as? ApiResult.Success)?.value
            if (release != null && release.versionCode > currentVersionCode && _state.value == UpdateState.None) {
                _state.value = UpdateState.Available(release)
            }
        }
    }

    fun update() {
        when (val state = _state.value) {
            is UpdateState.Available -> download(state.release)
            is UpdateState.Failed -> download(state.release)
            is UpdateState.Installing -> install(state.release, state.apk)
            UpdateState.None, is UpdateState.Downloading -> Unit
        }
    }

    private fun download(release: AppRelease) {
        _state.value = UpdateState.Downloading(release, null)
        viewModelScope.launch {
            val apk = try {
                source.download(release) { _state.value = UpdateState.Downloading(release, it) }
            } catch (e: CancellationException) {
                throw e
            } catch (_: Exception) { // IOException, or a malformed URL from the server
                _state.value = UpdateState.Failed(release)
                return@launch
            }
            install(release, apk)
        }
    }

    private fun install(release: AppRelease, apk: File) {
        _state.value = try {
            installer.install(apk)
            UpdateState.Installing(release, apk)
        } catch (_: Exception) {
            UpdateState.Failed(release)
        }
    }
}
