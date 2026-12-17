package io.github.whait666.tpcplus.ui.theme

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.drawscope.DrawScope
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.drawscope.withTransform
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import kotlin.math.cos
import kotlin.math.sin

// Small pictures drawn in the friends' style (outlined, flat colour), so
// they look the same on every tablet instead of depending on its emoji.

private const val ICON_LINE = 3.2f

/** Draws on a 100×100 grid scaled to the canvas. */
@Composable
private fun Icon100(size: Dp, modifier: Modifier = Modifier, draw: DrawScope.() -> Unit) {
    Canvas(modifier.size(size)) {
        val u = this.size.minDimension / 100f
        withTransform({ scale(u, u, pivot = Offset.Zero) }) { draw() }
    }
}

/** The picture of a topic. */
@Composable
fun TopicIcon(skillId: String, size: Dp, modifier: Modifier = Modifier) {
    when (skillId) {
        "mat.fracoes_equivalentes" -> Icon100(size, modifier) { pie() }
        "mat.fracoes_somar_subtrair" -> Icon100(size, modifier) { plusMinus() }
        "mat.fracao_de_quantidade" -> Icon100(size, modifier) { chocolate() }
        "mat.comparar_fracoes" -> Icon100(size, modifier) { compare() }
        "mat.arredondar" -> Icon100(size, modifier) { round() }
        else -> StarIcon(size, modifier)
    }
}

/** A pie cut in six, one slice pulled out: fractions you can see. */
private fun DrawScope.pie() {
    val c = Offset(46f, 54f)
    val r = 36f
    drawArc(Coral, -60f, 300f, useCenter = true, topLeft = c - Offset(r, r), size = Size(r * 2, r * 2))
    drawArc(Ink, -60f, 300f, useCenter = true, topLeft = c - Offset(r, r), size = Size(r * 2, r * 2), style = Stroke(ICON_LINE, join = StrokeJoin.Round))
    // Slice lines.
    listOf(0f, 60f, 120f, 180f).forEach { deg ->
        val a = Math.toRadians(deg.toDouble())
        drawLine(Ink, c, c + Offset((r * cos(a)).toFloat(), (r * sin(a)).toFloat()), strokeWidth = 2f)
    }
    // Pepperoni.
    listOf(Offset(30f, 44f), Offset(48f, 74f), Offset(28f, 66f), Offset(62f, 64f)).forEach { drawCircle(Color(0xFFD93B2B), 4.2f, it) }
    // The slice taken out.
    val o = Offset(8f, -8f)
    drawArc(Sunshine, -60f, 60f, useCenter = true, topLeft = c + o - Offset(r, r), size = Size(r * 2, r * 2))
    drawArc(Ink, -60f, 60f, useCenter = true, topLeft = c + o - Offset(r, r), size = Size(r * 2, r * 2), style = Stroke(ICON_LINE, join = StrokeJoin.Round))
}

/** A plus tile and a minus tile. */
private fun DrawScope.plusMinus() {
    fun tile(x: Float, y: Float, s: Float, color: Color) {
        drawRoundRect(color, Offset(x, y), Size(s, s), CornerRadius(12f))
        drawRoundRect(Ink, Offset(x, y), Size(s, s), CornerRadius(12f), style = Stroke(ICON_LINE))
    }
    tile(10f, 10f, 52f, Sky)
    drawLine(Color.White, Offset(24f, 36f), Offset(48f, 36f), strokeWidth = 9f, cap = StrokeCap.Round)
    drawLine(Color.White, Offset(36f, 24f), Offset(36f, 48f), strokeWidth = 9f, cap = StrokeCap.Round)
    tile(44f, 44f, 46f, Mint)
    drawLine(Color.White, Offset(56f, 67f), Offset(78f, 67f), strokeWidth = 9f, cap = StrokeCap.Round)
}

