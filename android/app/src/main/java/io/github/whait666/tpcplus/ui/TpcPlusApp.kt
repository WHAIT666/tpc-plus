package io.github.whait666.tpcplus.ui

import android.Manifest
import android.os.Build
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.runtime.Composable
import androidx.compose.ui.platform.LocalContext
import io.github.whait666.tpcplus.reminder.Reminders
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LifecycleEventEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import io.github.whait666.tpcplus.AppContainer
import io.github.whait666.tpcplus.BuildConfig
import io.github.whait666.tpcplus.data.Friend
import io.github.whait666.tpcplus.ui.calendar.CalendarScreen
import io.github.whait666.tpcplus.ui.calendar.CalendarUiState
import io.github.whait666.tpcplus.ui.calendar.CalendarViewModel
import io.github.whait666.tpcplus.ui.friend.ChooseFriendScreen
import io.github.whait666.tpcplus.ui.update.UpdateState
import io.github.whait666.tpcplus.ui.update.UpdateViewModel
import io.github.whait666.tpcplus.ui.home.HomeScreen
import io.github.whait666.tpcplus.ui.home.HomeUiState
import io.github.whait666.tpcplus.ui.home.HomeViewModel
import io.github.whait666.tpcplus.ui.pairing.PairingScreen
import io.github.whait666.tpcplus.ui.pairing.PairingViewModel
import io.github.whait666.tpcplus.ui.session.Key
import io.github.whait666.tpcplus.ui.session.Phase
import io.github.whait666.tpcplus.ui.session.SessionActions
import io.github.whait666.tpcplus.ui.session.SessionScreen
import io.github.whait666.tpcplus.ui.session.SessionViewModel
import io.github.whait666.tpcplus.ui.session.Voice

/**
 * The app's root: pairing until the device has a token, then home, and a
 * session on top of home while she practises. If the server stops
 * recognising the token (the device was revoked), the token is dropped and
 * pairing starts again.
 */
