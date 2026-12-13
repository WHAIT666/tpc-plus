package io.github.whait666.tpcplus.ui.home

import androidx.compose.foundation.background
import androidx.compose.foundation.border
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
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import io.github.whait666.tpcplus.DayPart
import io.github.whait666.tpcplus.R
import io.github.whait666.tpcplus.data.Friend
import io.github.whait666.tpcplus.data.api.Skill
import io.github.whait666.tpcplus.data.api.SkillLevel
import io.github.whait666.tpcplus.data.api.UpcomingTest
import io.github.whait666.tpcplus.dayPartOf
import io.github.whait666.tpcplus.ui.friend.FriendArt
import io.github.whait666.tpcplus.ui.friend.Mood
import io.github.whait666.tpcplus.ui.friend.Species
import io.github.whait666.tpcplus.ui.theme.CalendarIcon
import io.github.whait666.tpcplus.ui.theme.ChunkyButton
import io.github.whait666.tpcplus.ui.theme.Coral
import io.github.whait666.tpcplus.ui.theme.CountdownIcon
import io.github.whait666.tpcplus.ui.theme.GlassCard
import io.github.whait666.tpcplus.ui.theme.GradientScreen
import io.github.whait666.tpcplus.ui.theme.Ink
import io.github.whait666.tpcplus.ui.theme.LockIcon
import io.github.whait666.tpcplus.ui.theme.Pill
import io.github.whait666.tpcplus.ui.theme.SpeechBubble
import io.github.whait666.tpcplus.ui.theme.StarIcon
import io.github.whait666.tpcplus.ui.theme.Sunshine
import io.github.whait666.tpcplus.ui.theme.TopicIcon
import io.github.whait666.tpcplus.ui.theme.TopicStyle
import io.github.whait666.tpcplus.ui.theme.TpcPlusTheme
import io.github.whait666.tpcplus.ui.theme.topicStyle
import io.github.whait666.tpcplus.ui.update.UpdateBanner
import io.github.whait666.tpcplus.ui.update.UpdateState
import java.time.LocalTime

/** Content never stretches wider than this on a landscape tablet. */
private val MaxContentWidth = 720.dp

private val DemoFriend = Friend(Species.FOX, "Faísca")

