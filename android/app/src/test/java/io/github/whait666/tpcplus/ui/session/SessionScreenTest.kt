package io.github.whait666.tpcplus.ui.session

import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.assertIsEnabled
import androidx.compose.ui.test.assertIsNotEnabled
import androidx.compose.ui.test.assertTextEquals
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performScrollTo
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.test.swipe
import io.github.whait666.tpcplus.data.api.AnswerKind
import io.github.whait666.tpcplus.data.api.AnswerResult
import io.github.whait666.tpcplus.data.api.Exercise
import io.github.whait666.tpcplus.data.api.FractionBar
import io.github.whait666.tpcplus.data.api.Outcome
import io.github.whait666.tpcplus.data.api.TalkStep
import io.github.whait666.tpcplus.ui.theme.TpcPlusTheme
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

/**
 * The session screen's controls, rendered on the JVM with Robolectric at the
 * size of her tablet. Clicks scroll to their target first, so the tests also
 * hold on a small screen where the keypad scrolls.
 */
@RunWith(RobolectricTestRunner::class)
@Config(qualifiers = "w800dp-h1280dp-xhdpi")
class SessionScreenTest {
    @get:Rule
    val compose = createComposeRule()

    private class Recorder : SessionActions {
        val calls = mutableListOf<String>()
        override fun onKey(key: Key) { calls += "key:$key" }
        override fun onSubmit() { calls += "submit" }
        override fun onChoose(option: Int) { calls += "choose:$option" }
        override fun onRetry() { calls += "retry" }
        override fun onNext() { calls += "next" }
        override fun onSkip() { calls += "skip" }
        override fun onTalk() { calls += "talk" }
        override fun onLeaveTalk() { calls += "leave" }
        override fun onListen() { calls += "listen" }
        override fun onListenReply(clips: List<String>) { calls += clips }
        override fun onAsk() { calls += "ask" }
        override fun onAskText(text: String) { calls += "text:$text" }
        override fun onAskSend() { calls += "send" }
        override fun onExit() { calls += "exit" }
        override fun onAgain() { calls += "again" }
    }

    private fun exercise(kind: AnswerKind) = Exercise(
        ref = "r",
        prompt = "Qual destas frações é equivalente a 3/5?",
        kind = kind,
        options = if (kind == AnswerKind.CHOICE) listOf("6/10", "5/7", "6/5", "5/3") else null,
    )

    private fun show(state: SessionUiState, unlocks: Int? = null, reading: Reading? = null): Recorder {
        val recorder = Recorder()
        compose.setContent { TpcPlusTheme { SessionScreen(state, recorder, unlocks = unlocks, reading = reading) } }
        return recorder
    }

    private fun summary(vararg outcomes: Outcome) = SessionUiState(
        phase = Phase.SUMMARY,
        exercises = List(outcomes.size) { exercise(AnswerKind.INTEGER) },
        outcomes = outcomes.toList(),
    )

    @Test
    fun fourRightOpenTheNextLevel() {
        show(summary(Outcome.CORRECT, Outcome.CORRECT, Outcome.WRONG, Outcome.CORRECT, Outcome.CORRECT), unlocks = 2)
        compose.onNodeWithTag("unlocked").assertIsDisplayed()
        compose.onNodeWithText("Desbloqueaste o nível 2!").assertIsDisplayed()
    }

    @Test
    fun threeRightOpenNothing() {
        show(summary(Outcome.CORRECT, Outcome.CORRECT, Outcome.WRONG, Outcome.WRONG, Outcome.CORRECT), unlocks = 2)
        compose.onNodeWithTag("unlocked").assertDoesNotExist()
    }

    @Test
    fun aFastWrongAnswerGetsAGentleNudge() {
        val verdict = AnswerResult(Outcome.WRONG, "24", "Ainda não. A resposta certa é 24.")
        show(exerciseState(AnswerKind.INTEGER, feedback = verdict).copy(rushed = true))
        compose.onNodeWithTag("calm").assertIsDisplayed()
        compose.onNodeWithText("Com calma! Lê o exercício com atenção, tu consegues.").assertIsDisplayed()
    }

