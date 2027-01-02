package foxindex

import (
	"context"
	"time"

	"omnimail/internal/mailimport/clients"
)

type Store struct {
	boxes                             boxLists
	locations                         map[uint32]mailLocation
	mime                              textTable
	body, subject, extra, ids, emails textTable
	messageIDs, parents, senders      map[uint32]uint32
	sent, received                    map[uint32]time.Time
	to, cc, bcc                       recipients
	mailboxes                         map[uint32]string
	attachments                       map[uint32]int
}

func (s *Store) Close() {
	for _, t := range []*textTable{&s.body, &s.subject, &s.extra, &s.ids, &s.emails, &s.mime} {
		if t.file != nil {
			t.file.Close()
			t.file = nil
		}
	}
}

func Open(ctx context.Context, src *clients.FoxIndex) (*Store, error) {
	s := &Store{mailboxes: make(map[uint32]string), attachments: make(map[uint32]int)}
	if err := s.open(ctx, src); err != nil {
		s.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) open(ctx context.Context, src *clients.FoxIndex) error {
	for _, entry := range []struct {
		table *textTable
		name  string
	}{
		{&s.subject, "subject/subject_txt"},
		{&s.ids, "msgid/msgid_id_org"}, {&s.emails, "email/emailid_org"},
	} {
		if err := entry.table.open(ctx, src, entry.name); err != nil {
			return err
		}
	}
	if src.Files["msgBody/bodytxt_txt.map"].Path != "" && src.Files["msgBody/bodytxt_txt.rec0"].Path != "" {
		if err := s.body.open(ctx, src, "msgBody/bodytxt_txt"); err != nil {
			return err
		}
	}
	if _, ok := src.Files["msgExt/exttxt_txt.map"]; ok {
		if err := s.extra.open(ctx, src, "msgExt/exttxt_txt"); err != nil {
			s.extra.spans = nil
		}
	}
	var err error
	if s.messageIDs, err = numbers(ctx, src.Files["msgid/id_msgid.map"]); err != nil {
		return err
	}
	if s.senders, err = numbers(ctx, src.Files["recipients/from.ind"]); err != nil {
		return err
	}
	if s.sent, err = mailDates(ctx, src.Files["senddate.ind"]); err != nil {
		return err
	}
	if s.received, err = mailDates(ctx, src.Files["recvdate.ind"]); err != nil {
		return err
	}
	if s.to, err = mailRecipients(ctx, src.Files["recipients/tos.ind"]); err != nil {
		return err
	}
	if s.cc, err = mailRecipients(ctx, src.Files["recipients/ccs.ind"]); err != nil {
		return err
	}
	if s.bcc, err = mailRecipients(ctx, src.Files["recipients/bccs.ind"]); err != nil {
		return err
	}
	if file, ok := src.Files["msgid/inReply.map"]; ok {
		if s.parents, err = numbers(ctx, file); err != nil {
			s.parents = nil
		}
	}
	if err := s.boxes.load(ctx, src); err != nil {
		return err
	}
	s.boxes.group(s.messageIDs, src.Active)
	if _, ok := src.Files["Mime/Decode.map"]; ok {
		if err := s.mime.open(ctx, src, "Mime/Decode"); err != nil {
			s.mime.spans = nil
		}
	}
	if file, ok := src.Files["attach/attach.idx"]; ok {
		return scan(ctx, file, 8, 8, func(r row) error {
			if _, exists := s.messageIDs[r.id]; exists {
				s.attachments[r.id]++
			}
			return nil
		})
	}
	return nil
}

// TTimeStamp 的日期从公元 1 年 1 月 1 日开始，时间是本地午夜以来的毫秒数。
func mailDates(ctx context.Context, file clients.File) (map[uint32]time.Time, error) {
	dates := make(map[uint32]time.Time)
	err := scan(ctx, file, 4, 8, func(r row) error {
		if _, ok := dates[r.id]; ok || len(dates) >= 2_000_000 {
			return errIndex
		}
		var stamp time.Time
		if r.value > 0 && r.value <= 3652059 && r.extra < 86_400_000 {
			day := time.Time{}.AddDate(0, 0, int(r.value)-1)
			y, m, d := day.Date()
			stamp = time.Date(y, m, d, 0, 0, int(r.extra/1000), int(r.extra%1000)*1_000_000, time.Local)
		}
		dates[r.id] = stamp
		return nil
	})
	return dates, err
}

type recipients map[uint32][]uint32

func mailRecipients(ctx context.Context, file clients.File) (recipients, error) {
	if file.Path == "" {
		return nil, nil
	}
	values := make(recipients)
	count := 0
	err := scan(ctx, file, 4, 8, func(r row) error {
		if r.extra >= 4096 {
			return errIndex
		}
		list := values[r.id]
		if int(r.extra) >= len(list) {
			added := int(r.extra) + 1 - len(list)
			count += added
			if count > 4_000_000 {
				return errIndex
			}
			list = append(list, make([]uint32, added)...)
		}
		if list[r.extra] != 0 {
			return errIndex
		}
		list[r.extra] = r.value
		values[r.id] = list
		return nil
	})
	return values, err
}
