package io.github.whait666.tpcplus

import android.graphics.Bitmap
import androidx.compose.runtime.Composable
import androidx.compose.runtime.snapshots.Snapshot
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.asAndroidBitmap
import androidx.compose.ui.test.captureToImage
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onRoot
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.test.swipe
import io.github.whait666.tpcplus.data.api.AnswerKind
import io.github.whait666.tpcplus.data.api.AnswerResult
import io.github.whait666.tpcplus.data.api.AppRelease
import io.github.whait666.tpcplus.data.api.Exercise
import io.github.whait666.tpcplus.data.api.FractionBar
import io.github.whait666.tpcplus.data.api.Outcome
import io.github.whait666.tpcplus.data.api.Skill
import io.github.whait666.tpcplus.data.api.SkillLevel
import io.github.whait666.tpcplus.data.api.TalkStep
import io.github.whait666.tpcplus.data.api.UpcomingTest
import io.github.whait666.tpcplus.data.Friend
import io.github.whait666.tpcplus.ui.friend.ChooseFriendScreen
import io.github.whait666.tpcplus.ui.friend.Species
import io.github.whait666.tpcplus.ui.home.HomeScreen
import io.github.whait666.tpcplus.ui.home.HomeViewModel
import io.github.whait666.tpcplus.ui.pairing.PairingScreen
import io.github.whait666.tpcplus.ui.pairing.PairingUiState
import io.github.whait666.tpcplus.ui.session.Ask
import io.github.whait666.tpcplus.ui.session.AskTurn
import io.github.whait666.tpcplus.ui.session.Key
import io.github.whait666.tpcplus.ui.session.Phase
import io.github.whait666.tpcplus.ui.session.SessionActions
import io.github.whait666.tpcplus.ui.session.SessionScreen
import io.github.whait666.tpcplus.ui.session.SessionUiState
import io.github.whait666.tpcplus.ui.session.Talk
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

    /** The mini-test before a test: eight exercises, here one that compares. */
    @Test
    @Config(qualifiers = "w800dp-h1280dp-xhdpi")
    fun miniTest() = shoot("mini-test-tablet") {
        SessionScreen(
            state = SessionUiState(
                phase = Phase.EXERCISE,
                exercises = List(8) { Exercise("r$it", "Completa com <, > ou =: 1/2 ? 2/5", AnswerKind.CHOICE, listOf("<", ">", "=")) },
                index = 2,
                outcomes = listOf(Outcome.CORRECT, Outcome.CORRECT, null, null, null, null, null, null),
            ),
            actions = NoActions,
        )
    }

    @Test
    fun newTopics() = shoot("home-topics") {
        HomeScreen(
            state = HomeViewModel.ready(
                listOf(
                    Skill(
                        "mat.comparar_fracoes",
                        "Comparar frações",
                        listOf(SkillLevel(1, "Maior ou menor do que 1?"), SkillLevel(2, "Um denominador é múltiplo do outro"), SkillLevel(3, "Denominadores diferentes")),
                        unlockedLevel = 1,
                    ),
                    Skill("mat.arredondar", "Arredondar", listOf(SkillLevel(1, "Às unidades"), SkillLevel(2, "Às décimas"), SkillLevel(3, "Às centésimas")), unlockedLevel = 1),
                ),
                emptyList(),
            ),
            onRetry = {},
            onStart = { _, _ -> },
            hour = 9,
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
                    voice = listOf("3f9a01bc5d2e7788"),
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
                    voice = listOf("3f9a01bc5d2e7788"),
                ),
                tried = setOf(3),
            ),
            actions = NoActions,
        )
    }

    private fun subtraction(clue: AnswerResult?, misses: Int) = SessionUiState(
        phase = Phase.EXERCISE,
        exercises = List(5) { Exercise("r$it", "Calcula: 5/8 − 1/4", AnswerKind.FRACTION) },
        index = 1,
        outcomes = listOf(Outcome.CORRECT, null, null, null, null),
        clue = clue,
        misses = misses,
    )

    @Test
    @Config(qualifiers = "w411dp-h1400dp-xxhdpi")
    fun guide() = shoot("clue-guide") {
        SessionScreen(
            state = subtraction(
                AnswerResult(
                    Outcome.WRONG,
                    message = "Estás quase! Vamos juntos, passo a passo.",
                    tryAgain = true,
                    voice = listOf("3f9a01bc5d2e7788"),
                    steps = listOf(
                        "No 1/4 multiplica por 2 em baixo e em cima: fica 2/8.",
                        "Agora os pedaços são todos do mesmo tamanho. Tens 5 pedaços. Tiras 2. Quantos ficam?",
                        "Esse número vai para cima. Em baixo fica o 8, porque o tamanho dos pedaços não muda.",
                    ),
                    bars = listOf(FractionBar("5/8", 8, 5, 0), FractionBar("1/4 = 2/8", 8, 2, 0)),
                ),
                misses = 2,
            ),
            actions = NoActions,
        )
    }

    @Test
    @Config(qualifiers = "w411dp-h1400dp-xxhdpi")
    fun example() = shoot("clue-example") {
        SessionScreen(
            state = subtraction(
                AnswerResult(
                    Outcome.WRONG,
                    message = "Não desistas! Vê este exemplo e depois faz igual no teu.",
                    hint = "Calcula: 5/6 − 1/3",
                    tryAgain = true,
                    voice = listOf("3f9a01bc5d2e7788"),
                    steps = listOf(
                        "Os denominadores são diferentes. Um denominador comum é 6.",
                        "1/3 = 2/6 (multiplica os dois termos por 2).",
                        "Subtrai os numeradores: 5 − 2 = 3. Fica 3/6.",
                        "Simplifica, dividindo os dois termos por 3: 3/6 = 1/2.",
                    ),
                    bars = listOf(
                        FractionBar("5/6", 6, 5, 0),
                        FractionBar("1/3 = 2/6", 6, 2, 0),
                        FractionBar("5/6 − 2/6 = 3/6", 6, 5, 2),
                    ),
                ),
                misses = 3,
            ),
            actions = NoActions,
        )
    }

    private val talkClue = AnswerResult(
        Outcome.WRONG,
        message = "Estás quase! Vamos juntos, passo a passo.",
        tryAgain = true,
        voice = listOf("3f9a01bc5d2e7788"),
        bars = listOf(FractionBar("5/8", 8, 5, 0), FractionBar("1/4 = 2/8", 8, 2, 0)),
        talk = TalkStep(1, 4, listOf("Vamos mudar só o 1/4, para ter 8 em baixo.", "Por que número multiplicas o 4 para dar 8?")),
    )

    @Test
    @Config(qualifiers = "w411dp-h1200dp-xxhdpi")
    fun talk() = shoot("talk") {
        SessionScreen(
            state = subtraction(talkClue, misses = 2).copy(
                drawing = listOf(FractionBar("5/8", 8, 5, 0), FractionBar("1/4", 4, 1, 0)),
                input = "2",
                talk = Talk(
                    TalkStep(3, 4, listOf("Agora os pedaços são todos do mesmo tamanho.", "Tens 5 pedaços e tiras 2. Com quantos ficas?"), listOf("3f9a01bc5d2e7788")),
                    misses = 1,
                    message = "Ainda não. Desenha 5 pedaços no quadro e risca 2. Conta os que sobraram.",
                    solved = listOf("Por que número multiplicas o 4 para dar 8?" to "2", "Quanto é 1 × 2?" to "2"),
                ),
            ),
            actions = NoActions,
        )
    }

    @Test
    @Config(qualifiers = "w800dp-h1280dp-xhdpi")
    fun talkFinished() = shoot("talk-finished-tablet") {
        SessionScreen(
            state = subtraction(talkClue, misses = 2).copy(
                drawing = listOf(FractionBar("5/8", 8, 5, 0), FractionBar("1/4", 4, 1, 0)),
                talk = Talk(
                    TalkStep(4, 4, listOf("Esse número vai para cima.", "E em baixo, que número fica?")),
                    message = "Conseguiste todos os passos! Agora escreve a resposta.",
                    solved = listOf(
                        "Por que número multiplicas o 4 para dar 8?" to "2",
                        "Quanto é 1 × 2?" to "2",
                        "Tens 5 pedaços e tiras 2. Com quantos ficas?" to "3",
                        "E em baixo, que número fica?" to "8",
                    ),
                    finished = true,
                ),
            ),
            actions = NoActions,
        )
    }

    @Test
    fun askClosed() = shoot("ask-closed") {
        SessionScreen(state = subtraction(clue = null, misses = 0).copy(canAsk = true), actions = NoActions)
    }

    @Test
    @Config(qualifiers = "w800dp-h1280dp-xhdpi")
    fun ask() = shoot("ask-tablet") {
        SessionScreen(
            state = subtraction(clue = null, misses = 0).copy(
                canAsk = true,
                ask = Ask(
                    open = true,
                    turns = listOf(
                        AskTurn(
                            "o que faço com os 5/8?",
                            "Os 5/8 ficam como estão, porque os pedaços já têm o tamanho certo. E o 1/4, por que número multiplicas o 4 para dar 8?",
                            voice = listOf("3f9a01bc5d2e7788"),
                        ),
                    ),
                ),
            ),
            actions = NoActions,
        )
    }

    /** The whole screen at the size of her tablet, with the board open and something written on it. */
    @Test
    @Config(qualifiers = "w800dp-h1280dp-xhdpi")
    fun board() = shoot(
        "board-tablet",
        act = {
            compose.onNodeWithTag("board_toggle").performClick()
            compose.mainClock.advanceTimeBy(500)
            compose.onNodeWithTag("board").performTouchInput {
                swipe(Offset(width * 0.2f, height * 0.5f), Offset(width * 0.35f, height * 0.5f))
                swipe(Offset(width * 0.45f, height * 0.5f), Offset(width * 0.52f, height * 0.5f))
                swipe(Offset(width * 0.6f, height * 0.5f), Offset(width * 0.75f, height * 0.5f))
            }
            // The clock is frozen, so nothing else tells Compose about the new strokes.
            Snapshot.sendApplyNotifications()
        },
    ) {
        SessionScreen(state = subtraction(clue = null, misses = 0), actions = NoActions)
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
        override fun onSkip() = Unit
        override fun onTalk() = Unit
        override fun onLeaveTalk() = Unit
        override fun onListen() = Unit
        override fun onListenReply(clips: List<String>) = Unit
        override fun onAsk() = Unit
        override fun onAskText(text: String) = Unit
        override fun onAskSend() = Unit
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
