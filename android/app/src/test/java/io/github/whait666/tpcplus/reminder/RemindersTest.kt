package io.github.whait666.tpcplus.reminder

import io.github.whait666.tpcplus.data.Friend
import io.github.whait666.tpcplus.data.api.UpcomingTest
import io.github.whait666.tpcplus.ui.friend.Species
import java.time.ZoneId
import java.time.ZonedDateTime
import org.junit.Assert.assertEquals
import org.junit.Test

class RemindersTest {
    private val lisbon = ZoneId.of("Europe/Lisbon")
    private fun at(s: String) = ZonedDateTime.of(java.time.LocalDateTime.parse(s), lisbon)

    @Test
    fun twiceADayNeverAtNight() {
        assertEquals(at("2026-12-14T17:30"), nextSlot(at("2026-12-14T08:00")))
        assertEquals(at("2026-12-14T19:30"), nextSlot(at("2026-12-14T17:30")))
        assertEquals(at("2026-12-14T19:30"), nextSlot(at("2026-12-14T18:10")))
        assertEquals(at("2026-12-15T17:30"), nextSlot(at("2026-12-14T19:30")))
        assertEquals(at("2026-12-15T17:30"), nextSlot(at("2026-12-14T23:59")))
    }

    @Test
    fun theFriendInvitesHer() {
        val test = UpcomingTest("t_0000abcd", "mat", "Matemática", "2026-12-17", 3, emptyList(), true)
        assertEquals(
            "Faltam 3 dias para o teste de Matemática!" to "Bambu está à tua espera. Vamos praticar um bocadinho?",
            reminderText(test, Friend(Species.PANDA, "Bambu")),
        )
        assertEquals("O teste de Matemática é amanhã!", reminderText(test.copy(daysLeft = 1), null).first)
        assertEquals("Vamos praticar um bocadinho?", reminderText(test, null).second)
    }
}
