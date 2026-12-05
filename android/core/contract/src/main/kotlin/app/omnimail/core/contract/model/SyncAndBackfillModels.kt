package app.omnimail.core.contract.model

import kotlinx.serialization.Serializable

@Serializable
enum class HistoryBackfillRunState {
    IDLE,
    RUNNING,
    PAUSED,
    COMPLETED,
    ERROR
}

@Serializable
data class HistoryBackfillProgress(
    val spaceId: String,
    val state: HistoryBackfillRunState = HistoryBackfillRunState.IDLE,
    val activeAccountEmail: String = "",
    val completedAccounts: Int = 0,
    val totalAccounts: Int = 0,
    val fetchedCount: Int = 0,
    val totalDiscoveredCount: Int = 0,
    val statusSummary: String = "历史同步就绪"
) {
    val progressFraction: Float
        get() = when {
            state == HistoryBackfillRunState.COMPLETED -> 1f
            totalDiscoveredCount > 0 -> (fetchedCount.toFloat() / totalDiscoveredCount.toFloat()).coerceIn(0f, 1f)
            totalAccounts > 0 -> (completedAccounts.toFloat() / totalAccounts.toFloat()).coerceIn(0f, 1f)
            else -> 0f
        }
}

@Serializable
data class ChatBubblePage(
    val items: List<ChatBubbleMessage> = emptyList(),
    val nextCursor: String? = null,
    val hasMoreLocal: Boolean = false,
    val totalLocalCount: Int = 0,
    val canBackfillRemote: Boolean = false
)

fun formatSyncWindowLabel(days: Int): String = when (days) {
    0 -> "全部历史"
    365 -> "1 年"
    else -> "$days 天"
}
