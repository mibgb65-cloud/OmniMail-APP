import type { EmailAccount, ProviderId } from "../../../types/account";
import type { IconName } from "../../common/Icon";

const DOMAIN_PROVIDER_RULES: Array<[RegExp, ProviderId]> = [
  [/^(gmail|googlemail)\.com$/i, "gmail"],
  [/^(outlook|hotmail|live|msn)\.[a-z.]+$/i, "outlook"],
  [/^(qq|foxmail|vip\.qq)\.com$/i, "qq"],
  [/^(163|126)\.com$|^yeah\.net$/i, "netease"],
  [/^(icloud|me|mac)\.com$/i, "icloud"],
  [/^yahoo\.[a-z.]+$/i, "yahoo"],
  [/^yandex\.[a-z.]+$/i, "yandex"],
  [/^linux\.do$/i, "linuxdo"],
  [/^naver\.com$/i, "nevermail"],
  [/^(feishu\.cn|larksuite\.com)$/i, "feishu"],
  [/^263\.net(\.cn)?$/i, "mail263"],
  [/^zoho\.[a-z.]+$/i, "zoho_exmail"],
  [/^fastmail\.[a-z.]+$/i, "fastmail"],
  [/^aliyun\.com$/i, "aliyun_exmail"],
];

export function inferProviderFromEmail(
  rawEmail: string,
  accounts: EmailAccount[] = [],
): ProviderId {
  const email = rawEmail.trim().toLowerCase();
  if (!email) return "imap";

  const exactAccount = accounts.find((a) => a.email.toLowerCase() === email);
  if (exactAccount) return exactAccount.provider;

  const atIdx = email.lastIndexOf("@");
  if (atIdx < 0) return "imap";
  const domain = email.slice(atIdx + 1);

  for (const [pattern, provider] of DOMAIN_PROVIDER_RULES) {
    if (pattern.test(domain)) return provider;
  }

  const sameDomainAcc = accounts.find((a) =>
    a.email.toLowerCase().endsWith(`@${domain}`),
  );
  if (sameDomainAcc) return sameDomainAcc.provider;

  return "imap";
}

export function resolvePeerProviders(
  emails: string[],
  accounts: EmailAccount[] = [],
): ProviderId[] {
  const seen = new Set<ProviderId>();
  const branded: ProviderId[] = [];
  let hasGeneric = false;

  for (const email of emails) {
    if (!email) continue;
    const p = inferProviderFromEmail(email, accounts);
    if (seen.has(p)) continue;
    seen.add(p);
    if (p === "imap" || p === "jmap") {
      hasGeneric = true;
    } else {
      branded.push(p);
    }
  }

  if (hasGeneric) branded.push("imap");
  return branded.length > 0 ? branded : ["imap"];
}

export interface AttachmentVisual {
  icon: IconName;
  tone: "doc" | "sheet" | "image" | "archive";
  extLabel: string;
}

export function resolveAttachmentVisual(
  kind?: string,
  ext?: string,
): AttachmentVisual {
  const cleanExt = (ext || kind || "FILE")
    .replace(/^\./, "")
    .trim()
    .toUpperCase();

  if (
    kind === "image" ||
    /^(PNG|JPG|JPEG|GIF|WEBP|SVG|BMP|AVIF)$/.test(cleanExt)
  ) {
    return { icon: "image", tone: "image", extLabel: cleanExt };
  }
  if (/^(XLS|XLSX|CSV|TSV|ODS)$/.test(cleanExt)) {
    return { icon: "listBullet", tone: "sheet", extLabel: cleanExt };
  }
  if (
    kind === "pdf" ||
    /^(PDF|DOC|DOCX|TXT|MD|RTF|PPT|PPTX|KEY)$/.test(cleanExt)
  ) {
    return { icon: "documentText", tone: "doc", extLabel: cleanExt };
  }
  return { icon: "file", tone: "archive", extLabel: cleanExt };
}

export function formatAccountSendLabel(account?: EmailAccount): string {
  if (!account) return "IMAP";
  const tag = account.shortTag || account.name;
  const provider = account.providerLabel || account.provider.toUpperCase();
  return tag && !tag.toLowerCase().includes(provider.toLowerCase())
    ? `${tag} · ${provider}`
    : tag || provider;
}
