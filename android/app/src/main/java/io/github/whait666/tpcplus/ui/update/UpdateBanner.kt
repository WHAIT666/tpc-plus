package io.github.whait666.tpcplus.ui.update

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import io.github.whait666.tpcplus.R

/** The update offer at the top of the home screen; nothing at all when there is none. */
@Composable
fun UpdateBanner(state: UpdateState, onUpdate: () -> Unit, modifier: Modifier = Modifier) {
    if (state == UpdateState.None) return
    Card(
        colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.tertiaryContainer),
        modifier = modifier
            .fillMaxWidth()
            .testTag("update_banner"),
    ) {
        Column(modifier = Modifier.padding(20.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            when (state) {
                UpdateState.None -> Unit

                is UpdateState.Available -> {
                    Text(stringResource(R.string.update_available), style = MaterialTheme.typography.titleLarge)
                    UpdateButton(R.string.update_button, onUpdate)
                }

                is UpdateState.Downloading -> {
                    Text(stringResource(R.string.update_downloading), style = MaterialTheme.typography.titleLarge)
                    val progress = state.progress
                    if (progress == null) {
                        LinearProgressIndicator(modifier = Modifier.fillMaxWidth())
                    } else {
                        LinearProgressIndicator(progress = { progress }, modifier = Modifier.fillMaxWidth())
                    }
                }

                is UpdateState.Installing -> {
                    Text(stringResource(R.string.update_installing), style = MaterialTheme.typography.titleLarge)
                    UpdateButton(R.string.update_install, onUpdate)
                }

                is UpdateState.Failed -> {
                    Text(stringResource(R.string.update_failed), style = MaterialTheme.typography.titleLarge)
                    UpdateButton(R.string.retry, onUpdate)
                }
            }
        }
    }
}

@Composable
private fun UpdateButton(label: Int, onClick: () -> Unit) {
    Button(
        onClick = onClick,
        modifier = Modifier
            .fillMaxWidth()
            .testTag("update_button"),
    ) { Text(stringResource(label), style = MaterialTheme.typography.titleMedium) }
}
