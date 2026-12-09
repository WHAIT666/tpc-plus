package io.github.whait666.tpcplus.ui.theme

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.drawscope.rotate
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.unit.dp
import kotlin.math.sin
import kotlin.random.Random

private val ConfettiColors = listOf(Grape, Bubblegum, Coral, Mint, Sky, Sunshine)

private class Piece(
    val x: Float, // 0..1 across the width
    val delay: Float, // 0..0.3 of the animation
    val speed: Float,
    val sway: Float,
    val spin: Float,
    val size: Float,
    val colorIndex: Int,
)

/**
 * A burst of confetti that falls once over the screen when [key] changes:
 * a reward for a right answer or a good score. It runs once and stops,
 * draws only, and never blocks a tap.
 */
@Composable
fun Confetti(key: Any, modifier: Modifier = Modifier, pieces: Int = 70, durationMillis: Int = 2200) {
    val progress = remember(key) { Animatable(0f) }
    val shapes = remember(key) {
        val random = Random(key.hashCode())
        List(pieces) {
            Piece(
                x = random.nextFloat(),
                delay = random.nextFloat() * 0.3f,
                speed = 0.8f + random.nextFloat() * 0.6f,
                sway = 10f + random.nextFloat() * 30f,
                spin = 180f + random.nextFloat() * 540f,
                size = 8f + random.nextFloat() * 10f,
                colorIndex = random.nextInt(ConfettiColors.size),
            )
        }
    }
    LaunchedEffect(key) { progress.animateTo(1f, tween(durationMillis, easing = LinearEasing)) }

    Canvas(modifier.testTag("confetti")) {
        val t = progress.value
        if (t >= 1f) return@Canvas
        shapes.forEach { p ->
            val local = ((t - p.delay) / (1f - p.delay)).coerceIn(0f, 1f)
            if (local <= 0f) return@forEach
            val y = -40f + local * p.speed * (size.height + 80f)
            val x = p.x * size.width + sin(local * 12f + p.x * 6f) * p.sway
            val w = p.size.dp.toPx() / 2f
            rotate(degrees = local * p.spin, pivot = Offset(x, y)) {
                drawRect(
                    color = ConfettiColors[p.colorIndex].copy(alpha = 1f - local * 0.4f),
                    topLeft = Offset(x - w / 2, y - w),
                    size = Size(w, w * 2f),
                )
            }
        }
    }
}
