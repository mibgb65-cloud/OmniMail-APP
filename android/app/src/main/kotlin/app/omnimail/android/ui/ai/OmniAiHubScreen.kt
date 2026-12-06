package app.omnimail.android.ui.ai

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import app.omnimail.core.designsystem.icon.AutoAwesome
import app.omnimail.core.designsystem.icon.Shield
import androidx.compose.material3.Icon
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.unit.dp
import app.omnimail.android.ui.state.OmniSessionUiState
import app.omnimail.core.contract.model.AiCitationAnswer
import app.omnimail.core.contract.model.DraftTonePreset
import app.omnimail.core.contract.model.PrivacyGuardDecision
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.component.DockClearanceSpacer
import app.omnimail.core.designsystem.component.ElevatedSheetSurface
import app.omnimail.core.designsystem.component.WorkspaceHeader
import app.omnimail.core.designsystem.theme.OmniTheme
import kotlinx.coroutines.launch

/**
 * 画板 07.01 ~ 07.04：Omni AI 工作台中枢（5 步本地隐私守卫卡、跨邮箱溯源问答、多轮语气拟稿精简）。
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
    val scope = rememberCoroutineScope()
    val ws = state.activeWorkspace
    var question by remember { mutableStateOf("首页走查") }
    var answer by remember { mutableStateOf<AiCitationAnswer?>(null) }
    var draftText by remember { mutableStateOf("我们已核对 44 项令牌与双栏间距，今日下午评审会定稿。") }

    LaunchedEffect(state.activeWorkspaceId) {
        if (state.activeWorkspaceId.isNotBlank()) {
            runCatching { bundle.aiAssistant.askAcrossMailbox(state.activeWorkspaceId, question) }
                .onSuccess { answer = it }
                .onFailure { onNotify(it.message ?: "跨邮箱检索未通过校验") }
        }
    }

    Column(
        modifier = Modifier.fillMaxSize().background(colors.bgCanvas)
            .statusBarsPadding().imePadding().verticalScroll(rememberScrollState())
    ) {
        WorkspaceHeader(
            title = "Omni AI 隐私工作台",
            subtitle = "${state.settings.aiGatewayProvider} · 5步端侧脱敏",
            workspaceAvatarText = ws?.name?.take(1) ?: "工",
            workspaceAccentHex = ws?.accentHex ?: "#4F46E5",
            compactMode = isDualPane,
            onWorkspaceClick = onOpenWorkspaceSheet
        )

        ElevatedSheetSurface {
            Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Icon(Icons.Rounded.Shield, contentDescription = null, tint = colors.brandAi, modifier = Modifier.size(20.dp))
                    Spacer(Modifier.width(8.dp))
                    Text("5 步本地 PrivacyGuard 隐私守卫实时审计", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
                }
                Text("1. 本地 FTS 召回 → 2. 私钥/助记词硬拦截 → 3. 动态验证码 [REDACTED_CODE] 打码 → 4. 最小化片段裁剪 → 5. BYOK 直连推理", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
                state.inboxMessages.take(3).forEach { msg ->
                    val audit = bundle.aiAssistant.auditMailPrivacy(msg, allowSoftOtpRedaction = true)
                    val tagColor = when (audit.decision) {
                        PrivacyGuardDecision.HARD_BLOCKED_SENSITIVE -> colors.statusDanger
                        PrivacyGuardDecision.SOFT_REDACTED_OTP -> colors.statusWarning
                        PrivacyGuardDecision.ALLOWED -> colors.statusSuccess
                    }
                    Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(10.dp)).background(colors.bgSurface).padding(10.dp), verticalAlignment = Alignment.CenterVertically) {
                        Column(Modifier.weight(1f)) {
                            Text(msg.subject, style = OmniTheme.typography.subjectEmphasis, color = colors.textInk, maxLines = 1)
                            Text(
                                text = audit.reason.ifBlank { "已通过 5 步安全审计 · 允许最小化脱敏推理" },
                                style = OmniTheme.typography.microTabular,
                                color = tagColor
                            )
                        }
                    }
                }
            }
        }

        Spacer(Modifier.height(10.dp))
        ElevatedSheetSurface {
            Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Icon(Icons.Rounded.AutoAwesome, contentDescription = null, tint = colors.brandAi, modifier = Modifier.size(18.dp))
                    Spacer(Modifier.width(6.dp))
                    Text("跨邮箱检索与原信溯源问答", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
                }
                OutlinedTextField(value = question, onValueChange = { question = it }, label = { Text("向本地邮件索引提问（如：首页走查 / PR #418）") }, singleLine = true, modifier = Modifier.fillMaxWidth())
                Box(
                    modifier = Modifier.fillMaxWidth().height(44.dp).clip(RoundedCornerShape(OmniTheme.radius.pill))
                        .background(colors.brandAi).clickable {
                            scope.launch {
                                runCatching { bundle.aiAssistant.askAcrossMailbox(state.activeWorkspaceId, question.trim()) }
                                    .onSuccess { answer = it }
                                    .onFailure { onNotify(it.message ?: "检索提问未通过校验") }
                            }
                        },
                    contentAlignment = Alignment.Center
                ) {
                    Text("执行脱敏检索问答", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
                }
                answer?.let { ans ->
                    Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).background(colors.bgAiSurface).border(1.dp, colors.borderAi, RoundedCornerShape(12.dp)).padding(12.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                        Text(ans.answerMarkdown, style = OmniTheme.typography.bodyReading, color = colors.textInk)
                        if (ans.citedSubjects.isNotEmpty()) {
                            Text("溯源引用：${ans.citedSubjects.joinToString(" · ")}", style = OmniTheme.typography.microTabular, color = colors.brandAi)
                        }
                    }
                }
            }
        }

        Spacer(Modifier.height(10.dp))
        ElevatedSheetSurface {
            Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                Text("AI 拟稿与多轮语气精简工作台", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
                OutlinedTextField(value = draftText, onValueChange = { draftText = it }, minLines = 3, modifier = Modifier.fillMaxWidth())
                Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                    listOf(
                        DraftTonePreset.CONCISE to "精简结论",
                        DraftTonePreset.POLITE to "礼貌得体",
                        DraftTonePreset.FORMAL to "正式商务",
                        DraftTonePreset.BILINGUAL to "中英双语"
                    ).forEach { (tone, label) ->
                        Box(
                            modifier = Modifier.weight(1f).clip(RoundedCornerShape(8.dp)).background(colors.bgSurface)
                                .border(1.dp, colors.borderDefault, RoundedCornerShape(8.dp))
                                .clickable {
                                    scope.launch {
                                        runCatching { bundle.aiAssistant.refineDraftBody(draftText, tone) }
                                            .onSuccess { draftText = it }
                                            .onFailure { onNotify(it.message ?: "语气精简未通过校验") }
                                    }
                                }
                                .padding(vertical = 7.dp),
                            contentAlignment = Alignment.Center
                        ) {
                            Text(label, style = OmniTheme.typography.microTabular, color = colors.textInk)
                        }
                    }
                }
                Box(
                    modifier = Modifier.fillMaxWidth().height(46.dp).clip(RoundedCornerShape(OmniTheme.radius.pill))
                        .background(colors.brandPrimary).clickable { onComposeWithBody(draftText) },
                    contentAlignment = Alignment.Center
                ) {
                    Text("带入写信抽屉发送", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
                }
            }
        }
        DockClearanceSpacer(showDockClearance = !isDualPane)
    }
}
