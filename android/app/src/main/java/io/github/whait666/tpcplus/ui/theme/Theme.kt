package io.github.whait666.tpcplus.ui.theme

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color
import io.github.whait666.tpcplus.data.api.Outcome

// A bright, friendly palette: it must not look like a worksheet (M0).
// Step 9 of M2 refines it.
private val Violet = Color(0xFF6A4CFF)
private val Coral = Color(0xFFFF6F61)
private val Mint = Color(0xFF2EC4A0)

private val LightColors = lightColorScheme(
    primary = Violet,
    secondary = Coral,
    tertiary = Mint,
)

private val DarkColors = darkColorScheme(
    primary = Color(0xFFB7A8FF),
    secondary = Color(0xFFFFA89F),
    tertiary = Color(0xFF7FE3C8),
)

/** Colours that carry a verdict: green for right, amber for almost, coral for not yet. */
data class FeedbackColors(val container: Color, val content: Color, val accent: Color)

@Composable
fun feedbackColors(outcome: Outcome, darkTheme: Boolean = isSystemInDarkTheme()): FeedbackColors =
    when (outcome) {
        Outcome.CORRECT ->
            if (darkTheme) FeedbackColors(Color(0xFF1E4D3F), Color(0xFFD7F5E9), Mint)
            else FeedbackColors(Color(0xFFD7F5E9), Color(0xFF0B3B2E), Mint)
        Outcome.NOT_SIMPLIFIED ->
            if (darkTheme) FeedbackColors(Color(0xFF5A4614), Color(0xFFFFF1C9), Amber)
            else FeedbackColors(Color(0xFFFFF1C9), Color(0xFF4A3600), Amber)
        else ->
            if (darkTheme) FeedbackColors(Color(0xFF5C2B25), Color(0xFFFFE1DC), Coral)
            else FeedbackColors(Color(0xFFFFE1DC), Color(0xFF5C1A12), Coral)
    }

private val Amber = Color(0xFFFFB300)
private val Sky = Color(0xFF3D8BFD)

/** Each topic's accent, so she recognises a topic by its colour. */
fun topicColor(skillId: String): Color = when (skillId) {
    "mat.fracoes_equivalentes" -> Mint
    "mat.fracoes_somar_subtrair" -> Coral
    "mat.fracao_de_quantidade" -> Sky
    else -> Violet
}

@Composable
fun TpcPlusTheme(darkTheme: Boolean = isSystemInDarkTheme(), content: @Composable () -> Unit) {
    MaterialTheme(
        colorScheme = if (darkTheme) DarkColors else LightColors,
        content = content,
    )
}
