import { ManualRun } from "../settings/automation/ManualRun";
import { SendCheckModal } from "../compose/SendCheckModal";
import { ManageFolderModal } from "../folders/ManageFolderModal";
import { CreateFolderModal } from "../folders/CreateFolderModal";
import { FoldersModal } from "../folders/FolderSection";
import { useApp } from "../../state/AppContext";
import { useValuePresence } from "../../state/usePresence";
import type { OverlayModal } from "../../types/ui";
import { AiConsentModal } from "../ai/AiConsentModal";
import { ScheduleSendModal } from "../compose/ScheduleSendModal";
import { ContactGroupsModal } from "../contacts/groups/ContactGroupsModal";
import { ContactBackupModal } from "../contacts/backup/ContactBackupModal";
import { EnterpriseDirectoryModal } from "../contacts/enterprise/EnterpriseDirectoryModal";
import { ContactEditModal } from "../contacts/ContactEditModal";
import { DuplicateModal } from "../contacts/duplicates/DuplicateModal";
import {
  isConnectSuiteOverlay,
  resolveConnectSuiteStageKey,
} from "../onboarding/addAccountCatalog";
import { ConnectSuiteOverlay } from "../onboarding/ConnectSuiteOverlay";
import { LegalDocModal } from "../onboarding/LegalDocModal";
import { SettingsModal } from "../settings/SettingsModal";
import { AdvancedSearchModal } from "./AdvancedSearchModal";
import {
  AttachmentPreviewModal,
  AttachmentTransferModal,
} from "./AttachmentModals";
import { BackupMigrationModal } from "./BackupMigrationModal";
import { CommandPaletteModal } from "./CommandPaletteModal";
import { DangerConfirmModal } from "./DangerConfirmModal";
import { DataDirMigrateModal } from "./DataDirMigrateModal";
import { DesktopExtrasModal } from "./DesktopExtrasModal";
import { ExternalLinkConfirmModal } from "./ExternalLinkConfirmModal";
import { ImageLightboxModal } from "./lightbox/ImageLightboxModal";
import { LabelManageModal } from "./LabelManageModal";
import { FolderSyncModal } from "./mail-import/sync/FolderSyncModal";
import { MailImportModal } from "./mail-import/MailImportModal";
import { MailSourceModal, PrintExportModal } from "./MailMetaModals";
import { MoveFolderModal } from "./MoveFolderModal";
import { AccountServerModal, DiagnosticsModal } from "./OpsModals";
import { ProfileManageModal } from "./ProfileManageModal";
import { RuleEditorModal } from "./RuleEditorModal";
import { SnoozeModal } from "./SnoozeModal";
import { ReplyReminderModal } from "../mail/followup/ReplyReminderModal";
import { UpdateFlowModal } from "./UpdateFlowModal";
type ActiveOverlay = Exclude<OverlayModal, { type: "none" }>;
function renderModal(ov: ActiveOverlay, closing: boolean) {
  if (isConnectSuiteOverlay(ov)) {
    return <ConnectSuiteOverlay overlay={ov} />;
  }
  switch (ov.type) {
    case "manual-automation":
      return <ManualRun ids={ov.ids} />;
    case "send-check":
      return <SendCheckModal {...ov} />;
    case "settings":
      return (
        <SettingsModal
          key={`${ov.tab}:${ov.accountId ?? ""}:${ov.focusProxy ? "1" : "0"}:${ov.automationSeed?.ruleId ?? ""}`}
          initialTab={ov.tab}
          initialAiSection={ov.aiSection}
          initialMcpSection={ov.mcpSection}
          initialAccountId={ov.accountId}
          automationSeed={ov.automationSeed}
          automationSender={ov.automationSender}
          automationHistory={ov.automationHistory}
          focusProxy={ov.focusProxy}
        />
      );
    case "command-palette":
      return <CommandPaletteModal />;
    case "advanced-search":
      return <AdvancedSearchModal />;
    case "profile-manage":
      return (
        <ProfileManageModal
          key={ov.targetProfileId ?? "current"}
          initialMode={ov.mode}
          targetProfileId={ov.targetProfileId}
        />
      );
    case "legal-doc":
      return <LegalDocModal doc={ov.doc} onAgree={ov.onAgree} />;
    case "ai-consent":
      return (
        <AiConsentModal
          actionLabel={ov.actionLabel}
          action={ov.action}
          mailId={ov.mailId}
          profileId={ov.profileId}
        />
      );
    case "snooze":
      return <SnoozeModal mailIds={ov.mailIds} />;
    case "reply-reminder":
      return <ReplyReminderModal key={ov.mail.id} mail={ov.mail} />;
    case "label-manage":
      return <LabelManageModal mailIds={ov.mailIds} />;
    case "manage-folder":
      return <ManageFolderModal folderId={ov.folderId} remove={ov.remove} />;
    case "folders":
      return <FoldersModal />;
    case "create-folder":
      return (
        <CreateFolderModal accountId={ov.accountId} parentId={ov.parentId} />
      );
    case "move-folder":
      return <MoveFolderModal mailIds={ov.mailIds} />;
    case "schedule-send":
      return <ScheduleSendModal key={ov.draftId} draftId={ov.draftId} />;
    case "attachment-preview":
      return (
        <AttachmentPreviewModal
          key={ov.profileId + ":" + ov.attachment.id}
          {...ov}
        />
      );
    case "image-lightbox":
      return (
        <ImageLightboxModal
          images={ov.images}
          initialIndex={ov.initialIndex}
          closing={closing}
        />
      );
    case "attachment-transfer":
      return <AttachmentTransferModal mode={ov.mode} />;
    case "mail-source":
      return <MailSourceModal mailId={ov.mailId} />;
    case "print-export":
      return <PrintExportModal mailId={ov.mailId} />;
    case "external-link":
      return <ExternalLinkConfirmModal {...ov} />;
    case "rule-editor":
      return <RuleEditorModal ruleId={ov.ruleId} seed={ov.seed} />;
    case "account-server":
      return <AccountServerModal accountId={ov.accountId} />;
    case "diagnostics":
      return <DiagnosticsModal accountId={ov.accountId} />;
    case "backup-migration":
      return <BackupMigrationModal />;
    case "sync-folder":
      return <FolderSyncModal key={ov.folderId} {...ov} />;
    case "mail-import":
      return <MailImportModal initialAccountId={ov.accountId} />;
    case "data-dir-migrate":
      return <DataDirMigrateModal />;
    case "contact-edit":
      return <ContactEditModal {...ov} />;
    case "contact-groups":
      return <ContactGroupsModal group={ov.group} />;
    case "contact-backup":
      return <ContactBackupModal />;
    case "enterprise-directory":
      return <EnterpriseDirectoryModal {...ov} />;
    case "contact-duplicates":
      return <DuplicateModal key={ov.mode} mode={ov.mode} />;
    case "danger-confirm":
      return <DangerConfirmModal {...ov} />;
    case "update-flow":
      return <UpdateFlowModal stage={ov.stage} />;
    case "desktop-extras":
      return <DesktopExtrasModal tab={ov.tab} />;
  }
}

export const OVERLAY_EXIT_MS = 180;
export function OverlayRouter() {
  const { workspace } = useApp();
  const active = workspace.overlay.type === "none" ? null : workspace.overlay;
  const { rendered, closing } = useValuePresence(active, OVERLAY_EXIT_MS);
  if (!rendered) return null;
  const isConnectSuite = isConnectSuiteOverlay(rendered);
  const rootKey = isConnectSuite ? "connect-suite" : rendered.type;

  return (
    <div
      key={rootKey}
      className={`overlay-motion-root ${isConnectSuite ? "is-connect-suite" : ""}`}
      data-layer="overlay"
      data-overlay-type={rendered.type}
      data-closing={closing ? "true" : "false"}
    >
      {isConnectSuite ? (
        <div
          key={resolveConnectSuiteStageKey(rendered)}
          className="connect-suite-stage"
          data-dir={rendered.type === "add-account" ? "back" : "fwd"}
        >
          {renderModal(rendered, closing)}
        </div>
      ) : (
        renderModal(rendered, closing)
      )}
    </div>
  );
}
