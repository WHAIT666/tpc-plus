package io.github.whait666.tpcplus.ui.update

import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import io.github.whait666.tpcplus.R
import io.github.whait666.tpcplus.ui.theme.ChunkyButton
import io.github.whait666.tpcplus.ui.theme.GiftIcon
import io.github.whait666.tpcplus.ui.theme.GlassCard
import io.github.whait666.tpcplus.ui.theme.Ink
import io.github.whait666.tpcplus.ui.theme.Mint

/** The update offer at the top of the home screen, wrapped like a present; nothing at all when there is none. */
@Composable
fun UpdateBanner(state: UpdateState, onUpdate: () -> Unit, modifier: Modifier = Modifier) {
    if (state == UpdateState.None) return
    val title = when (state) {
        UpdateState.None -> return
        is UpdateState.Available -> R.string.update_available
        is UpdateState.Downloading -> R.string.update_downloading
        is UpdateState.Installing -> R.string.update_installing
        is UpdateState.Failed -> R.string.update_failed
    }
    GlassCard(
        modifier = modifier
            .fillMaxWidth()
            .testTag("update_banner"),
    ) {
        Column(verticalArrangement = Arrangement.spacedBy(14.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(14.dp)) {
                GiftIcon(56.dp)
                Text(stringResource(title), style = MaterialTheme.typography.titleLarge, color = Ink, modifier = Modifier.weight(1f))
            }
            when (state) {
                is UpdateState.Available -> UpdateButton(R.string.update_button, onUpdate)
                is UpdateState.Installing -> UpdateButton(R.string.update_install, onUpdate)
                is UpdateState.Failed -> UpdateButton(R.string.retry, onUpdate)
                is UpdateState.Downloading -> {
                    val progress = state.progress
                    val bar = Modifier
                        .fillMaxWidth()
                        .height(16.dp)
                        .clip(RoundedCornerShape(50))
                        .border(2.dp, Ink, RoundedCornerShape(50))
                    if (progress == null) {
                        LinearProgressIndicator(modifier = bar, color = Mint, trackColor = Color.White)
                    } else {
                        LinearProgressIndicator(progress = { progress }, modifier = bar, color = Mint, trackColor = Color.White, drawStopIndicator = {})
                    }
                }
                UpdateState.None -> Unit
            }
        }
    }
}

@Composable
private fun UpdateButton(label: Int, onClick: () -> Unit) {
    ChunkyButton(
        onClick = onClick,
        color = Mint,
        modifier = Modifier
            .fillMaxWidth()
            .height(60.dp)
            .testTag("update_button"),
    ) { Text(stringResource(label), style = MaterialTheme.typography.titleMedium) }
}