@Composable
fun TpcPlusApp(container: AppContainer) {
    var paired by rememberSaveable { mutableStateOf(container.tokens.read() != null) }
    // The open session, if any: a skill and level, or a review for a test
    // (sessionReview), and a counter so "Mais uma" gets a new one.
    var sessionSkill by rememberSaveable { mutableStateOf<String?>(null) }
    var sessionReview by rememberSaveable { mutableStateOf<String?>(null) }
    var sessionLevel by rememberSaveable { mutableIntStateOf(0) }
    var sessionCount by rememberSaveable { mutableIntStateOf(0) }
    // Her friend lives on the tablet only. Devices paired before friends
    // existed meet the chooser once; she can come back to change it.
    var friend by remember { mutableStateOf(container.friends.read()) }
    var choosingFriend by rememberSaveable { mutableStateOf(false) }
    var calendarOpen by rememberSaveable { mutableStateOf(false) }

    // Release builds look for a newer version once paired (ADR-023); debug
    // builds come from CI artifacts and never update themselves.
    val updates = if (BuildConfig.UPDATES_ENABLED) {
        viewModel {
            UpdateViewModel(container.api, BuildConfig.VERSION_CODE, container.apkSource, container.apkInstaller)
        }
    } else {
        null
    }
    val update by updates?.state?.collectAsStateWithLifecycle() ?: remember { mutableStateOf(UpdateState.None) }
    // Again whenever the app comes back: a tablet keeps it open for days, or
    // was offline at launch. check() does nothing while an update is shown.
    LaunchedEffect(paired) { if (paired) updates?.check() }
    LifecycleEventEffect(Lifecycle.Event.ON_START) { if (paired) updates?.check() }

    val unpair = {
        container.tokens.clear()
        sessionSkill = null
        sessionReview = null
        paired = false
    }

    // Study reminders: ask once for permission to notify (Android 13+), then
    // keep the next alarm set while the tablet is paired.
    val context = LocalContext.current
    val askToNotify = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { }
    LaunchedEffect(paired, friend) {
        if (!paired || friend == null) return@LaunchedEffect
        Reminders.schedule(context)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU && !Reminders.canNotify(context)) {
            askToNotify.launch(Manifest.permission.POST_NOTIFICATIONS)
        }
    }

    val current = friend
    when {
        !paired -> {
            val vm = viewModel { PairingViewModel(container.api, container.tokens) }
            val state by vm.state.collectAsStateWithLifecycle()
            LaunchedEffect(state.paired) { if (state.paired) paired = true }
            PairingScreen(state = state, onCodeChange = vm::onCodeChange, onSubmit = vm::submit)
        }

        current == null || choosingFriend -> ChooseFriendScreen(
            current = current,
            onBack = if (current != null) ({ choosingFriend = false }) else null,
            onDone = { chosen: Friend ->
                container.friends.write(chosen)
                friend = chosen
                choosingFriend = false
            },
        )

        calendarOpen && sessionSkill == null && sessionReview == null -> {
            val vm = viewModel(key = "calendar") { CalendarViewModel(container.api) }
            val state by vm.state.collectAsStateWithLifecycle()
            LaunchedEffect(state) { if (state is CalendarUiState.Unpaired) unpair() }
            CalendarScreen(
                state = state,
                friend = current,
                onBack = { calendarOpen = false },
                onRetry = vm::load,
                onReview = { testId ->
                    sessionCount++
                    sessionSkill = null
                    sessionReview = testId
                },
            )
        }

        sessionSkill != null || sessionReview != null -> {
            val skill = sessionSkill
            val review = sessionReview
            val level = sessionLevel
            val vm = viewModel(key = "session-$skill-$review-$level-$sessionCount") {
                SessionViewModel(container.api) {
                    if (review != null) startReview(review) else startSession(skill!!, level)
                }
            }
            val state by vm.state.collectAsStateWithLifecycle()
            LaunchedEffect(state.phase) { if (state.phase == Phase.UNPAIRED) unpair() }
            // The level this session opens with 4 of 5 right: only when it is
            // the highest one open and not the last (the server decides; the
            // summary just celebrates it).
            val home = viewModel { HomeViewModel(container.api) }
            val homeState by home.state.collectAsStateWithLifecycle()
            val topic = (homeState as? HomeUiState.Ready)?.skills?.find { it.id == skill }
            val unlocks = topic?.takeIf { review == null && level == it.unlockedLevel && level < it.levels.size }?.let { level + 1 }
            val context = LocalContext.current
            val scope = rememberCoroutineScope()
            val voice = remember { Voice(context, container.api, scope) }
            // Silent until she asks to listen. After that each new explanation
            // is read too, as in a conversation, until the session ends.
            var listening by rememberSaveable(sessionCount) { mutableStateOf(false) }
            LaunchedEffect(state.index, state.clue, state.talk, state.feedback, state.phase) {
                val clips = state.voice
                if (listening && clips != null) voice.play(clips) else voice.stop()
            }
            LaunchedEffect(state.ask.turns.size) {
                val clips = state.ask.turns.lastOrNull()?.voice
                if (listening && clips != null) voice.play(clips)
            }
            SessionScreen(
                friend = current.species,
                unlocks = unlocks,
                reading = voice.reading,
                state = state,
                actions = object : SessionActions {
                    override fun onKey(key: Key) = vm.onKey(key)
                    override fun onSubmit() = vm.submit()
                    override fun onChoose(option: Int) = vm.choose(option)
                    override fun onRetry() = vm.retry()
                    override fun onNext() = vm.next()
                    override fun onSkip() = vm.skip()
                    override fun onTalk() = vm.startTalk()
                    override fun onLeaveTalk() = vm.leaveTalk()
                    override fun onAsk() = vm.toggleAsk()
                    override fun onAskText(text: String) = vm.onAskText(text)
                    override fun onAskSend() = vm.sendQuestion()
                    override fun onListen() {
                        listening = true
                        state.voice?.let(voice::play)
                    }
                    override fun onListenReply(clips: List<String>) {
                        listening = true
                        voice.play(clips)
                    }
                    override fun onExit() {
                        sessionSkill = null
                        sessionReview = null
                    }
                    override fun onAgain() {
                        sessionCount++
                    }
                },
            )
        }

        else -> {
            val vm = viewModel { HomeViewModel(container.api) }
            val state by vm.state.collectAsStateWithLifecycle()
            LaunchedEffect(state) { if (state is HomeUiState.Unpaired) unpair() }
            // Back from a session or the calendar: a level she just unlocked opens.
            LaunchedEffect(Unit) { vm.refresh() }
            HomeScreen(
                state = state,
                onRetry = vm::load,
                onStart = { skill, level ->
                    sessionLevel = level
                    sessionCount++
                    sessionReview = null
                    sessionSkill = skill
                },
                onReview = { testId ->
                    sessionCount++
                    sessionSkill = null
                    sessionReview = testId
                },
                update = update,
                onUpdate = { updates?.update() },
                friend = current,
                onFriend = { choosingFriend = true },
                onCalendar = { calendarOpen = true },
            )
        }
    }
}
