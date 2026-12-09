package services

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/events"
	"omnimail/internal/mailproto"
)

func (s *MailService) RemoveCalendarSuggestion(ctx context.Context, mailID string) error {
	mailID = strings.TrimSpace(mailID)
	if mailID == "" || len(mailID) > 512 {
		return apperr.New(apperr.CodeInvalidInput, "无效的邮件标识")
	}
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return err
	}
	_, err = sess.DB.ExecContext(ctx, `DELETE FROM calendar_events WHERE message_id=? AND source='ai_extracted'`, mailID)
	if err == nil && s.bus != nil {
		s.bus.Emit(events.CalendarChanged, events.CalendarChangedPayload{ProfileID: sess.Meta.ID, MessageID: mailID})
	}
	return err
}

func (s *MailService) ExportCalendarNote(input mailproto.ComposeCalendarInput) (string, error) {
	if err := validateCalendarNote(input); err != nil {
		return "", err
	}
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return "", err
	}
	raw, err := mailproto.BuildICSExportPayload(mailproto.ParsedMeetingInvite{
		UID: calendarNoteID(), Method: "PUBLISH", Sequence: "0", Title: input.Title,
		StartAtMs: input.StartAtMs, EndAtMs: input.EndAtMs, IsAllDay: input.IsAllDay,
		Description: input.Description, MeetingLink: input.MeetingLink, LocationText: input.Location,
	})
	if err != nil {
		return "", err
	}
	if s.app != nil {
		dlg := s.app.Dialog.SaveFile().SetMessage("导出日程 .ics").SetFilename("event.ics")
		if s.win != nil {
			dlg.AttachToWindow(s.win)
		}
		target, err := dlg.PromptForSingleSelection()
		if err != nil || target == "" {
			return "", nil
		}
		return target, os.WriteFile(target, []byte(raw), 0o600)
	}
	dir := filepath.Join(sess.ProfileDir, "exports")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	f, err := os.CreateTemp(dir, "event-*.ics")
	if err != nil {
		return "", err
	}
	if _, err := f.WriteString(raw); err != nil {
		_ = f.Close()
		return "", err
	}
	return f.Name(), f.Close()
}
