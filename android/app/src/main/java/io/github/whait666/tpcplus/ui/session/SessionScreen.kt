package io.github.whait666.tpcplus.ui.session

import androidx.activity.compose.BackHandler
import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animateIntAsState
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import io.github.whait666.tpcplus.R
import io.github.whait666.tpcplus.data.api.AnswerKind
import io.github.whait666.tpcplus.data.api.AnswerResult
import io.github.whait666.tpcplus.data.api.Exercise
import io.github.whait666.tpcplus.data.api.FractionBar
import io.github.whait666.tpcplus.data.api.Outcome
import io.github.whait666.tpcplus.ui.friend.FriendArt
import io.github.whait666.tpcplus.ui.friend.Mood
import io.github.whait666.tpcplus.ui.friend.Species
import io.github.whait666.tpcplus.ui.theme.ChunkyButton
import io.github.whait666.tpcplus.ui.theme.Confetti
import io.github.whait666.tpcplus.ui.theme.Coral
import io.github.whait666.tpcplus.ui.theme.GlassCard
import io.github.whait666.tpcplus.ui.theme.GradientScreen
import io.github.whait666.tpcplus.ui.theme.Grape
import io.github.whait666.tpcplus.ui.theme.Ink
import io.github.whait666.tpcplus.ui.theme.LockIcon
import io.github.whait666.tpcplus.ui.theme.Mint
import io.github.whait666.tpcplus.ui.theme.Sky
import io.github.whait666.tpcplus.ui.theme.SpeechBubble
import io.github.whait666.tpcplus.ui.theme.StarIcon
import io.github.whait666.tpcplus.ui.theme.Sunshine
import io.github.whait666.tpcplus.ui.theme.TpcPlusTheme
import io.github.whait666.tpcplus.ui.theme.feedbackColors

/** Everything the session screen can ask for; the ViewModel answers. */
interface SessionActions {
    fun onKey(key: Key)

    fun onSubmit()

    fun onChoose(option: Int)

    fun onRetry()

    fun onNext()

    fun onSkip()

    /** Opens the guided conversation. */
    fun onTalk()

    fun onLeaveTalk()

    /** Opens or closes the box for her own questions. */
    fun onAsk()

    fun onAskText(text: String)

    fun onAskSend()

    /** Plays the recording of the explanation on screen. */
    fun onListen()

    /** Plays a reply to one of her questions. */
    fun onListenReply(clips: List<String>)

    fun onExit()

    fun onAgain()
}

// Keypad colours: digits lilac, the fraction/decimal key sky, delete coral.
private val DigitKey = Color(0xFFEDE4FF)
private val SymbolKey = Color(0xFFDDEEFF)
private val DeleteKey = Color(0xFFFFE3DF)

private val ClueCard = Color(0xFFFFF0C7)

/** The friend's mood for what is on screen. */
private fun moodFor(state: SessionUiState): Mood = when (state.feedback?.outcome) {
    Outcome.CORRECT -> Mood.CHEERING
    Outcome.WRONG, Outcome.NOT_SIMPLIFIED -> Mood.ENCOURAGING
    else -> when {
        state.error != null -> Mood.SLEEPY
        state.clue != null -> Mood.ENCOURAGING
        else -> Mood.THINKING
    }
}

