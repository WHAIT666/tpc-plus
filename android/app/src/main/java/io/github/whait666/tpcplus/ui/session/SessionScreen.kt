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
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import io.github.whait666.tpcplus.R
import io.github.whait666.tpcplus.data.api.AnswerKind
import io.github.whait666.tpcplus.data.api.AnswerResult
import io.github.whait666.tpcplus.data.api.Exercise
import io.github.whait666.tpcplus.data.api.Outcome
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

@Composable
fun SessionScreen(state: SessionUiState, actions: SessionActions) {
    BackHandler(onBack = actions::onExit)
    Scaffold { padding ->
        Column(
            modifier = Modifier
                .fillMaxSize()
                .padding(padding)
                .padding(horizontal = 24.dp, vertical = 16.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            when (state.phase) {
                Phase.LOADING, Phase.UNPAIRED -> Centered { CircularProgressIndicator() }
                Phase.FAILED -> Centered {
                    Text(state.error.orEmpty(), style = MaterialTheme.typography.titleMedium, textAlign = TextAlign.Center)
                    Spacer(Modifier.height(16.dp))
                    Button(onClick = actions::onExit) { Text(stringResource(R.string.session_back)) }
                }
                Phase.EXERCISE -> ExerciseContent(state, actions)
                Phase.SUMMARY -> SummaryContent(state, actions)
            }
        }
    }
}

@Composable
private fun Centered(content: @Composable () -> Unit) {
    Column(
        modifier = Modifier.fillMaxSize(),
        verticalArrangement = Arrangement.Center,
        horizontalAlignment = Alignment.CenterHorizontally,
    ) { content() }
}

@Composable
private fun ColumnScope.ExerciseContent(state: SessionUiState, actions: SessionActions) {
    val exercise = state.exercise ?: return

    Row(modifier = Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
        TextButton(onClick = actions::onExit) { Text(stringResource(R.string.session_exit)) }
        Spacer(Modifier.weight(1f))
        ProgressDots(state)
    }

    Column(
        modifier = Modifier
            .weight(1f)
            .widthIn(max = 640.dp)
            .verticalScroll(rememberScrollState()),
        verticalArrangement = Arrangement.spacedBy(16.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Text(
            text = stringResource(R.string.session_exercise_of, state.index + 1, state.exercises.size),
            style = MaterialTheme.typography.labelLarge,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        Text(
            text = exercise.prompt,
            style = MaterialTheme.typography.headlineMedium,
            textAlign = TextAlign.Center,
            modifier = Modifier.testTag("prompt"),
        )

        when {
            state.feedback != null -> FeedbackPanel(state.feedback, state.isLast, actions::onNext)
            state.error != null -> ErrorPanel(state.error, actions::onRetry)
            exercise.kind == AnswerKind.CHOICE -> Options(exercise, state.busy, actions::onChoose)
            else -> {
                AnswerBox(state.input)
                state.hint?.let { Text(it, color = MaterialTheme.colorScheme.error, textAlign = TextAlign.Center) }
                Keypad(extra = state.extraKey, canSubmit = state.canSubmit, busy = state.busy, actions = actions)
            }
        }
        if (exercise.kind == AnswerKind.CHOICE && state.hint != null && state.feedback == null) {
            Text(state.hint, color = MaterialTheme.colorScheme.error, textAlign = TextAlign.Center)
        }
    }
}

@Composable
private fun ProgressDots(state: SessionUiState) {
    Row(horizontalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.testTag("progress")) {
        state.outcomes.forEachIndexed { i, outcome ->
            val graded = outcome?.takeIf { it != Outcome.INVALID_INPUT }
            val target = when {
                graded != null -> feedbackColors(graded).accent
                i == state.index -> MaterialTheme.colorScheme.primary
                else -> MaterialTheme.colorScheme.surfaceVariant
            }
            val color by animateColorAsState(target, tween(400), label = "dot")
            Box(
                Modifier
                    .size(16.dp)
                    .background(color, CircleShape),
            )
        }
    }
}

@Composable
private fun AnswerBox(input: String) {
    Box(
        modifier = Modifier
            .widthIn(min = 220.dp)
            .heightIn(min = 72.dp)
            .border(2.dp, MaterialTheme.colorScheme.primary, RoundedCornerShape(16.dp))
            .padding(horizontal = 24.dp, vertical = 12.dp)
            .testTag("answer"),
        contentAlignment = Alignment.Center,
    ) {
        Text(
            text = input.ifEmpty { " " },
            style = MaterialTheme.typography.displaySmall.copy(fontFamily = FontFamily.Monospace),
        )
    }
}

@Composable
private fun Keypad(extra: Key?, canSubmit: Boolean, busy: Boolean, actions: SessionActions) {
    val rows = listOf("123", "456", "789")
    Column(verticalArrangement = Arrangement.spacedBy(10.dp), horizontalAlignment = Alignment.CenterHorizontally) {
        rows.forEach { row ->
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                row.forEach { d -> KeyButton(d.toString(), "key_$d") { actions.onKey(Key.Digit(d)) } }
            }
        }
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            when (extra) {
                Key.Slash -> KeyButton("/", "key_slash") { actions.onKey(Key.Slash) }
                Key.Comma -> KeyButton(",", "key_comma") { actions.onKey(Key.Comma) }
                else -> Spacer(Modifier.size(KeySize))
            }
            KeyButton("0", "key_0") { actions.onKey(Key.Digit('0')) }
            val deleteLabel = stringResource(R.string.session_delete)
            KeyButton("⌫", "key_delete", Modifier.semantics { contentDescription = deleteLabel }) { actions.onKey(Key.Delete) }
        }
        Button(
            onClick = actions::onSubmit,
            enabled = canSubmit,
            modifier = Modifier
                .widthIn(min = 236.dp)
                .height(64.dp)
                .testTag("submit"),
        ) {
            if (busy) {
                CircularProgressIndicator(Modifier.size(24.dp), strokeWidth = 3.dp, color = MaterialTheme.colorScheme.onPrimary)
            } else {
                Text(stringResource(R.string.session_submit), style = MaterialTheme.typography.titleLarge)
            }
        }
    }
}

private val KeySize = 72.dp

@Composable
private fun KeyButton(label: String, tag: String, modifier: Modifier = Modifier, onClick: () -> Unit) {
    FilledTonalButton(
        onClick = onClick,
        shape = RoundedCornerShape(16.dp),
        modifier = modifier
            .size(KeySize)
            .testTag(tag),
    ) {
        Text(label, style = MaterialTheme.typography.headlineSmall, fontWeight = FontWeight.SemiBold)
    }
}

@Composable
private fun Options(exercise: Exercise, busy: Boolean, onChoose: (Int) -> Unit) {
    Column(verticalArrangement = Arrangement.spacedBy(12.dp), modifier = Modifier.widthIn(max = 420.dp)) {
        exercise.options.orEmpty().forEachIndexed { i, text ->
            OutlinedButton(
                onClick = { onChoose(i) },
                enabled = !busy,
                shape = RoundedCornerShape(16.dp),
                modifier = Modifier
                    .fillMaxWidth()
                    .height(64.dp)
                    .testTag("option_$i"),
            ) {
                Text(text, style = MaterialTheme.typography.headlineSmall.copy(fontFamily = FontFamily.Monospace))
            }
        }
    }
}

@Composable
private fun FeedbackPanel(feedback: AnswerResult, isLast: Boolean, onNext: () -> Unit) {
    // The server's message already says "Certo!", "Quase!" or "Ainda não";
    // the colour carries the verdict at a glance.
    val colors = feedbackColors(feedback.outcome)
    // The card pops in; a correct answer bounces a little more.
    val scale = remember(feedback) { Animatable(0.85f) }
    LaunchedEffect(feedback) {
        val bounce = if (feedback.outcome == Outcome.CORRECT) Spring.DampingRatioMediumBouncy else Spring.DampingRatioNoBouncy
        scale.animateTo(1f, spring(dampingRatio = bounce, stiffness = Spring.StiffnessMediumLow))
    }
    Card(
        colors = CardDefaults.cardColors(containerColor = colors.container, contentColor = colors.content),
        modifier = Modifier
            .fillMaxWidth()
            .graphicsLayer {
                scaleX = scale.value
                scaleY = scale.value
            }
            .testTag("feedback"),
    ) {
        Column(Modifier.padding(24.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Text(feedback.message, style = MaterialTheme.typography.headlineSmall, fontWeight = FontWeight.SemiBold)
            feedback.hint?.let { Text(it, style = MaterialTheme.typography.bodyLarge) }
        }
    }
    Button(
        onClick = onNext,
        modifier = Modifier
            .widthIn(min = 236.dp)
            .height(64.dp)
            .testTag("next"),
    ) {
        Text(
            stringResource(if (isLast) R.string.session_see_result else R.string.session_next),
            style = MaterialTheme.typography.titleLarge,
        )
    }
}

@Composable
private fun ErrorPanel(message: String, onRetry: () -> Unit) {
    Text(message, color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.titleMedium, textAlign = TextAlign.Center)
    Button(onClick = onRetry, modifier = Modifier.testTag("retry")) { Text(stringResource(R.string.retry)) }
}

@Composable
private fun SummaryContent(state: SessionUiState, actions: SessionActions) {
    val total = state.exercises.size
    val praise = when {
        state.correct == total -> R.string.summary_perfect
        state.correct * 2 >= total -> R.string.summary_good
        else -> R.string.summary_keep_going
    }
    // The score counts up from 0, a small reward for finishing.
    var target by remember { mutableIntStateOf(0) }
    LaunchedEffect(state.correct) { target = state.correct }
    val shown by animateIntAsState(target, tween(durationMillis = 150 * state.correct.coerceAtLeast(1)), label = "score")
    Centered {
        Text(stringResource(praise), style = MaterialTheme.typography.headlineMedium, color = MaterialTheme.colorScheme.primary)
        Spacer(Modifier.height(12.dp))
        Text(
            text = stringResource(R.string.summary_score, shown, total),
            style = MaterialTheme.typography.displaySmall,
            modifier = Modifier.testTag("score"),
        )
        if (state.almost > 0) {
            Text(stringResource(R.string.summary_almost, state.almost), style = MaterialTheme.typography.titleMedium)
        }
        Spacer(Modifier.height(32.dp))
        Button(onClick = actions::onAgain, modifier = Modifier.widthIn(min = 236.dp).height(64.dp).testTag("again")) {
            Text(stringResource(R.string.summary_again), style = MaterialTheme.typography.titleLarge)
        }
        Spacer(Modifier.height(12.dp))
        OutlinedButton(
            onClick = actions::onExit,
            colors = ButtonDefaults.outlinedButtonColors(),
            modifier = Modifier.widthIn(min = 236.dp).height(56.dp),
        ) {
            Text(stringResource(R.string.summary_back_to_topics))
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

@Preview(showBackground = true, widthDp = 800, heightDp = 1280)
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

@Preview(showBackground = true, widthDp = 800, heightDp = 1280)
@Composable
private fun ChoicePreview() {
    TpcPlusTheme {
        SessionScreen(
            state = SessionUiState(
                phase = Phase.EXERCISE,
                exercises = List(5) { Exercise("r$it", "Qual destas frações é equivalente a 3/5?", AnswerKind.CHOICE, listOf("6/10", "5/7", "6/5", "5/3")) },
                outcomes = List(5) { null },
            ),
            actions = PreviewActions,
        )
    }
}
