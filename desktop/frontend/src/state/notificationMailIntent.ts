export interface NotificationMailIntent {
  profileId: string;
  accountId: string;
  mailId: string;
}

export function parseNotificationMailIntent(
  input: unknown,
): NotificationMailIntent | null {
  if (!input || typeof input !== "object") return null;
  const { profileId, accountId, mailId } =
    input as Partial<NotificationMailIntent>;
  const valid = (id: unknown): id is string =>
    typeof id === "string" &&
    id.length > 0 &&
    id.length <= 128 &&
    !/[^a-zA-Z0-9_-]/.test(id);
  return valid(profileId) && valid(accountId) && valid(mailId)
    ? { profileId, accountId, mailId }
    : null;
}
