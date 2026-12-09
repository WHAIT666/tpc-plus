package io.github.whait666.tpcplus.ui.friend

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.drawscope.DrawScope
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.drawscope.clipPath
import androidx.compose.ui.graphics.drawscope.rotate
import androidx.compose.ui.graphics.drawscope.withTransform
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp

/** Who studies with her. Each one is drawn here, in code, so it stays sharp and can move. */
enum class Species { FOX, PANDA, AXOLOTL, PENGUIN }

/** How the friend feels: every state of the app has one. */
enum class Mood { HAPPY, THINKING, CHEERING, ENCOURAGING, SLEEPY }

private val Outline = Color(0xFF2E2350)
private val Blush = Color(0xFFFF7FA8)
private val Mouth = Color(0xFF8A1F3D)
private val Tongue = Color(0xFFFF8FA3)

/** Colours and features of one species on the shared rig. */
private data class Look(
    val body: Color,
    val limbs: Color,
    val patch: Color,
    val accent: Color,
)

private fun lookOf(species: Species) = when (species) {
    Species.FOX -> Look(body = Color(0xFFFF8A3D), limbs = Color(0xFFFF8A3D), patch = Color(0xFFFFF4E8), accent = Color(0xFFFFC9A3))
    Species.PANDA -> Look(body = Color.White, limbs = Color(0xFF3B3350), patch = Color(0xFF3B3350), accent = Color(0xFFFFD1E0))
    Species.AXOLOTL -> Look(body = Color(0xFFFFA6C9), limbs = Color(0xFFFFA6C9), patch = Color(0xFFFFD9E8), accent = Color(0xFFFF5F9E))
    Species.PENGUIN -> Look(body = Color(0xFF4057A8), limbs = Color(0xFF4057A8), patch = Color.White, accent = Color(0xFFFFB23D))
}

/**
 * A friend in a mood. Screens only ask for (species, mood), so this drawing
 * can later be swapped for an illustrator's art without touching any flow.
 */
@Composable
fun FriendArt(species: Species, mood: Mood, modifier: Modifier = Modifier, size: Dp = 160.dp) {
    Canvas(modifier.size(size)) {
        val u = this.size.minDimension / 100f // the art is drawn on a 100×100 grid
        withTransform({ scale(u, u, pivot = Offset.Zero) }) {
            drawFriend(species, mood)
        }
    }
}

private const val LINE = 2.8f

private fun DrawScope.outlined(path: Path, fill: Color) {
    drawPath(path, fill)
    drawPath(path, Outline, style = Stroke(LINE, cap = StrokeCap.Round, join = StrokeJoin.Round))
}

private fun DrawScope.outlinedOval(center: Offset, w: Float, h: Float, fill: Color) {
    val topLeft = Offset(center.x - w / 2, center.y - h / 2)
    drawOval(fill, topLeft, Size(w, h))
    drawOval(Outline, topLeft, Size(w, h), style = Stroke(LINE))
}

/** A limb as a thick rounded stroke with an outline: draws an outline line, then the colour on top. */
private fun DrawScope.limb(from: Offset, to: Offset, color: Color, width: Float = 9f) {
    drawLine(Outline, from, to, strokeWidth = width + LINE * 2, cap = StrokeCap.Round)
    drawLine(color, from, to, strokeWidth = width, cap = StrokeCap.Round)
}

private fun DrawScope.drawFriend(species: Species, mood: Mood) {
    val look = lookOf(species)

    // Ground shadow.
    drawOval(Color.Black.copy(alpha = 0.10f), Offset(26f, 91f), Size(48f, 6f))

    // Arms behind the body when raised, so the shoulder hides the joint.
    val raised = arms(mood)
    raised.filter { it.behind }.forEach { limb(it.from, it.to, look.limbs) }

    ears(species, look)

    // Feet.
    outlinedOval(Offset(38f, 89f), 15f, 8f, look.limbs.darker(species))
    outlinedOval(Offset(62f, 89f), 15f, 8f, look.limbs.darker(species))

    // The body: one soft bean for head and body together.
    val body = Path().apply { addRoundRect(androidx.compose.ui.geometry.RoundRect(Rect(17f, 24f, 83f, 90f), CornerRadius(31f, 33f))) }
    // Fill, then the markings clipped to the body, then the outline on top,
    // so no patch ever spills over the edge.
    drawPath(body, look.body)
    clipPath(body) { markings(species, look) }
    drawPath(body, Outline, style = Stroke(LINE, cap = StrokeCap.Round, join = StrokeJoin.Round))

    raised.filterNot { it.behind }.forEach { limb(it.from, it.to, look.limbs) }

    face(species, mood, look)
    extras(mood, look)
}

