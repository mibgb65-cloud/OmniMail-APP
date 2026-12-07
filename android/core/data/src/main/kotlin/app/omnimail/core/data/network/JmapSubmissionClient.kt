package app.omnimail.core.data.network

import app.omnimail.core.contract.model.ComposeDraft
import app.omnimail.core.data.security.InputBoundaryValidator
import app.omnimail.core.data.service.Delivery
import kotlinx.serialization.json.*
import okhttp3.HttpUrl
import okhttp3.OkHttpClient

internal class JmapSubmissionClient(private val client: OkHttpClient) {
    suspend fun send(sessionUrl: HttpUrl, email: String, token: String, draft: ComposeDraft): Delivery {
        val session = JmapSessionClient(client).discover(sessionUrl, token)
        val account = session.mailAccountId
        if (!session.canSubmit || account.isNullOrBlank()) return Delivery.Failed("JMAP 未授予邮件投递能力")
        val api = InputBoundaryValidator.httpsEndpoint(session.apiUrl)
        val (mailboxes, identities) = client.jmapCall(api, token, listOf(
            "Mailbox/get" to buildJsonObject { put("accountId", account); put("properties", strings("id", "role")) },
            "Identity/get" to buildJsonObject { put("accountId", account); put("properties", strings("id", "email")) }
        ), submission = true)
        val drafts = parseResponse { findId(mailboxes, "role", "drafts") }
            ?: return Delivery.Failed("JMAP 缺少草稿文件夹")
        val sent = parseResponse { findId(mailboxes, "role", "sent") }
            ?: return Delivery.Failed("JMAP 缺少已发送文件夹")
        val identity = parseResponse { findId(identities, "email", email) }
            ?: return Delivery.Failed("JMAP 没有与该邮箱匹配的发件身份")
        return try {
            val result = client.jmapCall(api, token, listOf(
                "Email/set" to createEmail(account, drafts, email, draft),
                "EmailSubmission/set" to submitEmail(account, drafts, sent, identity)
            ), submission = true).last()
            when {
                (result["created"] as? JsonObject)?.get("submission") is JsonObject -> Delivery.Sent
                (result["notCreated"] as? JsonObject)?.get("submission") is JsonObject ->
                    Delivery.Failed("JMAP 拒绝投递，请检查收件地址和发送授权")
                else -> Delivery.Failed("JMAP 投递结果待确认，请先核对服务端", uncertain = true)
            }
        } catch (failure: RemoteServiceException) {
            if (failure.failure == RemoteFailure.AUTH) throw failure
            Delivery.Failed("JMAP 投递结果待确认，请先核对服务端", uncertain = true)
        }
    }

    private fun findId(items: JsonObject, key: String, match: String) = items.getValue("list").jsonArray
        .map { it.jsonObject }.firstOrNull { it.text(key).equals(match, ignoreCase = true) }
        ?.text("id")?.takeIf { it.matches(Regex("[A-Za-z0-9_-]{1,255}")) }

    private fun createEmail(account: String, drafts: String, email: String, draft: ComposeDraft) = buildJsonObject {
        put("accountId", account)
        putJsonObject("create") {
            putJsonObject("email") {
                putJsonObject("mailboxIds") { put(drafts, true) }
                putJsonObject("keywords") { put("\$draft", true) }
                put("from", addresses(listOf(email)))
                put("to", addresses(draft.to))
                put("cc", addresses(draft.cc))
                put("bcc", addresses(draft.bcc))
                put("subject", draft.subject)
                putJsonObject("bodyValues") { putJsonObject("text") { put("value", draft.body) } }
                putJsonObject("bodyStructure") { put("partId", "text"); put("type", "text/plain") }
            }
        }
    }

    private fun submitEmail(account: String, draft: String, sent: String, identity: String) = buildJsonObject {
        put("accountId", account)
        putJsonObject("create") {
            putJsonObject("submission") { put("emailId", "#email"); put("identityId", identity) }
        }
        putJsonObject("onSuccessUpdateEmail") {
            putJsonObject("#submission") {
                put("mailboxIds/$draft", JsonNull)
                put("mailboxIds/$sent", true)
                put("keywords/\$draft", JsonNull)
            }
        }
    }

    private fun addresses(emails: List<String>) = JsonArray(emails.map { buildJsonObject { put("email", it) } })
}
