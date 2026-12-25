import { getCurrentLanguage, translateWithLang } from "../../i18n/index.ts";
import type { AppSettings, LanguageCode } from "../../types/settings.ts";
import type { MailAiAction } from "../../types/mailAi.ts";

export const nameFields = ["SenderName", "RecipientNames", "CcNames"] as const;
export const headerFields = [
  "SenderAndAttachments",
  "SentAt",
  "Priority",
] as const;
const mailFields = [...headerFields, ...nameFields] as const;
export type SharedField = (typeof mailFields)[number];
type SharingSettings = Pick<
  AppSettings,
  `aiInclude${SharedField}` | "aiIncludeChatHistory" | "aiPersonalMemory"
>;

export function mailAiScope(
  settings: SharingSettings,
  lang: LanguageCode = getCurrentLanguage(),
  action?: MailAiAction["kind"] | "calendar",
  direction?: string,
) {
  const fields = mailFields.filter((key) => settings[`aiInclude${key}`]);
  const included = [
    translateWithLang(lang, "settings.aiSharingBase"),
    ...fields.map((key) => translateWithLang(lang, `settings.aiShare${key}`)),
  ];
  const separator = lang === "en-US" ? ", " : "、";
  if (action === "draft" && direction?.trim())
    included.push(translateWithLang(lang, "settings.aiShareDirection"));
  if (
    settings.aiPersonalMemory?.trim() &&
    (action === "draft" || action === "analysis" || action === "chat")
  )
    included.push(translateWithLang(lang, "settings.aiPersonalMemory"));
  const short = included.join(separator);
  if (action === "chat") {
    included.push(translateWithLang(lang, "settings.aiShareQuestion"));
    if (settings.aiIncludeChatHistory)
      included.push(translateWithLang(lang, "settings.aiShareSameHistory"));
  }
  if (action === "analysis")
    included.push(translateWithLang(lang, "settings.aiShareAnalysis"));
  if (action === "calendar")
    included.push(translateWithLang(lang, "settings.aiShareCalendar"));
  const excluded = [translateWithLang(lang, "ai.scopeNotShared")];
  if (action === "chat" && !settings.aiIncludeChatHistory)
    excluded.unshift(translateWithLang(lang, "settings.aiShareChatHistory"));
  return {
    short,
    mailContent: included.join(separator),
    notShared: excluded.join(separator),
  };
}
