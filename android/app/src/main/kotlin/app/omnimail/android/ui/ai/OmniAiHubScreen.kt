package app.omnimail.android.ui.ai

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.foundation.*
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.material.icons.Icons
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.omnimail.android.ui.state.OmniSessionUiState
import app.omnimail.core.contract.model.AiCitationAnswer
import app.omnimail.core.contract.model.PrivacyGuardDecision
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.component.DockClearanceSpacer
import app.omnimail.core.designsystem.icon.*
import app.omnimail.core.designsystem.theme.OmniTheme
import kotlinx.coroutines.launch

/**
 * 画板 07.01：Omni AI 工作台（无边框提问卡 + 今日晨间简报待跟进列表 + 2×2 高频智能指令 + 语气拟稿抽屉）。
 */
@Composable
fun OmniAiHubScreen(
    state: OmniSessionUiState,
    bundle: OmniMailRepositoryBundle,
    isDualPane: Boolean = false,
    onOpenWorkspaceSheet: () -> Unit,
    onNotify: (String) -> Unit = {},
    onComposeWithBody: (String) -> Unit
) {
    val colors = OmniTheme.colors
    val isDark = colors.isDark
    val scope = rememberCoroutineScope()
    val ws = state.activeWorkspace
    var question by remember { mutableStateOf("") }
    var answer by remember { mutableStateOf<AiCitationAnswer?>(null) }
    var showDraftWorkbench by remember { mutableStateOf(false) }
    var draftText by remember { mutableStateOf("收到方案，我们已核对关键结论，稍后按计划推进。") }

    fun runQuery(rawQuery: String) {
        val q = rawQuery.trim().ifBlank { "未读" }
        question = q
        scope.launch {
            runCatching { bundle.aiAssistant.askAcrossMailbox(state.activeWorkspaceId, q) }
                .onSuccess { answer = it }
                .onFailure { onNotify(it.message ?: "跨邮箱检索未通过校验") }
        }
    }

    val followUpMails = state.inboxMessages.sortedByDescending { it.isUnread }.take(3)
    val unreadTotal = state.inboxMessages.count { it.isUnread }
    val cardShape = RoundedCornerShape(18.dp)

    Column(
        modifier = Modifier.fillMaxSize().background(colors.bgCanvas)
            .statusBarsPadding().imePadding().verticalScroll(rememberScrollState())
    ) {
        OmniAiTopBar(
            providerLabel = "${state.settings.aiGatewayProvider.take(12)} · 端侧脱敏",
            showDraftWorkbench = showDraftWorkbench,
            onToggleDraftWorkbench = { showDraftWorkbench = !showDraftWorkbench }
        )
        OmniAiPromptCard(
            question = question,
            onQuestionChange = { question = it },
            workspaceName = ws?.name ?: "工作空间",
            accountCount = state.accounts.size,
            answer = answer,
            onWorkspaceClick = onOpenWorkspaceSheet,
            onAsk = { runQuery(question) },
            onResetConversation = { question = ""; answer = null }
        )

        AnimatedVisibility(visible = showDraftWorkbench) {
            Column(
                modifier = Modifier.padding(horizontal = 16.dp, vertical = 10.dp).fillMaxWidth()
                    .shadow(if (isDark) 0.dp else 2.dp, cardShape, clip = false)
                    .clip(cardShape).background(colors.bgCard).border(1.dp, colors.borderDefault, cardShape).padding(14.dp),
                verticalArrangement = Arrangement.spacedBy(10.dp)
            ) {
                Text("AI 拟稿与多轮语气润色", fontSize = 14.sp, fontWeight = FontWeight.Bold, color = colors.textInk)
                BasicTextField(
                    value = draftText, onValueChange = { draftText = it },
                    textStyle = TextStyle(color = colors.textInk, fontSize = 14.sp, lineHeight = 20.sp),
                    cursorBrush = SolidColor(colors.brandAccent),
                    modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).background(colors.bgSubtle).padding(12.dp)
                )
                Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                    aiTonePresets.forEach { (tone, label) ->
                        Box(
                            modifier = Modifier.weight(1f).clip(RoundedCornerShape(10.dp)).background(colors.bgSubtle)
                                .border(1.dp, colors.borderDefault, RoundedCornerShape(10.dp))
                                .clickable {
                                    scope.launch {
                                        runCatching { bundle.aiAssistant.refineDraftBody(draftText, tone) }
                                            .onSuccess { draftText = it }.onFailure { onNotify(it.message ?: "语气精简未通过校验") }
                                    }
                                }.padding(vertical = 7.dp),
                            contentAlignment = Alignment.Center
                        ) { Text(label, fontSize = 11.5.sp, fontWeight = FontWeight.SemiBold, color = colors.textInk) }
                    }
                }
                Box(
                    modifier = Modifier.fillMaxWidth().height(42.dp).clip(RoundedCornerShape(OmniTheme.radius.pill))
                        .background(colors.brandPrimary).clickable { onComposeWithBody(draftText) },
                    contentAlignment = Alignment.Center
                ) { Text("带入写信抽屉发送", fontSize = 13.5.sp, fontWeight = FontWeight.SemiBold, color = colors.brandPrimaryInk) }
            }
        }

        Spacer(Modifier.height(16.dp))
        Row(Modifier.fillMaxWidth().padding(horizontal = 18.dp, vertical = 4.dp), verticalAlignment = Alignment.CenterVertically) {
            Text("今日晨间简报 · ${followUpMails.size} 项待跟进", fontSize = 12.5.sp, fontWeight = FontWeight.SemiBold, color = colors.textSecondary, modifier = Modifier.weight(1f))
            Text("提炼自 $unreadTotal 封未读", fontSize = 12.sp, fontWeight = FontWeight.SemiBold, color = colors.brandAccent)
        }
        Column(
            modifier = Modifier.padding(horizontal = 16.dp, vertical = 4.dp).fillMaxWidth()
                .shadow(if (isDark) 0.dp else 1.5.dp, cardShape, clip = false)
                .clip(cardShape).background(colors.bgCard).border(1.dp, colors.borderDefault, cardShape)
        ) {
            if (followUpMails.isEmpty()) {
                Text("当前空间暂无待跟进邮件，接入邮箱后自动生成端侧晨间简报。", fontSize = 13.sp, color = colors.textSecondary, modifier = Modifier.padding(16.dp))
            } else {
                val avatarTints = listOf(colors.brandAccent, colors.statusSuccess, colors.brandAi)
                followUpMails.forEachIndexed { idx, msg ->
                    val tint = avatarTints[idx % avatarTints.size]
                    val audit = bundle.aiAssistant.auditMailPrivacy(msg, allowSoftOtpRedaction = true)
                    val auditNote = if (audit.decision == PrivacyGuardDecision.ALLOWED) msg.senderName else "隐私守卫已脱敏 · ${msg.senderName}"
                    Row(Modifier.fillMaxWidth().padding(horizontal = 14.dp, vertical = 12.dp), verticalAlignment = Alignment.CenterVertically) {
                        Box(Modifier.size(34.dp).clip(RoundedCornerShape(10.dp)).background(tint.copy(alpha = 0.14f)), contentAlignment = Alignment.Center) {
                            Text(msg.senderName.take(1).uppercase(), fontSize = 13.sp, fontWeight = FontWeight.Bold, color = tint)
                        }
                        Spacer(Modifier.width(10.dp))
                        Column(Modifier.weight(1f)) {
                            Text(msg.subject, fontSize = 14.sp, fontWeight = FontWeight.Bold, color = colors.textInk, maxLines = 1, overflow = TextOverflow.Ellipsis)
                            Text("$auditNote · ${msg.snippet}", fontSize = 12.sp, color = colors.textSecondary, maxLines = 1, overflow = TextOverflow.Ellipsis)
                        }
                        Spacer(Modifier.width(8.dp))
                        Box(
                            modifier = Modifier.clip(RoundedCornerShape(OmniTheme.radius.pill)).background(colors.bgSelected)
                                .clickable { onComposeWithBody("您好 ${msg.senderName}，关于「${msg.subject}」已收到，确认按计划推进。") }
                                .padding(horizontal = 10.dp, vertical = 5.dp)
                        ) { Text("拟回信", fontSize = 11.5.sp, fontWeight = FontWeight.SemiBold, color = colors.brandAccent) }
                    }
                    if (idx < followUpMails.lastIndex) HorizontalDivider(color = colors.borderDefault.copy(alpha = 0.6f), modifier = Modifier.padding(start = 58.dp, end = 14.dp))
                }
            }
        }

        Spacer(Modifier.height(14.dp))
        Text("高频智能指令", fontSize = 12.5.sp, fontWeight = FontWeight.SemiBold, color = colors.textSecondary, modifier = Modifier.padding(horizontal = 18.dp, vertical = 4.dp))
        Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 4.dp), horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            AiCommandBentoTile(Icons.Rounded.Inbox, colors.brandAccent, colors.bgSelected, "未读要点速览", "一屏汇总今日关键结论", Modifier.weight(1f)) { runQuery("汇总未读重点") }
            AiCommandBentoTile(Icons.Rounded.Description, Color(0xFFD97706), if (isDark) Color(0xFF3F2B12) else Color(0xFFFEF3C7), "账单发票提取", "汇总本月收据与总金额", Modifier.weight(1f)) { runQuery("账单 发票") }
        }
        Spacer(Modifier.height(6.dp))
        Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp), horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            AiCommandBentoTile(Icons.Rounded.Schedule, colors.statusSuccess, if (isDark) Color(0xFF0E2E22) else Color(0xFFDCFCE7), "逾期未回筛查", "识别待回复联系人与会议", Modifier.weight(1f)) { runQuery("评审 确认 待办") }
            AiCommandBentoTile(Icons.Rounded.Translate, colors.brandAi, colors.bgAiSurface, "串联邮件拟稿", "多轮语气精简与双语周报", Modifier.weight(1f)) { showDraftWorkbench = true }
        }

        Spacer(Modifier.height(12.dp))
        Row(
            modifier = Modifier.padding(horizontal = 16.dp).fillMaxWidth().clip(RoundedCornerShape(14.dp))
                .background(colors.bgCard).border(1.dp, colors.borderDefault, RoundedCornerShape(14.dp)).padding(horizontal = 14.dp, vertical = 10.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Icon(Icons.Rounded.Shield, contentDescription = null, tint = colors.statusSuccess, modifier = Modifier.size(16.dp))
            Spacer(Modifier.width(8.dp))
            Text("5 步本地 PrivacyGuard 守卫开启中：助记词硬拦截 · 验证码自动打码", fontSize = 11.5.sp, color = colors.textSecondary, maxLines = 1, overflow = TextOverflow.Ellipsis)
        }
        DockClearanceSpacer(showDockClearance = !isDualPane)
    }
}