private fun Color.darker(species: Species): Color = when (species) {
    Species.PANDA -> this
    else -> Color(red * 0.85f, green * 0.85f, blue * 0.85f, alpha)
}

private fun DrawScope.ears(species: Species, look: Look) {
    when (species) {
        Species.FOX -> listOf(false, true).forEach { right ->
            val ear = Path().apply {
                moveTo(m(right, 22f), 38f); lineTo(m(right, 24f), 9f); lineTo(m(right, 46f), 27f); close()
            }
            outlined(ear, look.body)
            val inner = Path().apply {
                moveTo(m(right, 27f), 31f); lineTo(m(right, 28f), 17f); lineTo(m(right, 39f), 27f); close()
            }
            drawPath(inner, look.accent)
        }
        Species.PANDA -> listOf(26f, 74f).forEach { x -> outlinedOval(Offset(x, 29f), 20f, 19f, look.patch) }
        Species.AXOLOTL -> listOf(false, true).forEach { right ->
            listOf(-28f to 34f, -8f to 44f, 12f to 54f).forEach { (angle, y) ->
                rotate(if (right) -angle else angle, pivot = Offset(m(right, 20f), y)) {
                    outlinedOval(Offset(m(right, 11f), y), 16f, 7.5f, look.accent)
                }
            }
        }
        Species.PENGUIN -> Unit
    }
}

private fun DrawScope.markings(species: Species, look: Look) {
    when (species) {
        Species.FOX -> {
            // White cheeks and chest.
            // Below the mouth, so the smile always shows on the orange.
            val muzzle = Path().apply {
                moveTo(19.5f, 66f)
                cubicTo(30f, 62f, 42f, 66f, 50f, 71f)
                cubicTo(58f, 66f, 70f, 62f, 80.5f, 66f)
                cubicTo(80f, 81f, 68f, 89f, 50f, 89f)
                cubicTo(32f, 89f, 20f, 81f, 19.5f, 66f)
                close()
            }
            drawPath(muzzle, look.patch)
        }
        Species.PANDA -> {
            // Eye patches, tilted.
            listOf(false, true).forEach { right ->
                rotate(if (right) 25f else -25f, pivot = Offset(m(right, 37f), 51f)) {
                    drawOval(look.patch, Offset(m(right, 37f) - 7.5f, 51f - 9.5f), Size(15f, 19f))
                }
            }
        }
        Species.AXOLOTL -> drawOval(look.patch, Offset(33f, 66f), Size(34f, 21f))
        Species.PENGUIN -> {
            val face = Path().apply {
                moveTo(50f, 44f)
                cubicTo(58f, 34f, 76f, 38f, 75f, 56f)
                cubicTo(76f, 76f, 64f, 88f, 50f, 88f)
                cubicTo(36f, 88f, 24f, 76f, 25f, 56f)
                cubicTo(24f, 38f, 42f, 34f, 50f, 44f)
                close()
            }
            drawPath(face, look.patch)
        }
    }
}

