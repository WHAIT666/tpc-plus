package io.github.whait666.tpcplus.reminder

import android.Manifest
import android.annotation.SuppressLint
import android.app.AlarmManager
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.os.Build
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import androidx.core.content.ContextCompat
import io.github.whait666.tpcplus.MainActivity
import io.github.whait666.tpcplus.R
import io.github.whait666.tpcplus.TpcPlusApplication
import io.github.whait666.tpcplus.data.ApiResult
import io.github.whait666.tpcplus.data.Friend
import io.github.whait666.tpcplus.data.api.UpcomingTest
import java.time.LocalTime
import java.time.ZonedDateTime
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.launch

// Study reminders: twice a day the tablet asks the server whether to remind
// her (a test 1–7 days away and no session finished today) and, if so,
// posts a notification from her friend. Android alarms only: no Google
// services, nothing leaves the server but the yes or no.

/** When the tablet asks: late afternoon and early evening, never at night. */
val ReminderSlots: List<LocalTime> = listOf(LocalTime.of(17, 30), LocalTime.of(19, 30))

/** The next reminder slot strictly after [now], in now's time zone. */
fun nextSlot(now: ZonedDateTime, slots: List<LocalTime> = ReminderSlots): ZonedDateTime {
    val today = slots.map { now.with(it).withSecond(0).withNano(0) }.firstOrNull { it.isAfter(now) }
    return today ?: now.plusDays(1).with(slots.first()).withSecond(0).withNano(0)
}

/** The notification's title and text, in her friend's voice. */
fun reminderText(test: UpcomingTest, friend: Friend?): Pair<String, String> {
    val title = when (test.daysLeft) {
        1 -> "O teste de ${test.subjectTitle} é amanhã!"
        else -> "Faltam ${test.daysLeft} dias para o teste de ${test.subjectTitle}!"
    }
    val body = if (friend != null) "${friend.name} está à tua espera. Vamos praticar um bocadinho?" else "Vamos praticar um bocadinho?"
    return title to body
}

object Reminders {
    const val CHANNEL = "study"
    private const val ACTION_CHECK = "io.github.whait666.tpcplus.reminder.CHECK"
    private const val NOTIFICATION_ID = 1

    /** Creates the "Lembretes de estudo" channel; safe to call more than once. */
    fun createChannel(context: Context) {
        val channel = NotificationChannel(CHANNEL, context.getString(R.string.reminder_channel), NotificationManager.IMPORTANCE_DEFAULT)
        context.getSystemService(NotificationManager::class.java).createNotificationChannel(channel)
    }

    /** Sets the alarm for the next slot. An inexact window: a few minutes late is fine, and needs no special permission. */
    fun schedule(context: Context, now: ZonedDateTime = ZonedDateTime.now()) {
        val at = nextSlot(now).toInstant().toEpochMilli()
        val alarms = context.getSystemService(AlarmManager::class.java)
        alarms.setWindow(AlarmManager.RTC_WAKEUP, at, 15 * 60 * 1000L, checkIntent(context))
    }

    private fun checkIntent(context: Context): PendingIntent =
        PendingIntent.getBroadcast(
            context,
            0,
            Intent(context, ReminderReceiver::class.java).setAction(ACTION_CHECK),
            PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT,
        )

    fun canNotify(context: Context): Boolean =
        NotificationManagerCompat.from(context).areNotificationsEnabled() &&
            (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU ||
                ContextCompat.checkSelfPermission(context, Manifest.permission.POST_NOTIFICATIONS) == PackageManager.PERMISSION_GRANTED)

    /** Asks the server and posts the reminder when it says so. */
    @SuppressLint("MissingPermission") // canNotify checks it, and a late withdrawal is caught below
    suspend fun check(context: Context) {
        val container = (context.applicationContext as TpcPlusApplication).container
        if (container.tokens.read() == null || !canNotify(context)) return
        val reminder = (container.api.reminder() as? ApiResult.Success)?.value ?: return
        val test = reminder.test ?: return
        if (!reminder.remind) return
        val (title, body) = reminderText(test, container.friends.read())
        val open = PendingIntent.getActivity(
            context,
            0,
            Intent(context, MainActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TOP),
            PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT,
        )
        val notification = NotificationCompat.Builder(context, CHANNEL)
            .setSmallIcon(R.drawable.ic_notification)
            .setContentTitle(title)
            .setContentText(body)
            .setStyle(NotificationCompat.BigTextStyle().bigText(body))
            .setContentIntent(open)
            .setAutoCancel(true)
            .build()
        if (canNotify(context)) {
            try {
                NotificationManagerCompat.from(context).notify(NOTIFICATION_ID, notification)
            } catch (_: SecurityException) {
                // The permission was withdrawn between the check and now: nothing to do.
            }
        }
    }
}

/** Fires at each slot (and after a reboot or an update) to check and to set the next alarm. */
class ReminderReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        val pending = goAsync()
        scope.launch {
            try {
                if (intent.action != Intent.ACTION_BOOT_COMPLETED && intent.action != Intent.ACTION_MY_PACKAGE_REPLACED) {
                    Reminders.check(context)
                }
            } finally {
                Reminders.schedule(context)
                pending.finish()
            }
        }
    }

    private companion object {
        val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    }
}
