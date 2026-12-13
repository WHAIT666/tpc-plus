package io.github.whait666.tpcplus.data.api

import io.github.whait666.tpcplus.FakeTokenStore
import io.github.whait666.tpcplus.data.ApiResult
import kotlinx.coroutines.test.runTest
import mockwebserver3.MockResponse
import mockwebserver3.MockWebServer
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Before
import org.junit.Test

/** The client against a fake server speaking the contract. */
class ApiClientTest {
    private val server = MockWebServer()
    private val tokens = FakeTokenStore()
    private lateinit var client: ApiClient

    @Before
    fun setUp() {
        server.start()
        client = ApiClient(server.url("/").toString(), tokens)
    }

    @After
    fun tearDown() = server.close()

    private fun respond(code: Int, body: String) {
        server.enqueue(MockResponse.Builder().code(code).addHeader("Content-Type", "application/json").body(body).build())
    }

    @Test
    fun pairingSendsTheCodeWithoutAToken() = runTest {
        respond(200, """{"device_token":"abc"}""")

        val result = client.pair("K7MX3Q")

        assertEquals(ApiResult.Success("abc"), result)
        val request = server.takeRequest()
        assertEquals("/v1/pair", request.url.encodedPath)
        assertEquals("""{"code":"K7MX3Q"}""", request.body?.utf8())
        assertNull(request.headers["Authorization"])
    }

    @Test
    fun pairedRequestsCarryTheToken() = runTest {
        tokens.token = "the-token"
        respond(200, """[{"id":"mat.fracoes_equivalentes","title":"Frações equivalentes","levels":[{"level":1,"description":"Completar"}]}]""")

        val result = client.skills()

        assertEquals(
            ApiResult.Success(listOf(Skill("mat.fracoes_equivalentes", "Frações equivalentes", listOf(SkillLevel(1, "Completar"))))),
            result,
        )
        assertEquals("Bearer the-token", server.takeRequest().headers["Authorization"])
    }

    @Test
    fun theServersMessageReachesTheChild() = runTest {
        val message = "Este tablet ainda não está ligado ao TPC+. Pede a um adulto para o emparelhar."
        respond(401, """{"error":{"code":"unauthorized","message":"$message"}}""")

        assertEquals(ApiResult.Failure(message, ApiResult.Kind.Unauthorized), client.skills())
    }

    @Test
    fun serverErrorsWithoutABodyGetALocalMessage() = runTest {
        respond(500, "oops")
        assertEquals(ApiResult.Failure(ApiClient.MSG_SERVER, ApiResult.Kind.Server), client.skills())
    }

    @Test
    fun unknownFieldsAreIgnored() = runTest {
        respond(200, """{"device_token":"abc","something_new":1}""")
        assertEquals(ApiResult.Success("abc"), client.pair("K7MX3Q"))
    }

    @Test
    fun noServerMeansOffline() = runTest {
        val url = server.url("/").toString()
        server.close()
        val offline = ApiClient(url, tokens)
        assertEquals(ApiResult.Failure(ApiClient.MSG_OFFLINE, ApiResult.Kind.Offline), offline.skills())
    }

    @Test
    fun latestAppReadsTheRelease() = runTest {
        respond(200, """{"version_code":600,"version_name":"0.6.0","apk_url":"https://example.org/a.apk","sha256":"ab"}""")
        assertEquals(ApiResult.Success(AppRelease(600, "0.6.0", "https://example.org/a.apk", "ab")), client.latestApp())
        assertEquals("/v1/app/latest", server.takeRequest().url.encodedPath)
    }

    @Test
    fun allTestsAsksForTheWholeCalendar() = runTest {
        respond(200, """[{"id":"t_0000abcd","subject":"mat","subject_title":"Matemática","date":"2027-01-22","days_left":44,"topics":[],"review_offered":false}]""")
        val result = client.allTests()
        assertEquals(ApiResult.Success(listOf(UpcomingTest("t_0000abcd", "mat", "Matemática", "2027-01-22", 44, emptyList(), false))), result)
        assertEquals("/v1/tests", server.takeRequest().url.encodedPath)
    }

    @Test
    fun reminderAsksTheServer() = runTest {
        respond(200, """{"remind":true,"test":{"id":"t_0000abcd","subject":"mat","subject_title":"Matemática","date":"2026-12-17","days_left":3,"topics":[],"review_offered":true}}""")
        val r = (client.reminder() as ApiResult.Success).value
        assertEquals(true, r.remind)
        assertEquals(3, r.test?.daysLeft)
        assertEquals("/v1/reminder", server.takeRequest().url.encodedPath)
    }

    @Test
    fun noReleaseYetIsNotAnError() = runTest {
        respond(404, """{"error":{"code":"not_found","message":"Ainda não há versão."}}""")
        assertEquals(ApiResult.Success(null), client.latestApp())
    }

    @Test
    fun otherLatestAppErrorsAreFailures() = runTest {
        respond(500, "")
        assertEquals(ApiResult.Failure(ApiClient.MSG_SERVER, ApiResult.Kind.Server), client.latestApp())
    }
}
