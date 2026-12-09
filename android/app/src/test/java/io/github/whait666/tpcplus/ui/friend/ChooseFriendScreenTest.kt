package io.github.whait666.tpcplus.ui.friend

import androidx.compose.ui.test.assertIsEnabled
import androidx.compose.ui.test.assertIsNotEnabled
import androidx.compose.ui.test.assertTextContains
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performScrollTo
import androidx.compose.ui.test.performTextReplacement
import io.github.whait666.tpcplus.data.Friend
import io.github.whait666.tpcplus.ui.theme.TpcPlusTheme
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

@RunWith(RobolectricTestRunner::class)
@Config(qualifiers = "w800dp-h1280dp-xhdpi")
class ChooseFriendScreenTest {
    @get:Rule
    val compose = createComposeRule()

    private val chosen = mutableListOf<Friend>()

    private fun show(current: Friend? = null, onBack: (() -> Unit)? = null) {
        compose.setContent { TpcPlusTheme { ChooseFriendScreen(onDone = { chosen += it }, current = current, onBack = onBack) } }
    }

    @Test
    fun sheMustPickAFriendFirst() {
        show()
        compose.onNodeWithTag("friend_next").performScrollTo().assertIsNotEnabled()
        compose.onNodeWithTag("friend_panda").performClick()
        compose.onNodeWithText("Calmo e paciente. Acha que errar faz parte de aprender.").performScrollTo()
        compose.onNodeWithTag("friend_next").performScrollTo().assertIsEnabled()
    }

    @Test
    fun aSuggestedNameNeedsNoKeyboard() {
        show()
        compose.onNodeWithTag("friend_panda").performClick()
        compose.onNodeWithTag("friend_next").performScrollTo().performClick()
        compose.onNodeWithTag("friend_done").performScrollTo().assertIsNotEnabled()
        compose.onNodeWithTag("name_Bambu").performScrollTo().performClick()
        compose.onNodeWithTag("friend_done").performScrollTo().performClick()
        assertEquals(listOf(Friend(Species.PANDA, "Bambu")), chosen)
    }

    @Test
    fun sheCanTypeHerOwnName() {
        show()
        compose.onNodeWithTag("friend_axolotl").performClick()
        compose.onNodeWithTag("friend_next").performScrollTo().performClick()
        compose.onNodeWithTag("friend_name").performTextReplacement("  Estrela ")
        compose.onNodeWithTag("friend_done").performScrollTo().performClick()
        assertEquals(listOf(Friend(Species.AXOLOTL, "Estrela")), chosen)
    }

    @Test
    fun changingKeepsTheCurrentFriendUntilShePicksAnother() {
        var backed = false
        show(current = Friend(Species.PENGUIN, "Pingo"), onBack = { backed = true })
        compose.onNodeWithTag("friend_next").performScrollTo().assertIsEnabled().performClick()
        compose.onNodeWithTag("friend_name").assertTextContains("Pingo")
        compose.onNodeWithText("Escolher outro").performScrollTo().performClick()
        compose.onNodeWithText("Deixar como está").performScrollTo().performClick()
        assertEquals(true, backed)
        assertEquals(emptyList<Friend>(), chosen)
    }
}
