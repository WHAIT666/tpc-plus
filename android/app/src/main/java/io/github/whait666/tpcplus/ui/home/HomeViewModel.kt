package io.github.whait666.tpcplus.ui.home

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import io.github.whait666.tpcplus.data.ApiResult
import io.github.whait666.tpcplus.data.api.DeviceApi
import io.github.whait666.tpcplus.data.api.Skill
import io.github.whait666.tpcplus.data.api.UpcomingTest
import kotlinx.coroutines.async
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

sealed interface HomeUiState {
    data object Loading : HomeUiState

    /**
     * [skills] are already in display order: the topics of the nearest test
     * first, marked by [forTest] (ADR-024).
     */
    data class Ready(
        val skills: List<Skill>,
        val tests: List<UpcomingTest> = emptyList(),
        val forTest: Set<String> = emptySet(),
    ) : HomeUiState

    data class Error(val message: String) : HomeUiState

    /** The server no longer knows this device: it must pair again. */
    data object Unpaired : HomeUiState
}

/** Loads the skills and the upcoming tests. The tests are a bonus: if they fail, the skills still show. */
class HomeViewModel(private val api: DeviceApi) : ViewModel() {
    private val _state = MutableStateFlow<HomeUiState>(HomeUiState.Loading)
    val state: StateFlow<HomeUiState> = _state.asStateFlow()

    init {
        load()
    }

    /**
     * Reloads quietly when she comes back from a session, so a level she
     * just unlocked opens; the list stays on screen meanwhile.
     */
    fun refresh() {
        if (_state.value is HomeUiState.Ready) load(quietly = true)
    }

    fun load() = load(quietly = false)

    private fun load(quietly: Boolean) {
        if (!quietly) _state.value = HomeUiState.Loading
        viewModelScope.launch {
            val testsCall = async { api.upcomingTests() }
            val skills = api.skills()
            val tests = testsCall.await()

            _state.value = when {
                skills is ApiResult.Failure && skills.kind == ApiResult.Kind.Unauthorized -> HomeUiState.Unpaired
                tests is ApiResult.Failure && tests.kind == ApiResult.Kind.Unauthorized -> HomeUiState.Unpaired
                skills is ApiResult.Failure -> HomeUiState.Error(skills.message)
                else -> ready(
                    (skills as ApiResult.Success).value,
                    (tests as? ApiResult.Success)?.value.orEmpty(),
                )
            }
        }
    }

    companion object {
        /** Puts the nearest test's topics first, keeping the teaching order otherwise. */
        fun ready(skills: List<Skill>, tests: List<UpcomingTest>): HomeUiState.Ready {
            val nearest = tests.minByOrNull { it.daysLeft }
            val forTest = nearest?.topics.orEmpty().toSet()
            val (first, rest) = skills.partition { it.id in forTest }
            return HomeUiState.Ready(first + rest, tests.sortedBy { it.daysLeft }, forTest)
        }
    }
}
