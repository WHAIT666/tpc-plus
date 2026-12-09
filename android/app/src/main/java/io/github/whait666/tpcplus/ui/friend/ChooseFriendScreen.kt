package io.github.whait666.tpcplus.ui.friend

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.spring
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import io.github.whait666.tpcplus.R
import io.github.whait666.tpcplus.data.Friend
import io.github.whait666.tpcplus.data.MAX_NAME
import io.github.whait666.tpcplus.data.cleanFriendName
import io.github.whait666.tpcplus.ui.theme.ChunkyButton
import io.github.whait666.tpcplus.ui.theme.GlassCard
import io.github.whait666.tpcplus.ui.theme.GradientScreen
import io.github.whait666.tpcplus.ui.theme.Grape
import io.github.whait666.tpcplus.ui.theme.Ink
import io.github.whait666.tpcplus.ui.theme.Sunshine

/**
 * "Escolhe um amigo": she picks who studies with her, then names it.
 * [current] preselects the friend she already has when she comes back to
 * change it; [startNaming] opens on the name step (screenshots).
 */
@Composable
fun ChooseFriendScreen(
    onDone: (Friend) -> Unit,
    current: Friend? = null,
    onBack: (() -> Unit)? = null,
    startNaming: Boolean = false,
) {
    var species by rememberSaveable { mutableStateOf(current?.species) }
    var naming by rememberSaveable { mutableStateOf(startNaming && current != null) }
    var name by rememberSaveable { mutableStateOf(current?.name.orEmpty()) }

    GradientScreen {
        Column(
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(18.dp),
            modifier = Modifier
                .fillMaxSize()
                .safeDrawingPadding()
                .verticalScroll(rememberScrollState())
                .padding(horizontal = 20.dp, vertical = 24.dp),
        ) {
            val chosen = species
            if (!naming || chosen == null) {
                Picker(species, onPick = { species = it })
                Spacer(Modifier.height(4.dp))
                ChunkyButton(
                    onClick = { naming = true },
                    enabled = chosen != null,
                    modifier = Modifier
                        .widthIn(min = 260.dp)
                        .height(66.dp)
                        .testTag("friend_next"),
                ) { Text(stringResource(R.string.friend_next), style = MaterialTheme.typography.titleLarge) }
                if (onBack != null) {
                    Text(
                        stringResource(R.string.friend_keep),
                        style = MaterialTheme.typography.titleMedium,
                        color = Grape,
                        modifier = Modifier
                            .clip(RoundedCornerShape(50))
                            .clickable(onClick = onBack)
                            .padding(12.dp),
                    )
                }
            } else {
                Naming(
                    species = chosen,
                    name = name,
                    onName = { name = it.take(MAX_NAME) },
                    onBack = { naming = false },
                    onDone = { cleanFriendName(name)?.let { onDone(Friend(chosen, it)) } },
                )
            }
        }
    }
}

@Composable
private fun Picker(selected: Species?, onPick: (Species) -> Unit) {
    Text(
        stringResource(R.string.friend_title),
        style = MaterialTheme.typography.displaySmall,
        color = Ink,
        textAlign = TextAlign.Center,
    )
    Text(
        stringResource(R.string.friend_subtitle),
        style = MaterialTheme.typography.titleMedium,
        color = Ink.copy(alpha = 0.75f),
        textAlign = TextAlign.Center,
    )
    Column(verticalArrangement = Arrangement.spacedBy(14.dp), modifier = Modifier.widthIn(max = 560.dp)) {
        FriendCatalog.chunked(2).forEach { pair ->
            Row(horizontalArrangement = Arrangement.spacedBy(14.dp)) {
                pair.forEach { info ->
                    FriendTile(info, selected == info.species, Modifier.weight(1f)) { onPick(info.species) }
                }
            }
        }
    }
    selected?.let { s ->
        GlassCard(modifier = Modifier.widthIn(max = 560.dp).fillMaxWidth()) {
            Text(stringResource(infoOf(s).personality), style = MaterialTheme.typography.titleMedium, color = Ink, textAlign = TextAlign.Center, modifier = Modifier.fillMaxWidth())
        }
    }
}

