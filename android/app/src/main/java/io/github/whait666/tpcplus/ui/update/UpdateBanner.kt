package io.github.whait666.tpcplus.ui.update

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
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
import androidx.compose.ui.unit.sp
import io.github.whait666.tpcplus.R
import io.github.whait666.tpcplus.ui.theme.Grape
import io.github.whait666.tpcplus.ui.theme.Ink
import io.github.whait666.tpcplus.ui.theme.Mint

private val GiftTint = Color(0xFFD3F5E9)

/** The update offer at the top of the home screen, wrapped like a present; nothing at all when there is none. */
@Composable
fun UpdateBanner(state: UpdateState, onUpdate: () -> Unit, modifier: Modifier = Modifier) {
    if (state == UpdateState.None) return
    Column(
        verticalArrangement = Arrangement.spacedBy(14.dp),
        modifier = modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(28.dp))
            .background(GiftTint)
            .padding(20.dp)
            .testTag("update_banner"),
    ) {
        val title = when (state) {
            UpdateState.None -> return@Column
            is UpdateState.Available -> R.string.update_available
            is UpdateState.Downloading -> R.string.update_downloading
            is UpdateState.Installing -> R.string.update_installing
            is UpdateState.Failed -> R.string.update_failed
        }
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(14.dp)) {
            Box(
                contentAlignment = Alignment.Center,
                modifier = Modifier
                    .size(56.dp)
                    .background(Color.White, CircleShape),
            ) { Text("🎁", fontSize = 30.sp) }
            Text(stringResource(title), style = MaterialTheme.typography.titleLarge, color = Ink)
        }
        when (state) {
            is UpdateState.Available -> UpdateButton(R.string.update_button, onUpdate)
            is UpdateState.Installing -> UpdateButton(R.string.update_install, onUpdate)
            is UpdateState.Failed -> UpdateButton(R.string.retry, onUpdate)
            is UpdateState.Downloading -> {
                val progress = state.progress
                val bar = Modifier
                    .fillMaxWidth()
                    .height(12.dp)
                    .clip(RoundedCornerShape(50))
                if (progress == null) {
                    LinearProgressIndicator(modifier = bar, color = Mint, trackColor = Color.White)
                } else {
                    LinearProgressIndicator(progress = { progress }, modifier = bar, color = Mint, trackColor = Color.White)
                }
            }
            UpdateState.None -> Unit
        }
    }
}

@Composable
private fun UpdateButton(label: Int, onClick: () -> Unit) {
    Button(
        onClick = onClick,
        colors = ButtonDefaults.buttonColors(containerColor = Grape, contentColor = Color.White),
        modifier = Modifier
            .fillMaxWidth()
            .height(56.dp)
            .testTag("update_button"),
    ) { Text(stringResource(label), style = MaterialTheme.typography.titleMedium) }
}
