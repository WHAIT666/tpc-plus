package io.github.whait666.tpcplus.ui.home

import io.github.whait666.tpcplus.FakeApi
import io.github.whait666.tpcplus.data.ApiResult
import io.github.whait666.tpcplus.data.api.Skill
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
class HomeViewModelTest {
    private val dispatcher = StandardTestDispatcher()

    @Before
    fun setUp() = Dispatchers.setMain(dispatcher)

    @After
    fun tearDown() = Dispatchers.resetMain()

    @Test
    fun loadsTheSkills() = runTest(dispatcher) {
        val skills = listOf(Skill("mat.fracoes_equivalentes", "Frações equivalentes", emptyList()))
        val vm = HomeViewModel(FakeApi(skillsResult = ApiResult.Success(skills)))
        assertEquals(HomeUiState.Loading, vm.state.value)
        advanceUntilIdle()
        assertEquals(HomeUiState.Ready(skills), vm.state.value)
    }

    @Test
    fun offlineShowsAMessageAndCanRetry() = runTest(dispatcher) {
        val api = FakeApi(skillsResult = ApiResult.Failure("Sem ligação.", ApiResult.Kind.Offline))
        val vm = HomeViewModel(api)
        advanceUntilIdle()
        assertEquals(HomeUiState.Error("Sem ligação."), vm.state.value)

        api.skillsResult = ApiResult.Success(emptyList())
        vm.load()
        advanceUntilIdle()
        assertEquals(HomeUiState.Ready(emptyList()), vm.state.value)
    }

    @Test
    fun aRevokedDeviceMustPairAgain() = runTest(dispatcher) {
        val vm = HomeViewModel(FakeApi(skillsResult = ApiResult.Failure("x", ApiResult.Kind.Unauthorized)))
        advanceUntilIdle()
        assertEquals(HomeUiState.Unpaired, vm.state.value)
    }
}
