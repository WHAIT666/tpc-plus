package io.github.whait666.tpcplus

/** The part of the day, for a greeting in the child's language. */
enum class DayPart { MORNING, AFTERNOON, EVENING }

/**
 * Returns the part of the day for an hour from 0 to 23, the way Portuguese
 * greetings split it: "Bom dia" until noon, "Boa tarde" until 8 pm,
 * "Boa noite" after that and before 6 am.
 */
fun dayPartOf(hour: Int): DayPart {
    require(hour in 0..23) { "hour must be 0..23, got $hour" }
    return when (hour) {
        in 6..11 -> DayPart.MORNING
        in 12..19 -> DayPart.AFTERNOON
        else -> DayPart.EVENING
    }
}
