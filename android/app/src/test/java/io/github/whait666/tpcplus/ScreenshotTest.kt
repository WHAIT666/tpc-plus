package io.github.whait666.tpcplus

import android.graphics.Bitmap
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.asAndroidBitmap
import androidx.compose.ui.test.captureToImage
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.test.onRoot
import io.github.whait666.tpcplus.data.api.AnswerKind
import io.github.whait666.tpcplus.data.api.AnswerResult
import io.github.whait666.tpcplus.data.api.AppRelease
import io.github.whait666.tpcplus.data.api.Exercise
import io.github.whait666.tpcplus.data.api.FractionBar
import io.github.whait666.tpcplus.data.api.Outcome
import io.github.whait666.tpcplus.data.api.Skill
import io.github.whait666.tpcplus.data.api.SkillLevel
import io.github.whait666.tpcplus.data.api.UpcomingTest
import io.github.whait666.tpcplus.data.Friend
import io.github.whait666.tpcplus.ui.friend.ChooseFriendScreen
import io.github.whait666.tpcplus.ui.friend.Species
import io.github.whait666.tpcplus.ui.home.HomeScreen
import io.github.whait666.tpcplus.ui.home.HomeViewModel
import io.github.whait666.tpcplus.ui.pairing.PairingScreen
import io.github.whait666.tpcplus.ui.pairing.PairingUiState
import io.github.whait666.tpcplus.ui.session.Key
import io.github.whait666.tpcplus.ui.session.Phase
import io.github.whait666.tpcplus.ui.session.SessionActions
import io.github.whait666.tpcplus.ui.session.SessionScreen
import io.github.whait666.tpcplus.ui.session.SessionUiState
import io.github.whait666.tpcplus.ui.theme.TpcPlusTheme
import io.github.whait666.tpcplus.ui.update.UpdateState
import java.io.File
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode

/**
 * Renders every screen with demo data (never hers) into
 * app/build/screenshots, which CI uploads. The author has no Android SDK on
 * his PC, so this is how a design change is seen before it reaches a phone;
 * the images also feed docs/media.
 */
@RunWith(RobolectricTestRunner::class)
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@Config(qualifiers = "w411dp-h891dp-xxhdpi")
class ScreenshotTest {
    @get:Rule
    val compose = createComposeRule()

    /** [atMillis] freezes the animations there, e.g. mid-confetti; [act] taps through to a state first. */
    private fun shoot(name: String, atMillis: Long = 4_000, act: () -> Unit = {}, content: @Composable () -> Unit) {
        compose.mainClock.autoAdvance = false
        compose.setContent { TpcPlusTheme { content() } }
        compose.mainClock.advanceTimeBy(500)
        act()
        compose.mainClock.advanceTimeBy(atMillis)
        val bitmap = compose.onRoot().captureToImage().asAndroidBitmap()
        val dir = File("build/screenshots").apply { mkdirs() }
        File(dir, "$name.png").outputStream().use { bitmap.compress(Bitmap.CompressFormat.PNG, 100, it) }
    }

    @Test
    @Config(qualifiers = "w411dp-h1500dp-xxhdpi")
    fun home() = shoot("home") {
        HomeScreen(
            state = HomeViewModel.ready(DemoSkills, listOf(DemoTest)),
            onRetry = {},
            onStart = { _, _ -> },
            update = UpdateState.Available(AppRelease(700, "0.7.0", "https://example.org/a.apk", "0".repeat(64))),
            onCalendar = {},
            hour = 17,
        )
    }

    @Test
    @Config(qualifiers = "w411dp-h891dp-night-xxhdpi")
    fun homeWithTheSystemInDarkMode() = shoot("home-night") {
        HomeScreen(state = HomeViewModel.ready(DemoSkills, listOf(DemoTest)), onRetry = {}, onStart = { _, _ -> }, hour = 9)
    }

    @Test
    fun exercise() = shoot("exercise") {
        SessionScreen(
            state = SessionUiState(
                phase = Phase.EXERCISE,
                exercises = List(5) { Exercise("r$it", "Calcula: 5/8 − 1/4", AnswerKind.FRACTION) },
                index = 1,
                input = "3/8",
                outcomes = listOf(Outcome.CORRECT, null, null, null, null),
            ),
            actions = NoActions,
        )
    }

