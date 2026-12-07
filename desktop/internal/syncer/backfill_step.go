package syncer

import "sort"

type backfillStep struct {
	created  int
	advanced bool
	folders  []string
}

func (s *backfillStep) addFolder(folder string) {
	switch folder {
	case "inbox", "sent", "drafts", "archive", "spam", "trash", "snoozed", "outbox", "scheduled":
		for _, f := range s.folders {
			if f == folder {
				return
			}
		}
		s.folders = append(s.folders, folder)
		sort.Strings(s.folders)
	}
}

func (s *backfillStep) merge(other backfillStep) {
	s.created += other.created
	s.advanced = s.advanced || other.advanced
	for _, f := range other.folders {
		s.addFolder(f)
	}
}
