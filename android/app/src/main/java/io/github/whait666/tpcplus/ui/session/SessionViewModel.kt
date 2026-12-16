package io.github.whait666.tpcplus.ui.session

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import io.github.whait666.tpcplus.data.ApiResult
import io.github.whait666.tpcplus.data.api.AnswerKind
import io.github.whait666.tpcplus.data.api.AnswerResult
import io.github.whait666.tpcplus.data.api.DeviceApi
import io.github.whait666.tpcplus.data.api.Exercise
import io.github.whait666.tpcplus.data.api.FractionBar
import io.github.whait666.tpcplus.data.api.Outcome
import io.github.whait666.tpcplus.data.api.QuestionRequest
import io.github.whait666.tpcplus.data.api.Session
import io.github.whait666.tpcplus.data.api.StepRequest
import io.github.whait666.tpcplus.data.api.TalkStep
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

/** A key on the maths keypad. */
sealed interface Key {
    data class Digit(val digit: Char) : Key

    data object Slash : Key

    data object Comma : Key

    data object Delete : Key
}

enum class Phase { LOADING, EXERCISE, SUMMARY, FAILED, UNPAIRED }

/** The guided conversation about the current exercise (ADR-027). */
data class Talk(
    /** The question on screen; the last one once [finished]. */
    val step: TalkStep,
    /** Wrong answers to this question. */
    val misses: Int = 0,
    /** Praise for the last answer, or another way to look at this question. */
    val message: String? = null,
    /** The questions she solved, with her answers: all she needs for the exercise. */
    val solved: List<Pair<String, String>> = emptyList(),
    val finished: Boolean = false,
    /** Recordings of [message] and the question. */
    val voice: List<String>? = step.voice,
) {
    val question: String get() = step.say.joinToString(" ")
}

/** One question of hers and the reply. */
data class AskTurn(
    val question: String,
    val reply: String,
    /** The recording of [reply], or null when it can only be read. */
    val voice: List<String>? = null,
)

/** Her own questions about the current exercise (ADR-029). */
data class Ask(
    val open: Boolean = false,
    val draft: String = "",
    val waiting: Boolean = false,
    /** What she asked and what she was told, oldest first. */
    val turns: List<AskTurn> = emptyList(),
    val error: String? = null,
) {
    val canSend: Boolean get() = draft.isNotBlank() && !waiting
}

data class SessionUiState(
    val phase: Phase = Phase.LOADING,
    val exercises: List<Exercise> = emptyList(),
    val index: Int = 0,
    val input: String = "",
    val busy: Boolean = false,
    /** Why the last input could not be read; she tries again. */
    val hint: String? = null,
    /** The verdict on the current exercise, once graded. */
    val feedback: AnswerResult? = null,
    /** A network or server problem; [SessionViewModel.retry] resends the same answer. */
    val error: String? = null,
    /** Outcome per position, null until graded. */
    val outcomes: List<Outcome?> = emptyList(),
    /** The explanation of her last miss on this exercise. She keeps trying while it is set. */
    val clue: AnswerResult? = null,
    /** Graded misses on this exercise. */
    val misses: Int = 0,
    /** Options she already chose on this exercise, from 0: they cannot be chosen again. */
    val tried: Set<Int> = emptySet(),
    /** The server offers to answer her questions in this session. */
    val canAsk: Boolean = false,
    val ask: Ask = Ask(),
    /** The exercise as it is written, drawn. From the first miss; later drawings show results. */
    val drawing: List<FractionBar>? = null,
    /** The guided conversation, once opened. Her answers go to it until it is finished. */
    val talk: Talk? = null,
    /** Positions she got right after one or more misses, from 0. */
    val recoveredAt: Set<Int> = emptySet(),
    /** The last wrong answer came too fast to have been worked out: the friend says "Com calma!". */
    val rushed: Boolean = false,
) {
    val exercise: Exercise? get() = exercises.getOrNull(index)
    val isLast: Boolean get() = index == exercises.lastIndex
    val canSubmit: Boolean get() = input.isNotEmpty() && !busy && feedback == null && error == null

    /** Right on the first try: what stars and the next level count, as on the server. */
    val correct: Int get() = outcomes.count { it == Outcome.CORRECT } - recovered

    /** Right after one or more misses. */
    val recovered: Int get() = recoveredAt.size
    val almost: Int get() = outcomes.count { it == Outcome.NOT_SIMPLIFIED }

    /** Recordings of what is being explained now, or null when it can only be read. */
    val voice: List<String>?
        get() = when {
            feedback != null -> null
            talk != null -> talk.voice
            else -> clue?.voice
        }?.takeIf { it.isNotEmpty() }

    /** The keypad answers the conversation's question, not the exercise. */
    val talking: Boolean get() = talk != null && !talk.finished

    /** The extra key the exercise's kind accepts besides digits; the conversation takes digits only. */
    val extraKey: Key?
        get() = when {
            talking -> null
            exercise?.kind == AnswerKind.FRACTION -> Key.Slash
            exercise?.kind == AnswerKind.DECIMAL -> Key.Comma
            else -> null
        }
}