@Composable
fun SessionScreen(
    state: SessionUiState,
    actions: SessionActions,
    friend: Species = Species.FOX,
    /** The level this session would open with enough right answers, or null when none. */
    unlocks: Int? = null,
    /** A recording on its way, or that failed. */
    reading: Reading? = null,
) {
    BackHandler(onBack = actions::onExit)
    GradientScreen {
        Column(
            modifier = Modifier
                .fillMaxSize()
                .safeDrawingPadding()
                .padding(horizontal = 20.dp, vertical = 12.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            when (state.phase) {
                Phase.LOADING, Phase.UNPAIRED -> Centered {
                    FriendArt(friend, Mood.THINKING, size = 160.dp)
                    Spacer(Modifier.height(12.dp))
                    CircularProgressIndicator(color = Ink)
                }
                Phase.FAILED -> Centered {
                    FriendArt(friend, Mood.SLEEPY, size = 170.dp)
                    Spacer(Modifier.height(12.dp))
                    Text(state.error.orEmpty(), style = MaterialTheme.typography.titleMedium, color = Ink, textAlign = TextAlign.Center)
                    Spacer(Modifier.height(20.dp))
                    PillButton(stringResource(R.string.session_back), Grape, onClick = actions::onExit)
                }
                Phase.EXERCISE -> ExerciseContent(state, actions, friend, reading)
                Phase.SUMMARY -> SummaryContent(state, actions, friend, unlocks)
            }
        }
        // A burst of confetti for every right answer, and for a good score.
        if (state.phase == Phase.EXERCISE && state.feedback?.outcome == Outcome.CORRECT) {
            Confetti(key = "answer-${state.index}", modifier = Modifier.fillMaxSize())
        }
        if (state.phase == Phase.SUMMARY && state.correct * 2 >= state.exercises.size) {
            Confetti(key = "summary", modifier = Modifier.fillMaxSize(), pieces = 120, durationMillis = 3000)
        }
    }
}

@Composable
private fun Centered(content: @Composable ColumnScope.() -> Unit) {
    Column(
        modifier = Modifier.fillMaxSize(),
        verticalArrangement = Arrangement.Center,
        horizontalAlignment = Alignment.CenterHorizontally,
        content = content,
    )
}

@Composable
private fun ColumnScope.ExerciseContent(state: SessionUiState, actions: SessionActions, friend: Species, reading: Reading?) {
    val exercise = state.exercise ?: return
    // Stays open from one exercise to the next; the drawing starts clean.
    var boardOpen by rememberSaveable { mutableStateOf(false) }

    Row(modifier = Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
        ChunkyButton(
            onClick = actions::onExit,
            color = Color.White,
            contentColor = Ink,
            depth = 3.dp,
            gloss = false,
            contentPadding = 14.dp,
        ) { Text(stringResource(R.string.session_exit), style = MaterialTheme.typography.titleSmall) }
        Spacer(Modifier.weight(1f))
        ProgressDots(state)
        Spacer(Modifier.weight(1f))
        ChunkyButton(
            onClick = { boardOpen = !boardOpen },
            color = if (boardOpen) Sunshine else Color.White,
            contentColor = Ink,
            depth = 3.dp,
            gloss = false,
            contentPadding = 14.dp,
            modifier = Modifier.testTag("board_toggle"),
        ) { Text(stringResource(R.string.session_board), style = MaterialTheme.typography.titleSmall) }
    }
    Spacer(Modifier.height(10.dp))

    val scroll = rememberScrollState()
    // She pressed OK at the bottom of the keypad; the clue appears above it.
    LaunchedEffect(state.clue, state.talk) { if (state.clue != null) scroll.animateScrollTo(0) }
    Column(
        modifier = Modifier
            .weight(1f)
            .widthIn(max = 640.dp)
            .verticalScroll(scroll),
        verticalArrangement = Arrangement.spacedBy(16.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        // The friend asks the question.
        Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.fillMaxWidth()) {
            FriendArt(friend, moodFor(state), size = 104.dp)
            SpeechBubble(modifier = Modifier.weight(1f)) {
                Text(
                    text = stringResource(R.string.session_exercise_of, state.index + 1, state.exercises.size),
                    style = MaterialTheme.typography.labelLarge,
                    color = Grape,
                )
                Text(
                    text = exercise.prompt,
                    style = MaterialTheme.typography.headlineSmall,
                    color = Ink,
                    modifier = Modifier.testTag("prompt"),
                )
            }
        }

        if (state.canAsk && state.feedback == null) AskPanel(state.ask, actions, reading)
        if (state.clue != null && state.feedback == null) {
            // Without a recording there is nothing to listen to, and no button.
            val onListen = if (state.voice != null) actions::onListen else null
            if (state.talk != null) {
                // Not the clue's own drawing: "1/4 = 2/8" would answer the questions.
                TalkPanel(state.talk, state.drawing, actions::onLeaveTalk, onListen)
            } else {
                CluePanel(state.clue, state.rushed, actions::onTalk, onListen)
            }
        }
        if (boardOpen && state.feedback == null) key(state.index) { DrawingBoard() }
        when {
            state.feedback != null -> FeedbackPanel(state.feedback, state.isLast, state.rushed, actions::onNext)
            state.error != null -> ErrorPanel(state.error, actions::onRetry)
            exercise.kind == AnswerKind.CHOICE -> Options(exercise, state.busy, state.tried, actions::onChoose)
            else -> {
                AnswerBox(state.input)
                state.hint?.let { Hint(it) }
                Keypad(extra = state.extraKey, canSubmit = state.canSubmit, busy = state.busy, actions = actions)
            }
        }
        if (exercise.kind == AnswerKind.CHOICE && state.hint != null && state.feedback == null) {
            Hint(state.hint)
        }
        if (state.clue != null && state.feedback == null && state.error == null) {
            ChunkyButton(
                onClick = actions::onSkip,
                enabled = !state.busy,
                color = Color.White,
                contentColor = Ink,
                gloss = false,
                depth = 3.dp,
                modifier = Modifier.testTag("skip"),
            ) { Text(stringResource(R.string.session_skip), style = MaterialTheme.typography.titleSmall) }
        }
    }
}

@Composable
private fun Hint(text: String, modifier: Modifier = Modifier) {
    Text(
        text,
        color = Ink,
        style = MaterialTheme.typography.titleSmall,
        textAlign = TextAlign.Center,
        modifier = modifier
            .clip(RoundedCornerShape(16.dp))
            .background(Sunshine.copy(alpha = 0.35f))
            .border(2.dp, Ink, RoundedCornerShape(16.dp))
            .padding(horizontal = 16.dp, vertical = 10.dp),
    )
}

@Composable
private fun ProgressDots(state: SessionUiState) {
    Row(horizontalArrangement = Arrangement.spacedBy(7.dp), modifier = Modifier.testTag("progress")) {
        state.outcomes.forEachIndexed { i, outcome ->
            val graded = outcome?.takeIf { it != Outcome.INVALID_INPUT }
            val target = when {
                graded != null -> feedbackColors(graded).accent
                i == state.index -> Grape
                else -> Color.White
            }
            val color by animateColorAsState(target, tween(400), label = "dot")
            Box(
                Modifier
                    .size(if (i == state.index) 22.dp else 18.dp)
                    .background(color, CircleShape)
                    .border(2.dp, Ink, CircleShape),
            )
        }
    }
}

@Composable
private fun AnswerBox(input: String) {
    val shape = RoundedCornerShape(24.dp)
    Box(
        modifier = Modifier
            .widthIn(min = 248.dp)
            .heightIn(min = 82.dp)
            .clip(shape)
            .background(Color.White)
            .border(3.dp, Ink, shape)
            .padding(horizontal = 28.dp, vertical = 12.dp)
            .testTag("answer"),
        contentAlignment = Alignment.Center,
    ) {
        Text(text = input.ifEmpty { " " }, style = MaterialTheme.typography.displaySmall, color = Ink)
    }
}

@Composable
private fun Keypad(extra: Key?, canSubmit: Boolean, busy: Boolean, actions: SessionActions) {
    val rows = listOf("123", "456", "789")
    Column(verticalArrangement = Arrangement.spacedBy(10.dp), horizontalAlignment = Alignment.CenterHorizontally) {
        rows.forEach { row ->
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                row.forEach { d -> KeyButton(d.toString(), "key_$d", DigitKey) { actions.onKey(Key.Digit(d)) } }
            }
        }
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            when (extra) {
                Key.Slash -> KeyButton("/", "key_slash", SymbolKey) { actions.onKey(Key.Slash) }
                Key.Comma -> KeyButton(",", "key_comma", SymbolKey) { actions.onKey(Key.Comma) }
                else -> Spacer(Modifier.size(KeySize))
            }
            KeyButton("0", "key_0", DigitKey) { actions.onKey(Key.Digit('0')) }
            val deleteLabel = stringResource(R.string.session_delete)
            KeyButton("⌫", "key_delete", DeleteKey, Modifier.semantics { contentDescription = deleteLabel }) { actions.onKey(Key.Delete) }
        }
        Spacer(Modifier.height(4.dp))
        ChunkyButton(
            onClick = actions::onSubmit,
            enabled = canSubmit,
            color = Mint,
            modifier = Modifier
                .widthIn(min = 248.dp)
                .height(70.dp)
                .testTag("submit"),
        ) {
            if (busy) {
                CircularProgressIndicator(Modifier.size(26.dp), strokeWidth = 3.dp, color = Color.White)
            } else {
                Text(stringResource(R.string.session_submit), style = MaterialTheme.typography.headlineSmall)
            }
        }
    }
}