    @Test
    fun choice() = shoot("choice") {
        SessionScreen(
            state = SessionUiState(
                phase = Phase.EXERCISE,
                exercises = List(5) {
                    Exercise("r$it", "Qual destas frações é equivalente a 3/5?", AnswerKind.CHOICE, listOf("6/10", "5/7", "6/5", "5/3"))
                },
                index = 2,
                outcomes = listOf(Outcome.CORRECT, Outcome.WRONG, null, null, null),
            ),
            actions = NoActions,
        )
    }

    @Test
    fun correct() = shoot("feedback-correct", atMillis = 700) {
        SessionScreen(
            state = SessionUiState(
                phase = Phase.EXERCISE,
                exercises = List(5) { Exercise("r$it", "Calcula: 5/8 − 1/4", AnswerKind.FRACTION) },
                index = 1,
                input = "3/8",
                outcomes = listOf(Outcome.CORRECT, Outcome.CORRECT, null, null, null),
                feedback = AnswerResult(Outcome.CORRECT, "3/8", "Certo! 5/8 − 1/4 = 3/8."),
            ),
            actions = NoActions,
        )
    }

    @Test
    fun clue() = shoot("clue-subtraction") {
        SessionScreen(
            state = SessionUiState(
                phase = Phase.EXERCISE,
                exercises = List(5) { Exercise("r$it", "Calcula: 5/8 − 1/4", AnswerKind.FRACTION) },
                index = 1,
                outcomes = listOf(Outcome.CORRECT, null, null, null, null),
                clue = AnswerResult(
                    Outcome.WRONG,
                    message = "Ainda não. Lê a pista e tenta outra vez!",
                    hint = "Subtraíste também os denominadores. O denominador só diz o tamanho dos pedaços: esse não se subtrai. " +
                        "O 5/8 fica como está. Muda só o 1/4 para ter 8 em baixo, e depois subtrai só os numeradores.",
                    tryAgain = true,
                    bars = listOf(FractionBar("5/8", 8, 5, 0), FractionBar("1/4", 4, 1, 0)),
                ),
            ),
            actions = NoActions,
        )
    }

    @Test
    fun clueChoice() = shoot("clue-choice") {
        SessionScreen(
            state = SessionUiState(
                phase = Phase.EXERCISE,
                exercises = List(5) {
                    Exercise("r$it", "Qual destas frações é equivalente a 3/5?", AnswerKind.CHOICE, listOf("6/10", "5/7", "6/5", "5/3"))
                },
                outcomes = List(5) { null },
                clue = AnswerResult(
                    Outcome.WRONG,
                    message = "Ainda não. Lê a pista e tenta outra vez!",
                    hint = "Trocaste o numerador com o denominador.",
                    tryAgain = true,
                ),
                tried = 3,
            ),
            actions = NoActions,
        )
    }

    @Test
    fun wrong() = shoot("feedback-wrong") {
        SessionScreen(
            state = SessionUiState(
                phase = Phase.EXERCISE,
                exercises = List(5) { Exercise("r$it", "Calcula: 5/8 − 1/4", AnswerKind.FRACTION) },
                index = 1,
                outcomes = listOf(Outcome.CORRECT, Outcome.WRONG, null, null, null),
                feedback = AnswerResult(
                    Outcome.WRONG,
                    "3/8",
                    "Ainda não. A resposta certa é 3/8.",
                    steps = listOf(
                        "Os denominadores são diferentes. Um denominador comum é 8.",
                        "1/4 = 2/8 (multiplica os dois termos por 2).",
                        "Subtrai os numeradores: 5 − 2 = 3. Fica 3/8.",
                    ),
                    bars = listOf(FractionBar("1/4 = 2/8", 8, 2, 0), FractionBar("5/8 − 2/8 = 3/8", 8, 5, 2)),
                ),
            ),
            actions = NoActions,
        )
    }

