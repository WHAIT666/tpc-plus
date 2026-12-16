package io.github.whait666.tpcplus.data.api

import io.github.whait666.tpcplus.ui.pairing.CODE_ALPHABET
import java.io.File
import kotlinx.serialization.KSerializer
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.yaml.snakeyaml.Yaml

/**
 * The app's hand-written models must match api/openapi.yaml field for field
 * (ADR-017): a renamed or added field in the contract fails here, not on her
 * tablet.
 */
class ContractTest {
    @Suppress("UNCHECKED_CAST")
    private val schemas: Map<String, Map<String, Any>> by lazy {
        // Unit tests run from android/app.
        val spec = File("../../api/openapi.yaml").readText()
        val root = Yaml().load<Map<String, Any>>(spec)
        (root["components"] as Map<String, Any>)["schemas"] as Map<String, Map<String, Any>>
    }

    @Suppress("UNCHECKED_CAST")
    private fun properties(schema: Map<String, Any>): Set<String> =
        (schema["properties"] as Map<String, Any>).keys

    private fun fields(serializer: KSerializer<*>): Set<String> =
        (0 until serializer.descriptor.elementsCount).map { serializer.descriptor.getElementName(it) }.toSet()

    private fun assertMatches(schema: String, serializer: KSerializer<*>) {
        val want = properties(schemas.getValue(schema))
        assertEquals("fields of $schema", want, fields(serializer))
    }

    @Test
    fun pairing() {
        assertMatches("PairRequest", PairRequest.serializer())
        assertMatches("PairResponse", PairResponse.serializer())
    }

    @Test
    fun skills() {
        assertMatches("Skill", Skill.serializer())
        assertMatches("SkillLevel", SkillLevel.serializer())
    }

    @Test
    fun sessionsAndAnswers() {
        assertMatches("CreateSessionRequest", CreateSessionRequest.serializer())
        assertMatches("Session", Session.serializer())
        assertMatches("Exercise", Exercise.serializer())
        assertMatches("AnswerRequest", AnswerRequest.serializer())
        assertMatches("AnswerResult", AnswerResult.serializer())
        assertMatches("FractionBar", FractionBar.serializer())
        assertMatches("TalkStep", TalkStep.serializer())
        assertMatches("QuestionRequest", QuestionRequest.serializer())
        assertMatches("QuestionReply", QuestionReply.serializer())
        assertMatches("StepRequest", StepRequest.serializer())
        assertMatches("StepResult", StepResult.serializer())
        assertMatches("UpcomingTest", UpcomingTest.serializer())
    }

    @Test
    fun appRelease() = assertMatches("AppRelease", AppRelease.serializer())

    @Test
    fun reminder() = assertMatches("Reminder", Reminder.serializer())

    /** Every enum value the contract allows is one the app knows, and no more. */
    @Test
    @Suppress("UNCHECKED_CAST")
    fun enums() {
        fun names(serializer: KSerializer<*>): Set<String> =
            (0 until serializer.descriptor.elementsCount).map { serializer.descriptor.getElementName(it) }.toSet()

        assertEquals("AnswerKind", (schemas.getValue("AnswerKind")["enum"] as List<String>).toSet(), names(AnswerKind.serializer()))
        val outcome = (schemas.getValue("AnswerResult")["properties"] as Map<String, Map<String, Any>>).getValue("outcome")
        assertEquals("AnswerResult.outcome", (outcome["enum"] as List<String>).toSet(), names(Outcome.serializer()))
    }

    @Test
    @Suppress("UNCHECKED_CAST")
    fun errorShape() {
        assertMatches("Error", ApiError.serializer())
        val inner = (schemas.getValue("Error")["properties"] as Map<String, Map<String, Any>>).getValue("error")
        assertEquals("fields of Error.error", properties(inner), fields(ApiErrorBody.serializer()))
    }

    /** The app filters typed codes with the same alphabet the contract allows. */
    @Test
    @Suppress("UNCHECKED_CAST")
    fun pairingCodeAlphabet() {
        val code = (schemas.getValue("PairRequest")["properties"] as Map<String, Map<String, Any>>).getValue("code")
        val pattern = Regex(code.getValue("pattern") as String)
        for (c in CODE_ALPHABET) {
            assertTrue("$c is allowed by the app but not the contract", pattern.matches(c.toString().repeat(6)))
        }
        for (c in "IO01io") {
            assertTrue("$c is allowed by the contract", !pattern.matches(c.toString().repeat(6)))
        }
    }
}