    private fun exerciseState(kind: AnswerKind, input: String = "", feedback: AnswerResult? = null) = SessionUiState(
        phase = Phase.EXERCISE,
        exercises = List(5) { exercise(kind) },
        input = input,
        feedback = feedback,
        outcomes = List(5) { null },
    )

    @Test
    fun fractionKeypadHasASlashButNoComma() {
        val recorder = show(exerciseState(AnswerKind.FRACTION))
        compose.onNodeWithTag("key_slash").performScrollTo().assertIsDisplayed().performClick()
        compose.onNodeWithTag("key_comma").assertDoesNotExist()
        compose.onNodeWithTag("key_7").performScrollTo().performClick()
        compose.onNodeWithTag("key_delete").performScrollTo().performClick()
        assertEquals(listOf("key:Slash", "key:Digit(digit=7)", "key:Delete"), recorder.calls)
    }

    @Test
    fun okNeedsAnAnswer() {
        show(exerciseState(AnswerKind.INTEGER))
        compose.onNodeWithTag("submit").assertIsNotEnabled()
        compose.onNodeWithTag("key_slash").assertDoesNotExist()
    }

    @Test
    fun okSendsTheTypedAnswer() {
        val recorder = show(exerciseState(AnswerKind.DECIMAL, input = "0,75"))
        compose.onNodeWithTag("answer").assertIsDisplayed()
        compose.onNodeWithText("0,75").assertIsDisplayed()
        compose.onNodeWithTag("submit").performScrollTo().assertIsEnabled().performClick()
        assertEquals(listOf("submit"), recorder.calls)
    }

    @Test
    fun choicesAreButtons() {
        val recorder = show(exerciseState(AnswerKind.CHOICE))
        compose.onNodeWithTag("submit").assertDoesNotExist()
        compose.onNodeWithTag("option_1").performScrollTo().assertIsDisplayed().performClick()
        assertEquals(listOf("choose:1"), recorder.calls)
    }

    @Test
    fun feedbackShowsTheMessageAndTheHint() {
        val verdict = AnswerResult(
            outcome = Outcome.WRONG,
            expected = "6/10",
            message = "Ainda não. A resposta certa é a opção 1: 6/10.",
            hint = "Trocaste o numerador com o denominador.",
        )
        val recorder = show(exerciseState(AnswerKind.CHOICE, feedback = verdict))
        compose.onNodeWithText(verdict.message).assertIsDisplayed()
        compose.onNodeWithText(verdict.hint!!).assertIsDisplayed()
        compose.onNodeWithTag("option_0").assertDoesNotExist()
        compose.onNodeWithTag("next").performScrollTo().performClick()
        assertEquals(listOf("next"), recorder.calls)
    }

    @Test
    fun aWrongAnswerShowsHowItIsDone() {
        val verdict = AnswerResult(
            outcome = Outcome.WRONG,
            expected = "24",
            message = "Ainda não. A resposta certa é 24.",
            steps = listOf("Divide 40 por 5: 40 ÷ 5 = 8. Isso é 1/5 de 40.", "Multiplica pelo numerador: 8 × 3 = 24.", "Por isso, 3/5 de 40 é 24."),
        )
        show(exerciseState(AnswerKind.INTEGER, feedback = verdict))
        compose.onNodeWithTag("steps").performScrollTo().assertIsDisplayed()
        compose.onNodeWithText("Como se faz").assertIsDisplayed()
        compose.onNodeWithText("Multiplica pelo numerador: 8 × 3 = 24.").assertIsDisplayed()
    }

