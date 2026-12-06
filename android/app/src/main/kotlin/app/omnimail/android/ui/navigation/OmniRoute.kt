package app.omnimail.android.ui.navigation

import androidx.compose.runtime.Immutable
import app.omnimail.core.contract.model.SystemFolderKind

/**
 * OmniMail 全画板（01 ~ 14）路由定义。
 */
@Immutable
sealed interface OmniScreenRoute {
    data object RootTabs : OmniScreenRoute
    data object Onboarding : OmniScreenRoute
    @Immutable
    data class MailDetail(val messageId: String) : OmniScreenRoute
    @Immutable
    data class Compose(
        val initialTo: String = "",
        val initialSubject: String = "",
        val initialBody: String = "",
        val replyToMessageId: String? = null,
        val lockedAccountId: String? = null
    ) : OmniScreenRoute
    data object Outbox : OmniScreenRoute
    @Immutable
    data class GlobalSearch(val initialKeyword: String = "") : OmniScreenRoute
    @Immutable
    data class FolderMessages(val folder: SystemFolderKind, val title: String) : OmniScreenRoute
    data object AttachmentVault : OmniScreenRoute
    data object PeopleChatList : OmniScreenRoute
    @Immutable
    data class PeopleChatDetail(val chatThreadId: String) : OmniScreenRoute
    data object ContactsDirectory : OmniScreenRoute
    @Immutable
    data class ContactDetail(val contactId: String) : OmniScreenRoute
    data object CalendarAgenda : OmniScreenRoute
    data object AutomationHub : OmniScreenRoute
    @Immutable
    data class SettingsSubpage(val kind: SettingsSubpageKind) : OmniScreenRoute
}

enum class SettingsSubpageKind(val title: String, val shortTitle: String, val subtitle: String) {
    ACCOUNTS_SPACES("邮箱账户与隔离空间", "账户与隔离空间", "多空间 SQLite 物理隔离与 11 大服务商独立代理管理"),
    APPEARANCE("通用与外观", "通用与外观", "浅色 / 深色 / 跟随系统与默认收件箱视图"),
    SYNC_NOTIFICATIONS("收信同步与通知", "收信同步与通知", "同步时间窗与私密空间锁屏脱敏通知预览"),
    COMPOSE_GESTURES("写信、签名与手势", "写信、签名与手势", "左右滑动动作映射与 10 秒发送撤回窗口"),
    OMNI_AI_TRANSLATION("Omni AI 与邮件翻译", "Omni AI 与邮件翻译", "BYOK 密钥槽、5步隐私守卫与双语翻译"),
    PRIVACY_VAULT("隐私与安全锁", "隐私与安全锁", "Android Keystore 指纹安全锁与立即锁定体验"),
    STORAGE_WIDGET("本地存储与数据迁移", "本地存储与数据迁移", "空间缓存清理二次确认与主屏小组件预览"),
    ABOUT_DIAGNOSTICS("关于 OmniMail", "关于 OmniMail", "版本号、零云端承诺与脱敏诊断报告导出")
}
