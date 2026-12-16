package io.github.whait666.tpcplus.data.api

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

// Hand-written models for the parts of api/openapi.yaml the app uses.
// ContractTest checks every field name against the spec (ADR-017).

@Serializable
data class PairRequest(val code: String)

@Serializable
data class PairResponse(@SerialName("device_token") val deviceToken: String)

@Serializable
data class Skill(
    val id: String,
    val title: String,
    val levels: List<SkillLevel>,
    /** The highest level she may start; the next opens after 4 of 5 right. */
    @SerialName("unlocked_level") val unlockedLevel: Int = Int.MAX_VALUE,
)

@Serializable
data class SkillLevel(
    val level: Int,
    val description: String,
)

@Serializable
data class CreateSessionRequest(
    @SerialName("skill_id") val skillId: String,
    val level: Int,
)

/** A session on one skill and level, or a review for a test ([testId]). */
@Serializable
data class Session(
    @SerialName("session_id") val sessionId: String,
    @SerialName("skill_id") val skillId: String? = null,
    val level: Int? = null,
    @SerialName("test_id") val testId: String? = null,
    val exercises: List<Exercise>,
    /** She can ask her own questions in this session (ADR-029). */
    @SerialName("can_ask") val canAsk: Boolean = false,
)

@Serializable
data class QuestionRequest(
    val position: Int,
    val ref: String,
    val question: String,
)

/** Written by a language model; the app says so. */
@Serializable
data class QuestionReply(
    val reply: String,
    /** The clip that reads the reply; null when it can only be read on the screen (ADR-030). */
    val voice: List<String>? = null,
)

/** The newest signed app release, for the in-app update (ADR-023). */
@Serializable
data class AppRelease(
    @SerialName("version_code") val versionCode: Int,
    @SerialName("version_name") val versionName: String,
    @SerialName("apk_url") val apkUrl: String,
    val sha256: String,
)

/** Whether to remind her to practise now, and for which test. */
@Serializable
data class Reminder(
    val remind: Boolean,
    val test: UpcomingTest? = null,
)

/** A school test in the next 7 days (ADR-024). */
@Serializable
data class UpcomingTest(
    val id: String,
    val subject: String,
    @SerialName("subject_title") val subjectTitle: String,
    val date: String,
    @SerialName("days_left") val daysLeft: Int,
    val topics: List<String>,
    @SerialName("review_offered") val reviewOffered: Boolean,
)

/** What the child sees of an exercise: never the answer (ADR-022). */
@Serializable
data class Exercise(
    val ref: String,
    val prompt: String,
    val kind: AnswerKind,
    val options: List<String>? = null,
)

@Serializable
enum class AnswerKind {
    @SerialName("integer") INTEGER,
    @SerialName("fraction") FRACTION,
    @SerialName("decimal") DECIMAL,
    @SerialName("choice") CHOICE,
}

@Serializable
data class AnswerRequest(
    val position: Int,
    val ref: String,
    val answer: String,
    /** Which try at this exercise, from 1. Sending it tells the server never to give the answer. */
    val attempt: Int,
)

@Serializable
data class AnswerResult(
    val outcome: Outcome,
    val expected: String? = null,
    val message: String,
    val hint: String? = null,
    /** How to solve it, sent after a wrong or almost-right answer. */
    val steps: List<String>? = null,
    /** True after a miss: she answers the same exercise again, with [hint], [steps] and [bars] as the explanation. */
    @SerialName("try_again") val tryAgain: Boolean = false,
    /** Drawings for a subtraction of fractions, from top to bottom. */
    val bars: List<FractionBar>? = null,
    /** The first question of the guided conversation, when the exercise has one. */
    val talk: TalkStep? = null,
    /** Recordings that read the explanation aloud, in order; null when there are none. */
    val voice: List<String>? = null,
)

/** One small question of the guided conversation (ADR-027); the answer is a whole number. */
@Serializable
data class TalkStep(
    /** From 1. */
    val step: Int,
    val steps: Int,
    /** One sentence per item. */
    val say: List<String>,
    val voice: List<String>? = null,
)

@Serializable
data class StepRequest(
    val position: Int,
    val ref: String,
    val step: Int,
    @SerialName("try") val attempt: Int,
    val answer: String,
)

@Serializable
data class StepResult(
    val right: Boolean,
    val message: String,
    /** The next question; null after a wrong answer and after the last question. */
    val next: TalkStep? = null,
    val voice: List<String>? = null,
)

/** A bar cut into [parts] equal parts: the first [filled] are coloured, and the last [crossed] of those are taken away. */
@Serializable
data class FractionBar(
    val label: String,
    val parts: Int,
    val filled: Int,
    val crossed: Int,
)

@Serializable
enum class Outcome {
    @SerialName("correct") CORRECT,
    @SerialName("wrong") WRONG,
    @SerialName("not_simplified") NOT_SIMPLIFIED,
    @SerialName("invalid_input") INVALID_INPUT,
}

/** The contract's Error shape: `message` is safe to show to the child. */
@Serializable
data class ApiError(val error: ApiErrorBody)

@Serializable
data class ApiErrorBody(
    val code: String,
    val message: String,
)