@Composable
private fun FriendTile(info: FriendInfo, selected: Boolean, modifier: Modifier, onClick: () -> Unit) {
    val shape = RoundedCornerShape(28.dp)
    // The chosen friend hops.
    val hop = remember { Animatable(1f) }
    LaunchedEffect(selected) {
        if (selected) {
            hop.snapTo(0.9f)
            hop.animateTo(1f, spring(dampingRatio = Spring.DampingRatioHighBouncy, stiffness = Spring.StiffnessMedium))
        }
    }
    Column(
        horizontalAlignment = Alignment.CenterHorizontally,
        modifier = modifier
            .graphicsLayer {
                scaleX = hop.value
                scaleY = hop.value
            }
            .clip(shape)
            .background(if (selected) Sunshine.copy(alpha = 0.35f) else Color.White.copy(alpha = 0.85f))
            .border(if (selected) 3.dp else 1.5.dp, if (selected) Ink else Color.White, shape)
            .clickable(onClick = onClick)
            .padding(vertical = 12.dp)
            .testTag("friend_${info.species.name.lowercase()}"),
    ) {
        FriendArt(info.species, if (selected) Mood.CHEERING else Mood.HAPPY, size = 130.dp)
        Text(stringResource(info.kind), style = MaterialTheme.typography.titleLarge, color = Ink)
    }
}

@Composable
private fun Naming(species: Species, name: String, onName: (String) -> Unit, onBack: () -> Unit, onDone: () -> Unit) {
    val info = infoOf(species)
    FriendArt(species, Mood.CHEERING, size = 200.dp)
    Text(
        stringResource(R.string.friend_name_title),
        style = MaterialTheme.typography.headlineMedium,
        color = Ink,
        textAlign = TextAlign.Center,
    )
    GlassCard(modifier = Modifier.widthIn(max = 480.dp).fillMaxWidth()) {
        Column(verticalArrangement = Arrangement.spacedBy(14.dp), horizontalAlignment = Alignment.CenterHorizontally) {
            OutlinedTextField(
                value = name,
                onValueChange = onName,
                singleLine = true,
                label = { Text(stringResource(R.string.friend_name_label)) },
                textStyle = MaterialTheme.typography.headlineSmall.copy(textAlign = TextAlign.Center, color = Ink),
                shape = RoundedCornerShape(20.dp),
                colors = OutlinedTextFieldDefaults.colors(focusedBorderColor = Grape, unfocusedBorderColor = Ink.copy(alpha = 0.3f)),
                keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Words, imeAction = ImeAction.Done),
                keyboardActions = KeyboardActions(onDone = { onDone() }),
                modifier = Modifier
                    .fillMaxWidth()
                    .testTag("friend_name"),
            )
            Text(stringResource(R.string.friend_name_ideas), style = MaterialTheme.typography.titleSmall, color = Ink.copy(alpha = 0.7f))
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                info.suggestedNames.forEach { suggestion ->
                    ChunkyButton(
                        onClick = { onName(suggestion) },
                        color = if (name == suggestion) Sunshine else Color.White,
                        contentColor = Ink,
                        depth = 3.dp,
                        gloss = false,
                        contentPadding = 14.dp,
                        modifier = Modifier.testTag("name_$suggestion"),
                    ) { Text(suggestion, style = MaterialTheme.typography.titleMedium) }
                }
            }
        }
    }
    ChunkyButton(
        onClick = onDone,
        enabled = cleanFriendName(name) != null,
        modifier = Modifier
            .widthIn(min = 260.dp)
            .height(66.dp)
            .testTag("friend_done"),
    ) { Text(stringResource(R.string.friend_done), style = MaterialTheme.typography.titleLarge) }
    Text(
        stringResource(R.string.friend_back),
        style = MaterialTheme.typography.titleMedium,
        color = Grape,
        modifier = Modifier
            .clip(RoundedCornerShape(50))
            .clickable(onClick = onBack)
            .padding(12.dp),
    )
}