private val KeySize = 78.dp

@Composable
private fun KeyButton(label: String, tag: String, color: Color, modifier: Modifier = Modifier, onClick: () -> Unit) {
    ChunkyButton(
        onClick = onClick,
        color = color,
        contentColor = Ink,
        shape = RoundedCornerShape(22.dp),
        depth = 4.dp,
        contentPadding = 0.dp,
        modifier = modifier
            .size(KeySize)
            .testTag(tag),
    ) {
        Text(label, style = MaterialTheme.typography.headlineMedium)
    }
}

/** Each option has its own colour, like a quiz game. */
private val OptionColors = listOf(Color(0xFFFFE3DF), Color(0xFFDDEEFF), Color(0xFFD6F6EA), Color(0xFFFFF0C7))

@Composable
private fun Options(exercise: Exercise, busy: Boolean, tried: Set<Int>, onChoose: (Int) -> Unit) {
    Column(verticalArrangement = Arrangement.spacedBy(12.dp), modifier = Modifier.widthIn(max = 440.dp)) {
        exercise.options.orEmpty().forEachIndexed { i, text ->
            ChunkyButton(
                onClick = { onChoose(i) },
                enabled = !busy && i !in tried,
                color = OptionColors[i % OptionColors.size],
                contentColor = Ink,
                shape = RoundedCornerShape(24.dp),
                modifier = Modifier
                    .fillMaxWidth()
                    .height(76.dp)
                    .testTag("option_$i"),
            ) {
                Text(text, style = MaterialTheme.typography.headlineMedium)
            }
        }
    }
}

