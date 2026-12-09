package io.github.whait666.tpcplus.ui.home

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import io.github.whait666.tpcplus.DayPart
import io.github.whait666.tpcplus.R
import io.github.whait666.tpcplus.data.api.Skill
import io.github.whait666.tpcplus.data.api.SkillLevel
import io.github.whait666.tpcplus.dayPartOf
import io.github.whait666.tpcplus.ui.theme.TpcPlusTheme
import java.time.LocalTime

@Composable
fun HomeScreen(
    state: HomeUiState,
    onRetry: () -> Unit,
    onStart: (skillId: String, level: Int) -> Unit,
    hour: Int = LocalTime.now().hour,
) {
    val greeting = when (dayPartOf(hour)) {
        DayPart.MORNING -> R.string.greeting_morning
        DayPart.AFTERNOON -> R.string.greeting_afternoon
        DayPart.EVENING -> R.string.greeting_evening
    }

    Scaffold { padding ->
        Column(
            modifier = Modifier
                .fillMaxSize()
                .padding(padding)
                .padding(horizontal = 32.dp, vertical = 24.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp),
        ) {
            Text(
                text = stringResource(greeting),
                style = MaterialTheme.typography.displaySmall,
                color = MaterialTheme.colorScheme.primary,
            )
            when (state) {
                HomeUiState.Loading, HomeUiState.Unpaired ->
                    CircularProgressIndicator(modifier = Modifier.align(Alignment.CenterHorizontally))

                is HomeUiState.Error -> {
                    Text(state.message, color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.bodyLarge)
                    Button(onClick = onRetry) { Text(stringResource(R.string.retry)) }
                }

                is HomeUiState.Ready -> {
                    Text(stringResource(R.string.home_choose_topic), style = MaterialTheme.typography.titleLarge)
                    LazyColumn(
                        verticalArrangement = Arrangement.spacedBy(12.dp),
                        contentPadding = PaddingValues(bottom = 24.dp),
                    ) {
                        items(state.skills, key = { it.id }) { skill -> SkillCard(skill, onStart) }
                    }
                }
            }
        }
    }
}

@Composable
private fun SkillCard(skill: Skill, onStart: (String, Int) -> Unit) {
    Card(modifier = Modifier.fillMaxWidth()) {
        Column(modifier = Modifier.padding(20.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            Text(skill.title, style = MaterialTheme.typography.titleLarge)
            skill.levels.forEach { level ->
                FilledTonalButton(
                    onClick = { onStart(skill.id, level.level) },
                    modifier = Modifier
                        .fillMaxWidth()
                        .testTag("start_${skill.id}_${level.level}"),
                ) {
                    Text(
                        text = stringResource(R.string.home_level, level.level, level.description),
                        style = MaterialTheme.typography.titleMedium,
                        textAlign = TextAlign.Start,
                        modifier = Modifier.fillMaxWidth(),
                    )
                }
            }
        }
    }
}

@Preview(showBackground = true, widthDp = 800, heightDp = 1280)
@Composable
private fun HomeScreenPreview() {
    TpcPlusTheme {
        HomeScreen(
            state = HomeUiState.Ready(
                listOf(Skill("mat.fracoes_equivalentes", "Frações equivalentes", listOf(SkillLevel(1, "Completar: 2/3 = ?/12")))),
            ),
            onRetry = {},
            onStart = { _, _ -> },
            hour = 17,
        )
    }
}
