import type { MailItem } from "../../../types/mail";
import { MailOtpInline } from "../otp/MailOtpInline";

export function ReaderOtpBanner({ mail }: { mail: MailItem }) {
  return <MailOtpInline mail={mail} variant="reader" />;
}