/**
 * One practice session: starts it on the server, collects each answer from
 * the keypad or the option buttons, shows the server's verdict and ends
 * with a summary. Grading always happens on the server.
 *
 * [start] asks the server for the session: one skill and level, or a review
 * for an upcoming test. Everything after that is the same.
 */
class SessionViewModel(
    private val api: DeviceApi,
    /** Milliseconds from any fixed point; tests pass a fake clock. Before [start], so that stays the trailing lambda. */
    private val clock: () -> Long = { System.nanoTime() / 1_000_000 },
    private val start: suspend DeviceApi.() -> ApiResult<Session>,
) : ViewModel() {
    private val _state = MutableStateFlow(SessionUiState())
    val state: StateFlow<SessionUiState> = _state.asStateFlow()

    private var sessionId: String? = null
    private var pendingAnswer: String? = null

    /** When the current exercise appeared, to tell a guess from an answer. */
    private var shownAt = 0L

    init {
        begin()
    }

    private fun begin() {
        _state.value = SessionUiState(phase = Phase.LOADING)
        viewModelScope.launch {
            when (val result = api.start()) {
                is ApiResult.Success -> {
                    sessionId = result.value.sessionId
                    shownAt = clock()
                    val exercises = result.value.exercises
                    _state.value = SessionUiState(
                        phase = Phase.EXERCISE,
                        exercises = exercises,
                        outcomes = List(exercises.size) { null },
                        canAsk = result.value.canAsk,
                    )
                }
                is ApiResult.Failure -> _state.value = failed(result)
            }
        }
    }

    fun onKey(key: Key) {
        val s = _state.value
        if (s.busy || s.feedback != null || s.exercise?.kind == AnswerKind.CHOICE) return
        val next = when (key) {
            Key.Delete -> s.input.dropLast(1)
            is Key.Digit -> if (key.digit.isDigit()) s.input + key.digit else s.input
            Key.Slash, Key.Comma -> if (key == s.extraKey) s.input + symbol(key) else s.input
        }
        if (next.length > MAX_INPUT) return
        _state.update { it.copy(input = next, hint = null) }
    }

    fun submit() {
        val s = _state.value
        if (!s.canSubmit) return
        if (s.talking) sendStep(s.input) else send(s.input)
    }

    /** Solves the exercise with her, one small question at a time. */
    fun startTalk() {
        val s = _state.value
        val first = s.clue?.talk ?: return
        if (s.busy || s.feedback != null || s.error != null || s.talking) return
        _state.update { it.copy(talk = Talk(first), input = "", hint = null) }
    }

    /** Back to the exercise: she already knows how to go on. */
    fun leaveTalk() {
        val s = _state.value
        if (s.busy || s.error != null || s.talk == null) return
        _state.update { it.copy(talk = null, input = "", hint = null) }
    }

    /** Chooses an option of a choice exercise; [option] counts from 0. */
    fun choose(option: Int) {
        val s = _state.value
        if (s.busy || s.feedback != null || s.error != null || s.exercise?.kind != AnswerKind.CHOICE || option in s.tried) return
        // The contract: a choice is answered with the number shown, from 1.
        send((option + 1).toString())
    }

    /** Resends the answer that failed to reach the server. The server never counts it twice. */
    fun retry() {
        val answer = pendingAnswer ?: return
        if (_state.value.busy) return
        _state.update { it.copy(error = null) }
        if (_state.value.talking) sendStep(answer) else send(answer)
    }

    fun next() {
        val s = _state.value
        if (s.feedback == null) return
        advance()
    }

    /** Leaves an exercise she could not solve yet. It counts as wrong, and the answer stays hidden. */
    fun skip() {
        val s = _state.value
        if (s.busy || s.clue == null || s.feedback != null) return
        _state.update { it.copy(outcomes = it.outcomes.toMutableList().also { o -> o[it.index] = Outcome.WRONG }) }
        advance()
    }

    fun toggleAsk() = _state.update { it.copy(ask = it.ask.copy(open = !it.ask.open, error = null)) }

    fun onAskText(text: String) = _state.update { it.copy(ask = it.ask.copy(draft = text.take(MAX_QUESTION), error = null)) }

    fun sendQuestion() {
        val id = sessionId ?: return
        val s = _state.value
        val exercise = s.exercise ?: return
        if (!s.canAsk || !s.ask.canSend) return
        val question = s.ask.draft.trim()
        _state.update { it.copy(ask = it.ask.copy(waiting = true, error = null)) }
        viewModelScope.launch {
            val result = api.ask(id, QuestionRequest(s.index + 1, exercise.ref, question))
            _state.update { current ->
                if (current.index != s.index) return@update current // she moved on
                when (result) {
                    is ApiResult.Success -> {
                        val turn = AskTurn(question, result.value.reply, result.value.voice?.takeIf { it.isNotEmpty() })
                        current.copy(ask = current.ask.copy(draft = "", waiting = false, turns = current.ask.turns + turn))
                    }
                    is ApiResult.Failure ->
                        if (result.kind == ApiResult.Kind.Unauthorized) failed(result)
                        else current.copy(ask = current.ask.copy(waiting = false, error = result.message))
                }
            }
        }
    }

    private fun advance() {
        shownAt = clock()
        pendingAnswer = null
        _state.update {
            if (it.isLast) {
                it.copy(phase = Phase.SUMMARY, rushed = false)
            } else {
                it.copy(
                    index = it.index + 1,
                    input = "",
                    hint = null,
                    feedback = null,
                    error = null,
                    clue = null,
                    talk = null,
                    drawing = null,
                    ask = Ask(),
                    misses = 0,
                    tried = emptySet(),
                    rushed = false,
                )
            }
        }
    }

    private fun send(answer: String) {
        val id = sessionId ?: return
        val s = _state.value
        val exercise = s.exercise ?: return
        val position = s.index + 1
        pendingAnswer = answer
        val took = clock() - shownAt
        // Only a graded miss counts, so a network retry repeats the same try.
        val attempt = s.misses + 1

        _state.update { it.copy(busy = true, hint = null, error = null) }
        viewModelScope.launch {
            val result = api.answer(id, position, exercise.ref, answer, attempt)
            if (result is ApiResult.Success && result.value.tryAgain) shownAt = clock()
            _state.update { current ->
                when (result) {
                    is ApiResult.Success -> {
                        pendingAnswer = null
                        val verdict = result.value
                        if (verdict.outcome == Outcome.INVALID_INPUT) {
                            current.copy(busy = false, hint = verdict.message)
                        } else {
                            val rushed = verdict.outcome != Outcome.CORRECT && took < RUSH_MILLIS
                            if (verdict.tryAgain) {
                                val tried = if (exercise.kind == AnswerKind.CHOICE) current.tried + (answer.toInt() - 1) else current.tried
                                current.copy(
                                    busy = false,
                                    input = "",
                                    clue = verdict,
                                    talk = talkAfter(attempt, verdict),
                                    drawing = if (attempt == 1) verdict.bars else current.drawing,
                                    misses = attempt,
                                    tried = tried,
                                    rushed = rushed,
                                )
                            } else {
                                val outcomes = current.outcomes.toMutableList().also { it[current.index] = verdict.outcome }
                                val recovered = attempt > 1 && verdict.outcome == Outcome.CORRECT
                                current.copy(
                                    busy = false,
                                    feedback = verdict,
                                    talk = null,
                                    outcomes = outcomes,
                                    recoveredAt = if (recovered) current.recoveredAt + current.index else current.recoveredAt,
                                    rushed = rushed,
                                )
                            }
                        }
                    }
                    is ApiResult.Failure -> when (result.kind) {
                        ApiResult.Kind.Unauthorized, ApiResult.Kind.Gone -> failed(result)
                        else -> current.copy(busy = false, error = result.message)
                    }
                }
            }
        }
    }

    /** The conversation opens by itself on the second miss; on the others she can ask for it. */
    private fun talkAfter(attempt: Int, verdict: AnswerResult): Talk? =
        verdict.talk?.takeIf { attempt == TALK_AT_MISS }?.let { Talk(it) }

    private fun sendStep(answer: String) {
        val id = sessionId ?: return
        val s = _state.value
        val exercise = s.exercise ?: return
        val talk = s.talk ?: return
        pendingAnswer = answer

        _state.update { it.copy(busy = true, error = null) }
        viewModelScope.launch {
            val request = StepRequest(s.index + 1, exercise.ref, talk.step.step, talk.misses + 1, answer)
            val result = api.answerStep(id, request)
            _state.update { current ->
                when (result) {
                    is ApiResult.Success -> {
                        pendingAnswer = null
                        shownAt = clock()
                        val reply = result.value
                        val next = if (reply.right) {
                            Talk(
                                step = reply.next ?: talk.step,
                                message = reply.message,
                                solved = talk.solved + (talk.step.say.last() to answer),
                                finished = reply.next == null,
                                voice = when {
                                    reply.next == null -> reply.voice
                                    reply.next.voice == null -> null // the praise alone says nothing
                                    else -> reply.voice.orEmpty() + reply.next.voice
                                },
                            )
                        } else {
                            talk.copy(misses = talk.misses + 1, message = reply.message, voice = reply.voice)
                        }
                        current.copy(busy = false, input = "", talk = next)
                    }
                    is ApiResult.Failure -> when (result.kind) {
                        ApiResult.Kind.Unauthorized, ApiResult.Kind.Gone -> failed(result)
                        else -> current.copy(busy = false, error = result.message)
                    }
                }
            }
        }
    }

    private fun failed(result: ApiResult.Failure): SessionUiState =
        if (result.kind == ApiResult.Kind.Unauthorized) {
            SessionUiState(phase = Phase.UNPAIRED)
        } else {
            SessionUiState(phase = Phase.FAILED, error = result.message)
        }

    private fun symbol(key: Key): Char = if (key == Key.Slash) '/' else ','

    companion object {
        /** Far below the server's 32, enough for any answer in M2. */
        const val MAX_INPUT = 12

        /** A wrong answer faster than this was a guess: nobody reads and works out a problem in 4 s. */
        const val RUSH_MILLIS = 4_000L

        /** As in the contract. */
        const val MAX_QUESTION = 300

        /** The miss that opens the guided conversation. */
        const val TALK_AT_MISS = 2

        /** Right answers out of 5 that open the next level; the server decides, this only celebrates. */
        const val PASS_MARK = 4
    }
}