/** After a miss: another explanation, above the keypad she answers with again. It never has the answer. */
@Composable
private fun CluePanel(clue: AnswerResult, rushed: Boolean, onTalk: () -> Unit, onListen: (() -> Unit)?) {
    if (rushed) Hint(stringResource(R.string.session_calm), Modifier.testTag("calm"))
    val shape = RoundedCornerShape(28.dp)
    Column(
        verticalArrangement = Arrangement.spacedBy(8.dp),
        modifier = Modifier
            .fillMaxWidth()
            .clip(shape)
            .background(ClueCard)
            .border(3.dp, Ink, shape)
            .padding(18.dp)
            .testTag("clue"),
    ) {
        Text(clue.message, style = MaterialTheme.typography.titleLarge, color = Ink)
        clue.hint?.let { Text(it, style = MaterialTheme.typography.bodyLarge, color = Ink) }
        clue.bars?.let { FractionBars(it) }
        clue.steps?.takeIf { it.isNotEmpty() }?.let { Steps(it, title = null) }
        if (onListen != null) {
            ChunkyButton(
                onClick = onListen,
                color = Sky,
                depth = 4.dp,
                modifier = Modifier
                    .align(Alignment.CenterHorizontally)
                    .testTag("speak"),
            ) { Text(stringResource(R.string.session_listen), style = MaterialTheme.typography.titleMedium) }
        }
        if (clue.talk != null) {
            ChunkyButton(
                onClick = onTalk,
                color = Grape,
                depth = 4.dp,
                modifier = Modifier
                    .align(Alignment.CenterHorizontally)
                    .testTag("talk_start"),
            ) { Text(stringResource(R.string.session_talk), style = MaterialTheme.typography.titleMedium) }
        }
    }
}

