package io.github.whait666.tpcplus.ui.calendar

import io.github.whait666.tpcplus.FakeApi
import io.github.whait666.tpcplus.data.ApiResult
import io.github.whait666.tpcplus.data.api.UpcomingTest
import java.time.YearMonth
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
class CalendarViewModelTest {
    private val dispatcher = StandardTestDispatcher()

    @Before
    fun setUp() = Dispatchers.setMain(dispatcher)

    @After
    fun tearDown() = Dispatchers.resetMain()

    private fun test(id: String, date: String, days: Int) = UpcomingTest(id, "mat", "Matemática", date, days, emptyList(), false)

    @Test
    fun testsAreGroupedByMonthSoonestFirst() {
        val months = CalendarViewModel.byMonth(
            listOf(
                test("t_c", "2027-01-22", 44),
                test("t_a", "2026-12-15", 6),
                test("t_x", "not a date", 1),
                test("t_b", "2026-12-17", 8),
            ),
        )
        assertEquals(listOf(YearMonth.of(2026, 12), YearMonth.of(2027, 1)), months.map { it.month })
        assertEquals(listOf("t_a", "t_b"), months[0].tests.map { it.test.id })
        assertEquals(listOf("t_c"), months[1].tests.map { it.test.id })
    }

    @Test
    fun loadsTheWholeCalendar() = runTest(dispatcher) {
        val api = FakeApi(allTestsResult = ApiResult.Success(listOf(test("t_a", "2026-12-15", 6))))
        val vm = CalendarViewModel(api)
        assertEquals(CalendarUiState.Loading, vm.state.value)
        advanceUntilIdle()
        val ready = vm.state.value as CalendarUiState.Ready
        assertEquals(listOf("t_a"), ready.months.single().tests.map { it.test.id })
    }

    @Test
    fun offlineCanRetry() = runTest(dispatcher) {
        val api = FakeApi(allTestsResult = ApiResult.Failure("Sem ligação.", ApiResult.Kind.Offline))
        val vm = CalendarViewModel(api)
        advanceUntilIdle()
        assertEquals(CalendarUiState.Error("Sem ligação."), vm.state.value)

        api.allTestsResult = ApiResult.Success(emptyList())
        vm.load()
        advanceUntilIdle()
        assertEquals(CalendarUiState.Ready(emptyList()), vm.state.value)
    }

    @Test
    fun aRevokedDeviceUnpairs() = runTest(dispatcher) {
        val vm = CalendarViewModel(FakeApi(allTestsResult = ApiResult.Failure("x", ApiResult.Kind.Unauthorized)))
        advanceUntilIdle()
        assertEquals(CalendarUiState.Unpaired, vm.state.value)
    }
}
