import { workflow } from "./en/workflow.ts";
import { workflowActions } from "./en/workflowActions.ts";
import { workflowEvents } from "./en/workflowEvents.ts";
import { conditionFields } from "./en/conditionFields.ts";
import { conditionUi } from "./en/conditionUi.ts";
import { operators } from "./en/operators.ts";
import { omni } from "./en/omni.ts";
import { folders } from "./en/folders.ts";
import { automation } from "./en/automation.ts";
import { mailWorkflow } from "./en/mailWorkflow.ts";
import { collab } from "./en/collab.ts";
import { agentTools } from "./en/agentTools.ts";
import { access } from "./en/access.ts";
import { codexUi } from "./en/codexUi.ts";
import { addAccountPicker } from "./en/addAccountPicker.ts";
import { agentCopilot } from "./en/agentCopilot.ts";
import { chat } from "./en/chat.ts";
import { common, sidebar, topbar } from "./en/commonAndShell.ts";
import { compose } from "./en/compose.ts";
import { composeInlineAi } from "./en/composeInlineAi.ts";
import { contacts } from "./en/contacts.ts";
import { enterprise } from "./en/enterprise.ts";
import { externalLink } from "./en/externalLink.ts";
import { fullSync } from "./en/fullSync.ts";
import { imageLightbox } from "./en/imageLightbox.ts";
import { documentPreview } from "./en/documentPreview.ts";
import { mailImport } from "./en/mailImport.ts";
import { labelPopover } from "./en/labelPopover.ts";
import { jmap, jmapErrors } from "./en/jmap.ts";
import { mailList, reader, security } from "./en/mailAndSecurity.ts";
import { readerRecipients } from "./en/readerRecipients.ts";
import { mailListBackfill } from "./en/mailListBackfill.ts";
import { mcp, mcpErrors } from "./en/mcp.ts";
import { networkProxy } from "./en/networkProxy.ts";
import { muse, museErrors } from "./en/museMail.ts";
import { onboarding } from "./en/onboarding.ts";
import { overlaysPrimary } from "./en/overlaysPrimary.ts";
import { otp } from "./en/otp.ts";
import { overlaysSecondary } from "./en/overlaysSecondary.ts";
import { providerConnect } from "./en/providerConnect.ts";
import {
  aiSensitiveGuard,
  sensitiveGuardErrors,
  translationSensitiveGuard,
} from "./en/sensitiveGuard.ts";
import { settingsAdvanced } from "./en/settingsAdvanced.ts";
import { settingsGeneral } from "./en/settingsGeneral.ts";
import { signatureSettings } from "./en/signatureSettings.ts";
import { sidebarAccounts } from "./en/sidebarAccounts.ts";
import { syncStatus } from "./en/syncStatus.ts";
import { errors, toasts } from "./en/toastsAndErrors.ts";
import { ai, translation } from "./en/translationAndAi.ts";
import { updater } from "./en/updater.ts";
import { workbuddy, workbuddyErrors } from "./en/workBuddy.ts";
import type { zhCN } from "./zhCN.ts";

import { calendarEN } from "./calendar.ts";

export const enUS = {
  workflow,
  workflowActions,
  workflowEvents,
  conditionFields,
  conditionUi,
  operators,
  automation,
  mailWorkflow,
  folders,
  calendar: calendarEN,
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
} satisfies typeof zhCN;
