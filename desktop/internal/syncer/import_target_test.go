package syncer

import (
	"testing"

	"github.com/emersion/go-imap/v2"
	"omnimail/internal/mailproto"
)

func TestImportTargetUsesServerHierarchy(t *testing.T) {
	boxes := []mailproto.DiscoveredMailbox{
		{RemoteName: "INBOX", LocalFolder: "inbox", Delimiter: "."},
		{RemoteName: "项目", LocalFolder: "custom", Delimiter: ".", NoSelect: true},
		{RemoteName: "项目.历史", LocalFolder: "custom", Delimiter: ".", Attrs: []imap.MailboxAttr{imap.MailboxAttrNoInferiors}},
		{RemoteName: "独立", LocalFolder: "custom"},
	}
	plan := ImportSyncPlan{AccountID: "a"}
	plan.setTargets(nil, boxes)
	parent := importTargetFolder("a", boxes[1]).ID
	leaf := importTargetFolder("a", boxes[2]).ID
	target := ImportSyncTarget{Create: true, FolderID: parent, Name: "往来"}
	remote, _, err := plan.resolve(target, boxes)
	if err != nil || remote != "项目.往来" {
		t.Fatal(remote, err)
	}
	if display, err := plan.Choose(target); err != nil || display != "项目 / 往来" {
		t.Fatal(display, err)
	}
	if display, err := plan.Choose(ImportSyncTarget{FolderID: leaf}); err != nil || display != "项目 / 历史" {
		t.Fatal(display, err)
	}
	for _, bad := range []ImportSyncTarget{
		{FolderID: parent},
		{FolderID: importTargetFolder("other", boxes[2]).ID},
		{Create: true, FolderID: leaf, Name: "子级"},
		{Create: true, FolderID: importTargetFolder("a", boxes[3]).ID, Name: "子级"},
		{Create: true, FolderID: parent, Name: "历史"},
		{Create: true, FolderID: parent, Name: "往来.旧"},
		{Create: true, Name: "项目.新"},
	} {
		if _, _, err := plan.resolve(bad, boxes); err == nil {
			t.Fatalf("不应允许此目标 %+v", bad)
		}
	}
}
