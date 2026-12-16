package io.github.whait666.tpcplus.ui.session

import io.github.whait666.tpcplus.FakeApi
import io.github.whait666.tpcplus.SentAnswer
import io.github.whait666.tpcplus.data.ApiResult
import io.github.whait666.tpcplus.data.api.AnswerKind
import io.github.whait666.tpcplus.data.api.AnswerResult
import io.github.whait666.tpcplus.data.api.Exercise
import io.github.whait666.tpcplus.data.api.FractionBar
import io.github.whait666.tpcplus.data.api.Outcome
import io.github.whait666.tpcplus.data.api.QuestionReply
import io.github.whait666.tpcplus.data.api.QuestionRequest
import io.github.whait666.tpcplus.data.api.Session
import io.github.whait666.tpcplus.data.api.StepResult
import io.github.whait666.tpcplus.data.api.TalkStep
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.test.advanceUntilIdle
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.test.setMain
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class SessionViewModelTest {
    private val dispatcher = StandardTestDispatcher()

    @Before
    fun setUp() = Dispatchers.setMain(dispatcher)

    @After
    fun tearDown() = Dispatchers.resetMain()

    private fun session(vararg kinds: AnswerKind) = Session(
        sessionId = "s_1",
        skillId = "mat.fracoes_equivalentes",
        level = 1,
        exercises = kinds.mapIndexed { i, kind ->
            Exercise(
                ref = "mat.fracoes_equivalentes@1:1:${100 + i}",
                prompt = "Exercício $i",
                kind = kind,
                options = if (kind == AnswerKind.CHOICE) listOf("a", "b", "c", "d") else null,
            )
        },
    )

    private val fiveFractions = session(*Array(5) { AnswerKind.FRACTION })

    private fun TestScope.started(api: FakeApi): SessionViewModel {
        val vm = SessionViewModel(api) { startSession("mat.fracoes_equivalentes", 1) }
        advanceUntilIdle()
        return vm
    }

    private fun SessionViewModel.type(text: String) = text.forEach { c ->
        onKey(
            when (c) {
                '/' -> Key.Slash
                ',' -> Key.Comma
                else -> Key.Digit(c)
            },
        )
    }

    /** A guess is a wrong answer within 4 s of the exercise appearing; a quick right answer is fine. */
    @Test
    fun aFastWrongAnswerAsksHerToSlowDown() = runTest(dispatcher) {
        var now = 0L
        val api = FakeApi(sessionResult = ApiResult.Success(fiveFractions))
        val vm = SessionViewModel(api, clock = { now }) { startSession("mat.fracoes_equivalentes", 1) }
        advanceUntilIdle()

        api.grade = { ApiResult.Success(AnswerResult(Outcome.WRONG, "1/2", "Ainda não.")) }
        now = 2_000
        vm.type("9/9"); vm.submit(); advanceUntilIdle()
        assertTrue("wrong in 2 s", vm.state.value.rushed)

        vm.next()
        assertFalse("a new exercise starts calm", vm.state.value.rushed)
        now += 30_000
        vm.type("9/9"); vm.submit(); advanceUntilIdle()
        assertFalse("wrong after 30 s of thinking", vm.state.value.rushed)

        vm.next()
        api.grade = { ApiResult.Success(AnswerResult(Outcome.CORRECT, "1/2", "Certo!")) }
        now += 1_000
        vm.type("1/2"); vm.submit(); advanceUntilIdle()
        assertFalse("right in 1 s is just quick", vm.state.value.rushed)
    }

    @Test
    fun startsWithTheFirstExercise() = runTest(dispatcher) {
        val vm = started(FakeApi(sessionResult = ApiResult.Success(fiveFractions)))
        val s = vm.state.value
        assertEquals(Phase.EXERCISE, s.phase)
        assertEquals(0, s.index)
        assertEquals(5, s.outcomes.size)
        assertEquals(Key.Slash, s.extraKey)
    }

    @Test
    fun theKeypadOnlyTypesWhatTheKindAccepts() = runTest(dispatcher) {
        val vm = started(FakeApi(sessionResult = ApiResult.Success(session(AnswerKind.INTEGER, AnswerKind.DECIMAL))))
        vm.type("1/2,3")
        assertEquals("123", vm.state.value.input) // no / or , for an integer
        vm.onKey(Key.Delete)
        assertEquals("12", vm.state.value.input)
        repeat(20) { vm.onKey(Key.Digit('9')) }
        assertEquals(SessionViewModel.MAX_INPUT, vm.state.value.input.length)
    }

    @Test
    fun aCorrectAnswerShowsFeedbackThenMovesOn() = runTest(dispatcher) {
        val api = FakeApi(sessionResult = ApiResult.Success(fiveFractions))
        val vm = started(api)

        vm.type("3/4")
        vm.submit()
        advanceUntilIdle()

        assertEquals(listOf(SentAnswer("s_1", 1, "mat.fracoes_equivalentes@1:1:100", "3/4")), api.answers)
        assertEquals(Outcome.CORRECT, vm.state.value.feedback?.outcome)
        assertEquals(Outcome.CORRECT, vm.state.value.outcomes[0])

        vm.next()
        assertEquals(1, vm.state.value.index)
        assertEquals("", vm.state.value.input)
        assertNull(vm.state.value.feedback)
    }

    @Test
    fun invalidInputIsAHintNotAnAttempt() = runTest(dispatcher) {
        val api = FakeApi(sessionResult = ApiResult.Success(fiveFractions)) {
            ApiResult.Success(AnswerResult(Outcome.INVALID_INPUT, message = "O denominador não pode ser 0. Tenta outra vez."))
        }
        val vm = started(api)

        vm.type("1/0")
        vm.submit()
        advanceUntilIdle()

        val s = vm.state.value
        assertEquals("O denominador não pode ser 0. Tenta outra vez.", s.hint)
        assertNull(s.feedback)
        assertEquals("1/0", s.input) // kept, so she can fix it
        assertNull(s.outcomes[0])

        vm.onKey(Key.Delete)
        assertNull("typing clears the hint", vm.state.value.hint)
    }

    @Test
    fun offlineRetriesTheSameAnswer() = runTest(dispatcher) {
        var offline = true
        val api = FakeApi(sessionResult = ApiResult.Success(fiveFractions)) {
            if (offline) ApiResult.Failure("Sem ligação.", ApiResult.Kind.Offline)
            else ApiResult.Success(AnswerResult(Outcome.WRONG, "3/4", "Ainda não."))
        }
        val vm = started(api)

        vm.type("1/2")
        vm.submit()
        advanceUntilIdle()
        assertEquals("Sem ligação.", vm.state.value.error)
        assertFalse(vm.state.value.canSubmit)

        offline = false
        vm.retry()
        advanceUntilIdle()

        assertEquals(2, api.answers.size)
        assertEquals("the retry is the same answer at the same position", api.answers[0], api.answers[1])
        assertEquals(Outcome.WRONG, vm.state.value.feedback?.outcome)
        assertNull(vm.state.value.error)
    }

    private val clue = AnswerResult(Outcome.WRONG, message = "Ainda não.", hint = "Reparte 20 em 4 partes.", tryAgain = true)

    @Test
    fun aMissKeepsTheExerciseForAnotherTry() = runTest(dispatcher) {
        var now = 0L
        val api = FakeApi(sessionResult = ApiResult.Success(fiveFractions)) { sent ->
            ApiResult.Success(if (sent.attempt == 1) clue else AnswerResult(Outcome.CORRECT, "1/2", "Certo! Não desististe e conseguiste."))
        }
        val vm = SessionViewModel(api, clock = { now }) { startSession("mat.fracoes_equivalentes", 1) }
        advanceUntilIdle()

        now = 1_000
        vm.type("9/9"); vm.submit(); advanceUntilIdle()
        val s = vm.state.value
        assertEquals(clue, s.clue)
        assertNull("no verdict yet", s.feedback)
        assertNull(s.outcomes[0])
        assertEquals("the keypad is ready for a new answer", "", s.input)
        assertEquals(1, s.misses)
        assertEquals(0, s.index)
        assertTrue("wrong in 1 s", s.rushed)

        vm.type("1/2"); vm.submit(); advanceUntilIdle()
        assertEquals(listOf(1, 2), api.answers.map { it.attempt })
        assertEquals(Outcome.CORRECT, vm.state.value.feedback?.outcome)
        assertFalse(vm.state.value.rushed)
        assertEquals("the next level counts first tries only", 0, vm.state.value.correct)
        assertEquals(1, vm.state.value.recovered)

        vm.next()
        assertNull("the next exercise starts without a clue", vm.state.value.clue)
        vm.type("1/2"); vm.submit(); advanceUntilIdle()
        assertEquals("and on the first try", 1, api.answers.last().attempt)
    }

    @Test
    fun eachTryHasItsOwnClock() = runTest(dispatcher) {
        var now = 0L
        val api = FakeApi(sessionResult = ApiResult.Success(fiveFractions)) { ApiResult.Success(clue) }
        val vm = SessionViewModel(api, clock = { now }) { startSession("mat.fracoes_equivalentes", 1) }
        advanceUntilIdle()
        now = 30_000
        vm.type("9/9"); vm.submit(); advanceUntilIdle()
        assertFalse(vm.state.value.rushed)
        now += 1_000
        vm.type("8/8"); vm.submit(); advanceUntilIdle()
        assertTrue("1 s after the clue is a guess", vm.state.value.rushed)
        assertEquals(listOf(1, 2), api.answers.map { it.attempt })
    }

    @Test
    fun sheKeepsTryingUntilSheGetsIt() = runTest(dispatcher) {
        val api = FakeApi(sessionResult = ApiResult.Success(fiveFractions)) { sent ->
            ApiResult.Success(if (sent.attempt < 7) clue else AnswerResult(Outcome.CORRECT, "1/2", "Certo!"))
        }
        val vm = started(api)
        repeat(7) { vm.type("1/2"); vm.submit(); advanceUntilIdle() }
        assertEquals((1..7).toList(), api.answers.map { it.attempt })
        assertEquals(setOf(0), vm.state.value.recoveredAt)
        assertEquals(0, vm.state.value.correct)
    }

    @Test
    fun skippingLeavesTheExerciseWrongAndTheAnswerHidden() = runTest(dispatcher) {
        val api = FakeApi(sessionResult = ApiResult.Success(fiveFractions)) { ApiResult.Success(clue) }
        val vm = started(api)
        vm.skip()
        assertEquals("only after trying", 0, vm.state.value.index)
        vm.type("9/9"); vm.submit(); advanceUntilIdle()
        vm.skip()
        val s = vm.state.value
        assertEquals(1, s.index)
        assertEquals(Outcome.WRONG, s.outcomes[0])
        assertNull(s.clue)
        assertNull(s.feedback)
        assertEquals(0, s.misses)
        vm.type("9/9"); vm.submit(); advanceUntilIdle()
        assertEquals("the next exercise starts from try 1", 1, api.answers.last().attempt)
    }

    @Test
    fun losingTheConnectionUsesUpNoTry() = runTest(dispatcher) {
        var offline = false
        val api = FakeApi(sessionResult = ApiResult.Success(fiveFractions)) { sent ->
            when {
                offline -> ApiResult.Failure("Sem ligação.", ApiResult.Kind.Offline)
                sent.attempt == 1 -> ApiResult.Success(clue)
                else -> ApiResult.Success(AnswerResult(Outcome.CORRECT, "1/2", "Certo!"))
            }
        }
        val vm = started(api)
        offline = true
        vm.type("9/9"); vm.submit(); advanceUntilIdle()
        vm.retry(); advanceUntilIdle()
        offline = false
        vm.retry(); advanceUntilIdle()
        assertEquals(clue, vm.state.value.clue)

        offline = true
        vm.type("1/2"); vm.submit(); advanceUntilIdle()
        assertEquals("the clue stays while offline", clue, vm.state.value.clue)
        offline = false
        vm.retry(); advanceUntilIdle()
        assertEquals(listOf(1, 1, 1, 2, 2), api.answers.map { it.attempt })
        assertEquals(1, vm.state.value.recovered)
    }

    @Test
    fun theOptionsSheTriedCannotBeChosenAgain() = runTest(dispatcher) {
        val api = FakeApi(sessionResult = ApiResult.Success(session(AnswerKind.CHOICE))) { ApiResult.Success(clue) }
        val vm = started(api)
        vm.choose(2); advanceUntilIdle()
        assertEquals(setOf(2), vm.state.value.tried)
        vm.choose(2); advanceUntilIdle()
        assertEquals(1, api.answers.size)
        vm.choose(0); advanceUntilIdle()
        assertEquals(listOf("3" to 1, "1" to 2), api.answers.map { it.answer to it.attempt })
        assertEquals(setOf(0, 2), vm.state.value.tried)
    }

    private val first = TalkStep(1, 2, listOf("Por que número multiplicas o 4 para dar 8?"))
    private val second = TalkStep(2, 2, listOf("Agora faz o mesmo em cima.", "Quanto é 1 × 2?"))

    /** An exercise that is always wrong, with a conversation where the answer to both questions is 2. */
    private fun talkingApi() = FakeApi(sessionResult = ApiResult.Success(fiveFractions)) { ApiResult.Success(clue.copy(talk = first)) }
        .apply {
            talkReply = { sent ->
                ApiResult.Success(
                    when {
                        sent.answer != "2" -> StepResult(false, "Ainda não. Ajuda ${sent.attempt}.")
                        sent.step == 1 -> StepResult(true, "Boa!", second)
                        else -> StepResult(true, "Conseguiste todos os passos!")
                    },
                )
            }
        }

    @Test
    fun theConversationOpensOnTheSecondMiss() = runTest(dispatcher) {
        val asWritten = listOf(FractionBar("5/8", 8, 5, 0), FractionBar("1/4", 4, 1, 0))
        val rewritten = listOf(FractionBar("5/8", 8, 5, 0), FractionBar("1/4 = 2/8", 8, 2, 0))
        val api = talkingApi()
        api.grade = { sent -> ApiResult.Success(clue.copy(talk = first, bars = if (sent.attempt == 1) asWritten else rewritten)) }
        val vm = started(api)
        vm.type("9/9"); vm.submit(); advanceUntilIdle()
        assertNull("after one miss she can still do it alone", vm.state.value.talk)
        vm.type("8/8"); vm.submit(); advanceUntilIdle()
        assertEquals(first, vm.state.value.talk?.step)
        assertTrue(vm.state.value.talking)
        assertEquals("the drawing must not answer the questions", asWritten, vm.state.value.drawing)
        vm.leaveTalk()
        vm.type("7/7"); vm.submit(); advanceUntilIdle()
        assertNull("from the third on, an example comes first", vm.state.value.talk)
    }

    @Test
    fun theConversationAsksUntilEachStepIsRight() = runTest(dispatcher) {
        val api = talkingApi()
        val vm = started(api)
        vm.startTalk()
        assertNull("only after a miss", vm.state.value.talk)
        vm.type("9/9"); vm.submit(); advanceUntilIdle()
        vm.startTalk()

        vm.type("3/"); vm.submit(); advanceUntilIdle()
        assertEquals("a step is a whole number: the / key does nothing", "3", api.steps.last().answer)
        vm.type("5"); vm.submit(); advanceUntilIdle()
        assertEquals("Ainda não. Ajuda 2.", vm.state.value.talk?.message)
        assertEquals("", vm.state.value.input)

        vm.type("2"); vm.submit(); advanceUntilIdle()
        assertEquals(second, vm.state.value.talk?.step)
        assertEquals(0, vm.state.value.talk?.misses)
        assertEquals(listOf("Por que número multiplicas o 4 para dar 8?" to "2"), vm.state.value.talk?.solved)

        vm.type("2"); vm.submit(); advanceUntilIdle()
        val s = vm.state.value
        assertTrue(s.talk!!.finished)
        assertFalse("the keypad is back on the exercise", s.talking)
        assertEquals(Key.Slash, s.extraKey)
        assertEquals(2, s.talk?.solved?.size)
        assertEquals(listOf(1 to 1, 1 to 2, 1 to 3, 2 to 1), api.steps.map { it.step to it.attempt })
        assertEquals("the conversation is not an answer to the exercise", 1, api.answers.size)

        vm.type("1/8"); vm.submit(); advanceUntilIdle()
        assertEquals(2, api.answers.last().attempt)
    }

    @Test
    fun theVoiceFollowsWhatIsOnScreen() = runTest(dispatcher) {
        val api = talkingApi()
        api.grade = { ApiResult.Success(clue.copy(voice = listOf("clue"), talk = first.copy(voice = listOf("q1")))) }
        api.talkReply = { sent ->
            ApiResult.Success(
                when {
                    sent.answer != "2" -> StepResult(false, "Ainda não.", voice = listOf("help"))
                    sent.step == 1 -> StepResult(true, "Boa!", second.copy(voice = listOf("q2")), voice = listOf("praise"))
                    else -> StepResult(true, "Conseguiste!", voice = listOf("done"))
                },
            )
        }
        val vm = started(api)
        assertNull(vm.state.value.voice)
        vm.type("9/9"); vm.submit(); advanceUntilIdle()
        assertEquals(listOf("clue"), vm.state.value.voice)
        vm.startTalk()
        assertEquals(listOf("q1"), vm.state.value.voice)
        vm.type("7"); vm.submit(); advanceUntilIdle()
        assertEquals(listOf("help"), vm.state.value.voice)
        vm.type("2"); vm.submit(); advanceUntilIdle()
        assertEquals(listOf("praise", "q2"), vm.state.value.voice)
        vm.type("2"); vm.submit(); advanceUntilIdle()
        assertEquals(listOf("done"), vm.state.value.voice)
    }

    @Test
    fun herQuestionsAreAboutTheExerciseOnScreen() = runTest(dispatcher) {
        val api = FakeApi(sessionResult = ApiResult.Success(fiveFractions.copy(canAsk = true)))
        api.questionReply = { ApiResult.Success(QuestionReply("Em quantas partes repartes?", listOf("3f9a01bc5d2e7788"))) }
        val vm = started(api)
        assertTrue(vm.state.value.canAsk)
        vm.toggleAsk()
        vm.sendQuestion()
        assertEquals("nothing to send yet", 0, api.questions.size)

        vm.onAskText("  o que faço? ")
        vm.sendQuestion()
        vm.sendQuestion() // a double tap
        advanceUntilIdle()
        assertEquals(listOf(QuestionRequest(1, "mat.fracoes_equivalentes@1:1:100", "o que faço?")), api.questions)
        assertEquals(listOf(AskTurn("o que faço?", "Em quantas partes repartes?", listOf("3f9a01bc5d2e7788"))), vm.state.value.ask.turns)
        assertEquals("", vm.state.value.ask.draft)
        assertEquals("asking is not answering", 0, api.answers.size)

        api.questionReply = { ApiResult.Failure("Agora não consigo.", ApiResult.Kind.Server) }
        vm.onAskText("e depois?"); vm.sendQuestion(); advanceUntilIdle()
        assertEquals("Agora não consigo.", vm.state.value.ask.error)
        assertEquals("she does not have to write it again", "e depois?", vm.state.value.ask.draft)

        vm.onAskText("a".repeat(400))
        assertEquals(SessionViewModel.MAX_QUESTION, vm.state.value.ask.draft.length)
        vm.type("3/4"); vm.submit(); advanceUntilIdle(); vm.next()
        assertEquals("the next exercise starts without questions", Ask(), vm.state.value.ask)
    }

    @Test
    fun aReplyThatComesTooLateIsDropped() = runTest(dispatcher) {
        val api = FakeApi(sessionResult = ApiResult.Success(fiveFractions.copy(canAsk = true)))
        api.questionReply = { delay(30_000); ApiResult.Success(QuestionReply("Tarde.")) }
        val vm = started(api)
        vm.onAskText("?"); vm.sendQuestion(); runCurrent()
        vm.type("3/4"); vm.submit(); runCurrent(); vm.next()
        advanceUntilIdle()
        assertEquals(Ask(), vm.state.value.ask)
    }

    @Test
    fun losingTheConnectionInTheConversationRepeatsTheStep() = runTest(dispatcher) {
        val api = talkingApi()
        val vm = started(api)
        vm.type("9/9"); vm.submit(); advanceUntilIdle()
        vm.startTalk()
        val online = api.talkReply
        api.talkReply = { ApiResult.Failure("Sem ligação.", ApiResult.Kind.Offline) }
        vm.type("2"); vm.submit(); advanceUntilIdle()
        assertEquals("Sem ligação.", vm.state.value.error)
        api.talkReply = online
        vm.retry(); advanceUntilIdle()
        assertEquals(api.steps[0], api.steps[1])
        assertEquals(second, vm.state.value.talk?.step)
        assertEquals(1, api.answers.size)
    }

    @Test
    fun choicesAreAnsweredWithTheNumberFromOne() = runTest(dispatcher) {
        val api = FakeApi(sessionResult = ApiResult.Success(session(AnswerKind.CHOICE)))
        val vm = started(api)

        vm.type("12") // the keypad does nothing on a choice
        assertEquals("", vm.state.value.input)

        vm.choose(1)
        advanceUntilIdle()
        assertEquals("2", api.answers.single().answer)
    }

    @Test
    fun aDoubleTapSendsOnce() = runTest(dispatcher) {
        val api = FakeApi(sessionResult = ApiResult.Success(fiveFractions))
        val vm = started(api)
        vm.type("3/4")
        vm.submit()
        vm.submit()
        advanceUntilIdle()
        assertEquals(1, api.answers.size)
    }

    @Test
    fun theSummaryCountsCorrectAndAlmost() = runTest(dispatcher) {
        val outcomes = listOf(Outcome.CORRECT, Outcome.WRONG, Outcome.NOT_SIMPLIFIED, Outcome.CORRECT, Outcome.CORRECT)
        val api = FakeApi(sessionResult = ApiResult.Success(fiveFractions)) { sent ->
            ApiResult.Success(AnswerResult(outcomes[sent.position - 1], "3/4", "…"))
        }
        val vm = started(api)

        repeat(5) {
            vm.type("6/8")
            vm.submit()
            advanceUntilIdle()
            assertEquals(it == 4, vm.state.value.isLast)
            vm.next()
        }

        val s = vm.state.value
        assertEquals(Phase.SUMMARY, s.phase)
        assertEquals(3, s.correct)
        assertEquals(1, s.almost)
        assertEquals((1..5).toList(), api.answers.map { it.position })
    }

    @Test
    fun aRevokedDeviceEndsTheSession() = runTest(dispatcher) {
        val api = FakeApi(sessionResult = ApiResult.Success(fiveFractions)) {
            ApiResult.Failure("x", ApiResult.Kind.Unauthorized)
        }
        val vm = started(api)
        vm.type("1")
        vm.submit()
        advanceUntilIdle()
        assertEquals(Phase.UNPAIRED, vm.state.value.phase)
    }

    @Test
    fun aRetiredExerciseCannotBeRetried() = runTest(dispatcher) {
        val api = FakeApi(sessionResult = ApiResult.Success(fiveFractions)) {
            ApiResult.Failure("Este exercício mudou. Começa uma nova sessão.", ApiResult.Kind.Gone)
        }
        val vm = started(api)
        vm.type("1")
        vm.submit()
        advanceUntilIdle()
        assertEquals(Phase.FAILED, vm.state.value.phase)
        assertEquals("Este exercício mudou. Começa uma nova sessão.", vm.state.value.error)
    }

    @Test
    fun aReviewStartsFromTheTest() = runTest(dispatcher) {
        val api = FakeApi(sessionResult = ApiResult.Success(fiveFractions))
        val vm = SessionViewModel(api) { startReview("t_0000abcd") }
        advanceUntilIdle()
        assertEquals(listOf("t_0000abcd"), api.reviews)
        assertEquals(Phase.EXERCISE, vm.state.value.phase)
    }

    @Test
    fun aSessionThatCannotStartSaysWhy() = runTest(dispatcher) {
        val vm = started(FakeApi(sessionResult = ApiResult.Failure("Sem ligação.", ApiResult.Kind.Offline)))
        assertEquals(Phase.FAILED, vm.state.value.phase)
        assertEquals("Sem ligação.", vm.state.value.error)
        assertTrue(vm.state.value.exercises.isEmpty())
    }
}
