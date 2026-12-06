package app.omnimail.android.ui.inbox

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material3.Icon
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.HistoryBackfillProgress
import app.omnimail.core.contract.model.HistoryBackfillRunState
import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.designsystem.component.OfflineLocalFirstBanner
import app.omnimail.core.designsystem.icon.SyncProblem
import app.omnimail.core.designsystem.theme.OmniTheme

@Composable
internal fun InboxTopStatusBanners(
    offlineModeSimulated: Boolean,
    outboxCount: Int,
    degradedAccount: MailAccount?,
    backfill: HistoryBackfillProgress,
    onDisableOfflineSimulation: () -> Unit,
    onRepairAccount: (MailAccount) -> Unit,
    onToggleBackfillPause: () -> Unit
) {
    val colors = OmniTheme.colors
    if (offlineModeSimulated) {
        OfflineLocalFirstBanner(outboxCount, onDisableOfflineSimulation)
    }
    if (degradedAccount != null) {
        Row(
            modifier = Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 4.dp)
                .clip(RoundedCornerShape(12.dp)).background(colors.statusWarningBg)
                .border(1.dp, colors.statusWarning.copy(alpha = 0.4f), RoundedCornerShape(12.dp))
                .clickable { onRepairAccount(degradedAccount) }.padding(horizontal = 12.dp, vertical = 8.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Icon(Icons.Rounded.SyncProblem, null, tint = colors.statusWarning, modifier = Modifier.size(16.dp))
            Spacer(Modifier.width(8.dp))
            Text(
                "${degradedAccount.displayName}（${degradedAccount.statusNote}）· 点击一键修复凭据",
                style = OmniTheme.typography.microTabular,
                color = colors.statusWarning
            )
        }
    }
    if (backfill.state in setOf(HistoryBackfillRunState.RUNNING, HistoryBackfillRunState.PAUSED, HistoryBackfillRunState.ERROR)) {
        val isRunning = backfill.state == HistoryBackfillRunState.RUNNING
        Column(
            modifier = Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 4.dp)
                .clip(RoundedCornerShape(12.dp)).background(colors.bgSelected)
                .border(1.dp, colors.borderSelected, RoundedCornerShape(12.dp))
                .padding(horizontal = 12.dp, vertical = 8.dp),
            verticalArrangement = Arrangement.spacedBy(5.dp)
        ) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(
                    text = backfill.statusSummary,
                    style = OmniTheme.typography.microTabular,
                    color = colors.brandAccent,
                    modifier = Modifier.weight(1f),
                    maxLines = 1
                )
                Spacer(Modifier.width(8.dp))
                Text(
                    text = if (isRunning) "暂停" else "继续",
                    style = OmniTheme.typography.microTabular,
                    color = colors.brandPrimaryInk,
                    modifier = Modifier.clip(RoundedCornerShape(999.dp)).background(colors.brandPrimary)
                        .clickable(onClick = onToggleBackfillPause).padding(horizontal = 10.dp, vertical = 3.dp)
                )
            }
            LinearProgressIndicator(
                progress = { backfill.progressFraction },
                modifier = Modifier.fillMaxWidth().height(4.dp).clip(RoundedCornerShape(999.dp)),
                color = colors.brandAccent,
                trackColor = colors.borderDefault
            )
        }
    }
}
