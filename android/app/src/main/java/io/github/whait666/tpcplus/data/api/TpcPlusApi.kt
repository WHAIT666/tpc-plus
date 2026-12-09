package io.github.whait666.tpcplus.data.api

import retrofit2.http.Body
import retrofit2.http.GET
import retrofit2.http.POST

/** The endpoints of api/openapi.yaml the app uses so far. */
interface TpcPlusApi {
    @POST("v1/pair")
    suspend fun pair(@Body request: PairRequest): PairResponse

    @GET("v1/skills")
    suspend fun skills(): List<Skill>
}
