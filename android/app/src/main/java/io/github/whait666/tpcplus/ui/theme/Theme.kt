package io.github.whait666.tpcplus.ui.theme

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color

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

@Composable
fun TpcPlusTheme(darkTheme: Boolean = isSystemInDarkTheme(), content: @Composable () -> Unit) {
    MaterialTheme(
        colorScheme = if (darkTheme) DarkColors else LightColors,
        content = content,
    )
}
