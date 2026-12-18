import { memo } from "react";
import type { MailItem } from "../../types/mail";
import { identityText, identityTone } from "./senderIdentity";

type PersonProps = {
  name: string;
  email: string;
  avatarTone?: MailItem["avatarTone"];
  avatarText?: string;
  className: string;
  small?: boolean;
};

export const SenderAvatar = memo(function SenderAvatar({
  name,
  email,
  avatarTone = "blue",
  avatarText = "",
  className,
  small,
}: PersonProps) {
  const label = identityText(name, avatarText || email, small);
  return (
    <span
      aria-hidden="true"
      className={`sender-avatar ${className}`}
      data-tone={identityTone(email, avatarTone, name)}
      data-length={Array.from(label).length}
      title={name || email}
    >
      {label}
    </span>
  );
});
