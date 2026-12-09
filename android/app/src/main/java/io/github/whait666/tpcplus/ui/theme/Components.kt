package io.github.whait666.tpcplus.ui.theme

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.interaction.collectIsPressedAsState
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.LocalContentColor
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.Shape
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp

// The "mixed" style (M2 step 9): soft pastel surfaces, and bold outlined
// pieces for what she touches and for the friends.

/** The background of every screen: lavender into cream into mint. */
val ScreenBrush = Brush.verticalGradient(listOf(Color(0xFFEFE8FF), Color(0xFFFFF7EE), Color(0xFFE3F6EE)))

@Composable
fun GradientScreen(modifier: Modifier = Modifier, content: @Composable BoxScope.() -> Unit) {
    Box(
        modifier
            .fillMaxSize()
            .background(ScreenBrush),
        content = content,
    )
}

/** A soft frosted card: translucent white, a white rim and a lilac glow. */
@Composable
fun GlassCard(
    modifier: Modifier = Modifier,
    shape: Shape = RoundedCornerShape(28.dp),
    padding: Dp = 20.dp,
    content: @Composable ColumnScope.() -> Unit,
) {
    Column(
        modifier = modifier
            .shadow(14.dp, shape, ambientColor = Grape.copy(alpha = 0.18f), spotColor = Grape.copy(alpha = 0.22f))
            .clip(shape)
            .background(Color.White.copy(alpha = 0.88f))
            .border(1.5.dp, Color.White, shape)
            .padding(padding),
        content = content,
    )
}

private fun Color.lighter(by: Float) = Color(red + (1 - red) * by, green + (1 - green) * by, blue + (1 - blue) * by, alpha)

private val DisabledFace = Color(0xFFE6E0F0)
private val DisabledText = Color(0xFFA59CB8)

/**
 * A button she wants to press: a glossy face with a dark outline sitting on
 * a hard shadow. Pressing pushes the face down onto the shadow.
 */
@Composable
fun ChunkyButton(
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    color: Color = Grape,
    contentColor: Color = Color.White,
    enabled: Boolean = true,
    shape: Shape = RoundedCornerShape(50),
    depth: Dp = 5.dp,
    gloss: Boolean = true,
    contentPadding: Dp = 16.dp,
    content: @Composable RowScope.() -> Unit,
) {
    val interaction = remember { MutableInteractionSource() }
    val pressed by interaction.collectIsPressedAsState()
    val down = if (pressed || !enabled) depth else 0.dp
    val face = if (enabled) color else DisabledFace
    // Min constraints pass through, so a caller's height or width sizes the face.
    Box(
        modifier.clickable(interactionSource = interaction, indication = null, enabled = enabled, role = Role.Button, onClick = onClick),
        propagateMinConstraints = true,
    ) {
        // The hard shadow underneath.
        Box(
            Modifier
                .matchParentSize()
                .padding(top = depth)
                .clip(shape)
                .background(if (enabled) Ink else DisabledFace.copy(alpha = 0f)),
        )
        Row(
            horizontalArrangement = Arrangement.Center,
            verticalAlignment = Alignment.CenterVertically,
            modifier = Modifier
                .padding(bottom = depth)
                .offset(y = down)
                .clip(shape)
                .background(Brush.verticalGradient(listOf(face.lighter(0.18f), face)))
                .drawBehind {
                    if (gloss && enabled) {
                        // A soft shine across the top half.
                        drawRoundRect(
                            Color.White.copy(alpha = 0.28f),
                            topLeft = Offset(size.width * 0.06f, size.height * 0.10f),
                            size = Size(size.width * 0.88f, size.height * 0.30f),
                            cornerRadius = CornerRadius(size.height * 0.15f),
                        )
                    }
                }
                .border(2.5.dp, if (enabled) Ink else DisabledFace, shape)
                .padding(horizontal = contentPadding, vertical = 10.dp),
        ) {
            CompositionLocalProvider(LocalContentColor provides if (enabled) contentColor else DisabledText) {
                content()
            }
        }
    }
}

/** What the friend says: a white bubble with an outline and a tail pointing at the friend on its left. */
@Composable
fun SpeechBubble(modifier: Modifier = Modifier, tailLeft: Boolean = true, content: @Composable ColumnScope.() -> Unit) {
    val shape = RoundedCornerShape(24.dp)
    Box(modifier) {
        Column(
            modifier = Modifier
                .padding(start = if (tailLeft) 10.dp else 0.dp)
                .clip(shape)
                .background(Color.White)
                .border(2.5.dp, Ink, shape)
                .padding(horizontal = 18.dp, vertical = 14.dp),
            content = content,
        )
        if (tailLeft) {
            androidx.compose.foundation.Canvas(
                Modifier
                    .align(Alignment.CenterStart)
                    .size(14.dp, 22.dp),
            ) {
                val tail = Path().apply {
                    moveTo(size.width + 2f, size.height * 0.12f)
                    lineTo(0f, size.height * 0.5f)
                    lineTo(size.width + 2f, size.height * 0.88f)
                }
                drawPath(tail, Color.White)
                drawPath(tail, Ink, style = Stroke(2.5.dp.toPx()))
            }
        }
    }
}

/** A small rounded label, e.g. "Para o teste" or the friend's name. */
@Composable
fun Pill(text: String, color: Color, modifier: Modifier = Modifier, textColor: Color = Ink, leading: (@Composable () -> Unit)? = null) {
    Row(
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(6.dp),
        modifier = modifier
            .clip(RoundedCornerShape(50))
            .background(color)
            .border(2.dp, Ink, RoundedCornerShape(50))
            .padding(horizontal = 12.dp, vertical = 4.dp),
    ) {
        leading?.invoke()
        Text(text, style = MaterialTheme.typography.labelLarge, color = textColor)
    }
}
