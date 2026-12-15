package io.github.whait666.tpcplus.ui.home

import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performScrollTo
import io.github.whait666.tpcplus.data.api.Skill
import io.github.whait666.tpcplus.data.api.SkillLevel
import io.github.whait666.tpcplus.data.api.UpcomingTest
import io.github.whait666.tpcplus.ui.theme.TpcPlusTheme
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

@RunWith(RobolectricTestRunner::class)
@Config(qualifiers = "w800dp-h1280dp-xhdpi")
class HomeScreenTest {
    @get:Rule
    val compose = createComposeRule()

    private val skills = listOf(
        Skill("mat.fracoes_equivalentes", "Frações equivalentes", listOf(SkillLevel(1, "Completar"), SkillLevel(2, "Simplificar"))),
        Skill("mat.fracao_de_quantidade", "Fração de uma quantidade", listOf(SkillLevel(1, "1/4 de 20"))),
    )

    private fun show(state: HomeUiState, onStart: (String, Int) -> Unit = { _, _ -> }, onReview: (String) -> Unit = {}) {
        compose.setContent { TpcPlusTheme { HomeScreen(state, onRetry = {}, onStart = onStart, onReview = onReview, hour = 17) } }
    }

    @Test
    fun aTestInTwoDaysOffersAReview() {
        val reviews = mutableListOf<String>()
        val test = UpcomingTest("t_0000abcd", "mat", "Matemática", "2026-12-17", 2, listOf("mat.fracoes_equivalentes"), true)
        show(HomeViewModel.ready(skills, listOf(test)), onReview = { reviews += it })

        compose.onNodeWithText("Teste de Matemática daqui a 2 dias").assertIsDisplayed()
        compose.onNodeWithTag("for_test_mat.fracoes_equivalentes").performScrollTo().assertIsDisplayed()
        compose.onNodeWithTag("for_test_mat.fracao_de_quantidade").assertDoesNotExist()
        compose.onNodeWithTag("review_t_0000abcd").performClick()
        assertEquals(listOf("t_0000abcd"), reviews)
    }

    @Test
    fun aTestWithoutPracticeIsOnlyAReminder() {
        val test = UpcomingTest("t_0000hgp1", "hgp", "História e Geografia de Portugal", "2026-12-15", 0, emptyList(), false)
        show(HomeViewModel.ready(skills, listOf(test)))

        compose.onNodeWithText("O teste de História e Geografia de Portugal é hoje. Boa sorte!").assertIsDisplayed()
        compose.onNodeWithTag("review_t_0000hgp1").assertDoesNotExist()
    }

    @Test
    fun aLockedLevelSaysWhatOpensItAndCannotStart() {
        val started = mutableListOf<Pair<String, Int>>()
        val locked = listOf(Skill("mat.fracoes_equivalentes", "Frações equivalentes", listOf(SkillLevel(1, "Completar"), SkillLevel(2, "Simplificar")), unlockedLevel = 1))
        show(HomeUiState.Ready(locked), onStart = { s, l -> started += s to l })

        compose.onNodeWithTag("locked_mat.fracoes_equivalentes_2", useUnmergedTree = true).performScrollTo().assertIsDisplayed()
        compose.onNodeWithText("Acerta 4 em 5 à primeira no nível 1 para abrir").assertIsDisplayed()
        compose.onNodeWithTag("start_mat.fracoes_equivalentes_2").performClick()
        compose.onNodeWithTag("locked_mat.fracoes_equivalentes_1", useUnmergedTree = true).assertDoesNotExist()
        compose.onNodeWithTag("start_mat.fracoes_equivalentes_1").performScrollTo().performClick()
        assertEquals(listOf("mat.fracoes_equivalentes" to 1), started)
    }

    @Test
    fun tappingALevelStartsIt() {
        val started = mutableListOf<Pair<String, Int>>()
        show(HomeUiState.Ready(skills), onStart = { s, l -> started += s to l })

        compose.onNodeWithTag("start_mat.fracoes_equivalentes_2").performScrollTo().performClick()
        assertEquals(listOf("mat.fracoes_equivalentes" to 2), started)
    }
}
