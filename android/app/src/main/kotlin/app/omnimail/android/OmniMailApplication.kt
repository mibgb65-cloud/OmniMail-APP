package app.omnimail.android

import android.app.Activity
import android.app.Application
import android.os.Bundle
import app.omnimail.android.notification.OmniMailNotificationNotifier
import app.omnimail.core.data.OmniMailDataModule
import java.util.concurrent.atomic.AtomicInteger

/**
 * 应用进程入口：
 * 1. 统一挂载新邮件脱敏通知与小组件刷新监听；
 * 2. 感知前台可见 Activity 生命周期，在前台启动轻量 IMAP IDLE 实时推送，退后台立即释放连接交接给 WorkManager。
 */
class OmniMailApplication : Application() {
    private val startedCount = AtomicInteger(0)

    override fun onCreate() {
        super.onCreate()
        val app = applicationContext
        OmniMailDataModule.setSyncIngestionListener { _, workspace, settings, newMessages ->
            OmniMailNotificationNotifier.notifyNewMessages(app, workspace, settings, newMessages)
        }
        registerActivityLifecycleCallbacks(object : ActivityLifecycleCallbacks {
            override fun onActivityStarted(activity: Activity) {
                if (startedCount.incrementAndGet() == 1) {
                    OmniMailDataModule.setForegroundActive(true)
                }
            }

            override fun onActivityStopped(activity: Activity) {
                val left = startedCount.decrementAndGet().coerceAtLeast(0)
                startedCount.set(left)
                if (left == 0 && !activity.isChangingConfigurations) {
                    OmniMailDataModule.setForegroundActive(false)
                }
            }

            override fun onActivityCreated(activity: Activity, savedInstanceState: Bundle?) = Unit
            override fun onActivityResumed(activity: Activity) = Unit
            override fun onActivityPaused(activity: Activity) = Unit
            override fun onActivitySaveInstanceState(activity: Activity, outState: Bundle) = Unit
            override fun onActivityDestroyed(activity: Activity) = Unit
        })
    }
}
