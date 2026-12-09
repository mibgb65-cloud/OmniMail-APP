package app.omnimail.core.data.network

import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.MailAttachment
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.data.protocol.HtmlMailPlainConverter
import app.omnimail.core.data.security.InputBoundaryValidator
import app.omnimail.core.data.security.diskId
import kotlinx.serialization.json.*
import okhttp3.HttpUrl
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import java.time.Instant
import java.time.temporal.ChronoUnit

internal class JmapInboxClient(private val client: OkHttpClient) {
    private val sessions = JmapSessionClient(client)

    suspend fun fetch(sessionUrl: HttpUrl, account: MailAccount, token: String, windowDays: Int): List<MailMessage> =
        fetchPage(sessionUrl, account, token, windowDays, position = 0, limit = 25).first

    suspend fun fetchPage(
        sessionUrl: HttpUrl,
        account: MailAccount,
        token: String,
        windowDays: Int,
        position: Int,
        limit: Int = 25,
        contactAddresses: List<String> = emptyList()
    ): Pair<List<MailMessage>, Int> {
        val session = sessions.discover(sessionUrl, token)
        val api = InputBoundaryValidator.httpsEndpoint(session.apiUrl)
        val accountId = session.mailAccountId?.takeIf { it.length in 1..256 }
            ?: throw RemoteServiceException(RemoteFailure.INVALID_RESPONSE)
        val mailboxes = client.jmapCall(api, token, listOf("Mailbox/get" to buildJsonObject {
            put("accountId", accountId)
            put("properties", strings("id", "role"))
        })).single()
        val inbox = parseResponse {
            mailboxes.getValue("list").jsonArray.firstOrNull { it.jsonObject.text("role") == "inbox" }
                ?.jsonObject?.text("id")
        } ?: return emptyList<MailMessage>() to 0
        val calls = client.jmapCall(api, token, listOf(
            "Email/query" to buildJsonObject {
                put("accountId", accountId)
                put("position", position.coerceAtLeast(0))
                put("limit", limit.coerceIn(1, 50))
                put("calculateTotal", true)
                putJsonObject("filter") {
                    if (contactAddresses.isEmpty()) {
                        put("inMailbox", inbox)
                        if (windowDays > 0) put("after", Instant.now().minus(windowDays.toLong(), ChronoUnit.DAYS).toString())
                    } else {
                        put("operator", "OR")
                        putJsonArray("conditions") {
                            contactAddresses.take(6).forEach { addr ->
                                addJsonObject { put("from", addr) }
                                addJsonObject { put("to", addr) }
                            }
                        }
                    }
                }
                putJsonArray("sort") { addJsonObject { put("property", "receivedAt"); put("isAscending", false) } }
            },
            "Email/get" to buildJsonObject {
                put("accountId", accountId)
                putJsonObject("#ids") { put("resultOf", "0"); put("name", "Email/query"); put("path", "/ids") }
                put("properties", strings("id", "threadId", "from", "to", "cc", "subject", "preview",
                    "receivedAt", "keywords", "textBody", "bodyValues", "attachments"))
                put("fetchTextBodyValues", true)
                put("maxBodyValueBytes", 16_384)
            }
        ))
        val queryObj = calls.first()
        val total = queryObj["total"]?.jsonPrimitive?.intOrNull
            ?: queryObj["ids"]?.jsonArray?.size ?: 0
        val list = parseResponse { calls.last().getValue("list").jsonArray.map { toMessage(account, it.jsonObject) } }
        return list to total
    }

    private fun toMessage(account: MailAccount, item: JsonObject): MailMessage {
        val sourceId = item.text("id").also { require(it.length in 1..256) }
        val id = "jmap-${diskId("${account.id}:$sourceId")}"
        val senders = item.array("from")
        val from = senders.firstOrNull()?.jsonObject ?: JsonObject(emptyMap())
        val sender = from.text("email").takeIf(InputBoundaryValidator::email).orEmpty()
        val name = from.text("name").take(200).ifBlank { sender.ifBlank { "未知发件人" } }
        val timestamp = Instant.parse(item.text("receivedAt"))
        val keywords = item["keywords"]?.jsonObject.orEmpty()
        val bodyValues = item["bodyValues"]?.jsonObject.orEmpty()
        val body = item.array("textBody").take(10).joinToString("\n") { part ->
            bodyValues[part.jsonObject.text("partId")]?.jsonObject?.text("value").orEmpty()
        }.take(16_384)
        val attachments = item.array("attachments").take(100).mapIndexed { index, attachment ->
            val part = attachment.jsonObject
            MailAttachment("$id-$index", id, part.text("name").take(255).ifBlank { "未命名附件" },
                part.text("type").take(100), "${part.text("size").toLongOrNull()?.coerceAtLeast(0) ?: 0} B",
                isCachedLocally = false)
        }
        fun addresses(key: String) = item.array(key).take(100)
            .mapNotNull { it.jsonObject.text("email").takeIf(InputBoundaryValidator::email) }
        return MailMessage(id, "jmap-${diskId("${account.id}:${item.text("threadId")}")}", account.id, account.spaceId,
            senderName = name, senderEmail = sender, senderAvatarText = name.take(1), senderAvatarHex = "#2563EB",
            recipients = addresses("to"), cc = addresses("cc"), subject = item.text("subject").take(500),
            snippet = item.text("preview").take(1000), bodyPlain = body,
            timestampEpochMs = timestamp.toEpochMilli(), timeLabel = HtmlMailPlainConverter.formatHumanTime(timestamp),
            isUnread = "\$seen" !in keywords, isStarred = "\$flagged" in keywords, attachments = attachments)
    }

    private fun JsonObject.array(key: String) = this[key] as? JsonArray ?: JsonArray(emptyList())
}

internal fun JsonObject.text(key: String) = (this[key] as? JsonPrimitive)?.contentOrNull.orEmpty()
internal fun strings(vararg values: String) = JsonArray(values.map(::JsonPrimitive))

internal suspend fun OkHttpClient.jmapCall(
    url: HttpUrl, token: String, methods: List<Pair<String, JsonObject>>, submission: Boolean = false
): List<JsonObject> {
    val request = buildJsonObject {
        put("using", if (submission) strings("urn:ietf:params:jmap:core", "urn:ietf:params:jmap:mail",
            "urn:ietf:params:jmap:submission") else strings("urn:ietf:params:jmap:core", "urn:ietf:params:jmap:mail"))
        putJsonArray("methodCalls") {
            methods.forEachIndexed { index, (name, args) ->
                add(JsonArray(listOf(JsonPrimitive(name), args, JsonPrimitive(index.toString()))))
            }
        }
    }
    val response = exchange(Request.Builder().url(url).header("Authorization", "Bearer $token")
        .post(request.toString().toRequestBody(jsonMediaType)).build())
    return parseResponse {
        val replies = Json.parseToJsonElement(response).jsonObject.getValue("methodResponses").jsonArray
        methods.mapIndexed { index, (name, _) ->
            val tuple = replies.first { it.jsonArray[2].jsonPrimitive.content == index.toString() }.jsonArray
            require(tuple[0].jsonPrimitive.content == name)
            tuple[1].jsonObject
        }
    }
}
