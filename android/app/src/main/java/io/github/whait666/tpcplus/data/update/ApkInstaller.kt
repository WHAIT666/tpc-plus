package io.github.whait666.tpcplus.data.update

import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.pm.PackageInstaller
import android.os.Build
import android.util.Log
import androidx.core.content.IntentCompat
import java.io.File

/** Hands a verified APK to Android; the update screen and test fakes both implement it. */
fun interface ApkInstaller {
    fun install(apk: File)
}

/**
 * Installs through [PackageInstaller] (ADR-023). Android shows its own
 * confirmation, and the first time it also asks to allow installs from
 * TPC+ ("install unknown apps"). An update signed by another key is
 * refused by Android itself.
 */
class PackageInstallerApkInstaller(private val context: Context) : ApkInstaller {
    override fun install(apk: File) {
        val installer = context.packageManager.packageInstaller
        val params = PackageInstaller.SessionParams(PackageInstaller.SessionParams.MODE_FULL_INSTALL).apply {
            setAppPackageName(context.packageName)
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
                // Skips the confirmation once TPC+ installed itself; the
                // first update (from a manual install) still asks.
                setRequireUserAction(PackageInstaller.SessionParams.USER_ACTION_NOT_REQUIRED)
            }
        }
        val sessionId = installer.createSession(params)
        installer.openSession(sessionId).use { session ->
            session.openWrite("base.apk", 0, apk.length()).use { output ->
                apk.inputStream().use { it.copyTo(output) }
                session.fsync(output)
            }
            // Mutable: Android adds the result to the intent. It is explicit,
            // so only InstallResultReceiver can receive it.
            val flags = PendingIntent.FLAG_UPDATE_CURRENT or
                if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) PendingIntent.FLAG_MUTABLE else 0
            val result = PendingIntent.getBroadcast(
                context,
                sessionId,
                Intent(context, InstallResultReceiver::class.java).setPackage(context.packageName),
                flags,
            )
            session.commit(result.intentSender)
        }
    }
}

/** Shows Android's confirmation when it needs one; logs failures (she just taps "Atualizar" again). */
class InstallResultReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        when (val status = intent.getIntExtra(PackageInstaller.EXTRA_STATUS, PackageInstaller.STATUS_FAILURE)) {
            PackageInstaller.STATUS_PENDING_USER_ACTION -> {
                val confirm = IntentCompat.getParcelableExtra(intent, Intent.EXTRA_INTENT, Intent::class.java)
                confirm?.let { context.startActivity(it.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)) }
            }
            // Android stops the old version; she opens TPC+ again on the new one.
            PackageInstaller.STATUS_SUCCESS -> Unit
            else -> Log.w(TAG, "install failed ($status): ${intent.getStringExtra(PackageInstaller.EXTRA_STATUS_MESSAGE)}")
        }
    }

    private companion object {
        const val TAG = "TpcPlusUpdate"
    }
}