private fun DrawScope.face(species: Species, mood: Mood, look: Look) {
    val eyeColor = if (species == Species.PANDA) Color.White else Outline
    val eyeY = 52f
    val left = Offset(38f, eyeY)
    val right = Offset(62f, eyeY)

    // Cheeks.
    listOf(29f, 71f).forEach { x -> drawOval(Blush.copy(alpha = 0.55f), Offset(x - 5f, 59f), Size(10f, 5.5f)) }

    when (mood) {
        Mood.HAPPY, Mood.ENCOURAGING -> {
            dotEye(left, eyeColor, species)
            dotEye(right, eyeColor, species)
        }
        Mood.CHEERING -> {
            arcEye(left, eyeColor, up = true)
            arcEye(right, eyeColor, up = true)
        }
        Mood.THINKING -> {
            dotEye(left + Offset(1.5f, -1.5f), eyeColor, species)
            dotEye(right + Offset(1.5f, -1.5f), eyeColor, species)
            // One raised brow.
            drawLine(Outline, Offset(57f, 41f), Offset(66f, 39f), strokeWidth = 2.2f, cap = StrokeCap.Round)
        }
        Mood.SLEEPY -> {
            arcEye(left, eyeColor, up = false)
            arcEye(right, eyeColor, up = false)
        }
    }
    if (mood == Mood.ENCOURAGING) {
        // Determined brows.
        drawLine(Outline, Offset(32f, 42f), Offset(41f, 44f), strokeWidth = 2.2f, cap = StrokeCap.Round)
        drawLine(Outline, Offset(68f, 42f), Offset(59f, 44f), strokeWidth = 2.2f, cap = StrokeCap.Round)
    }

    if (species == Species.FOX) drawOval(Outline, Offset(47.5f, 57.5f), Size(5f, 3.6f)) // nose
    if (species == Species.PANDA) drawOval(Outline, Offset(47.5f, 57.5f), Size(5f, 3.6f))
    if (species == Species.PENGUIN) {
        val beak = Path().apply { moveTo(45f, 57f); lineTo(55f, 57f); lineTo(50f, 62f); close() }
        outlined(beak, look.accent)
    }

    val mouthY = if (species == Species.PENGUIN) 65f else 62f
    when (mood) {
        Mood.HAPPY, Mood.ENCOURAGING -> {
            val smile = Path().apply { moveTo(44.5f, mouthY); quadraticTo(50f, mouthY + 5f, 55.5f, mouthY) }
            drawPath(smile, Outline, style = Stroke(2.4f, cap = StrokeCap.Round))
        }
        Mood.CHEERING -> {
            val open = Path().apply {
                moveTo(43.5f, mouthY - 0.5f); lineTo(56.5f, mouthY - 0.5f)
                quadraticTo(56.5f, mouthY + 9f, 50f, mouthY + 9f)
                quadraticTo(43.5f, mouthY + 9f, 43.5f, mouthY - 0.5f); close()
            }
            drawPath(open, Mouth)
            drawOval(Tongue, Offset(46.5f, mouthY + 4.5f), Size(7f, 4f))
            drawPath(open, Outline, style = Stroke(2.2f, join = StrokeJoin.Round))
        }
        Mood.THINKING -> {
            val wavy = Path().apply { moveTo(46f, mouthY + 1.5f); quadraticTo(49f, mouthY - 0.5f, 51f, mouthY + 1.5f); quadraticTo(53f, mouthY + 3f, 55f, mouthY + 0.5f) }
            drawPath(wavy, Outline, style = Stroke(2.2f, cap = StrokeCap.Round))
        }
        Mood.SLEEPY -> drawOval(Outline, Offset(48f, mouthY), Size(4f, 4.4f), style = Stroke(2f))
    }
}

private fun DrawScope.dotEye(c: Offset, color: Color, species: Species) {
    drawOval(color, Offset(c.x - 3.8f, c.y - 4.6f), Size(7.6f, 9.2f))
    val shine = if (species == Species.PANDA) Outline else Color.White
    drawCircle(shine, 1.6f, Offset(c.x + 1.3f, c.y - 1.9f))
}

private fun DrawScope.arcEye(c: Offset, color: Color, up: Boolean) {
    val p = Path().apply {
        moveTo(c.x - 4.2f, c.y + if (up) 1.5f else -1f)
        quadraticTo(c.x, c.y + if (up) -4.5f else 3.5f, c.x + 4.2f, c.y + if (up) 1.5f else -1f)
    }
    drawPath(p, color, style = Stroke(2.6f, cap = StrokeCap.Round))
}

private data class Arm(val from: Offset, val to: Offset, val behind: Boolean)

