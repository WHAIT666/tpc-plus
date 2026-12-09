package io.github.whait666.tpcplus.ui.theme

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.Dp

/** The owl that cheers her on: home, pairing and the session summary. */
@Composable
fun Mascot(size: Dp, modifier: Modifier = Modifier, background: Color = Color.White) {
    val fontSize = with(LocalDensity.current) { (size * 0.56f).toSp() }
    Box(
        contentAlignment = Alignment.Center,
        modifier = modifier
            .size(size)
            .background(background, CircleShape),
    ) {
        Text("🦉", fontSize = fontSize)
    }
}
