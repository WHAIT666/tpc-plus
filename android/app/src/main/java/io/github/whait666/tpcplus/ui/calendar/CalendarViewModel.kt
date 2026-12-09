package io.github.whait666.tpcplus.ui.calendar

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import io.github.whait666.tpcplus.data.ApiResult
import io.github.whait666.tpcplus.data.api.DeviceApi
import io.github.whait666.tpcplus.data.api.UpcomingTest
import java.time.LocalDate
import java.time.YearMonth
import java.time.format.DateTimeParseException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

/** One month of the calendar, with its tests soonest first. */
data class CalendarMonth(val month: YearMonth, val tests: List<CalendarTest>)

data class CalendarTest(val test: UpcomingTest, val date: LocalDate)

sealed interface CalendarUiState {
    data object Loading : CalendarUiState

    /** [months] in order; empty when no test is planned. */
    data class Ready(val months: List<CalendarMonth>) : CalendarUiState

    data class Error(val message: String) : CalendarUiState

    data object Unpaired : CalendarUiState
}

/** The calendar screen: every school test from today on, grouped by month. */
class CalendarViewModel(private val api: DeviceApi) : ViewModel() {
    private val _state = MutableStateFlow<CalendarUiState>(CalendarUiState.Loading)
    val state: StateFlow<CalendarUiState> = _state.asStateFlow()

    init {
        load()
    }

    fun load() {
        _state.value = CalendarUiState.Loading
        viewModelScope.launch {
            _state.value = when (val result = api.allTests()) {
                is ApiResult.Success -> CalendarUiState.Ready(byMonth(result.value))
                is ApiResult.Failure ->
                    if (result.kind == ApiResult.Kind.Unauthorized) CalendarUiState.Unpaired else CalendarUiState.Error(result.message)
            }
        }
    }

    companion object {
        /** Groups tests by month, soonest first; a test with an unreadable date is left out. */
        fun byMonth(tests: List<UpcomingTest>): List<CalendarMonth> =
            tests
                .mapNotNull { t ->
                    try {
                        CalendarTest(t, LocalDate.parse(t.date))
                    } catch (_: DateTimeParseException) {
                        null
                    }
                }
                .sortedBy { it.date }
                .groupBy { YearMonth.from(it.date) }
                .map { (month, tests) -> CalendarMonth(month, tests) }
    }
}