@Composable
fun HomeScreen(
    state: HomeUiState,
    onRetry: () -> Unit,
    onStart: (skillId: String, level: Int) -> Unit,
    onReview: (testId: String) -> Unit = {},
    update: UpdateState = UpdateState.None,
    onUpdate: () -> Unit = {},
    friend: Friend = DemoFriend,
    onFriend: () -> Unit = {},
    onCalendar: (() -> Unit)? = null,
    hour: Int = LocalTime.now().hour,
) {
    val part = dayPartOf(hour)
    GradientScreen {
        // Everything scrolls together, so test cards sit right under the
        // greeting instead of sliding beneath a fixed header.
        LazyColumn(
            modifier = Modifier
                .fillMaxSize()
                .safeDrawingPadding(),
            contentPadding = PaddingValues(horizontal = 20.dp, vertical = 16.dp),
            verticalArrangement = Arrangement.spacedBy(18.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            item { Header(part, friend, offline = state is HomeUiState.Error, onFriend = onFriend) }
            item { UpdateBanner(update, onUpdate, Modifier.widthIn(max = MaxContentWidth)) }
            when (state) {
                HomeUiState.Loading, HomeUiState.Unpaired -> item {
                    CircularProgressIndicator(color = Ink, modifier = Modifier.padding(32.dp))
                }

                is HomeUiState.Error -> item { ErrorCard(state.message, onRetry) }

                is HomeUiState.Ready -> {
                    items(state.tests, key = { it.id }) { test -> TestCard(test, onReview) }
                    if (onCalendar != null) item { CalendarButton(onCalendar) }
                    item { SectionTitle() }
                    items(state.skills, key = { it.id }) { skill ->
                        SkillCard(skill, skill.id in state.forTest, onStart)
                    }
                }
            }
        }
    }
}

/** Her friend waves and says hello in a speech bubble. Tapping the friend lets her change it. */
@Composable
private fun Header(part: DayPart, friend: Friend, offline: Boolean, onFriend: () -> Unit) {
    val greeting = when (part) {
        DayPart.MORNING -> R.string.greeting_morning
        DayPart.AFTERNOON -> R.string.greeting_afternoon
        DayPart.EVENING -> R.string.greeting_evening
    }
    Row(
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(8.dp),
        modifier = Modifier
            .widthIn(max = MaxContentWidth)
            .fillMaxWidth(),
    ) {
        Column(
            horizontalAlignment = Alignment.CenterHorizontally,
            modifier = Modifier
                .clip(RoundedCornerShape(24.dp))
                .clickable(role = Role.Button, onClickLabel = stringResource(R.string.home_change_friend), onClick = onFriend)
                .testTag("friend"),
        ) {
            FriendArt(friend.species, if (offline) Mood.SLEEPY else Mood.HAPPY, size = 132.dp)
            Pill(friend.name, Color.White)
        }
        SpeechBubble(modifier = Modifier.weight(1f)) {
            Text(stringResource(greeting), style = MaterialTheme.typography.headlineLarge, color = Ink)
            Text(
                stringResource(if (offline) R.string.home_offline else R.string.home_subtitle),
                style = MaterialTheme.typography.titleMedium,
                color = Ink.copy(alpha = 0.8f),
            )
        }
    }
}

/** Opens the calendar with every test of the term. */
@Composable
private fun CalendarButton(onClick: () -> Unit) {
    ChunkyButton(
        onClick = onClick,
        color = Color.White,
        contentColor = Ink,
        depth = 4.dp,
        gloss = false,
        contentPadding = 14.dp,
        shape = RoundedCornerShape(22.dp),
        modifier = Modifier
            .widthIn(max = MaxContentWidth)
            .fillMaxWidth()
            .testTag("open_calendar"),
    ) {
        CalendarIcon(40.dp)
        Text(
            stringResource(R.string.home_calendar),
            style = MaterialTheme.typography.titleMedium,
            color = Ink,
            modifier = Modifier
                .weight(1f)
                .padding(horizontal = 14.dp),
        )
        Text("▶", color = Coral, style = MaterialTheme.typography.labelLarge)
    }
}

@Composable
private fun SectionTitle() {
    Text(
        stringResource(R.string.home_choose_topic),
        style = MaterialTheme.typography.headlineSmall,
        color = Ink,
        modifier = Modifier
            .widthIn(max = MaxContentWidth)
            .fillMaxWidth()
            .padding(top = 6.dp, start = 4.dp),
    )
}

@Composable
private fun ErrorCard(message: String, onRetry: () -> Unit) {
    GlassCard(
        modifier = Modifier
            .widthIn(max = MaxContentWidth)
            .fillMaxWidth(),
    ) {
        Column(
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(14.dp),
            modifier = Modifier.fillMaxWidth(),
        ) {
            Text(message, style = MaterialTheme.typography.titleMedium, color = Ink, textAlign = TextAlign.Center)
            ChunkyButton(
                onClick = onRetry,
                modifier = Modifier
                    .widthIn(min = 240.dp)
                    .height(60.dp),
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
    GlassCard(
        modifier = Modifier
            .widthIn(max = MaxContentWidth)
            .fillMaxWidth()
            .testTag("test_${test.id}"),
    ) {
        Column(verticalArrangement = Arrangement.spacedBy(16.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(16.dp)) {
                CountdownIcon(test.daysLeft, 64.dp)
                Text(countdown, style = MaterialTheme.typography.titleLarge, color = Ink, modifier = Modifier.weight(1f))
            }
            if (test.reviewOffered) {
                ChunkyButton(
                    onClick = { onReview(test.id) },
                    color = Coral,
                    modifier = Modifier
                        .fillMaxWidth()
                        .height(64.dp)
                        .testTag("review_${test.id}"),
                ) {
                    StarIcon(28.dp)
                    Text(
                        stringResource(R.string.test_review),
                        style = MaterialTheme.typography.titleLarge,
                        modifier = Modifier.padding(start = 10.dp),
                    )
                }
            }
        }
    }
}

@Composable
private fun SkillCard(skill: Skill, forTest: Boolean, onStart: (String, Int) -> Unit) {
    val style = topicStyle(skill.id)
    GlassCard(
        modifier = Modifier
            .widthIn(max = MaxContentWidth)
            .fillMaxWidth(),
        padding = 18.dp,
    ) {
        Column(verticalArrangement = Arrangement.spacedBy(14.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(14.dp)) {
                Box(
                    contentAlignment = Alignment.Center,
                    modifier = Modifier
                        .size(64.dp)
                        .background(style.tint, CircleShape),
                ) { TopicIcon(skill.id, 46.dp) }
                Column(modifier = Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                    Text(skill.title, style = MaterialTheme.typography.titleLarge, color = Ink)
                    if (forTest) {
                        Pill(
                            stringResource(R.string.for_the_test),
                            Sunshine,
                            modifier = Modifier.testTag("for_test_${skill.id}"),
                            leading = { StarIcon(16.dp) },
                        )
                    }
                }
            }
            skill.levels.forEach { level -> LevelButton(skill.id, level, style, locked = level.level > skill.unlockedLevel, onStart) }
        }
    }
}

/**
 * A level as one chunky coloured button: the number, what it practises, and
 * "play". A locked level is greyed with a padlock and says what opens it.
 */
@Composable
private fun LevelButton(skillId: String, level: SkillLevel, style: TopicStyle, locked: Boolean, onStart: (String, Int) -> Unit) {
    ChunkyButton(
        onClick = { onStart(skillId, level.level) },
        enabled = !locked,
        color = style.tint,
        contentColor = Ink,
        shape = RoundedCornerShape(22.dp),
        depth = 4.dp,
        gloss = false,
        contentPadding = 12.dp,
        modifier = Modifier
            .fillMaxWidth()
            .testTag("start_${skillId}_${level.level}"),
    ) {
        Box(
            contentAlignment = Alignment.Center,
            modifier = Modifier
                .size(42.dp)
                .background(if (locked) Color(0xFFCFC7DE) else style.color, CircleShape)
                .border(2.dp, if (locked) Color(0xFFB3A9C6) else Ink, CircleShape),
        ) {
            Text(level.level.toString(), style = MaterialTheme.typography.titleLarge, color = Color.White)
        }
        Column(
            modifier = Modifier
                .weight(1f)
                .padding(horizontal = 14.dp),
        ) {
            Text(
                text = level.description,
                style = MaterialTheme.typography.titleMedium,
                color = if (locked) Ink.copy(alpha = 0.45f) else Ink,
            )
            if (locked) {
                Text(
                    stringResource(R.string.home_locked, level.level - 1),
                    style = MaterialTheme.typography.labelMedium,
                    color = Ink.copy(alpha = 0.6f),
                    modifier = Modifier.testTag("locked_${skillId}_${level.level}"),
                )
            }
        }
        if (locked) {
            LockIcon(34.dp, body = Color(0xFFE6E0F0))
        } else {
            Box(
                contentAlignment = Alignment.Center,
                modifier = Modifier
                    .size(34.dp)
                    .background(Color.White, CircleShape)
                    .border(2.dp, Ink, CircleShape),
            ) {
                Text("▶", color = style.color, style = MaterialTheme.typography.labelLarge)
            }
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
