import { workflow } from "./zh/workflow.ts";
import { workflowActions } from "./zh/workflowActions.ts";
import { workflowEvents } from "./zh/workflowEvents.ts";
import { conditionFields } from "./zh/conditionFields.ts";
import { conditionUi } from "./zh/conditionUi.ts";
import { operators } from "./zh/operators.ts";
import { omni } from "./zh/omni.ts";
import { folders } from "./zh/folders.ts";
import { automation } from "./zh/automation.ts";
import { mailWorkflow } from "./zh/mailWorkflow.ts";
import { collab } from "./zh/collab.ts";
import { agentTools } from "./zh/agentTools.ts";
import { access } from "./zh/access.ts";
import { codexUi } from "./zh/codexUi.ts";
import { addAccountPicker } from "./zh/addAccountPicker.ts";
import { agentCopilot } from "./zh/agentCopilot.ts";
import { chat } from "./zh/chat.ts";
import { common, sidebar, topbar } from "./zh/commonAndShell.ts";
import { compose } from "./zh/compose.ts";
import { composeInlineAi } from "./zh/composeInlineAi.ts";
import { contacts } from "./zh/contacts.ts";
import { enterprise } from "./zh/enterprise.ts";
import { externalLink } from "./zh/externalLink.ts";
import { fullSync } from "./zh/fullSync.ts";
import { imageLightbox } from "./zh/imageLightbox.ts";
import { documentPreview } from "./zh/documentPreview.ts";
import { mailImport } from "./zh/mailImport.ts";
import { labelPopover } from "./zh/labelPopover.ts";
import { jmap, jmapErrors } from "./zh/jmap.ts";
import { mailList, reader, security } from "./zh/mailAndSecurity.ts";
import { readerRecipients } from "./zh/readerRecipients.ts";
import { mailListBackfill } from "./zh/mailListBackfill.ts";
import { mcp, mcpErrors } from "./zh/mcp.ts";
import { networkProxy } from "./zh/networkProxy.ts";
import { muse, museErrors } from "./zh/museMail.ts";
import { onboarding } from "./zh/onboarding.ts";
import { providerConnect } from "./zh/providerConnect.ts";
import { overlaysPrimary } from "./zh/overlaysPrimary.ts";
import { otp } from "./zh/otp.ts";
import { overlaysSecondary } from "./zh/overlaysSecondary.ts";
import {
  aiSensitiveGuard,
  sensitiveGuardErrors,
  translationSensitiveGuard,
} from "./zh/sensitiveGuard.ts";
import { settingsAdvanced } from "./zh/settingsAdvanced.ts";
import { settingsGeneral } from "./zh/settingsGeneral.ts";
import { signatureSettings } from "./zh/signatureSettings.ts";
import { sidebarAccounts } from "./zh/sidebarAccounts.ts";
import { syncStatus } from "./zh/syncStatus.ts";
import { errors, toasts } from "./zh/toastsAndErrors.ts";
import { ai, translation } from "./zh/translationAndAi.ts";
import { updater } from "./zh/updater.ts";
import { workbuddy, workbuddyErrors } from "./zh/workBuddy.ts";

import { calendarZH } from "./calendar.ts";

export const zhCN = {
  workflow,
  workflowActions,
  workflowEvents,
  conditionFields,
  conditionUi,
  operators,
  automation,
  mailWorkflow,
  folders,
  calendar: calendarZH,
  common,
  topbar: {
    ...topbar,
    ...syncStatus,
  },
  sidebar: {
    ...sidebar,
    ...sidebarAccounts,
  },
  mailList: {
    ...mailList,
    ...mailListBackfill,
  },
  reader: {
    ...reader,
    ...readerRecipients,
  },
  chat,
  security,
  externalLink,
  imageLightbox,
  documentPreview,
  labels: labelPopover,
  translation: {
    ...translation,
    ...translationSensitiveGuard,
  },
  ai: {
    ...ai,
    ...aiSensitiveGuard,
  },
  agentCopilot,
  omni,
  agentTools,
  access,
  collab,
  codexUi,
  compose: {
    ...compose,
    ...composeInlineAi,
  },
  contacts,
  enterprise,
  settings: {
    ...settingsGeneral,
    ...settingsAdvanced,
    ...signatureSettings,
  },
  onboarding: {
    ...onboarding,
    ...providerConnect,
    ...addAccountPicker,
  },
  overlays: {
    ...overlaysPrimary,
    ...overlaysSecondary,
  },
  muse,
  workbuddy,
  jmap,
  mcp,
  networkProxy,
  otp,
  updater,
  fullSync,
  mailImport,
  toasts,
  errors: {
    ...errors,
    ...sensitiveGuardErrors,
    ...museErrors,
    ...workbuddyErrors,
    ...jmapErrors,
    ...mcpErrors,
  },
};

export type Messages = typeof zhCN;
export type MessageDomain = keyof Messages;
export type TranslationKey = {
  [D in MessageDomain]: `${D}.${Extract<keyof Messages[D], string>}`;
}[MessageDomain];