/**
 * The guided conversation: what she already worked out, and one small
 * question. The keypad below answers it. Once finished, her own steps stay
 * on screen while she writes the answer to the exercise.
 */
@Composable
private fun TalkPanel(talk: Talk, bars: List<FractionBar>?, onLeave: () -> Unit, onListen: (() -> Unit)?) {
    val shape = RoundedCornerShape(28.dp)
    Column(
        verticalArrangement = Arrangement.spacedBy(10.dp),
        modifier = Modifier
            .fillMaxWidth()
            .clip(shape)
            .background(ClueCard)
            .border(3.dp, Ink, shape)
            .padding(18.dp)
            .testTag("talk"),
    ) {
        bars?.let { FractionBars(it) }
        talk.solved.forEach { (question, answer) ->
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                Text(question, style = MaterialTheme.typography.bodyMedium, color = Ink, modifier = Modifier.weight(1f))
                Text(
                    answer,
                    style = MaterialTheme.typography.titleMedium,
                    color = Color.White,
                    modifier = Modifier
                        .background(Mint, RoundedCornerShape(12.dp))
                        .border(2.dp, Ink, RoundedCornerShape(12.dp))
                        .padding(horizontal = 12.dp, vertical = 4.dp),
                )
            }
        }
        talk.message?.let {
            Text(it, style = MaterialTheme.typography.titleMedium, color = Ink, modifier = Modifier.testTag("talk_message"))
        }
        if (!talk.finished) {
            val card = RoundedCornerShape(20.dp)
            Column(
                verticalArrangement = Arrangement.spacedBy(4.dp),
                modifier = Modifier
                    .fillMaxWidth()
                    .clip(card)
                    .background(Color.White)
                    .border(2.dp, Ink, card)
                    .padding(16.dp),
            ) {
                Text(
                    stringResource(R.string.session_talk_step, talk.step.step, talk.step.steps),
                    style = MaterialTheme.typography.labelLarge,
                    color = Grape,
                )
                Text(talk.question, style = MaterialTheme.typography.titleLarge, color = Ink, modifier = Modifier.testTag("talk_question"))
            }
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp), modifier = Modifier.align(Alignment.CenterHorizontally)) {
                if (onListen != null) {
                    ChunkyButton(
                        onClick = onListen,
                        color = Sky,
                        depth = 3.dp,
                        contentPadding = 14.dp,
                        modifier = Modifier.testTag("talk_speak"),
                    ) { Text(stringResource(R.string.session_talk_listen), style = MaterialTheme.typography.titleSmall) }
                }
                ChunkyButton(
                    onClick = onLeave,
                    color = Color.White,
                    contentColor = Ink,
                    gloss = false,
                    depth = 3.dp,
                    contentPadding = 14.dp,
                    modifier = Modifier.testTag("talk_leave"),
                ) { Text(stringResource(R.string.session_talk_leave), style = MaterialTheme.typography.titleSmall) }
            }
        }
    }
}