private fun arms(mood: Mood): List<Arm> = when (mood) {
    Mood.HAPPY -> listOf(
        Arm(Offset(21f, 66f), Offset(14f, 78f), behind = false),
        Arm(Offset(78f, 58f), Offset(91f, 40f), behind = true), // waving
    )
    Mood.CHEERING -> listOf(
        Arm(Offset(22f, 56f), Offset(8f, 36f), behind = true),
        Arm(Offset(78f, 56f), Offset(92f, 36f), behind = true),
    )
    Mood.THINKING -> listOf(
        Arm(Offset(21f, 66f), Offset(14f, 78f), behind = false),
        Arm(Offset(74f, 76f), Offset(60f, 68f), behind = false), // hand at the chin
    )
    Mood.ENCOURAGING -> listOf(
        Arm(Offset(21f, 66f), Offset(14f, 78f), behind = false),
        Arm(Offset(78f, 62f), Offset(88f, 46f), behind = true), // a raised fist
    )
    Mood.SLEEPY -> listOf(
        Arm(Offset(22f, 68f), Offset(17f, 80f), behind = false),
        Arm(Offset(78f, 68f), Offset(83f, 80f), behind = false),
    )
}

private fun DrawScope.extras(mood: Mood, look: Look) {
    when (mood) {
        Mood.CHEERING -> {
            sparkle(Offset(10f, 20f), 5f, Color(0xFFFFC23D))
            sparkle(Offset(90f, 18f), 4f, Color(0xFFFF5FA2))
            sparkle(Offset(84f, 8f), 2.6f, Color(0xFF2F8FFF))
            sparkle(Offset(16f, 8f), 2.6f, Color(0xFF14B88A))
        }
        Mood.THINKING -> {
            drawCircle(Color.White, 2f, Offset(80f, 30f)); drawCircle(Outline, 2f, Offset(80f, 30f), style = Stroke(1.6f))
            drawCircle(Color.White, 3f, Offset(85f, 22f)); drawCircle(Outline, 3f, Offset(85f, 22f), style = Stroke(1.6f))
            outlinedOval(Offset(91f, 10f), 15f, 12f, Color.White)
            // A question mark.
            val q = Path().apply { moveTo(88f, 8f); quadraticTo(88.5f, 4.5f, 91.5f, 5f); quadraticTo(94.5f, 5.8f, 93.5f, 8.6f); quadraticTo(92.5f, 10.2f, 91.2f, 11f) }
            drawPath(q, Outline, style = Stroke(1.8f, cap = StrokeCap.Round))
            drawCircle(Outline, 0.95f, Offset(91.2f, 13.6f))
        }
        Mood.SLEEPY -> {
            zee(Offset(88f, 24f), 7f)
            zee(Offset(95f, 12f), 5f)
        }
        Mood.ENCOURAGING -> {
            // Motion lines next to the fist.
            drawLine(Outline, Offset(94f, 38f), Offset(98f, 34f), strokeWidth = 2f, cap = StrokeCap.Round)
            drawLine(Outline, Offset(96f, 46f), Offset(99.5f, 45f), strokeWidth = 2f, cap = StrokeCap.Round)
        }
        Mood.HAPPY -> {
            drawLine(Outline, Offset(95f, 32f), Offset(98f, 28f), strokeWidth = 2f, cap = StrokeCap.Round)
            drawLine(Outline, Offset(97f, 40f), Offset(100f, 39f), strokeWidth = 2f, cap = StrokeCap.Round)
        }
    }
}

private fun DrawScope.sparkle(c: Offset, r: Float, color: Color) {
    val p = Path().apply {
        moveTo(c.x, c.y - r)
        quadraticTo(c.x + r * 0.15f, c.y - r * 0.15f, c.x + r, c.y)
        quadraticTo(c.x + r * 0.15f, c.y + r * 0.15f, c.x, c.y + r)
        quadraticTo(c.x - r * 0.15f, c.y + r * 0.15f, c.x - r, c.y)
        quadraticTo(c.x - r * 0.15f, c.y - r * 0.15f, c.x, c.y - r)
        close()
    }
    drawPath(p, color)
    drawPath(p, Outline, style = Stroke(1.2f, join = StrokeJoin.Round))
}

private fun DrawScope.zee(c: Offset, s: Float) {
    val p = Path().apply {
        moveTo(c.x - s / 2, c.y - s / 2); lineTo(c.x + s / 2, c.y - s / 2)
        lineTo(c.x - s / 2, c.y + s / 2); lineTo(c.x + s / 2, c.y + s / 2)
    }
    drawPath(p, Outline, style = Stroke(1.8f, cap = StrokeCap.Round, join = StrokeJoin.Round))
}

/** Mirrors an x coordinate across the middle of the grid for the right-hand side. */
private fun m(right: Boolean, x: Float) = if (right) 100f - x else x
