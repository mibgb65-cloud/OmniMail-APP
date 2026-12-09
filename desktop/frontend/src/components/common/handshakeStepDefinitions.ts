import type { TranslationKey } from "../../i18n";

interface Step {
  stage: string;
  num: number;
  short: string;
  titleKey: TranslationKey;
}

export const IMAP_HANDSHAKE_STEPS: readonly Step[] = [
  { stage: "dns", num: 1, short: "1/4 DNS", titleKey: "common.handshakeStep1" },
  { stage: "tls", num: 2, short: "2/4 TLS", titleKey: "common.handshakeStep2" },
  {
    stage: "imap",
    num: 3,
    short: "3/4 IMAP",
    titleKey: "common.handshakeStep3",
  },
  {
    stage: "smtp",
    num: 4,
    short: "4/4 SMTP",
    titleKey: "common.handshakeStep4",
  },
];

export const JMAP_HANDSHAKE_STEPS: readonly Step[] = [
  {
    stage: "discovery",
    num: 1,
    short: "1/4 Session",
    titleKey: "jmap.discoveryStep",
  },
  { stage: "tls_auth", num: 2, short: "2/4 TLS", titleKey: "jmap.authStep" },
  {
    stage: "capabilities",
    num: 3,
    short: "3/4 Mail",
    titleKey: "jmap.capabilitiesStep",
  },
  { stage: "push", num: 4, short: "4/4 SSE", titleKey: "jmap.pushStep" },
];
