package io.github.whait666.tpcplus.ui.session

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.unit.dp
import io.github.whait666.tpcplus.R
import io.github.whait666.tpcplus.ui.theme.ChunkyButton
import io.github.whait666.tpcplus.ui.theme.Grape
import io.github.whait666.tpcplus.ui.theme.Ink

private val AskCard = Color(0xFFEDE4FF)

/**
 * Her own questions about the exercise, answered by a language model
 * (ADR-029). It always says that an AI writes the replies. She types, or
 * dictates with the keyboard's microphone.
 */
@Composable
internal fun AskPanel(ask: Ask, actions: SessionActions) {
    if (!ask.open) {
        ChunkyButton(
            onClick = actions::onAsk,
            color = Color.White,
            contentColor = Grape,
            gloss = false,
            depth = 3.dp,
            modifier = Modifier.testTag("ask_open"),
        ) { Text(stringResource(R.string.ask_open), style = MaterialTheme.typography.titleSmall) }
        return
    }
    val shape = RoundedCornerShape(28.dp)
    Column(
        verticalArrangement = Arrangement.spacedBy(10.dp),
        modifier = Modifier
            .fillMaxWidth()
            .clip(shape)
            .background(AskCard)
            .border(3.dp, Ink, shape)
            .padding(18.dp)
            .testTag("ask"),
    ) {
        ask.turns.forEach { (question, reply) ->
            Text(question, style = MaterialTheme.typography.titleSmall, color = Grape)
            Text(reply, style = MaterialTheme.typography.bodyLarge, color = Ink)
        }
        val field = RoundedCornerShape(18.dp)
        BasicTextField(
            value = ask.draft,
            onValueChange = actions::onAskText,
            enabled = !ask.waiting,
            textStyle = MaterialTheme.typography.bodyLarge.copy(color = Ink),
            cursorBrush = SolidColor(Grape),
            keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences, imeAction = ImeAction.Send),
            keyboardActions = KeyboardActions(onSend = { actions.onAskSend() }),
            minLines = 2,
            maxLines = 5,
            modifier = Modifier
                .fillMaxWidth()
                .testTag("ask_text"),
            decorationBox = { text ->
                Box(
                    Modifier
                        .clip(field)
                        .background(Color.White)
                        .border(2.dp, Ink, field)
                        .padding(14.dp),
                ) {
                    if (ask.draft.isEmpty()) {
                        Text(stringResource(R.string.ask_hint), style = MaterialTheme.typography.bodyLarge, color = Ink.copy(alpha = 0.45f))
                    }
                    text()
                }
            },
        )
        ask.error?.let { Text(it, style = MaterialTheme.typography.titleSmall, color = Ink, modifier = Modifier.testTag("ask_error")) }
        ChunkyButton(
            onClick = actions::onAskSend,
            enabled = ask.canSend,
            color = Grape,
            depth = 4.dp,
            modifier = Modifier
                .align(Alignment.CenterHorizontally)
                .testTag("ask_send"),
        ) {
            if (ask.waiting) {
                CircularProgressIndicator(Modifier.size(22.dp), strokeWidth = 3.dp, color = Grape)
            } else {
                Text(stringResource(R.string.ask_send), style = MaterialTheme.typography.titleMedium)
            }
        }
        Text(stringResource(R.string.ask_about), style = MaterialTheme.typography.bodySmall, color = Ink)
        ChunkyButton(
            onClick = actions::onAsk,
            color = Color.White,
            contentColor = Ink,
            gloss = false,
            depth = 3.dp,
            contentPadding = 14.dp,
            modifier = Modifier
                .align(Alignment.CenterHorizontally)
                .testTag("ask_close"),
        ) { Text(stringResource(R.string.ask_close), style = MaterialTheme.typography.titleSmall) }
    }
}
