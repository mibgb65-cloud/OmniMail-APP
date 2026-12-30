package search

import (
	"context"
	"testing"

	"omnimail/internal/apperr"
	"omnimail/internal/storage"
)

func TestLocalMailboxRejectsCursorDirectionChange(t *testing.T) {
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)
	for _, tc := range []struct {
		ascending bool
		cursor    string
	}{
		{true, "1:mail"},
		{false, "asc:1:mail"},
		{true, "asc:invalid:mail"},
		{true, "asc:1:"},
	} {
		q := MailSearchQuery{AccountIDs: []string{"a"}, Ascending: tc.ascending, Cursor: tc.cursor}
		if _, err := ListLocalMailbox(context.Background(), db, q); apperr.CodeOf(err) != apperr.CodeInvalidInput {
			t.Fatalf("无效游标应要求重新检索 %+v err=%v", tc, err)
		}
	}
}
