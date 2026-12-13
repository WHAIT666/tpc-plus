package io.github.whait666.tpcplus

import android.app.Application
import io.github.whait666.tpcplus.reminder.Reminders
import io.github.whait666.tpcplus.data.update.ApkDownloader
import io.github.whait666.tpcplus.data.update.ApkInstaller
import io.github.whait666.tpcplus.data.update.ApkSource
import io.github.whait666.tpcplus.data.update.PackageInstallerApkInstaller
import java.io.File
import io.github.whait666.tpcplus.data.FriendStore
import io.github.whait666.tpcplus.data.KeystoreTokenStore
import io.github.whait666.tpcplus.data.PrefsFriendStore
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
        Reminders.createChannel(this)
    }
}

class AppContainer(application: Application) {
    val tokens: TokenStore = KeystoreTokenStore(application)
    val api: DeviceApi = ApiClient(BuildConfig.API_BASE_URL, tokens)
    val friends: FriendStore = PrefsFriendStore(application)

    // The in-app update (ADR-023); only release builds use it.
    val apkSource: ApkSource = ApkDownloader(ApiClient.downloadHttpClient(), File(application.cacheDir, "updates"))
    val apkInstaller: ApkInstaller = PackageInstallerApkInstaller(application)
}
