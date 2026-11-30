import * as MailService from "../../bindings/omnimail/services/mailservice";
import { isWailsDesktop } from "../state/storageHelpers";
import type { FolderId, MeetingInvite } from "../types/mail";

export const mailExportApi = {
  async respondMeetingInvite(
    mailId: string,
    rsvp: string,
  ): Promise<MeetingInvite> {
    const dto = await MailService.RespondMeetingInvite(mailId, rsvp);
    return dto as unknown as MeetingInvite;
  },
  async exportMeetingICS(mailId: string): Promise<string> {
    if (!isWailsDesktop()) return "invite.ics";
    return MailService.ExportMeetingICS(mailId);
  },
  async exportMessageEML(mailId: string): Promise<string> {
    if (!isWailsDesktop()) return "mail.eml";
    return MailService.ExportMessageEML(mailId);
  },
  async exportFolderMBOX(folder: FolderId): Promise<string> {
    if (!isWailsDesktop()) return `${folder}.mbox`;
    return MailService.ExportFolderMBOX(folder);
  },
};
