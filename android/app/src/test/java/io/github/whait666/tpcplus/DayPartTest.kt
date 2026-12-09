package io.github.whait666.tpcplus

import org.junit.Assert.assertEquals
import org.junit.Assert.assertThrows
import org.junit.Test

class DayPartTest {
    @Test
    fun everyHourHasTheRightGreeting() {
        val want = mapOf(
            0 to DayPart.EVENING,
            5 to DayPart.EVENING,
            6 to DayPart.MORNING,
            11 to DayPart.MORNING,
            12 to DayPart.AFTERNOON,
            19 to DayPart.AFTERNOON,
            20 to DayPart.EVENING,
            23 to DayPart.EVENING,
        )
        for ((hour, part) in want) {
            assertEquals("hour $hour", part, dayPartOf(hour))
        }
    }

    @Test
    fun rejectsHoursOutsideTheDay() {
        for (hour in listOf(-1, 24)) {
            assertThrows(IllegalArgumentException::class.java) { dayPartOf(hour) }
        }
    }
}
