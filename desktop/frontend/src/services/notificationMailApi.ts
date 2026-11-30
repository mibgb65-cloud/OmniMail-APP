import { MarkNotificationRead } from "../../bindings/omnimail/services/mailservice";
import type { NotificationMailIntent } from "../state/notificationMailIntent";
import { isWailsDesktop } from "../state/storageHelpers";

export async function markNotificationRead(
  target: NotificationMailIntent,
): Promise<void> {
  if (isWailsDesktop()) await MarkNotificationRead(target);
}
