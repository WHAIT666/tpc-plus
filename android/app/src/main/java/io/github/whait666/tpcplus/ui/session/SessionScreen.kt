package io.github.whait666.tpcplus.ui.session

import androidx.activity.compose.BackHandler
import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animateIntAsState
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.foundation.BorderStroke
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
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ElevatedCard
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.remember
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
import androidx.compose.ui.unit.sp
import io.github.whait666.tpcplus.R
import io.github.whait666.tpcplus.data.api.AnswerKind
import io.github.whait666.tpcplus.data.api.AnswerResult
import io.github.whait666.tpcplus.data.api.Exercise
import io.github.whait666.tpcplus.data.api.Outcome
import io.github.whait666.tpcplus.ui.theme.Confetti
import io.github.whait666.tpcplus.ui.theme.Coral
import io.github.whait666.tpcplus.ui.theme.Grape
import io.github.whait666.tpcplus.ui.theme.Ink
import io.github.whait666.tpcplus.ui.theme.Mascot
import io.github.whait666.tpcplus.ui.theme.Mint
import io.github.whait666.tpcplus.ui.theme.Sky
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

    fun onExit()

    fun onAgain()
}

// Keypad colours: digits lilac, the fraction/decimal key sky, delete coral.
private val DigitKey = Color(0xFFEDE4FF)
private val SymbolKey = Color(0xFFDDEEFF)
private val DeleteKey = Color(0xFFFFE3DF)

