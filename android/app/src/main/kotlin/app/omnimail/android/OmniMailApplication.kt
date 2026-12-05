package app.omnimail.android

import android.app.Application
import app.omnimail.android.notification.OmniMailNotificationNotifier
import app.omnimail.core.data.OmniMailDataModule

/**
 * 应用进程入口：
 * 无论通过主界面、`WorkManager` 后台同步还是桌面小组件唤醒进程，均统一挂载新邮件脱敏通知与小组件刷新监听。
 */
class OmniMailApplication : Application() {
    override fun onCreate() {
        super.onCreate()
        val app = applicationContext
        OmniMailDataModule.setSyncIngestionListener { _, workspace, settings, newMessages ->
            OmniMailNotificationNotifier.notifyNewMessages(app, workspace, settings, newMessages)
        }
    }
}
