package io.github.whait666.tpcplus.data

import org.robolectric.RuntimeEnvironment
import io.github.whait666.tpcplus.ui.friend.Species
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class FriendStoreTest {
    private val store = PrefsFriendStore(RuntimeEnvironment.getApplication())

    @Test
    fun noFriendUntilShePicksOne() = assertNull(store.read())

    @Test
    fun theFriendSurvivesARestart() {
        store.write(Friend(Species.AXOLOTL, "  Mochi "))
        val again = PrefsFriendStore(RuntimeEnvironment.getApplication())
        assertEquals(Friend(Species.AXOLOTL, "Mochi"), again.read())
    }

    @Test
    fun choosingAgainReplacesTheFriend() {
        store.write(Friend(Species.FOX, "Faísca"))
        store.write(Friend(Species.PENGUIN, "Pingo"))
        assertEquals(Friend(Species.PENGUIN, "Pingo"), store.read())
    }

    @Test
    fun namesAreTrimmedAndShort() {
        assertEquals("Bambu", cleanFriendName("  Bambu  "))
        assertNull(cleanFriendName("   "))
        assertEquals(MAX_NAME, cleanFriendName("x".repeat(40))!!.length)
    }
}
