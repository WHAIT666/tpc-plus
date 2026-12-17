package io.github.whait666.tpcplus.ui.theme

import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Shapes
import androidx.compose.material3.Typography
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.Font
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import io.github.whait666.tpcplus.R
import androidx.compose.ui.unit.dp
import io.github.whait666.tpcplus.data.api.Outcome

// TPC+ is for a 10-year-old: bright, warm and playful, never dark or grey
// (M2 step 9). The app is always light, even when the tablet is in dark
// mode: the palette is part of the design, not a preference.

val Grape = Color(0xFF7C4DFF)
val Bubblegum = Color(0xFFFF5FA2)
val Coral = Color(0xFFFF6F61)
val Mint = Color(0xFF14B88A)
val Sky = Color(0xFF2F8FFF)
val Sunshine = Color(0xFFFFC23D)

/** Text colour: a deep plum, softer than black. */
val Ink = Color(0xFF2E2350)

private val Cream = Color(0xFFFFF8EE)

private val Colors = lightColorScheme(
    primary = Grape,
    onPrimary = Color.White,
    primaryContainer = Color(0xFFEDE4FF),
    onPrimaryContainer = Color(0xFF2A1070),
    secondary = Coral,
    onSecondary = Color.White,
    secondaryContainer = Color(0xFFFFE3DF),
    onSecondaryContainer = Color(0xFF5C1A12),
    tertiary = Mint,
    onTertiary = Color.White,
    tertiaryContainer = Color(0xFFD3F5E9),
    onTertiaryContainer = Color(0xFF053D2C),
    background = Cream,
    onBackground = Ink,
    surface = Cream,
    onSurface = Ink,
    surfaceVariant = Color(0xFFF3ECFF),
    onSurfaceVariant = Color(0xFF5B5175),
    surfaceContainerLowest = Color.White,
    surfaceContainerLow = Color.White,
    surfaceContainer = Color.White,
    surfaceContainerHigh = Color.White,
    surfaceContainerHighest = Color(0xFFF3ECFF),
    outline = Color(0xFFD9CCF5),
    outlineVariant = Color(0xFFEDE4FF),
    error = Color(0xFFD93B2B),
)

/** The home header's sky: grape into bubblegum. */
val HeaderBrush = Brush.linearGradient(listOf(Grape, Bubblegum))

/** A topic's look: a colour she recognises it by, and its light tint. Its picture is [TopicIcon]. */
data class TopicStyle(val color: Color, val tint: Color)

/** Each topic keeps its own colour everywhere in the app. */
fun topicStyle(skillId: String): TopicStyle = when (skillId) {
    "mat.fracoes_equivalentes" -> TopicStyle(Coral, Color(0xFFFFE6E2))
    "mat.fracoes_somar_subtrair" -> TopicStyle(Sky, Color(0xFFDDEEFF))
    "mat.fracao_de_quantidade" -> TopicStyle(Mint, Color(0xFFD6F6EA))
    "mat.comparar_fracoes" -> TopicStyle(Bubblegum, Color(0xFFFFE3EF))
    else -> TopicStyle(Grape, Color(0xFFEDE4FF))
}

fun topicColor(skillId: String): Color = topicStyle(skillId).color

/** Colours that carry a verdict: green for right, sunshine for almost, coral for not yet. */
data class FeedbackColors(val container: Color, val content: Color, val accent: Color)

fun feedbackColors(outcome: Outcome): FeedbackColors = when (outcome) {
    Outcome.CORRECT -> FeedbackColors(Color(0xFFD3F5E9), Color(0xFF053D2C), Mint)
    Outcome.NOT_SIMPLIFIED -> FeedbackColors(Color(0xFFFFF0C7), Color(0xFF4A3600), Sunshine)
    else -> FeedbackColors(Color(0xFFFFE3DF), Color(0xFF5C1A12), Coral)
}

/**
 * Nunito (SIL OFL, android/licenses): rounded letters that read as friendly.
 * One static file per weight, cut from the variable font: some phones ignore
 * variation settings and show the variable font's default, its thinnest weight.
 */
val Nunito = FontFamily(
    Font(R.font.nunito_regular, FontWeight.Normal),
    Font(R.font.nunito_semibold, FontWeight.SemiBold),
    Font(R.font.nunito_bold, FontWeight.Bold),
    Font(R.font.nunito_extrabold, FontWeight.ExtraBold),
    Font(R.font.nunito_black, FontWeight.Black),
)

private val Base = Typography()

private fun TextStyle.nunito(weight: FontWeight) = copy(fontFamily = Nunito, fontWeight = weight)

// Rounder, bolder text reads as friendlier; sizes stay Material's.
private val Type = Typography(
    displayLarge = Base.displayLarge.nunito(FontWeight.Black),
    displayMedium = Base.displayMedium.nunito(FontWeight.Black),
    displaySmall = Base.displaySmall.nunito(FontWeight.Black),
    headlineLarge = Base.headlineLarge.nunito(FontWeight.ExtraBold),
    headlineMedium = Base.headlineMedium.nunito(FontWeight.ExtraBold),
    headlineSmall = Base.headlineSmall.nunito(FontWeight.ExtraBold),
    titleLarge = Base.titleLarge.nunito(FontWeight.ExtraBold),
    titleMedium = Base.titleMedium.nunito(FontWeight.Bold),
    titleSmall = Base.titleSmall.nunito(FontWeight.Bold),
    bodyLarge = Base.bodyLarge.nunito(FontWeight.SemiBold),
    bodyMedium = Base.bodyMedium.nunito(FontWeight.SemiBold),
    bodySmall = Base.bodySmall.nunito(FontWeight.SemiBold),
    labelLarge = Base.labelLarge.nunito(FontWeight.ExtraBold),
    labelMedium = Base.labelMedium.nunito(FontWeight.Bold),
    labelSmall = Base.labelSmall.nunito(FontWeight.Bold),
)

private val Rounded = Shapes(
    extraSmall = RoundedCornerShape(12.dp),
    small = RoundedCornerShape(16.dp),
    medium = RoundedCornerShape(24.dp),
    large = RoundedCornerShape(28.dp),
    extraLarge = RoundedCornerShape(36.dp),
)

@Composable
fun TpcPlusTheme(content: @Composable () -> Unit) {
    MaterialTheme(colorScheme = Colors, typography = Type, shapes = Rounded, content = content)
}