/** A chocolate bar with one square broken off. */
private fun DrawScope.chocolate() {
    val brown = Color(0xFF8B5A3C)
    val light = Color(0xFFA9714E)
    val bar = Path().apply {
        moveTo(14f, 22f); lineTo(80f, 22f); lineTo(80f, 62f); lineTo(58f, 62f); lineTo(58f, 84f); lineTo(14f, 84f); close()
    }
    drawPath(bar, brown)
    for (col in 0..2) for (row in 0..2) {
        if (col == 2 && row == 2) continue
        drawRoundRect(light, Offset(19f + col * 21f, 27f + row * 19.5f), Size(15f, 13.5f), CornerRadius(3f))
    }
    drawPath(bar, Ink, style = Stroke(ICON_LINE, join = StrokeJoin.Round))
    // The loose square.
    drawRoundRect(brown, Offset(66f, 70f), Size(20f, 18f), CornerRadius(4f))
    drawRoundRect(light, Offset(69.5f, 73f), Size(13f, 12f), CornerRadius(3f))
    drawRoundRect(Ink, Offset(66f, 70f), Size(20f, 18f), CornerRadius(4f), style = Stroke(ICON_LINE))
}

/** A short tower and a tall one: which is bigger? */
private fun DrawScope.compare() {
    fun tower(x: Float, blocks: Int, color: Color) {
        for (i in 0 until blocks) {
            val at = Offset(x, 70f - i * 19f)
            drawRoundRect(color, at, Size(32f, 18f), CornerRadius(5f))
            drawRoundRect(Ink, at, Size(32f, 18f), CornerRadius(5f), style = Stroke(ICON_LINE))
        }
    }
    tower(12f, 2, Sunshine)
    tower(56f, 4, Bubblegum)
}

/** A number line with a ball hopping to the nearest mark. */
private fun DrawScope.round() {
    drawLine(Ink, Offset(8f, 76f), Offset(92f, 76f), strokeWidth = 5f, cap = StrokeCap.Round)
    listOf(18f, 50f, 82f).forEach { drawLine(Ink, Offset(it, 66f), Offset(it, 86f), strokeWidth = 5f, cap = StrokeCap.Round) }
    val hop = Path().apply { moveTo(40f, 52f); quadraticTo(60f, 8f, 80f, 44f) }
    drawPath(hop, Grape, style = Stroke(5f, cap = StrokeCap.Round))
    val tip = Path().apply { moveTo(82f, 58f); lineTo(69f, 45f); lineTo(88f, 39f); close() }
    drawPath(tip, Grape)
    drawCircle(Sunshine, 11f, Offset(36f, 58f))
    drawCircle(Ink, 11f, Offset(36f, 58f), style = Stroke(ICON_LINE))
}

/** A chubby star; a faint one when not earned. */
@Composable
fun StarIcon(size: Dp, modifier: Modifier = Modifier, earned: Boolean = true) {
    Icon100(size, modifier) {
        val p = Path()
        for (i in 0 until 10) {
            val r = if (i % 2 == 0) 46f else 22f
            val a = Math.toRadians((-90 + i * 36).toDouble())
            val pt = Offset(50f + (r * cos(a)).toFloat(), 54f + (r * sin(a)).toFloat())
            if (i == 0) p.moveTo(pt.x, pt.y) else p.lineTo(pt.x, pt.y)
        }
        p.close()
        drawPath(p, if (earned) Sunshine else Color(0xFFE9E3F3))
        drawPath(p, if (earned) Ink else Color(0xFFD5CCE6), style = Stroke(5f, join = StrokeJoin.Round))
        if (earned) drawCircle(Color.White.copy(alpha = 0.6f), 5f, Offset(40f, 40f))
    }
}

