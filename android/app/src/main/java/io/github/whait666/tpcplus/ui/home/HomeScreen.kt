package io.github.whait666.tpcplus.ui.home

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ElevatedCard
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
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import io.github.whait666.tpcplus.DayPart
import io.github.whait666.tpcplus.R
import io.github.whait666.tpcplus.data.api.Skill
import io.github.whait666.tpcplus.data.api.SkillLevel
import io.github.whait666.tpcplus.data.api.UpcomingTest
import io.github.whait666.tpcplus.dayPartOf
import io.github.whait666.tpcplus.ui.theme.Coral
import io.github.whait666.tpcplus.ui.theme.HeaderBrush
import io.github.whait666.tpcplus.ui.theme.Ink
import io.github.whait666.tpcplus.ui.theme.Mascot
import io.github.whait666.tpcplus.ui.theme.Sunshine
import io.github.whait666.tpcplus.ui.theme.TopicStyle
import io.github.whait666.tpcplus.ui.theme.TpcPlusTheme
import io.github.whait666.tpcplus.ui.theme.topicStyle
import io.github.whait666.tpcplus.ui.update.UpdateBanner
import io.github.whait666.tpcplus.ui.update.UpdateState
import java.time.LocalTime

/** Content never stretches wider than this on a landscape tablet. */
private val MaxContentWidth = 720.dp

private val SunshineTint = Color(0xFFFFF0C7)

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
    val part = dayPartOf(hour)
    Scaffold(containerColor = MaterialTheme.colorScheme.background) { padding ->
        // Everything scrolls together, so test cards sit right under the
        // greeting instead of sliding beneath a fixed header.
        LazyColumn(
            modifier = Modifier
                .fillMaxSize()
                .padding(padding),
            contentPadding = PaddingValues(horizontal = 20.dp, vertical = 20.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            item { Header(part) }
            item { UpdateBanner(update, onUpdate, Modifier.widthIn(max = MaxContentWidth)) }
            when (state) {
                HomeUiState.Loading, HomeUiState.Unpaired -> item {
                    CircularProgressIndicator(modifier = Modifier.padding(32.dp))
                }

                is HomeUiState.Error -> item { ErrorCard(state.message, onRetry) }

                is HomeUiState.Ready -> {
                    items(state.tests, key = { it.id }) { test -> TestCard(test, onReview) }
                    item { SectionTitle() }
                    items(state.skills, key = { it.id }) { skill ->
                        SkillCard(skill, skill.id in state.forTest, onStart)
                    }
                }
            }
        }
    }
}

/** The greeting on a bright banner, with the owl that cheers her on. */
@Composable
private fun Header(part: DayPart) {
    val greeting = when (part) {
        DayPart.MORNING -> R.string.greeting_morning
        DayPart.AFTERNOON -> R.string.greeting_afternoon
        DayPart.EVENING -> R.string.greeting_evening
    }
    Row(
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(16.dp),
        modifier = Modifier
            .widthIn(max = MaxContentWidth)
            .fillMaxWidth()
            .clip(RoundedCornerShape(32.dp))
            .background(HeaderBrush)
            .padding(horizontal = 20.dp, vertical = 24.dp),
    ) {
        Mascot(size = 76.dp)
        Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(stringResource(greeting), style = MaterialTheme.typography.displaySmall, color = Color.White)
            Text(
                stringResource(R.string.home_subtitle),
                style = MaterialTheme.typography.titleMedium,
                color = Color.White.copy(alpha = 0.92f),
            )
        }
    }
}

@Composable
private fun SectionTitle() {
    Row(
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(10.dp),
        modifier = Modifier
            .widthIn(max = MaxContentWidth)
            .fillMaxWidth()
            .padding(top = 8.dp, start = 4.dp),
    ) {
        Text("✏️", fontSize = 26.sp)
        Text(stringResource(R.string.home_choose_topic), style = MaterialTheme.typography.headlineSmall)
    }
}

