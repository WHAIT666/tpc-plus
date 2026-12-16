package io.github.whait666.tpcplus.data.api

import io.github.whait666.tpcplus.data.ApiResult
import io.github.whait666.tpcplus.data.TokenStore
import java.io.IOException
import java.util.concurrent.TimeUnit
import kotlinx.coroutines.withContext
import kotlinx.coroutines.Dispatchers
import kotlinx.serialization.SerializationException
import kotlinx.serialization.json.Json
import okhttp3.Interceptor
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import retrofit2.HttpException
import retrofit2.Retrofit
import retrofit2.converter.kotlinx.serialization.asConverterFactory

/** What the screens need from the server; the client and test fakes both implement it. */
interface DeviceApi {
    /** Exchanges a pairing code for a device token. */
    suspend fun pair(code: String): ApiResult<String>

    suspend fun skills(): ApiResult<List<Skill>>

    suspend fun startSession(skillId: String, level: Int): ApiResult<Session>

    suspend fun upcomingTests(): ApiResult<List<UpcomingTest>>

    /** Every test from today on, for the calendar screen. */
    suspend fun allTests(): ApiResult<List<UpcomingTest>>

    /** Whether to remind her to practise now (the server decides). */
    suspend fun reminder(): ApiResult<Reminder>

    /** A review session that mixes an upcoming test's topics and levels. */
    suspend fun startReview(testId: String): ApiResult<Session>

    /** Grades one answer; [position] counts from 1. Repeating it returns the first result. */
    suspend fun answer(sessionId: String, position: Int, ref: String, answer: String, attempt: Int): ApiResult<AnswerResult>

    /** Answers one question of the guided conversation. */
    suspend fun answerStep(sessionId: String, request: StepRequest): ApiResult<StepResult>

    /** Her own question about an exercise; the reply can take most of a minute. */
    suspend fun ask(sessionId: String, request: QuestionRequest): ApiResult<QuestionReply>

    /** One recording, as MP3. A reply to her question is read when asked for, which takes some seconds. */
    suspend fun voice(clip: String): ApiResult<ByteArray>

    /** The newest app release, or null while none has been published. */
    suspend fun latestApp(): ApiResult<AppRelease?>
}

/**
 * Talks to the TPC+ API. Every call returns an [ApiResult] whose failure
 * message can be shown to the child as is: the server's own Portuguese
 * message when it sent one, or a local one when the network failed.
 */
class ApiClient(
    baseUrl: String,
    private val tokens: TokenStore,
    httpClient: OkHttpClient = defaultHttpClient(),
) : DeviceApi {
    private val json = Json {
        ignoreUnknownKeys = true // newer servers may add fields
        explicitNulls = false
    }

    private val client = httpClient.newBuilder().addInterceptor(authInterceptor()).build()
    private val api: TpcPlusApi = service(baseUrl, client)
    private val patientApi: TpcPlusApi = service(baseUrl, client.newBuilder().patient().build())

    private fun service(baseUrl: String, client: OkHttpClient): TpcPlusApi = Retrofit.Builder()
        .baseUrl(baseUrl)
        .client(client)
        .addConverterFactory(json.asConverterFactory("application/json".toMediaType()))
        .build()
        .create(TpcPlusApi::class.java)

    override suspend fun pair(code: String): ApiResult<String> = call { pair(PairRequest(code)).deviceToken }

    override suspend fun skills(): ApiResult<List<Skill>> = call { skills() }

    override suspend fun startSession(skillId: String, level: Int): ApiResult<Session> =
        call { createSession(CreateSessionRequest(skillId, level)) }

    override suspend fun upcomingTests(): ApiResult<List<UpcomingTest>> = call { upcomingTests() }

    override suspend fun allTests(): ApiResult<List<UpcomingTest>> = call { allTests() }

    override suspend fun reminder(): ApiResult<Reminder> = call { reminder() }

    override suspend fun startReview(testId: String): ApiResult<Session> = call { startTestReview(testId) }

    override suspend fun answer(sessionId: String, position: Int, ref: String, answer: String, attempt: Int): ApiResult<AnswerResult> =
        call { submitAnswer(sessionId, AnswerRequest(position, ref, answer, attempt)) }

    override suspend fun answerStep(sessionId: String, request: StepRequest): ApiResult<StepResult> =
        call { answerStep(sessionId, request) }

    override suspend fun ask(sessionId: String, request: QuestionRequest): ApiResult<QuestionReply> =
        call(patientApi) { askQuestion(sessionId, request) }

    override suspend fun voice(clip: String): ApiResult<ByteArray> =
        call(patientApi) { withContext(Dispatchers.IO) { voice(clip).bytes() } }

    override suspend fun latestApp(): ApiResult<AppRelease?> = call {
        val response = latestApp()
        when {
            response.isSuccessful -> response.body()
            response.code() == 404 -> null
            else -> throw HttpException(response)
        }
    }

    private suspend fun <T> call(service: TpcPlusApi = api, block: suspend TpcPlusApi.() -> T): ApiResult<T> =
        try {
            ApiResult.Success(service.block())
        } catch (e: HttpException) {
            val kind = when (e.code()) {
                401 -> ApiResult.Kind.Unauthorized
                410 -> ApiResult.Kind.Gone
                else -> ApiResult.Kind.Server
            }
            ApiResult.Failure(serverMessage(e) ?: MSG_SERVER, kind)
        } catch (e: IOException) {
            ApiResult.Failure(MSG_OFFLINE, ApiResult.Kind.Offline)
        } catch (e: SerializationException) {
            ApiResult.Failure(MSG_UPDATE, ApiResult.Kind.Server)
        }

    private fun serverMessage(e: HttpException): String? =
        try {
            e.response()?.errorBody()?.string()?.let { json.decodeFromString<ApiError>(it).error.message }
        } catch (_: Exception) {
            null
        }

    /** Adds the device token to every request once the device is paired. */
    private fun authInterceptor() = Interceptor { chain ->
        val token = tokens.read()
        val request = if (token == null) {
            chain.request()
        } else {
            chain.request().newBuilder().header("Authorization", "Bearer $token").build()
        }
        chain.proceed(request)
    }

    companion object {
        const val MSG_OFFLINE = "Sem ligação à internet. Verifica o Wi-Fi e tenta outra vez."
        const val MSG_SERVER = "Algo correu mal do nosso lado. Tenta outra vez daqui a pouco."
        const val MSG_UPDATE = "Esta versão da app está desatualizada. Pede a um adulto para a atualizar."

        fun defaultHttpClient(): OkHttpClient = OkHttpClient.Builder()
            .connectTimeout(10, TimeUnit.SECONDS)
            .readTimeout(15, TimeUnit.SECONDS)
            .callTimeout(20, TimeUnit.SECONDS)
            .build()

        /** For her questions: the server waits up to 40 s for the model. */
        private fun OkHttpClient.Builder.patient() = readTimeout(50, TimeUnit.SECONDS).callTimeout(55, TimeUnit.SECONDS)

        /** For the app update: an APK is megabytes, not a few hundred bytes. */
        fun downloadHttpClient(): OkHttpClient = defaultHttpClient().newBuilder()
            .readTimeout(30, TimeUnit.SECONDS)
            .callTimeout(5, TimeUnit.MINUTES)
            .build()
    }
}