/** A wrapped present: the update. */
@Composable
fun GiftIcon(size: Dp, modifier: Modifier = Modifier) {
    Icon100(size, modifier) {
        drawRoundRect(Bubblegum, Offset(14f, 44f), Size(72f, 46f), CornerRadius(8f))
        drawRoundRect(Ink, Offset(14f, 44f), Size(72f, 46f), CornerRadius(8f), style = Stroke(ICON_LINE))
        drawRoundRect(Coral, Offset(8f, 30f), Size(84f, 18f), CornerRadius(7f))
        drawRoundRect(Ink, Offset(8f, 30f), Size(84f, 18f), CornerRadius(7f), style = Stroke(ICON_LINE))
        drawRect(Sunshine, Offset(43f, 30f), Size(14f, 60f))
        drawLine(Ink, Offset(43f, 30f), Offset(43f, 90f), strokeWidth = 2f)
        drawLine(Ink, Offset(57f, 30f), Offset(57f, 90f), strokeWidth = 2f)
        // Bow.
        listOf(false, true).forEach { right ->
            val bow = Path().apply {
                moveTo(50f, 30f)
                cubicTo(if (right) 70f else 30f, 6f, if (right) 82f else 18f, 26f, 50f, 30f)
            }
            drawPath(bow, Sunshine)
            drawPath(bow, Ink, style = Stroke(ICON_LINE, join = StrokeJoin.Round))
        }
    }
}

/** A padlock, closed on a locked level or open when one unlocks. */
@Composable
fun LockIcon(size: Dp, modifier: Modifier = Modifier, open: Boolean = false, body: Color = Sunshine) {
    Icon100(size, modifier) {
        val shackle = Path().apply {
            val lift = if (open) 14f else 0f
            moveTo(30f, 46f - lift)
            lineTo(30f, 32f - lift)
            cubicTo(30f, 6f - lift, 70f, 6f - lift, 70f, 32f - lift)
            lineTo(70f, if (open) 26f else 46f)
        }
        drawPath(shackle, Ink, style = Stroke(9f, cap = StrokeCap.Round))
        drawRoundRect(body, Offset(18f, 44f), Size(64f, 48f), CornerRadius(12f))
        drawRoundRect(Ink, Offset(18f, 44f), Size(64f, 48f), CornerRadius(12f), style = Stroke(ICON_LINE))
        drawCircle(Ink, 6f, Offset(50f, 64f))
        drawLine(Ink, Offset(50f, 66f), Offset(50f, 78f), strokeWidth = 5f, cap = StrokeCap.Round)
    }
}

/** A small calendar: the button to the calendar screen. */
@Composable
fun CalendarIcon(size: Dp, modifier: Modifier = Modifier) {
    Icon100(size, modifier) {
        drawRoundRect(Color.White, Offset(10f, 16f), Size(80f, 74f), CornerRadius(14f))
        drawRoundRect(Coral, Offset(10f, 16f), Size(80f, 24f), CornerRadius(14f))
        drawRect(Coral, Offset(10f, 30f), Size(80f, 10f))
        for (row in 0..1) for (col in 0..2) {
            val c = if (row == 1 && col == 2) Sunshine else Color(0xFFE6E0F0)
            drawRoundRect(c, Offset(20f + col * 22f, 48f + row * 18f), Size(16f, 12f), CornerRadius(3f))
        }
        drawRoundRect(Ink, Offset(10f, 16f), Size(80f, 74f), CornerRadius(14f), style = Stroke(ICON_LINE))
        listOf(32f, 68f).forEach { x -> drawLine(Ink, Offset(x, 8f), Offset(x, 24f), strokeWidth = 6f, cap = StrokeCap.Round) }
    }
}

/** A calendar page showing how many days are left. */
@Composable
fun CountdownIcon(daysLeft: Int, size: Dp, modifier: Modifier = Modifier) {
    val shape = RoundedCornerShape(size * 0.22f)
    Column(
        horizontalAlignment = Alignment.CenterHorizontally,
        modifier = modifier
            .size(size)
            .clip(shape)
            .background(Color.White)
            .border(2.5.dp, Ink, shape),
    ) {
        Box(
            Modifier
                .fillMaxWidth()
                .height(size * 0.28f)
                .background(Coral),
        )
        Box(Modifier.fillMaxWidth().weight(1f), contentAlignment = Alignment.Center) {
            Text(
                daysLeft.toString(),
                color = Ink,
                fontFamily = Nunito,
                fontWeight = FontWeight.Black,
                fontSize = (size.value * 0.42f).sp,
            )
        }
    }
}
