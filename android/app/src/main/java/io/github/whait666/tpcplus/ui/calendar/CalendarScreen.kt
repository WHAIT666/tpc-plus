package io.github.whait666.tpcplus.ui.calendar

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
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
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import io.github.whait666.tpcplus.R
import io.github.whait666.tpcplus.data.Friend
import io.github.whait666.tpcplus.ui.friend.FriendArt
import io.github.whait666.tpcplus.ui.friend.Mood
import io.github.whait666.tpcplus.ui.theme.ChunkyButton
import io.github.whait666.tpcplus.ui.theme.Coral
import io.github.whait666.tpcplus.ui.theme.GlassCard
import io.github.whait666.tpcplus.ui.theme.GradientScreen
import io.github.whait666.tpcplus.ui.theme.Ink
import io.github.whait666.tpcplus.ui.theme.Mint
import io.github.whait666.tpcplus.ui.theme.Sky
import io.github.whait666.tpcplus.ui.theme.SpeechBubble
import io.github.whait666.tpcplus.ui.theme.StarIcon
import io.github.whait666.tpcplus.ui.theme.Sunshine
import java.time.YearMonth
import java.time.format.TextStyle
import java.util.Locale

private val MaxContentWidth = 720.dp
private val Portuguese: Locale = Locale.forLanguageTag("pt-PT")

/** Each subject's colour on the calendar. */
private fun subjectColor(subject: String): Color = when (subject) {
    "mat" -> Sky
    "hgp" -> Mint
    else -> Coral
}

/** "dezembro" → "Dezembro"; the year only when it is not this year. */
private fun monthTitle(month: YearMonth, thisYear: Int): String {
    val name = month.month.getDisplayName(TextStyle.FULL_STANDALONE, Portuguese).replaceFirstChar { it.titlecase(Portuguese) }
    return if (month.year == thisYear) name else "$name ${month.year}"
}

