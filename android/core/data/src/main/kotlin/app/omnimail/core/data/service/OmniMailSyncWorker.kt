package app.omnimail.core.data.service

import android.content.Context
import androidx.work.Constraints
import androidx.work.CoroutineWorker
import androidx.work.ExistingPeriodicWorkPolicy
import androidx.work.NetworkType
import androidx.work.PeriodicWorkRequestBuilder
import androidx.work.WorkManager
import androidx.work.WorkerParameters
import app.omnimail.core.data.OmniMailDataModule
import java.util.concurrent.TimeUnit
import kotlinx.coroutines.flow.first

/**
 * Android 系统级 `WorkManager` 周期后台增量同步 Worker：
 * 仅在有真实联网且未开启模拟离线模式时唤醒，执行当前空间增量拉信与到期定时任务派发。
 */
class OmniMailSyncWorker(
    appContext: Context,
    params: WorkerParameters
) : CoroutineWorker(appContext, params) {

    override suspend fun doWork(): Result {
        return try {
            val bundle = OmniMailDataModule.createRepositoryBundle(applicationContext)
            val settings = bundle.settingsSecurity.observeSettings().first()
            if (settings.offlineModeSimulated || settings.backgroundSyncMinutes <= 0) {
                return Result.success()
            }
            val activeSpace = bundle.workspaceAccounts.observeActiveWorkspaceId().first()
            if (activeSpace.isNotBlank()) {
                bundle.mail.refreshSync(activeSpace, null)
            }
            Result.success()
        } catch (_: Exception) {
            Result.retry()
        }
    }

    companion object {
        private const val UNIQUE_WORK_NAME = "omnimail_periodic_mailbox_sync"

        fun applySchedule(context: Context, intervalMinutes: Int) {
            val wm = runCatching { WorkManager.getInstance(context.applicationContext) }.getOrNull() ?: return
            if (intervalMinutes <= 0) {
                wm.cancelUniqueWork(UNIQUE_WORK_NAME)
                return
            }
            val safeMinutes = intervalMinutes.coerceAtLeast(15).toLong()
            val constraints = Constraints.Builder()
                .setRequiredNetworkType(NetworkType.CONNECTED)
                .setRequiresBatteryNotLow(true)
                .build()
            val request = PeriodicWorkRequestBuilder<OmniMailSyncWorker>(safeMinutes, TimeUnit.MINUTES)
                .setConstraints(constraints)
                .build()
            wm.enqueueUniquePeriodicWork(
                UNIQUE_WORK_NAME,
                ExistingPeriodicWorkPolicy.UPDATE,
                request
            )
        }
    }
}
