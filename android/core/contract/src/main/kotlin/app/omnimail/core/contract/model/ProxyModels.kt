package app.omnimail.core.contract.model

import kotlinx.serialization.Serializable

@Serializable
enum class AccountProxyRouteMode {
    FOLLOW_WORKSPACE,
    DEDICATED,
    FORCE_DIRECT
}

@Serializable
data class AccountProxySettings(
    val mode: AccountProxyRouteMode = AccountProxyRouteMode.FOLLOW_WORKSPACE,
    val proxyAddress: String = "",
    val proxyUsername: String = "",
    val proxyPassword: String = "",
    val hasStoredPassword: Boolean = false
)

class SanitizedRemoteImageBlob(
    val mimeType: String,
    val bytes: ByteArray
)

fun AccountProxyRouteMode.displayLabel(): String = when (this) {
    AccountProxyRouteMode.FOLLOW_WORKSPACE -> "跟随空间"
    AccountProxyRouteMode.DEDICATED -> "专用代理"
    AccountProxyRouteMode.FORCE_DIRECT -> "强制直连"
}