@Composable
fun CalendarScreen(
    state: CalendarUiState,
    friend: Friend,
    onBack: () -> Unit,
    onReview: (testId: String) -> Unit,
    onRetry: () -> Unit,
    thisYear: Int = java.time.LocalDate.now().year,
) {
    BackHandler(onBack = onBack)
    GradientScreen {
        LazyColumn(
            modifier = Modifier
                .fillMaxSize()
                .safeDrawingPadding(),
            contentPadding = PaddingValues(horizontal = 20.dp, vertical = 16.dp),
            verticalArrangement = Arrangement.spacedBy(14.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            item {
                Row(modifier = Modifier.widthIn(max = MaxContentWidth).fillMaxWidth()) {
                    ChunkyButton(
                        onClick = onBack,
                        color = Color.White,
                        contentColor = Ink,
                        depth = 3.dp,
                        gloss = false,
                        contentPadding = 14.dp,
                        modifier = Modifier.testTag("calendar_back"),
                    ) { Text(stringResource(R.string.calendar_back), style = MaterialTheme.typography.titleSmall) }
                }
            }
            item { Header(state, friend) }
            when (state) {
                CalendarUiState.Loading, CalendarUiState.Unpaired -> item {
                    CircularProgressIndicator(color = Ink, modifier = Modifier.padding(32.dp))
                }
                is CalendarUiState.Error -> item {
                    GlassCard(modifier = Modifier.widthIn(max = MaxContentWidth).fillMaxWidth()) {
                        Column(horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(14.dp), modifier = Modifier.fillMaxWidth()) {
                            Text(state.message, style = MaterialTheme.typography.titleMedium, color = Ink, textAlign = TextAlign.Center)
                            ChunkyButton(onClick = onRetry, modifier = Modifier.widthIn(min = 240.dp).height(60.dp)) {
                                Text(stringResource(R.string.retry), style = MaterialTheme.typography.titleMedium)
                            }
                        }
                    }
                }
                is CalendarUiState.Ready -> state.months.forEach { month ->
                    item(key = month.month.toString()) {
                        Text(
                            monthTitle(month.month, thisYear),
                            style = MaterialTheme.typography.headlineSmall,
                            color = Ink,
                            modifier = Modifier
                                .widthIn(max = MaxContentWidth)
                                .fillMaxWidth()
                                .padding(top = 8.dp, start = 4.dp)
                                .testTag("month_${month.month}"),
                        )
                    }
                    items(month.tests, key = { it.test.id }) { TestRow(it, onReview) }
                }
            }
        }
    }
}

@Composable
private fun Header(state: CalendarUiState, friend: Friend) {
    val count = (state as? CalendarUiState.Ready)?.months?.sumOf { it.tests.size }
    Row(
        verticalAlignment = Alignment.CenterVertically,
        modifier = Modifier
            .widthIn(max = MaxContentWidth)
            .fillMaxWidth(),
    ) {
        FriendArt(friend.species, if (count == 0) Mood.CHEERING else Mood.THINKING, size = 112.dp)
        SpeechBubble(modifier = Modifier.weight(1f)) {
            Text(stringResource(R.string.calendar_title), style = MaterialTheme.typography.headlineMedium, color = Ink)
            if (count != null) {
                Text(
                    if (count == 0) stringResource(R.string.calendar_none) else pluralStringResource(R.plurals.calendar_count, count, count),
                    style = MaterialTheme.typography.titleMedium,
                    color = Ink.copy(alpha = 0.8f),
                )
            }
        }
    }
}

/** One test: a date tile in the subject's colour, the subject, the countdown and, in the last days, a review. */
@Composable
private fun TestRow(item: CalendarTest, onReview: (String) -> Unit) {
    val test = item.test
    val color = subjectColor(test.subject)
    val weekday = item.date.dayOfWeek.getDisplayName(TextStyle.SHORT, Portuguese).trimEnd('.')
    val countdown = when (test.daysLeft) {
        0 -> stringResource(R.string.calendar_today)
        1 -> stringResource(R.string.calendar_tomorrow)
        else -> stringResource(R.string.calendar_in_days, test.daysLeft)
    }
    GlassCard(
        modifier = Modifier
            .widthIn(max = MaxContentWidth)
            .fillMaxWidth()
            .testTag("calendar_${test.id}"),
        padding = 16.dp,
    ) {
        Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(16.dp)) {
                val shape = RoundedCornerShape(18.dp)
                Column(
                    horizontalAlignment = Alignment.CenterHorizontally,
                    modifier = Modifier
                        .size(68.dp)
                        .clip(shape)
                        .background(color)
                        .border(2.5.dp, Ink, shape)
                        .padding(top = 6.dp),
                ) {
                    Text(item.date.dayOfMonth.toString(), style = MaterialTheme.typography.headlineMedium, color = Color.White)
                    Text(weekday, style = MaterialTheme.typography.labelMedium, color = Color.White)
                }
                Column(modifier = Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                    Text(test.subjectTitle, style = MaterialTheme.typography.titleLarge, color = Ink)
                    Text(
                        countdown,
                        style = MaterialTheme.typography.labelLarge,
                        color = Ink,
                        modifier = Modifier
                            .clip(RoundedCornerShape(50))
                            .background(if (test.daysLeft <= 3) Sunshine else color.copy(alpha = 0.18f))
                            .padding(horizontal = 12.dp, vertical = 4.dp),
                    )
                }
            }
            if (test.reviewOffered) {
                ChunkyButton(
                    onClick = { onReview(test.id) },
                    color = Coral,
                    modifier = Modifier
                        .fillMaxWidth()
                        .height(60.dp)
                        .testTag("calendar_review_${test.id}"),
                ) {
                    StarIcon(26.dp)
                    Text(stringResource(R.string.test_review), style = MaterialTheme.typography.titleMedium, modifier = Modifier.padding(start = 10.dp))
                }
            }
        }
    }
}
