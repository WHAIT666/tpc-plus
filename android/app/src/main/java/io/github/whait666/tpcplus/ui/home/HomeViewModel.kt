package io.github.whait666.tpcplus.ui.home

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import io.github.whait666.tpcplus.data.ApiResult
import io.github.whait666.tpcplus.data.api.DeviceApi
import io.github.whait666.tpcplus.data.api.Skill
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

sealed interface HomeUiState {
    data object Loading : HomeUiState

    data class Ready(val skills: List<Skill>) : HomeUiState

    data class Error(val message: String) : HomeUiState

    /** The server no longer knows this device: it must pair again. */
    data object Unpaired : HomeUiState
}

/** Loads the skills she can practise. Step 7 adds sessions on top. */
class HomeViewModel(private val api: DeviceApi) : ViewModel() {
    private val _state = MutableStateFlow<HomeUiState>(HomeUiState.Loading)
    val state: StateFlow<HomeUiState> = _state.asStateFlow()

    init {
        load()
    }

    fun load() {
        _state.value = HomeUiState.Loading
        viewModelScope.launch {
            _state.value = when (val result = api.skills()) {
                is ApiResult.Success -> HomeUiState.Ready(result.value)
                is ApiResult.Failure ->
                    if (result.kind == ApiResult.Kind.Unauthorized) HomeUiState.Unpaired else HomeUiState.Error(result.message)
            }
        }
    }
}
