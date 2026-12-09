package io.github.whait666.tpcplus

import io.github.whait666.tpcplus.data.ApiResult
import io.github.whait666.tpcplus.data.TokenStore
import io.github.whait666.tpcplus.data.api.DeviceApi
import io.github.whait666.tpcplus.data.api.Skill

class FakeTokenStore(var token: String? = null) : TokenStore {
    override fun read(): String? = token

    override fun write(token: String) {
        this.token = token
    }

    override fun clear() {
        token = null
    }
}

class FakeApi(
    var pairResult: ApiResult<String> = ApiResult.Success("token"),
    var skillsResult: ApiResult<List<Skill>> = ApiResult.Success(emptyList()),
) : DeviceApi {
    val pairedCodes = mutableListOf<String>()

    override suspend fun pair(code: String): ApiResult<String> {
        pairedCodes += code
        return pairResult
    }

    override suspend fun skills(): ApiResult<List<Skill>> = skillsResult
}
