package io.github.whait666.tpcplus.data.api

import okhttp3.ResponseBody
import retrofit2.Response
import retrofit2.http.Body
import retrofit2.http.GET
import retrofit2.http.POST
import retrofit2.http.Path

/** The endpoints of api/openapi.yaml the app uses so far. */
interface TpcPlusApi {
    @POST("v1/pair")
    suspend fun pair(@Body request: PairRequest): PairResponse

    @GET("v1/skills")
    suspend fun skills(): List<Skill>

    @POST("v1/sessions")
    suspend fun createSession(@Body request: CreateSessionRequest): Session

    @GET("v1/reminder")
    suspend fun reminder(): Reminder

    @GET("v1/tests")
    suspend fun allTests(): List<UpcomingTest>

    @GET("v1/tests/upcoming")
    suspend fun upcomingTests(): List<UpcomingTest>

    @POST("v1/tests/{test_id}/review")
    suspend fun startTestReview(@Path("test_id") testId: String): Session

    /** A [Response] because 404 is normal here: no release published yet. */
    @GET("v1/app/latest")
    suspend fun latestApp(): Response<AppRelease>

    @POST("v1/sessions/{session_id}/answers")
    suspend fun submitAnswer(@Path("session_id") sessionId: String, @Body request: AnswerRequest): AnswerResult

    @POST("v1/sessions/{session_id}/steps")
    suspend fun answerStep(@Path("session_id") sessionId: String, @Body request: StepRequest): StepResult

    @POST("v1/sessions/{session_id}/questions")
    suspend fun askQuestion(@Path("session_id") sessionId: String, @Body request: QuestionRequest): QuestionReply

    @GET("v1/voice/{clip}")
    suspend fun voice(@Path("clip") clip: String): ResponseBody
}
