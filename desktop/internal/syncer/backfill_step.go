package syncer

import (
	"omnimail/internal/search"
	"sort"
)

type backfillStep struct {
	created  int
	advanced bool
	folders  []string
}

func (s *backfillStep) addFolder(folder string) {
	if search.IsRemoteFolder(folder) || folder == "snoozed" || folder == "outbox" || folder == "scheduled" {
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