@Composable
fun SessionScreen(state: SessionUiState, actions: SessionActions) {
    BackHandler(onBack = actions::onExit)
    Scaffold(containerColor = MaterialTheme.colorScheme.background) { padding ->
        Box(Modifier.fillMaxSize()) {
            Column(
                modifier = Modifier
                    .fillMaxSize()
                    .padding(padding)
                    .padding(horizontal = 20.dp, vertical = 12.dp),
                horizontalAlignment = Alignment.CenterHorizontally,
            ) {
                when (state.phase) {
                    Phase.LOADING, Phase.UNPAIRED -> Centered { CircularProgressIndicator() }
                    Phase.FAILED -> Centered {
                        Text("📡", fontSize = 56.sp)
                        Spacer(Modifier.height(12.dp))
                        Text(state.error.orEmpty(), style = MaterialTheme.typography.titleMedium, textAlign = TextAlign.Center)
                        Spacer(Modifier.height(20.dp))
                        PillButton(stringResource(R.string.session_back), Grape, onClick = actions::onExit)
                    }
                    Phase.EXERCISE -> ExerciseContent(state, actions)
                    Phase.SUMMARY -> SummaryContent(state, actions)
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
private fun ColumnScope.ExerciseContent(state: SessionUiState, actions: SessionActions) {
    val exercise = state.exercise ?: return

    Row(modifier = Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
        OutlinedButton(
            onClick = actions::onExit,
            colors = ButtonDefaults.outlinedButtonColors(containerColor = Color.White, contentColor = Ink),
            border = BorderStroke(2.dp, MaterialTheme.colorScheme.outline),
        ) { Text(stringResource(R.string.session_exit), style = MaterialTheme.typography.titleSmall) }
        Spacer(Modifier.weight(1f))
        ProgressDots(state)
    }
    Spacer(Modifier.height(12.dp))

    Column(
        modifier = Modifier
            .weight(1f)
            .widthIn(max = 640.dp)
            .verticalScroll(rememberScrollState()),
        verticalArrangement = Arrangement.spacedBy(16.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        ElevatedCard(
            colors = CardDefaults.elevatedCardColors(containerColor = Color.White),
            elevation = CardDefaults.elevatedCardElevation(defaultElevation = 3.dp),
            shape = RoundedCornerShape(28.dp),
            modifier = Modifier.fillMaxWidth(),
        ) {
            Column(
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.spacedBy(12.dp),
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(horizontal = 20.dp, vertical = 22.dp),
            ) {
                Text(
                    text = stringResource(R.string.session_exercise_of, state.index + 1, state.exercises.size),
                    style = MaterialTheme.typography.labelLarge,
                    color = MaterialTheme.colorScheme.onPrimaryContainer,
                    modifier = Modifier
                        .clip(RoundedCornerShape(50))
                        .background(MaterialTheme.colorScheme.primaryContainer)
                        .padding(horizontal = 14.dp, vertical = 6.dp),
                )
                Text(
                    text = exercise.prompt,
                    style = MaterialTheme.typography.headlineMedium,
                    color = Ink,
                    textAlign = TextAlign.Center,
                    modifier = Modifier.testTag("prompt"),
                )
            }
        }

        when {
            state.feedback != null -> FeedbackPanel(state.feedback, state.isLast, actions::onNext)
            state.error != null -> ErrorPanel(state.error, actions::onRetry)
            exercise.kind == AnswerKind.CHOICE -> Options(exercise, state.busy, actions::onChoose)
            else -> {
                AnswerBox(state.input)
                state.hint?.let { Hint(it) }
                Keypad(extra = state.extraKey, canSubmit = state.canSubmit, busy = state.busy, actions = actions)
            }
        }
        if (exercise.kind == AnswerKind.CHOICE && state.hint != null && state.feedback == null) {
            Hint(state.hint)
        }
    }
}

@Composable
private fun Hint(text: String) {
    Text(
        text,
        color = MaterialTheme.colorScheme.onSecondaryContainer,
        style = MaterialTheme.typography.titleSmall,
        textAlign = TextAlign.Center,
        modifier = Modifier
            .clip(RoundedCornerShape(16.dp))
            .background(MaterialTheme.colorScheme.secondaryContainer)
            .padding(horizontal = 16.dp, vertical = 10.dp),
    )
}

@Composable
private fun ProgressDots(state: SessionUiState) {
    Row(horizontalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.testTag("progress")) {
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
                    .border(2.dp, if (graded == null && i != state.index) MaterialTheme.colorScheme.outline else Color.Transparent, CircleShape),
            )
        }
    }
}

@Composable
private fun AnswerBox(input: String) {
    Box(
        modifier = Modifier
            .widthIn(min = 240.dp)
            .heightIn(min = 80.dp)
            .clip(RoundedCornerShape(24.dp))
            .background(Color.White)
            .border(3.dp, Grape, RoundedCornerShape(24.dp))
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
        Button(
            onClick = actions::onSubmit,
            enabled = canSubmit,
            colors = ButtonDefaults.buttonColors(containerColor = Mint, contentColor = Color.White),
            modifier = Modifier
                .widthIn(min = 248.dp)
                .height(68.dp)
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

private val KeySize = 76.dp

@Composable
private fun KeyButton(label: String, tag: String, color: Color, modifier: Modifier = Modifier, onClick: () -> Unit) {
    Button(
        onClick = onClick,
        shape = RoundedCornerShape(22.dp),
        colors = ButtonDefaults.buttonColors(containerColor = color, contentColor = Ink),
        elevation = ButtonDefaults.buttonElevation(defaultElevation = 2.dp, pressedElevation = 0.dp),
        modifier = modifier
            .size(KeySize)
            .testTag(tag),
    ) {
        Text(label, style = MaterialTheme.typography.headlineMedium)
    }
}

/** Each option has its own colour, like a quiz game: border in the colour, a light tint inside. */
private val OptionColors = listOf(
    Coral to Color(0xFFFFF1EE),
    Sky to Color(0xFFEEF6FF),
    Mint to Color(0xFFEAFAF4),
    Sunshine to Color(0xFFFFF8E3),
)

@Composable
private fun Options(exercise: Exercise, busy: Boolean, onChoose: (Int) -> Unit) {
    Column(verticalArrangement = Arrangement.spacedBy(12.dp), modifier = Modifier.widthIn(max = 420.dp)) {
        exercise.options.orEmpty().forEachIndexed { i, text ->
            val (border, tint) = OptionColors[i % OptionColors.size]
            OutlinedButton(
                onClick = { onChoose(i) },
                enabled = !busy,
                shape = RoundedCornerShape(22.dp),
                colors = ButtonDefaults.outlinedButtonColors(containerColor = tint, contentColor = Ink),
                border = BorderStroke(3.dp, border),
                modifier = Modifier
                    .fillMaxWidth()
                    .height(72.dp)
                    .testTag("option_$i"),
            ) {
                Text(text, style = MaterialTheme.typography.headlineMedium)
            }
        }
    }
}

@Composable
private fun FeedbackPanel(feedback: AnswerResult, isLast: Boolean, onNext: () -> Unit) {
    // The server's message already says "Certo!", "Quase!" or "Ainda não";
    // the colour and the picture carry the verdict at a glance.
    val colors = feedbackColors(feedback.outcome)
    val emoji = when (feedback.outcome) {
        Outcome.CORRECT -> "🎉"
        Outcome.NOT_SIMPLIFIED -> "💡"
        else -> "💪"
    }
    // The card pops in; a right answer bounces a little more.
    val scale = remember(feedback) { Animatable(0.8f) }
    LaunchedEffect(feedback) {
        val bounce = if (feedback.outcome == Outcome.CORRECT) Spring.DampingRatioHighBouncy else Spring.DampingRatioNoBouncy
        scale.animateTo(1f, spring(dampingRatio = bounce, stiffness = Spring.StiffnessMediumLow))
    }
    Row(
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(16.dp),
        modifier = Modifier
            .fillMaxWidth()
            .graphicsLayer {
                scaleX = scale.value
                scaleY = scale.value
            }
            .clip(RoundedCornerShape(28.dp))
            .background(colors.container)
            .border(3.dp, colors.accent, RoundedCornerShape(28.dp))
            .padding(20.dp)
            .testTag("feedback"),
    ) {
        Text(emoji, fontSize = 44.sp)
        Column(verticalArrangement = Arrangement.spacedBy(6.dp), modifier = Modifier.weight(1f)) {
            Text(feedback.message, style = MaterialTheme.typography.headlineSmall, color = colors.content)
            feedback.hint?.let { Text(it, style = MaterialTheme.typography.bodyLarge, color = colors.content) }
        }
    }
    PillButton(
        label = stringResource(if (isLast) R.string.session_see_result else R.string.session_next),
        color = Grape,
        modifier = Modifier.testTag("next"),
        onClick = onNext,
    )
}

@Composable
private fun ErrorPanel(message: String, onRetry: () -> Unit) {
    Text("📡", fontSize = 44.sp)
    Text(message, color = Ink, style = MaterialTheme.typography.titleMedium, textAlign = TextAlign.Center)
    PillButton(stringResource(R.string.retry), Grape, modifier = Modifier.testTag("retry"), onClick = onRetry)
}

@Composable
private fun PillButton(label: String, color: Color, modifier: Modifier = Modifier, onClick: () -> Unit) {
    Button(
        onClick = onClick,
        colors = ButtonDefaults.buttonColors(containerColor = color, contentColor = Color.White),
        modifier = modifier
            .widthIn(min = 248.dp)
            .height(64.dp),
    ) {
        Text(label, style = MaterialTheme.typography.titleLarge)
    }
}

@Composable
private fun SummaryContent(state: SessionUiState, actions: SessionActions) {
    val total = state.exercises.size
    val praise = when {
        state.correct == total -> R.string.summary_perfect
        state.correct * 2 >= total -> R.string.summary_good
        else -> R.string.summary_keep_going
    }
    val stars = when {
        state.correct == total -> 3
        state.correct * 2 >= total -> 2
        else -> 1 // finishing always earns a star
    }
    // The score counts up from 0, a small reward for finishing.
    var target by remember { mutableIntStateOf(0) }
    LaunchedEffect(state.correct) { target = state.correct }
    val shown by animateIntAsState(target, tween(durationMillis = 150 * state.correct.coerceAtLeast(1)), label = "score")
    Centered {
        Mascot(size = 112.dp, background = MaterialTheme.colorScheme.primaryContainer)
        Spacer(Modifier.height(16.dp))
        Stars(earned = stars)
        Spacer(Modifier.height(12.dp))
        Text(stringResource(praise), style = MaterialTheme.typography.headlineLarge, color = Grape, textAlign = TextAlign.Center)
        Spacer(Modifier.height(8.dp))
        Text(
            text = stringResource(R.string.summary_score, shown, total),
            style = MaterialTheme.typography.displaySmall,
            color = Ink,
            modifier = Modifier.testTag("score"),
        )
        if (state.almost > 0) {
            Spacer(Modifier.height(8.dp))
            Hint(stringResource(R.string.summary_almost, state.almost))
        }
        Spacer(Modifier.height(32.dp))
        PillButton(stringResource(R.string.summary_again), Grape, modifier = Modifier.testTag("again"), onClick = actions::onAgain)
        Spacer(Modifier.height(12.dp))
        OutlinedButton(
            onClick = actions::onExit,
            colors = ButtonDefaults.outlinedButtonColors(containerColor = Color.White, contentColor = Ink),
            border = BorderStroke(2.dp, MaterialTheme.colorScheme.outline),
            modifier = Modifier
                .widthIn(min = 248.dp)
                .height(56.dp),
        ) {
            Text(stringResource(R.string.summary_back_to_topics), style = MaterialTheme.typography.titleMedium)
        }
    }
}

/** Three stars; the earned ones pop in one after another, the rest stay faint. */
@Composable
private fun Stars(earned: Int) {
    Row(horizontalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.testTag("stars")) {
        repeat(3) { i ->
            val scale = remember { Animatable(if (i < earned) 0f else 1f) }
            LaunchedEffect(earned) {
                if (i < earned) {
                    kotlinx.coroutines.delay(250L * i)
                    scale.animateTo(1f, spring(dampingRatio = Spring.DampingRatioHighBouncy, stiffness = Spring.StiffnessLow))
                }
            }
            Text(
                "⭐",
                fontSize = if (i == 1) 60.sp else 48.sp,
                modifier = Modifier.graphicsLayer {
                    scaleX = scale.value
                    scaleY = scale.value
                    alpha = if (i < earned) 1f else 0.2f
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
