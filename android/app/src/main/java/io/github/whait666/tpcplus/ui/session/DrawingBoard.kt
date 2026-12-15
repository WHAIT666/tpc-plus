package io.github.whait666.tpcplus.ui.session

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import io.github.whait666.tpcplus.R
import io.github.whait666.tpcplus.ui.theme.ChunkyButton
import io.github.whait666.tpcplus.ui.theme.Ink

/**
 * A white board for working things out with a finger or a pen. The drawing
 * lives on this screen only: it is not saved and not sent anywhere.
 */
@Composable
internal fun DrawingBoard(modifier: Modifier = Modifier) {
    val strokes = remember { mutableStateListOf<List<Offset>>() }
    val shape = RoundedCornerShape(24.dp)
    Column(
        verticalArrangement = Arrangement.spacedBy(8.dp),
        horizontalAlignment = Alignment.End,
        modifier = modifier.fillMaxWidth(),
    ) {
        Box(
            contentAlignment = Alignment.Center,
            modifier = Modifier
                .fillMaxWidth()
                .height(300.dp)
                .clip(shape)
                .background(Color.White)
                .border(3.dp, Ink, shape)
                .testTag("board"),
        ) {
            if (strokes.isEmpty()) {
                Text(stringResource(R.string.board_empty), style = MaterialTheme.typography.titleMedium, color = Ink.copy(alpha = 0.35f))
            }
            Canvas(
                Modifier
                    .fillMaxSize()
                    .pointerInput(Unit) {
                        awaitEachGesture {
                            // Consumed from the first touch, so writing never scrolls the page.
                            val down = awaitFirstDown()
                            down.consume()
                            val n = strokes.size
                            strokes.add(listOf(down.position))
                            while (true) {
                                val change = awaitPointerEvent().changes.firstOrNull { it.id == down.id } ?: break
                                change.consume()
                                if (!change.pressed) break
                                if (n < strokes.size) strokes[n] = strokes[n] + change.position
                            }
                        }
                    },
            ) {
                val width = 4.dp.toPx()
                strokes.forEach { points ->
                    if (points.size == 1) {
                        drawCircle(Ink, width / 2, points[0])
                    } else {
                        val path = Path().apply {
                            moveTo(points[0].x, points[0].y)
                            points.drop(1).forEach { lineTo(it.x, it.y) }
                        }
                        drawPath(path, Ink, style = Stroke(width, cap = StrokeCap.Round, join = StrokeJoin.Round))
                    }
                }
            }
        }
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            BoardButton(stringResource(R.string.board_undo), "board_undo", strokes.isNotEmpty()) { strokes.removeAt(strokes.lastIndex) }
            BoardButton(stringResource(R.string.board_clear), "board_clear", strokes.isNotEmpty()) { strokes.clear() }
        }
    }
}

@Composable
private fun BoardButton(label: String, tag: String, enabled: Boolean, onClick: () -> Unit) {
    ChunkyButton(
        onClick = onClick,
        enabled = enabled,
        color = Color.White,
        contentColor = Ink,
        gloss = false,
        depth = 3.dp,
        contentPadding = 14.dp,
        modifier = Modifier.testTag(tag),
    ) { Text(label, style = MaterialTheme.typography.titleSmall) }
}