@Composable
private fun FeedbackPanel(feedback: AnswerResult, isLast: Boolean, rushed: Boolean, onNext: () -> Unit) {
    // A wrong answer in a few seconds was a guess: the friend asks her to slow down.
    if (rushed) Hint(stringResource(R.string.session_calm), Modifier.testTag("calm"))
    // The server's message already says "Certo!", "Quase!" or "Ainda não";
    // the colour and the friend's face carry the verdict at a glance.
    val colors = feedbackColors(feedback.outcome)
    // The card pops in; a right answer bounces a little more.
    val scale = remember(feedback) { Animatable(0.8f) }
    LaunchedEffect(feedback) {
        val bounce = if (feedback.outcome == Outcome.CORRECT) Spring.DampingRatioHighBouncy else Spring.DampingRatioNoBouncy
        scale.animateTo(1f, spring(dampingRatio = bounce, stiffness = Spring.StiffnessMediumLow))
    }
    val shape = RoundedCornerShape(28.dp)
    Column(
        verticalArrangement = Arrangement.spacedBy(6.dp),
        modifier = Modifier
            .fillMaxWidth()
            .graphicsLayer {
                scaleX = scale.value
                scaleY = scale.value
            }
            .clip(shape)
            .background(colors.container)
            .border(3.dp, Ink, shape)
            .padding(20.dp)
            .testTag("feedback"),
    ) {
        Text(feedback.message, style = MaterialTheme.typography.headlineSmall, color = colors.content)
        feedback.hint?.let { Text(it, style = MaterialTheme.typography.bodyLarge, color = colors.content) }
        feedback.steps?.takeIf { it.isNotEmpty() }?.let { Steps(it, stringResource(R.string.session_how_to)) }
    }
    PillButton(
        label = stringResource(if (isLast) R.string.session_see_result else R.string.session_next),
        color = Grape,
        modifier = Modifier.testTag("next"),
        onClick = onNext,
    )
}

/** The method, one numbered step per line, on white so it reads like a worked example. */
@Composable
private fun Steps(steps: List<String>, title: String?) {
    val shape = RoundedCornerShape(20.dp)
    Column(
        verticalArrangement = Arrangement.spacedBy(10.dp),
        modifier = Modifier
            .padding(top = 8.dp)
            .fillMaxWidth()
            .clip(shape)
            .background(Color.White)
            .border(2.dp, Ink, shape)
            .padding(16.dp)
            .testTag("steps"),
    ) {
        title?.let { Text(it, style = MaterialTheme.typography.titleMedium, color = Grape) }
        steps.forEachIndexed { i, step ->
            Row(verticalAlignment = Alignment.Top, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                Box(
                    contentAlignment = Alignment.Center,
                    modifier = Modifier
                        .size(28.dp)
                        .background(Grape, CircleShape),
                ) { Text("${i + 1}", style = MaterialTheme.typography.labelLarge, color = Color.White) }
                Text(step, style = MaterialTheme.typography.bodyLarge, color = Ink, modifier = Modifier.weight(1f))
            }
        }
    }
}

@Composable
private fun ErrorPanel(message: String, onRetry: () -> Unit) {
    GlassCard(modifier = Modifier.fillMaxWidth()) {
        Text(message, color = Ink, style = MaterialTheme.typography.titleMedium, textAlign = TextAlign.Center, modifier = Modifier.fillMaxWidth())
    }
    PillButton(stringResource(R.string.retry), Grape, modifier = Modifier.testTag("retry"), onClick = onRetry)
}

@Composable
private fun PillButton(label: String, color: Color, modifier: Modifier = Modifier, onClick: () -> Unit) {
    ChunkyButton(
        onClick = onClick,
        color = color,
        modifier = modifier
            .widthIn(min = 260.dp)
            .height(68.dp),
    ) {
        Text(label, style = MaterialTheme.typography.titleLarge)
    }
}

