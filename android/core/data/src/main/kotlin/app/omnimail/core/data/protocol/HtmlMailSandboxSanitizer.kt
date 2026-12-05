package app.omnimail.core.data.protocol

import java.util.Locale

data class SanitizedHtmlMail(
    val html: String,
    val blockedRemoteResources: Int
)

/**
 * HTML 邮件零脚本沙盒净化器与 DTCG 双模阅读文档构建器：
 * 1. 剥离可执行标签、事件属性与危险伪协议；
 * 2. 将内联 `cid:` 引用映射为受控体积的 `data:image/png;base64,...`；
 * 3. 默认拦截远程 `http(s)://` 图片与 CSS `url(...)`，统计追踪信标数量并支持按需单封放行。
 */
object HtmlMailSandboxSanitizer {
    private val dangerousBlocks = Regex(
        "(?is)<\\s*(script|iframe|frame|frameset|object|embed|applet|form|meta|base|link|noscript)[^>]*>.*?</\\s*\\1\\s*>"
    )
    private val dangerousVoidTags = Regex(
        "(?is)<\\s*/?\\s*(script|iframe|frame|frameset|object|embed|applet|form|meta|base|link|input|button|textarea|select)\\b[^>]*>"
    )
    private val outerDocTags = Regex("(?is)</?\\s*(?:!doctype|html|head|body)\\b[^>]*>")
    private val eventHandlers = Regex("""(?is)\s+on[a-z0-9_-]+\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+)""")
    private val dangerousHrefOrSrc = Regex(
        """(?is)\s(href|src|xlink:href|formaction)\s*=\s*(?:"\s*(?:javascript|vbscript|file|content):[^"]*"|'\s*(?:javascript|vbscript|file|content):[^']*'|(?:\s*(?:javascript|vbscript|file|content):[^\s>]+))"""
    )
    private val cidSrcAttr = Regex("""(?is)\ssrc\s*=\s*(?:"cid:([^"]+)"|'cid:([^']+)'|cid:([^\s>]+))""")
    private val remoteImgSrc = Regex("""(?is)(<img\b[^>]*?)\ssrc\s*=\s*(?:"(https?://[^"]+)"|'(https?://[^']+)'|(https?://[^\s>]+))""")
    private val remoteSrcset = Regex("""(?is)\ssrcset\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+)""")
    private val remoteCssUrl = Regex("""(?is)url\s*\(\s*['"]?\s*https?://[^)]+\)""")
    private val deferredAttr = Regex("(?is)\\sdata-omnimail-src\\s*=\\s*\"(https?://[^\"]+)\"")

    fun sanitize(rawHtml: String, inlineCidDataUris: Map<String, String> = emptyMap()): SanitizedHtmlMail {
        if (rawHtml.isBlank()) return SanitizedHtmlMail("", 0)
        var working = rawHtml.take(160_000).replace("\u0000", "")
        working = dangerousBlocks.replace(working, "")
        working = dangerousVoidTags.replace(working, "")
        working = outerDocTags.replace(working, "")
        working = eventHandlers.replace(working, "")
        working = dangerousHrefOrSrc.replace(working) { m -> " ${m.groupValues[1]}=\"#\"" }

        if (inlineCidDataUris.isNotEmpty()) {
            working = cidSrcAttr.replace(working) { match ->
                val rawCid = (match.groupValues[1].ifBlank { match.groupValues[2] }.ifBlank { match.groupValues[3] })
                    .trim().trim('<', '>').lowercase(Locale.ROOT)
                val dataUri = inlineCidDataUris[rawCid]
                if (dataUri != null) " src=\"$dataUri\"" else " alt=\"[内联图片]\""
            }
        } else {
            working = cidSrcAttr.replace(working, " alt=\"[内联图片]\"")
        }

        var blockedCount = 0
        working = remoteSrcset.replace(working) {
            blockedCount++
            ""
        }
        working = remoteImgSrc.replace(working) { match ->
            val url = (match.groupValues[2].ifBlank { match.groupValues[3] }.ifBlank { match.groupValues[4] })
                .replace("\"", "&quot;")
            blockedCount++
            "${match.groupValues[1]} data-omnimail-src=\"$url\""
        }
        working = remoteCssUrl.replace(working) {
            blockedCount++
            "none"
        }
        return SanitizedHtmlMail(working.trim().take(96_000), blockedCount)
    }

    fun buildDocument(sanitizedHtml: String, isDark: Boolean, allowRemoteImages: Boolean): String {
        val reCleaned = sanitize(sanitizedHtml).html
        val bodyHtml = if (allowRemoteImages) {
            deferredAttr.replace(reCleaned) { m -> " src=\"${m.groupValues[1]}\"" }
        } else {
            reCleaned
        }
        val imgPolicy = if (allowRemoteImages) "img-src data: https: http:;" else "img-src data:;"
        val bg = if (isDark) "#131822" else "#FFFFFF"
        val fg = if (isDark) "#F1F5F9" else "#0F172A"
        val secondary = if (isDark) "#CBD5E1" else "#334155"
        val surface = if (isDark) "#181F2C" else "#F7F9FC"
        val border = if (isDark) "#232B3A" else "#E2E7F0"
        val accent = if (isDark) "#60A5FA" else "#2563EB"
        return """<!DOCTYPE html><html><head><meta charset="utf-8"/>
<meta name="viewport" content="width=device-width,initial-scale=1,maximum-scale=2"/>
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; $imgPolicy"/>
<style>
html,body{margin:0;padding:0;background:$bg;color:$fg;font-family:-apple-system,Roboto,"Noto Sans SC",sans-serif;font-size:15px;line-height:1.62;word-break:break-word;overflow-wrap:anywhere;}
p,ul,ol,blockquote,pre,table{margin:0 0 12px 0;}
ul,ol{padding-left:20px;}
a{color:$accent;text-decoration:underline;}
blockquote{margin-left:0;padding:8px 12px;border-left:3px solid $accent;background:$surface;color:$secondary;border-radius:0 10px 10px 0;}
pre,code{font-family:"JetBrains Mono",monospace;font-size:13px;background:$surface;border-radius:6px;}
code{padding:1px 5px;}
pre{padding:10px;overflow-x:auto;border:1px solid $border;}
table{max-width:100%;border-collapse:collapse;font-size:14px;}
td,th{padding:2px 4px;vertical-align:top;}
table[border]:not([border="0"]) th,table[border]:not([border="0"]) td{border:1px solid $border;padding:6px 8px;text-align:left;}
table[border]:not([border="0"]) th{background:$surface;}
img{max-width:100%;height:auto;border-radius:10px;}
img[data-omnimail-src]{display:none;}
hr{border:none;border-top:1px solid $border;margin:12px 0;}
</style></head><body>$bodyHtml</body></html>"""
    }
}
