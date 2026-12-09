package io.github.whait666.tpcplus

import android.app.Application
import io.github.whait666.tpcplus.data.KeystoreTokenStore
import io.github.whait666.tpcplus.data.TokenStore
import io.github.whait666.tpcplus.data.api.ApiClient
import io.github.whait666.tpcplus.data.api.DeviceApi

/**
 * Builds the app's few long-lived objects by hand. With two screens a DI
 * framework adds more than it saves; see the amendment to ADR-014.
 */
class TpcPlusApplication : Application() {
    lateinit var container: AppContainer
        private set

    override fun onCreate() {
        super.onCreate()
        container = AppContainer(this)
    }
}

class AppContainer(application: Application) {
    val tokens: TokenStore = KeystoreTokenStore(application)
    val api: DeviceApi = ApiClient(BuildConfig.API_BASE_URL, tokens)
}