    @Test
    fun theClueSitsAboveAWorkingKeypad() {
        val clue = AnswerResult(
            outcome = Outcome.WRONG,
            message = "Ainda não. Lê a pista e tenta outra vez!",
            hint = "Subtraíste também os denominadores.",
            tryAgain = true,
            bars = listOf(FractionBar("5/8", 8, 5, 0), FractionBar("1/4", 4, 1, 0)),
        )
        val recorder = show(exerciseState(AnswerKind.FRACTION).copy(clue = clue))
        compose.onNodeWithText(clue.message).performScrollTo().assertIsDisplayed()
        compose.onNodeWithText(clue.hint!!).performScrollTo().assertIsDisplayed()
        compose.onNodeWithTag("bars").performScrollTo().assertIsDisplayed()
        compose.onNodeWithText("1/4").assertIsDisplayed()
        compose.onNodeWithTag("next").assertDoesNotExist()
        compose.onNodeWithTag("speak").assertDoesNotExist() // not recorded
        compose.onNodeWithTag("key_3").performScrollTo().performClick()
        compose.onNodeWithTag("skip").performScrollTo().performClick()
        assertEquals(listOf("key:Digit(digit=3)", "skip"), recorder.calls)
    }

    @Test
    fun onlyARecordedExplanationCanBeListenedTo() {
        val clue = AnswerResult(Outcome.WRONG, message = "Estás quase!", tryAgain = true, voice = listOf("3f9a01bc5d2e7788"))
        val recorder = show(exerciseState(AnswerKind.FRACTION).copy(clue = clue))
        compose.onNodeWithTag("speak").performScrollTo().performClick()
        assertEquals(listOf("listen"), recorder.calls)
    }

    @Test
    fun theBoardOpensDrawsAndClears() {
        show(exerciseState(AnswerKind.FRACTION))
        compose.onNodeWithTag("skip").assertDoesNotExist() // nothing to give up on yet
        compose.onNodeWithTag("board").assertDoesNotExist()
        compose.onNodeWithTag("board_toggle").performClick()
        compose.onNodeWithTag("board").performScrollTo().assertIsDisplayed()
        compose.onNodeWithTag("board_clear").assertIsNotEnabled()
        compose.onNodeWithTag("board").performTouchInput { swipe(centerLeft, centerRight) }
        compose.onNodeWithText("Escreve aqui as tuas contas").assertDoesNotExist()
        compose.onNodeWithTag("board_clear").performScrollTo().assertIsEnabled().performClick()
        compose.onNodeWithText("Escreve aqui as tuas contas").assertExists()
    }

    private val question = TalkStep(2, 4, listOf("Agora faz o mesmo em cima.", "Quanto é 1 × 2?"))

    @Test
    fun aClueOffersTheConversation() {
        val clue = AnswerResult(Outcome.WRONG, message = "Ainda não.", hint = "Pista.", tryAgain = true, talk = question)
        val recorder = show(exerciseState(AnswerKind.FRACTION).copy(clue = clue, misses = 1))
        compose.onNodeWithTag("talk_start").performScrollTo().performClick()
        assertEquals(listOf("talk"), recorder.calls)
    }

    @Test
    fun theConversationShowsHerStepsAndTheNextQuestion() {
        val clue = AnswerResult(Outcome.WRONG, message = "Ainda não.", steps = listOf("a", "b"), tryAgain = true, talk = question)
        val talk = Talk(question, message = "Boa!", solved = listOf("Por que número multiplicas o 4 para dar 8?" to "2"))
        val recorder = show(exerciseState(AnswerKind.FRACTION).copy(clue = clue, misses = 2, talk = talk))
        compose.onNodeWithText("Passo 2 de 4").performScrollTo().assertIsDisplayed()
        compose.onNodeWithText("Agora faz o mesmo em cima. Quanto é 1 × 2?").performScrollTo().assertIsDisplayed()
        compose.onNodeWithText("Por que número multiplicas o 4 para dar 8?").assertExists()
        compose.onNodeWithTag("steps").assertDoesNotExist() // the written guide would answer the questions
        compose.onNodeWithTag("key_slash").assertDoesNotExist()
        compose.onNodeWithTag("talk_leave").performScrollTo().performClick()
        assertEquals(listOf("leave"), recorder.calls)
    }

