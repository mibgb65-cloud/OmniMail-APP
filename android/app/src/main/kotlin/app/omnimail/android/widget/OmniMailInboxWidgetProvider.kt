package app.omnimail.android.widget

import android.app.PendingIntent
import android.appwidget.AppWidgetManager
import android.appwidget.AppWidgetProvider
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.view.View
import android.widget.RemoteViews
import app.omnimail.android.MainActivity
import app.omnimail.android.R
import app.omnimail.core.contract.model.MailFilterSegment
import app.omnimail.core.contract.model.SystemFolderKind
import app.omnimail.core.data.OmniMailDataModule
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch

/**
 * 画板 10.01 · 4×2 桌面收件箱小组件宿主：
 * 实时读取当前空间未读计数与最新信件，私密空间自动执行脱敏隐藏。
 */
class OmniMailInboxWidgetProvider : AppWidgetProvider() {

    override fun onUpdate(context: Context, appWidgetManager: AppWidgetManager, appWidgetIds: IntArray) {
        if (appWidgetIds.isEmpty()) return
        val pendingResult = goAsync()
        val appCtx = context.applicationContext
        CoroutineScope(SupervisorJob() + Dispatchers.IO).launch {
            try {
                val views = buildWidgetRemoteViews(appCtx)
                appWidgetIds.forEach { id -> appWidgetManager.updateAppWidget(id, views) }
            } catch (_: Throwable) {
            } finally {
                pendingResult.finish()
            }
        }
    }

    companion object {
        fun requestRefresh(context: Context) {
            val app = context.applicationContext
            val mgr = AppWidgetManager.getInstance(app) ?: return
            val ids = runCatching {
                mgr.getAppWidgetIds(ComponentName(app, OmniMailInboxWidgetProvider::class.java))
            }.getOrNull() ?: return
            if (ids.isEmpty()) return
            CoroutineScope(SupervisorJob() + Dispatchers.IO).launch {
                runCatching {
                    val views = buildWidgetRemoteViews(app)
                    ids.forEach { id -> mgr.updateAppWidget(id, views) }
                }
            }
        }

        fun requestPinToHomeScreen(context: Context): Boolean {
            val app = context.applicationContext
            val mgr = AppWidgetManager.getInstance(app) ?: return false
            if (!mgr.isRequestPinAppWidgetSupported) return false
            val provider = ComponentName(app, OmniMailInboxWidgetProvider::class.java)
            return runCatching { mgr.requestPinAppWidget(provider, null, null) }.getOrDefault(false)
        }

        private suspend fun buildWidgetRemoteViews(context: Context): RemoteViews {
            val bundle = OmniMailDataModule.createRepositoryBundle(context)
            val spaceId = bundle.workspaceAccounts.observeActiveWorkspaceId().first()
            val workspaces = bundle.workspaceAccounts.observeWorkspaces().first()
            val ws = workspaces.firstOrNull { it.id == spaceId }
            val settings = bundle.settingsSecurity.observeSettings().first()
            val inbox = if (spaceId.isNotBlank()) {
                bundle.mail.observeMessages(spaceId, null, SystemFolderKind.INBOX, MailFilterSegment.ALL).first()
            } else emptyList()
            val unreadCount = inbox.count { it.isUnread }
            val masked = ws?.isPrivateVault == true || settings.maskNotificationPreview

            val views = RemoteViews(context.packageName, R.layout.omni_inbox_widget)
            views.setTextViewText(R.id.widget_title, "OmniMail · ${ws?.name ?: "收件箱"}")
            views.setTextViewText(
                R.id.widget_subtitle,
                if (unreadCount > 0) "$unreadCount 封未读 · 本地加密" else "Inbox Zero · 已全部读完"
            )
            views.setOnClickPendingIntent(R.id.widget_root, launchAppIntent(context, 1001, null, openCompose = false))
            views.setOnClickPendingIntent(R.id.widget_compose_btn, launchAppIntent(context, 1002, null, openCompose = true))

            if (masked && inbox.isNotEmpty()) {
                views.setViewVisibility(R.id.widget_row_1, View.VISIBLE)
                views.setTextViewText(R.id.widget_row_1_sender, "私密空间内容已受保护")
                views.setTextViewText(R.id.widget_row_1_subject, "收到 $unreadCount 封未读加密邮件，点击验证后查看")
                views.setOnClickPendingIntent(R.id.widget_row_1, launchAppIntent(context, 1003, null, false))
                views.setViewVisibility(R.id.widget_row_2, View.GONE)
            } else if (inbox.isEmpty()) {
                views.setViewVisibility(R.id.widget_row_1, View.VISIBLE)
                views.setTextViewText(R.id.widget_row_1_sender, "收件箱清零")
                views.setTextViewText(R.id.widget_row_1_subject, "当前空间暂无新信件")
                views.setViewVisibility(R.id.widget_row_2, View.GONE)
            } else {
                val first = inbox[0]
                views.setViewVisibility(R.id.widget_row_1, View.VISIBLE)
                views.setTextViewText(R.id.widget_row_1_sender, "${first.senderName} · ${first.timeLabel}")
                views.setTextViewText(R.id.widget_row_1_subject, first.subject)
                views.setOnClickPendingIntent(R.id.widget_row_1, launchAppIntent(context, 1004, first.id, false))

                val second = inbox.getOrNull(1)
                if (second != null) {
                    views.setViewVisibility(R.id.widget_row_2, View.VISIBLE)
                    views.setTextViewText(R.id.widget_row_2_sender, "${second.senderName} · ${second.timeLabel}")
                    views.setTextViewText(R.id.widget_row_2_subject, second.subject)
                    views.setOnClickPendingIntent(R.id.widget_row_2, launchAppIntent(context, 1005, second.id, false))
                } else {
                    views.setViewVisibility(R.id.widget_row_2, View.GONE)
                }
            }
            return views
        }

        private fun launchAppIntent(context: Context, reqCode: Int, messageId: String?, openCompose: Boolean): PendingIntent {
            val intent = Intent(context, MainActivity::class.java).apply {
                flags = Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TOP
                if (openCompose) putExtra(MainActivity.EXTRA_OPEN_COMPOSE, true)
                if (!messageId.isNullOrBlank()) putExtra(MainActivity.EXTRA_OPEN_MESSAGE_ID, messageId)
            }
            return PendingIntent.getActivity(
                context,
                reqCode,
                intent,
                PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
            )
        }
    }
}
