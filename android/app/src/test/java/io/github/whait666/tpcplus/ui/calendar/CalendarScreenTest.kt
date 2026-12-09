package io.github.whait666.tpcplus.ui.calendar

import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performScrollToNode
import androidx.compose.ui.test.hasTestTag
import androidx.compose.ui.test.onNode
import androidx.compose.ui.test.hasScrollAction
import io.github.whait666.tpcplus.data.Friend
import io.github.whait666.tpcplus.data.api.UpcomingTest
import io.github.whait666.tpcplus.ui.friend.Species
import io.github.whait666.tpcplus.ui.theme.TpcPlusTheme
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

@RunWith(RobolectricTestRunner::class)
@Config(qualifiers = "w800dp-h1280dp-xhdpi")
class CalendarScreenTest {
    @get:Rule
    val compose = createComposeRule()

    private val tests = listOf(
        UpcomingTest("t_0000aaaa", "mat", "Matemática", "2026-12-11", 2, emptyList(), true),
        UpcomingTest("t_0000bbbb", "hgp", "História e Geografia de Portugal", "2026-12-15", 6, emptyList(), false),
        UpcomingTest("t_0000cccc", "mat", "Matemática", "2027-01-22", 44, emptyList(), false),
    )

    private fun show(state: CalendarUiState, onReview: (String) -> Unit = {}, onBack: () -> Unit = {}) {
        compose.setContent {
            TpcPlusTheme {
                CalendarScreen(state, Friend(Species.PANDA, "Bambu"), onBack = onBack, onReview = onReview, onRetry = {}, thisYear = 2026)
            }
        }
    }

    @Test
    fun everyTestByMonthWithItsCountdown() {
        show(CalendarUiState.Ready(CalendarViewModel.byMonth(tests)))
        compose.onNodeWithText("Tens 3 testes marcados.").assertIsDisplayed()
        compose.onNodeWithText("Dezembro").assertIsDisplayed()
        compose.onNodeWithText("Daqui a 6 dias").assertIsDisplayed()
        compose.onNode(hasScrollAction()).performScrollToNode(hasTestTag("month_2027-01"))
        compose.onNodeWithText("Janeiro 2027").assertIsDisplayed()
        compose.onNodeWithText("Daqui a 44 dias").assertIsDisplayed()
    }

    @Test
    fun onlyTheLastDaysOfferAReview() {
        val reviews = mutableListOf<String>()
        show(CalendarUiState.Ready(CalendarViewModel.byMonth(tests)), onReview = { reviews += it })
        compose.onNodeWithTag("calendar_review_t_0000bbbb").assertDoesNotExist()
        compose.onNodeWithTag("calendar_review_t_0000aaaa").performClick()
        assertEquals(listOf("t_0000aaaa"), reviews)
    }

    @Test
    fun anEmptyCalendarSaysSo() {
        var back = false
        show(CalendarUiState.Ready(emptyList()), onBack = { back = true })
        compose.onNodeWithText("Ainda não há testes marcados.").assertIsDisplayed()
        compose.onNodeWithTag("calendar_back").performClick()
        assertEquals(true, back)
    }
}
