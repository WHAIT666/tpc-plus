package io.github.whait666.tpcplus.ui.session

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.unit.dp
import io.github.whait666.tpcplus.data.api.FractionBar
import io.github.whait666.tpcplus.ui.theme.Coral
import io.github.whait666.tpcplus.ui.theme.Ink
import io.github.whait666.tpcplus.ui.theme.Mint

private val TakenAway = Color(0xFFFFE3DF)

/**
 * Fractions as bars of the same length, one under the other. Parts of
 * different sizes show at a glance why they cannot be subtracted yet;
 * crossed parts show what subtracting takes away.
 */
@Composable
internal fun FractionBars(bars: List<FractionBar>, modifier: Modifier = Modifier) {
    val card = RoundedCornerShape(20.dp)
    Column(
        verticalArrangement = Arrangement.spacedBy(12.dp),
        modifier = modifier
            .padding(top = 4.dp)
            .fillMaxWidth()
            .clip(card)
            .background(Color.White)
            .border(2.dp, Ink, card)
            .padding(16.dp)
            .testTag("bars"),
    ) {
        bars.forEach { bar ->
            Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Text(bar.label, style = MaterialTheme.typography.titleMedium, color = Ink)
                Bar(bar)
            }
        }
    }
}

@Composable
private fun Bar(bar: FractionBar) {
    val shape = RoundedCornerShape(10.dp)
    // The label above says the same in numbers, so the drawing needs no description.
    Canvas(
        modifier = Modifier
            .fillMaxWidth()
            .height(40.dp)
            .clip(shape)
            .background(Color.White)
            .border(2.5.dp, Ink, shape),
    ) {
        val part = size.width / bar.parts
        val firstCrossed = bar.filled - bar.crossed
        repeat(bar.filled) { i ->
            val left = i * part
            val crossed = i >= firstCrossed
            drawRect(if (crossed) TakenAway else Mint, Offset(left, 0f), Size(part, size.height))
            if (crossed) {
                val inset = minOf(part, size.height) * 0.24f
                val centre = Offset(left + part / 2, size.height / 2)
                val arm = minOf(part, size.height) / 2 - inset / 2
                val stroke = 3.dp.toPx()
                drawLine(Coral, centre - Offset(arm, arm), centre + Offset(arm, arm), stroke, StrokeCap.Round)
                drawLine(Coral, centre + Offset(-arm, arm), centre + Offset(arm, -arm), stroke, StrokeCap.Round)
            }
        }
        for (i in 1 until bar.parts) {
            drawLine(Ink, Offset(i * part, 0f), Offset(i * part, size.height), 1.5.dp.toPx())
        }
    }
}