@Composable
private fun ErrorCard(message: String, onRetry: () -> Unit) {
    ElevatedCard(
        colors = CardDefaults.elevatedCardColors(containerColor = Color.White),
        shape = RoundedCornerShape(28.dp),
        modifier = Modifier
            .widthIn(max = MaxContentWidth)
            .fillMaxWidth(),
    ) {
        Column(
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(12.dp),
            modifier = Modifier
                .fillMaxWidth()
                .padding(24.dp),
        ) {
            Text("📡", fontSize = 48.sp)
            Text(message, style = MaterialTheme.typography.titleMedium, textAlign = TextAlign.Center)
            Button(
                onClick = onRetry,
                modifier = Modifier
                    .widthIn(min = 220.dp)
                    .height(56.dp),
            ) { Text(stringResource(R.string.retry), style = MaterialTheme.typography.titleMedium) }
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
    Column(
        verticalArrangement = Arrangement.spacedBy(14.dp),
        modifier = Modifier
            .widthIn(max = MaxContentWidth)
            .fillMaxWidth()
            .clip(RoundedCornerShape(28.dp))
            .background(SunshineTint)
            .padding(20.dp)
            .testTag("test_${test.id}"),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(14.dp)) {
            EmojiBadge(if (test.daysLeft == 0) "🍀" else "📅", Sunshine.copy(alpha = 0.45f))
            Text(countdown, style = MaterialTheme.typography.titleLarge, color = Ink)
        }
        if (test.reviewOffered) {
            Button(
                onClick = { onReview(test.id) },
                colors = ButtonDefaults.buttonColors(containerColor = Coral, contentColor = Color.White),
                modifier = Modifier
                    .fillMaxWidth()
                    .height(60.dp)
                    .testTag("review_${test.id}"),
            ) {
                Text("⭐", fontSize = 22.sp)
                Text(
                    stringResource(R.string.test_review),
                    style = MaterialTheme.typography.titleLarge,
                    modifier = Modifier.padding(start = 10.dp),
                )
            }
        }
    }
}

@Composable
private fun SkillCard(skill: Skill, forTest: Boolean, onStart: (String, Int) -> Unit) {
    val style = topicStyle(skill.id)
    ElevatedCard(
        colors = CardDefaults.elevatedCardColors(containerColor = Color.White),
        elevation = CardDefaults.elevatedCardElevation(defaultElevation = 3.dp),
        shape = RoundedCornerShape(28.dp),
        modifier = Modifier
            .widthIn(max = MaxContentWidth)
            .fillMaxWidth(),
    ) {
        Column(modifier = Modifier.padding(18.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(14.dp)) {
                EmojiBadge(style.emoji, style.tint)
                Column(modifier = Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                    Text(skill.title, style = MaterialTheme.typography.titleLarge, color = Ink)
                    if (forTest) ForTestChip(skill.id)
                }
            }
            skill.levels.forEach { level -> LevelButton(skill.id, level, style, onStart) }
        }
    }
}

@Composable
private fun ForTestChip(skillId: String) {
    Row(
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(6.dp),
        modifier = Modifier
            .clip(RoundedCornerShape(50))
            .background(Sunshine)
            .padding(horizontal = 12.dp, vertical = 4.dp)
            .testTag("for_test_$skillId"),
    ) {
        Text("⭐", fontSize = 14.sp)
        Text(stringResource(R.string.for_the_test), style = MaterialTheme.typography.labelLarge, color = Ink)
    }
}

@Composable
private fun EmojiBadge(emoji: String, background: Color) {
    Box(
        contentAlignment = Alignment.Center,
        modifier = Modifier
            .size(60.dp)
            .background(background, CircleShape),
    ) {
        Text(emoji, fontSize = 32.sp)
    }
}

/** A level as one big, round, coloured button: the number, what it practises, and "play". */
@Composable
private fun LevelButton(skillId: String, level: SkillLevel, style: TopicStyle, onStart: (String, Int) -> Unit) {
    Row(
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(14.dp),
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(22.dp))
            .background(style.tint)
            .clickable { onStart(skillId, level.level) }
            .padding(12.dp)
            .testTag("start_${skillId}_${level.level}"),
    ) {
        Box(
            contentAlignment = Alignment.Center,
            modifier = Modifier
                .size(44.dp)
                .background(style.color, CircleShape),
        ) {
            Text(level.level.toString(), style = MaterialTheme.typography.titleLarge, color = Color.White)
        }
        Text(
            text = level.description,
            style = MaterialTheme.typography.titleMedium,
            color = Ink,
            modifier = Modifier.weight(1f),
        )
        Box(
            contentAlignment = Alignment.Center,
            modifier = Modifier
                .size(36.dp)
                .background(Color.White, CircleShape),
        ) {
            Text("▶", color = style.color, fontSize = 16.sp)
        }
    }
}

@Preview(showBackground = true, widthDp = 411, heightDp = 891)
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
