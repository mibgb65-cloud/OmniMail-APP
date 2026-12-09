package app.omnimail.android.notification

import android.Manifest
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.os.Build
import android.widget.Toast
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import androidx.core.content.ContextCompat
import app.omnimail.android.MainActivity
import app.omnimail.android.R
import app.omnimail.android.widget.OmniMailInboxWidgetProvider
import app.omnimail.core.contract.model.AppSettingsSnapshot
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.contract.model.WorkspaceProfile
import app.omnimail.core.data.OmniMailDataModule
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.launch

internal data class NotificationPreviewSpec(
    val title: String,
    val content: String,
    val otpActionCode: String?
)

/**
 * 画板 10.02：隐私分级系统新邮件通知与通知栏验证码一键复制。
 */
internal object OmniMailNotificationNotifier {
    private const val CHANNEL_ID = "omnimail_inbox_alerts_v1"

    fun buildPreviewSpec(
        workspace: WorkspaceProfile?,
        settings: AppSettingsSnapshot,
        message: MailMessage
    ): NotificationPreviewSpec {
        val masked = workspace?.isPrivateVault == true || settings.maskNotificationPreview
        if (masked) {
            return NotificationPreviewSpec(
                title = "OmniMail ${workspace?.name ?: "私密空间"} · 收到 1 封新加密邮件",
                content = "已隐藏发件人与邮件摘要，解锁应用后可查看",
                otpActionCode = null
            )
        }
        val otp = if (settings.otpAutoExtractEnabled) message.otpSignal?.takeUnless { it.isExpired } else null
        return NotificationPreviewSpec(
            title = "${message.senderName}：${message.subject}",
            content = otp?.let { "验证码 ${it.code} · ${message.snippet}" } ?: message.snippet.ifBlank { "点击打开本地安全阅读器" },
            otpActionCode = otp?.code
        )
    }

    fun canPostNotifications(context: Context): Boolean =
        Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU ||
            ContextCompat.checkSelfPermission(context, Manifest.permission.POST_NOTIFICATIONS) == PackageManager.PERMISSION_GRANTED

    fun notifyNewMessages(
        context: Context,
        workspace: WorkspaceProfile?,
        settings: AppSettingsSnapshot,
        messages: List<MailMessage>
    ) {
        val app = context.applicationContext
        OmniMailInboxWidgetProvider.requestRefresh(app)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU &&
            ContextCompat.checkSelfPermission(app, Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED
        ) return
        if (messages.isEmpty()) return
        ensureChannel(app)
        val mgr = NotificationManagerCompat.from(app)
        messages.take(3).forEach { msg ->
            val spec = buildPreviewSpec(workspace, settings, msg)
            val notifId = (msg.id.hashCode() and 0x7FFFFFFF).coerceAtLeast(2000)
            val openIntent = Intent(app, MainActivity::class.java).apply {
                flags = Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TOP
                putExtra(MainActivity.EXTRA_OPEN_MESSAGE_ID, msg.id)
            }
            val contentPi = PendingIntent.getActivity(
                app, notifId, openIntent, PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
            )
            val builder = NotificationCompat.Builder(app, CHANNEL_ID)
                .setSmallIcon(R.drawable.ic_omni_notification)
                .setContentTitle(spec.title)
                .setContentText(spec.content)
                .setPriority(NotificationCompat.PRIORITY_DEFAULT)
                .setVisibility(NotificationCompat.VISIBILITY_PRIVATE)
                .setAutoCancel(true)
                .setContentIntent(contentPi)

            if (!spec.otpActionCode.isNullOrBlank()) {
                val copyIntent = Intent(app, OtpCopyBroadcastReceiver::class.java).apply {
                    action = OtpCopyBroadcastReceiver.ACTION_COPY_OTP
                    putExtra(OtpCopyBroadcastReceiver.EXTRA_OTP_CODE, spec.otpActionCode)
                    putExtra(OtpCopyBroadcastReceiver.EXTRA_MESSAGE_ID, msg.id)
                    putExtra(OtpCopyBroadcastReceiver.EXTRA_NOTIF_ID, notifId)
                }
                val copyPi = PendingIntent.getBroadcast(
                    app, notifId + 1, copyIntent, PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
                )
                builder.addAction(0, "复制验证码 ${spec.otpActionCode}", copyPi)
            }
            try {
                mgr.notify(notifId, builder.build())
            } catch (_: SecurityException) {
            }
        }
    }

    private fun ensureChannel(context: Context) {
        val mgr = context.getSystemService(Context.NOTIFICATION_SERVICE) as? NotificationManager ?: return
        val channel = NotificationChannel(
            CHANNEL_ID,
            "OmniMail 新邮件与安全验证码提醒",
            NotificationManager.IMPORTANCE_DEFAULT
        ).apply {
            description = "仅在本地拉取到新邮件时触发，遵循私密空间与锁屏脱敏规则"
            lockscreenVisibility = android.app.Notification.VISIBILITY_PRIVATE
        }
        mgr.createNotificationChannel(channel)
    }
}

class OtpCopyBroadcastReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent?) {
        if (intent?.action != ACTION_COPY_OTP) return
        val code = intent.getStringExtra(EXTRA_OTP_CODE)?.filter(Char::isDigit)?.take(8).orEmpty()
        if (code.length !in 4..8) return
        val msgId = intent.getStringExtra(EXTRA_MESSAGE_ID).orEmpty()
        val notifId = intent.getIntExtra(EXTRA_NOTIF_ID, 0)
        val cm = context.getSystemService(Context.CLIPBOARD_SERVICE) as? ClipboardManager
        cm?.setPrimaryClip(ClipData.newPlainText("OmniMail OTP", code))
        if (notifId > 0) NotificationManagerCompat.from(context).cancel(notifId)
        Toast.makeText(context, "验证码 $code 已复制", Toast.LENGTH_SHORT).show()
        if (msgId.isNotBlank()) {
            val pending = goAsync()
            CoroutineScope(SupervisorJob() + Dispatchers.IO).launch {
                try {
                    val bundle = OmniMailDataModule.createRepositoryBundle(context.applicationContext)
                    bundle.mail.toggleRead(listOf(msgId), markUnread = false)
                    OmniMailInboxWidgetProvider.requestRefresh(context.applicationContext)
                } catch (_: Throwable) {
                } finally {
                    pending.finish()
                }
            }
        }
    }

    companion object {
        const val ACTION_COPY_OTP = "app.omnimail.android.action.COPY_OTP"
        const val EXTRA_OTP_CODE = "extra_otp_code"
        const val EXTRA_MESSAGE_ID = "extra_message_id"
        const val EXTRA_NOTIF_ID = "extra_notif_id"
    }
}