@Composable
private fun SummaryContent(state: SessionUiState, actions: SessionActions, friend: Species, unlocks: Int?) {
    val total = state.exercises.size
    val good = state.correct * 2 >= total
    val praise = when {
        state.correct == total -> R.string.summary_perfect
        good -> R.string.summary_good
        else -> R.string.summary_keep_going
    }
    // Stars come from right answers only, so racing to the end earns nothing.
    // Two and three need them right at first; getting there later earns one.
    val stars = when {
        state.correct == total -> 3
        good -> 2
        state.correct + state.recovered > 0 -> 1
        else -> 0
    }
    val unlocked = unlocks?.takeIf { state.correct >= SessionViewModel.PASS_MARK }
    // The score counts up from 0, a small reward for finishing.
    var target by remember { mutableIntStateOf(0) }
    LaunchedEffect(state.correct) { target = state.correct }
    val shown by animateIntAsState(target, tween(durationMillis = 150 * state.correct.coerceAtLeast(1)), label = "score")
    Centered {
        Stars(earned = stars)
        unlocked?.let { Unlocked(it) }
        FriendArt(friend, if (good) Mood.CHEERING else Mood.ENCOURAGING, size = 190.dp)
        Spacer(Modifier.height(8.dp))
        Text(stringResource(praise), style = MaterialTheme.typography.headlineLarge, color = Grape, textAlign = TextAlign.Center)
        Text(
            text = stringResource(if (state.recovered > 0) R.string.summary_score_first else R.string.summary_score, shown, total),
            style = MaterialTheme.typography.displaySmall,
            color = Ink,
            modifier = Modifier.testTag("score"),
        )
        if (state.recovered > 0) {
            Spacer(Modifier.height(8.dp))
            Hint(stringResource(R.string.summary_recovered, state.recovered), Modifier.testTag("recovered"))
        }
        if (state.almost > 0) {
            Spacer(Modifier.height(8.dp))
            Hint(stringResource(R.string.summary_almost, state.almost))
        }
        Spacer(Modifier.height(28.dp))
        PillButton(stringResource(R.string.summary_again), Grape, modifier = Modifier.testTag("again"), onClick = actions::onAgain)
        Spacer(Modifier.height(12.dp))
        ChunkyButton(
            onClick = actions::onExit,
            color = Color.White,
            contentColor = Ink,
            gloss = false,
            depth = 4.dp,
            modifier = Modifier
                .widthIn(min = 260.dp)
                .height(60.dp),
        ) {
            Text(stringResource(R.string.summary_back_to_topics), style = MaterialTheme.typography.titleMedium)
        }
    }
}

/** "Desbloqueaste o nível N!" with an open padlock: the reward for learning the level. */
@Composable
private fun Unlocked(level: Int) {
    val shape = RoundedCornerShape(50)
    Row(
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(10.dp),
        modifier = Modifier
            .padding(top = 12.dp)
            .clip(shape)
            .background(Sunshine)
            .border(2.5.dp, Ink, shape)
            .padding(horizontal = 18.dp, vertical = 8.dp)
            .testTag("unlocked"),
    ) {
        LockIcon(30.dp, open = true, body = Color.White)
        Text(stringResource(R.string.summary_unlocked, level), style = MaterialTheme.typography.titleMedium, color = Ink)
    }
}

/** Three stars; the earned ones pop in one after another, the rest stay faint. */
@Composable
private fun Stars(earned: Int) {
    Row(
        horizontalArrangement = Arrangement.spacedBy(6.dp),
        verticalAlignment = Alignment.Bottom,
        modifier = Modifier.testTag("stars"),
    ) {
        repeat(3) { i ->
            val scale = remember { Animatable(if (i < earned) 0f else 1f) }
            LaunchedEffect(earned) {
                if (i < earned) {
                    kotlinx.coroutines.delay(250L * i)
                    scale.animateTo(1f, spring(dampingRatio = Spring.DampingRatioHighBouncy, stiffness = Spring.StiffnessLow))
                }
            }
            StarIcon(
                size = if (i == 1) 72.dp else 56.dp,
                earned = i < earned,
                modifier = Modifier.graphicsLayer {
                    scaleX = scale.value
                    scaleY = scale.value
                },
            )
        }
    }
}

private object PreviewActions : SessionActions {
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

@Preview(showBackground = true, widthDp = 411, heightDp = 891)
@Composable
private fun FractionPreview() {
    TpcPlusTheme {
        SessionScreen(
            state = SessionUiState(
                phase = Phase.EXERCISE,
                exercises = List(5) { Exercise("r$it", "Calcula: 2/3 − 1/4", AnswerKind.FRACTION) },
                index = 1,
                input = "5/1",
                outcomes = listOf(Outcome.CORRECT, null, null, null, null),
            ),
            actions = PreviewActions,
        )
    }
}