    @Test
    fun summaryRecovered() = shoot("summary-recovered", atMillis = 1_200) {
        SessionScreen(
            state = SessionUiState(
                phase = Phase.SUMMARY,
                exercises = List(5) { Exercise("r$it", "x", AnswerKind.FRACTION) },
                outcomes = listOf(Outcome.CORRECT, Outcome.CORRECT, Outcome.WRONG, Outcome.CORRECT, Outcome.CORRECT),
                recoveredAt = setOf(1, 3),
            ),
            actions = NoActions,
        )
    }

    @Test
    fun summary() = shoot("summary", atMillis = 1_200) {
        SessionScreen(
            unlocks = 2,
            state = SessionUiState(
                phase = Phase.SUMMARY,
                exercises = List(5) { Exercise("r$it", "x", AnswerKind.FRACTION) },
                outcomes = listOf(Outcome.CORRECT, Outcome.CORRECT, Outcome.WRONG, Outcome.CORRECT, Outcome.CORRECT),
            ),
            actions = NoActions,
        )
    }

    @Test
    @Config(qualifiers = "w411dp-h1200dp-xxhdpi")
    fun calendar() = shoot("calendar") {
        io.github.whait666.tpcplus.ui.calendar.CalendarScreen(
            state = io.github.whait666.tpcplus.ui.calendar.CalendarUiState.Ready(
                io.github.whait666.tpcplus.ui.calendar.CalendarViewModel.byMonth(
                    listOf(
                        UpcomingTest("t_demo0001", "mat", "Matemática", "2030-01-03", 2, emptyList(), true),
                        UpcomingTest("t_demo0002", "hgp", "História e Geografia de Portugal", "2030-01-08", 7, emptyList(), false),
                        UpcomingTest("t_demo0003", "mat", "Matemática", "2030-02-14", 44, emptyList(), false),
                        UpcomingTest("t_demo0004", "hgp", "História e Geografia de Portugal", "2030-03-20", 78, emptyList(), false),
                    ),
                ),
            ),
            friend = Friend(Species.PANDA, "Bambu"),
            onBack = {},
            onReview = {},
            onRetry = {},
            thisYear = 2030,
        )
    }

    @Test
    fun chooseFriend() = shoot("choose-friend") {
        ChooseFriendScreen(onDone = {}, current = Friend(Species.AXOLOTL, ""))
    }

    @Test
    fun nameFriend() = shoot("name-friend") {
        ChooseFriendScreen(onDone = {}, current = Friend(Species.PENGUIN, "Pingo"), startNaming = true)
    }

    @Test
    fun pairing() = shoot("pairing") {
        PairingScreen(state = PairingUiState(code = "K7MX"), onCodeChange = {}, onSubmit = {})
    }

    private object NoActions : SessionActions {
        override fun onKey(key: Key) = Unit
        override fun onSubmit() = Unit
        override fun onChoose(option: Int) = Unit
        override fun onRetry() = Unit
        override fun onNext() = Unit
        override fun onExit() = Unit
        override fun onAgain() = Unit
    }

    private companion object {
        val DemoSkills = listOf(
            Skill(
                "mat.fracoes_equivalentes",
                "Frações equivalentes",
                listOf(SkillLevel(1, "Completar: 2/3 = ?/12"), SkillLevel(2, "Simplificar o mais possível"), SkillLevel(3, "Escolher a fração equivalente")),
                unlockedLevel = 2,
            ),
            Skill(
                "mat.fracoes_somar_subtrair",
                "Somar e subtrair frações",
                listOf(SkillLevel(1, "Com o mesmo denominador"), SkillLevel(2, "Um denominador é múltiplo do outro"), SkillLevel(3, "Três parcelas: 1 + 1/5 + 1/10")),
                unlockedLevel = 1,
            ),
            Skill(
                "mat.fracao_de_quantidade",
                "Fração de uma quantidade",
                listOf(SkillLevel(1, "Frações unitárias: 1/4 de 20"), SkillLevel(2, "Qualquer fração: 3/5 de 40"), SkillLevel(3, "Problemas")),
            ),
        )
        val DemoTest = UpcomingTest("t_demo0001", "mat", "Matemática", "2030-01-02", 2, listOf("mat.fracoes_somar_subtrair"), true)
    }
}
