package io.github.whait666.tpcplus

import io.github.whait666.tpcplus.data.ApiResult
import io.github.whait666.tpcplus.data.TokenStore
import io.github.whait666.tpcplus.data.api.AnswerResult
import io.github.whait666.tpcplus.data.api.AppRelease
import io.github.whait666.tpcplus.data.api.DeviceApi
import io.github.whait666.tpcplus.data.api.QuestionReply
import io.github.whait666.tpcplus.data.api.QuestionRequest
import io.github.whait666.tpcplus.data.api.Session
import io.github.whait666.tpcplus.data.api.StepRequest
import io.github.whait666.tpcplus.data.api.StepResult
import io.github.whait666.tpcplus.data.api.Skill
import io.github.whait666.tpcplus.data.api.UpcomingTest

class FakeTokenStore(var token: String? = null) : TokenStore {
    override fun read(): String? = token

    override fun write(token: String) {
        this.token = token
    }

    override fun clear() {
        token = null
    }
}

/** One answer the session sent: what a test can assert about the wire. */
data class SentAnswer(val sessionId: String, val position: Int, val ref: String, val answer: String, val attempt: Int = 1)

class FakeApi(
    var pairResult: ApiResult<String> = ApiResult.Success("token"),
    var skillsResult: ApiResult<List<Skill>> = ApiResult.Success(emptyList()),
    var sessionResult: ApiResult<Session>? = null,
    var testsResult: ApiResult<List<UpcomingTest>> = ApiResult.Success(emptyList()),
    var allTestsResult: ApiResult<List<UpcomingTest>> = ApiResult.Success(emptyList()),
    var reminderResult: ApiResult<io.github.whait666.tpcplus.data.api.Reminder> = ApiResult.Success(io.github.whait666.tpcplus.data.api.Reminder(false)),
    var latestResult: ApiResult<AppRelease?> = ApiResult.Success(null),
    /** Decides each answer's result; by default every answer is correct. */
    var grade: (SentAnswer) -> ApiResult<AnswerResult> = {
        ApiResult.Success(AnswerResult(io.github.whait666.tpcplus.data.api.Outcome.CORRECT, "x", "Certo!"))
    },
) : DeviceApi {
    val pairedCodes = mutableListOf<String>()
    val answers = mutableListOf<SentAnswer>()
    val reviews = mutableListOf<String>()

    override suspend fun pair(code: String): ApiResult<String> {
        pairedCodes += code
        return pairResult
    }

    override suspend fun skills(): ApiResult<List<Skill>> = skillsResult

    override suspend fun startSession(skillId: String, level: Int): ApiResult<Session> =
        sessionResult ?: error("startSession not expected")

    override suspend fun upcomingTests(): ApiResult<List<UpcomingTest>> = testsResult

    override suspend fun allTests(): ApiResult<List<UpcomingTest>> = allTestsResult

    override suspend fun reminder(): ApiResult<io.github.whait666.tpcplus.data.api.Reminder> = reminderResult

    override suspend fun startReview(testId: String): ApiResult<Session> {
        reviews += testId
        return sessionResult ?: error("startReview not expected")
    }

    override suspend fun answer(sessionId: String, position: Int, ref: String, answer: String, attempt: Int): ApiResult<AnswerResult> {
        val sent = SentAnswer(sessionId, position, ref, answer, attempt)
        answers += sent
        return grade(sent)
    }

    val steps = mutableListOf<StepRequest>()

    /** Decides each reply of the guided conversation. */
    var talkReply: (StepRequest) -> ApiResult<StepResult> = { error("answerStep not expected") }

    override suspend fun answerStep(sessionId: String, request: StepRequest): ApiResult<StepResult> {
        steps += request
        return talkReply(request)
    }

    val questions = mutableListOf<QuestionRequest>()
    var questionReply: suspend (QuestionRequest) -> ApiResult<QuestionReply> = { error("ask not expected") }

    override suspend fun ask(sessionId: String, request: QuestionRequest): ApiResult<QuestionReply> {
        questions += request
        return questionReply(request)
    }

    /** Recordings the server has. */
    val recordings = mutableMapOf<String, ByteArray>()
    val downloads = mutableListOf<String>()

    override suspend fun voice(clip: String): ApiResult<ByteArray> {
        downloads += clip
        return recordings[clip]?.let { ApiResult.Success(it) } ?: ApiResult.Failure("Sem ligação.", ApiResult.Kind.Offline)
    }

    override suspend fun latestApp(): ApiResult<AppRelease?> = latestResult
}
