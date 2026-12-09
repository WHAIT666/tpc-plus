package io.github.whait666.tpcplus.ui.pairing

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import io.github.whait666.tpcplus.data.ApiResult
import io.github.whait666.tpcplus.data.TokenStore
import io.github.whait666.tpcplus.data.api.DeviceApi
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class PairingUiState(
    val code: String = "",
    val busy: Boolean = false,
    val error: String? = null,
    val paired: Boolean = false,
) {
    val canSubmit: Boolean get() = code.length == CODE_LENGTH && !busy
}

/**
 * Pairs the tablet with the server: the child (or an adult) types the code
 * printed by `admin pair`, and the token it is exchanged for is stored.
 */
class PairingViewModel(
    private val api: DeviceApi,
    private val tokens: TokenStore,
) : ViewModel() {
    private val _state = MutableStateFlow(PairingUiState())
    val state: StateFlow<PairingUiState> = _state.asStateFlow()

    fun onCodeChange(raw: String) {
        _state.update { it.copy(code = normalize(raw), error = null) }
    }

    fun submit() {
        val code = _state.value.code
        if (!_state.value.canSubmit) return

        _state.update { it.copy(busy = true, error = null) }
        viewModelScope.launch {
            when (val result = api.pair(code)) {
                is ApiResult.Success -> {
                    tokens.write(result.value)
                    _state.update { it.copy(busy = false, paired = true) }
                }
                is ApiResult.Failure -> _state.update { it.copy(busy = false, error = result.message) }
            }
        }
    }

    companion object {
        /**
         * Keeps only what a code can contain, in capitals: the server's
         * alphabet has no I, O, 0 or 1, so those can never be part of it.
         */
        fun normalize(raw: String): String =
            raw.uppercase().filter { it in CODE_ALPHABET }.take(CODE_LENGTH)
    }
}

const val CODE_LENGTH = 6

/** Matches devices.CodeAlphabet on the server and the contract's pattern. */
const val CODE_ALPHABET = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
