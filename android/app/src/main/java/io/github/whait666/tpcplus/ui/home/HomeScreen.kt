package io.github.whait666.tpcplus.ui.home

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.IntrinsicSize
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import io.github.whait666.tpcplus.DayPart
import io.github.whait666.tpcplus.R
import io.github.whait666.tpcplus.data.api.Skill
import io.github.whait666.tpcplus.data.api.SkillLevel
import io.github.whait666.tpcplus.data.api.UpcomingTest
import io.github.whait666.tpcplus.dayPartOf
import io.github.whait666.tpcplus.ui.theme.TpcPlusTheme
import io.github.whait666.tpcplus.ui.theme.topicColor
import io.github.whait666.tpcplus.ui.update.UpdateBanner
import io.github.whait666.tpcplus.ui.update.UpdateState
import java.time.LocalTime

/** Content never stretches wider than this on a landscape tablet. */
private val MaxContentWidth = 720.dp

@Composable
fun HomeScreen(
    state: HomeUiState,
    onRetry: () -> Unit,
    onStart: (skillId: String, level: Int) -> Unit,
    onReview: (testId: String) -> Unit = {},
    update: UpdateState = UpdateState.None,
    onUpdate: () -> Unit = {},
    hour: Int = LocalTime.now().hour,
) {
    val greeting = when (dayPartOf(hour)) {
        DayPart.MORNING -> R.string.greeting_morning
        DayPart.AFTERNOON -> R.string.greeting_afternoon
        DayPart.EVENING -> R.string.greeting_evening
    }

    Scaffold { padding ->
        // Everything scrolls together, so test cards sit right under the
        // greeting instead of sliding beneath a fixed header.
        LazyColumn(
            modifier = Modifier
                .fillMaxSize()
                .padding(padding),
            contentPadding = PaddingValues(horizontal = 24.dp, vertical = 24.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            item {
                Text(
                    text = stringResource(greeting),
                    style = MaterialTheme.typography.displaySmall,
                    fontWeight = FontWeight.Bold,
                    color = MaterialTheme.colorScheme.primary,
                    modifier = Modifier.widthIn(max = MaxContentWidth).fillMaxWidth(),
                )
            }
            item { UpdateBanner(update, onUpdate, Modifier.widthIn(max = MaxContentWidth)) }
            when (state) {
                HomeUiState.Loading, HomeUiState.Unpaired -> item { CircularProgressIndicator() }

                is HomeUiState.Error -> item {
                    Column(horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(12.dp)) {
                        Text(state.message, color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.bodyLarge)
                        Button(onClick = onRetry) { Text(stringResource(R.string.retry)) }
                    }
                }

                is HomeUiState.Ready -> {
                    items(state.tests, key = { it.id }) { test -> TestCard(test, onReview) }
                    item {
                        Text(
                            stringResource(R.string.home_choose_topic),
                            style = MaterialTheme.typography.titleLarge,
                            modifier = Modifier.widthIn(max = MaxContentWidth).fillMaxWidth(),
                        )
                    }
                    items(state.skills, key = { it.id }) { skill ->
                        SkillCard(skill, skill.id in state.forTest, onStart)
                    }
                }
            }
        }
    }
}

@Composable
private fun TestCard(test: UpcomingTest, onReview: (String) -> Unit) {
    val countdown = when (test.daysLeft) {
        0 -> stringResource(R.string.test_today, test.subjectTitle)
        1 -> stringResource(R.string.test_tomorrow, test.subjectTitle)
        else -> stringResource(R.string.test_in_days, test.subjectTitle, test.daysLeft)
    }
    Card(
        colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.primaryContainer),
        shape = RoundedCornerShape(24.dp),
        modifier = Modifier
            .widthIn(max = MaxContentWidth)
            .fillMaxWidth()
            .testTag("test_${test.id}"),
    ) {
        Column(modifier = Modifier.padding(20.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Text(countdown, style = MaterialTheme.typography.titleLarge, fontWeight = FontWeight.SemiBold)
            if (test.reviewOffered) {
                Button(
                    onClick = { onReview(test.id) },
                    modifier = Modifier
                        .fillMaxWidth()
                        .height(56.dp)
                        .testTag("review_${test.id}"),
                ) { Text(stringResource(R.string.test_review), style = MaterialTheme.typography.titleMedium) }
            }
        }
    }
}

@Composable
private fun SkillCard(skill: Skill, forTest: Boolean, onStart: (String, Int) -> Unit) {
    val accent = topicColor(skill.id)
    Card(
        shape = RoundedCornerShape(24.dp),
        modifier = Modifier
            .widthIn(max = MaxContentWidth)
            .fillMaxWidth(),
    ) {
        Row(modifier = Modifier.height(IntrinsicSize.Min)) {
            // A strip of the topic's colour, so each topic is recognisable at a glance.
            Box(
                Modifier
                    .width(8.dp)
                    .fillMaxHeight()
                    .background(accent),
            )
            Column(modifier = Modifier.padding(20.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                    Text(
                        skill.title,
                        style = MaterialTheme.typography.titleLarge,
                        fontWeight = FontWeight.SemiBold,
                        modifier = Modifier.weight(1f, fill = false),
                    )
                    if (forTest) {
                        Text(
                            stringResource(R.string.for_the_test),
                            style = MaterialTheme.typography.labelLarge,
                            color = MaterialTheme.colorScheme.onPrimary,
                            modifier = Modifier
                                .clip(RoundedCornerShape(50))
                                .background(MaterialTheme.colorScheme.primary)
                                .padding(horizontal = 10.dp, vertical = 4.dp)
                                .testTag("for_test_${skill.id}"),
                        )
                    }
                }
                skill.levels.forEach { level -> LevelRow(skill.id, level, accent, onStart) }
            }
        }
    }
}

@Composable
private fun LevelRow(skillId: String, level: SkillLevel, accent: Color, onStart: (String, Int) -> Unit) {
    Row(
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(14.dp),
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(16.dp))
            .background(MaterialTheme.colorScheme.surfaceVariant)
            .clickable { onStart(skillId, level.level) }
            .padding(horizontal = 14.dp, vertical = 12.dp)
            .testTag("start_${skillId}_${level.level}"),
    ) {
        Box(
            contentAlignment = Alignment.Center,
            modifier = Modifier
                .size(40.dp)
                .background(accent, CircleShape),
        ) {
            Text(level.level.toString(), style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold, color = Color.White)
        }
        Text(
            text = level.description,
            style = MaterialTheme.typography.titleMedium,
            modifier = Modifier.weight(1f),
        )
    }
}

@Preview(showBackground = true, widthDp = 800, heightDp = 1280)
@Composable
private fun HomeScreenPreview() {
    TpcPlusTheme {
        HomeScreen(
            state = HomeUiState.Ready(
                skills = listOf(
                    Skill(
                        "mat.fracoes_equivalentes",
                        "Frações equivalentes",
                        listOf(SkillLevel(1, "Completar: 2/3 = ?/12"), SkillLevel(2, "Simplificar até à fração irredutível")),
                    ),
                ),
                tests = listOf(UpcomingTest("t_1", "mat", "Matemática", "2026-12-17", 2, emptyList(), true)),
                forTest = setOf("mat.fracoes_equivalentes"),
            ),
            onRetry = {},
            onStart = { _, _ -> },
            hour = 17,
        )
    }
}
