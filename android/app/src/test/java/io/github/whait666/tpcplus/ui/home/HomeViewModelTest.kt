package io.github.whait666.tpcplus.ui.home

import io.github.whait666.tpcplus.FakeApi
import io.github.whait666.tpcplus.data.ApiResult
import io.github.whait666.tpcplus.data.api.Skill
import io.github.whait666.tpcplus.data.api.UpcomingTest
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

    private fun skill(id: String) = Skill(id, id, emptyList())

    private fun test(id: String, days: Int, vararg topics: String) =
        UpcomingTest(id, "mat", "Matemática", "2026-12-17", days, topics.toList(), days in 1..3)

    @Test
    fun theNearestTestsTopicsComeFirst() {
        val skills = listOf(skill("a"), skill("b"), skill("c"))
        val ready = HomeViewModel.ready(skills, listOf(test("t_far", 6, "a"), test("t_near", 2, "c")))

        assertEquals(listOf("c", "a", "b"), ready.skills.map { it.id })
        assertEquals(setOf("c"), ready.forTest)
        assertEquals(listOf("t_near", "t_far"), ready.tests.map { it.id })
    }

    @Test
    fun withoutTestsTheOrderStays() {
        val skills = listOf(skill("a"), skill("b"))
        assertEquals(HomeUiState.Ready(skills), HomeViewModel.ready(skills, emptyList()))
    }

    @Test
    fun testsThatFailToLoadDoNotHideTheSkills() = runTest(dispatcher) {
        val skills = listOf(skill("a"))
        val api = FakeApi(skillsResult = ApiResult.Success(skills), testsResult = ApiResult.Failure("x", ApiResult.Kind.Server))
        val vm = HomeViewModel(api)
        advanceUntilIdle()
        assertEquals(HomeUiState.Ready(skills), vm.state.value)
    }

    @Test
    fun aRevokedDeviceMustPairAgain() = runTest(dispatcher) {
        val vm = HomeViewModel(FakeApi(skillsResult = ApiResult.Failure("x", ApiResult.Kind.Unauthorized)))
        advanceUntilIdle()
        assertEquals(HomeUiState.Unpaired, vm.state.value)
    }
}