    @Test
    fun questionsAreOfferedOnlyWhenTheServerAnswersThem() {
        show(exerciseState(AnswerKind.FRACTION))
        compose.onNodeWithTag("ask_open").assertDoesNotExist()
    }

    @Test
    fun sheAsksInHerOwnWordsAndKnowsWhoAnswers() {
        val ask = Ask(open = true, draft = "e depois?", turns = listOf(AskTurn("o que faço?", "Em quantas partes repartes?")))
        val recorder = show(exerciseState(AnswerKind.FRACTION).copy(canAsk = true, ask = ask))
        compose.onNodeWithText("Em quantas partes repartes?").performScrollTo().assertIsDisplayed()
        compose.onNodeWithText("inteligência artificial", substring = true).performScrollTo().assertIsDisplayed()
        compose.onNodeWithTag("ask_send").performScrollTo().performClick()
        compose.onNodeWithTag("ask_close").performScrollTo().performClick()
        assertEquals(listOf("send", "ask"), recorder.calls)
    }

    private val twoReplies = exerciseState(AnswerKind.FRACTION).copy(
        canAsk = true,
        ask = Ask(open = true, turns = listOf(AskTurn("a?", "Só para ler."), AskTurn("b?", "Também para ouvir.", listOf("c1")))),
    )

    @Test
    fun aReplyWithARecordingCanBeListenedTo() {
        val recorder = show(twoReplies)
        compose.onNodeWithTag("ask_listen_0").assertDoesNotExist()
        compose.onNodeWithTag("ask_listen_1").performScrollTo().performClick()
        assertEquals(listOf("c1"), recorder.calls)
    }

    @Test
    fun theButtonWaitsWhileTheReplyIsBeingRead() {
        show(twoReplies, reading = Reading(listOf("c1")))
        compose.onNodeWithTag("ask_listen_1").performScrollTo().assertIsNotEnabled()
    }

    @Test
    fun aReadingThatFailsSaysSoAndCanBeTriedAgain() {
        show(twoReplies, reading = Reading(listOf("c1"), failed = true))
        compose.onNodeWithText("Agora não consigo ler em voz alta. Lê tu a resposta.").performScrollTo().assertIsDisplayed()
        compose.onNodeWithTag("ask_listen_1").performScrollTo().assertIsEnabled()
    }

    @Test
    fun theTriedOptionIsSwitchedOff() {
        val clue = AnswerResult(Outcome.WRONG, message = "Ainda não.", hint = "Trocaste.", tryAgain = true)
        show(exerciseState(AnswerKind.CHOICE).copy(clue = clue, tried = setOf(3)))
        compose.onNodeWithTag("option_3").performScrollTo().assertIsNotEnabled()
        compose.onNodeWithTag("option_0").performScrollTo().assertIsEnabled()
    }

    @Test
    fun laterTriesAreCelebratedButOpenNothing() {
        show(summary(*Array(5) { Outcome.CORRECT }).copy(recoveredAt = setOf(1, 4)), unlocks = 2)
        compose.onNodeWithTag("score").assertTextEquals("3 de 5 à primeira")
        compose.onNodeWithText("Mais 2 sem desistir!").assertIsDisplayed()
        compose.onNodeWithTag("unlocked").assertDoesNotExist()
    }

    @Test
    fun summaryShowsTheScore() {
        val recorder = show(
            SessionUiState(
                phase = Phase.SUMMARY,
                exercises = List(5) { exercise(AnswerKind.INTEGER) },
                outcomes = listOf(Outcome.CORRECT, Outcome.CORRECT, Outcome.WRONG, Outcome.NOT_SIMPLIFIED, Outcome.CORRECT),
            ),
        )
        compose.onNodeWithTag("score").assertTextEquals("3 de 5 certas")
        compose.onNodeWithText("Muito bem!").assertIsDisplayed()
        compose.onNodeWithTag("again").performClick()
        assertEquals(listOf("again"), recorder.calls)
    }
}
