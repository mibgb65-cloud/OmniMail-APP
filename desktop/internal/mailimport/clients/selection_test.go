package clients

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestExplicitFolderExtendsAutomaticScan(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Outlook Files")
	put(t, root, "archive.pst", "pst")
	put(t, root, "other.eml", "eml")
	auto := Root{Path: root, Client: outlook}
	manual := Root{Path: root}
	for _, roots := range [][]Root{{auto}, {manual}, {auto, manual}, {manual, auto}} {
		catalog, err := Scan(t.Context(), roots)
		want := 2
		if len(roots) == 1 && roots[0] == auto {
			want = 1
		}
		if err != nil || len(catalog.Preview.Sources) != want {
			t.Fatal(err, roots, catalog)
		}
	}
}

func TestAddingAppleFolderRecoversParts(t *testing.T) {
	root := t.TempDir()
	mail := put(t, root, "Inbox.mbox/Messages/1.partial.emlx", "test")
	put(t, root, "Inbox.mbox/Attachments/1/2/part.txt", "sample")
	catalog, err := Scan(t.Context(), []Root{{Path: mail}, {Path: root}})
	if err != nil || len(catalog.Preview.Sources) != 1 || slices.Contains(catalog.Preview.Notices, "partial") {
		t.Fatal(err, catalog)
	}
	files := catalog.Files[catalog.Preview.Sources[0].ID]
	if len(files) != 1 || files[0].AppleParts["2"].SizeBytes != 6 {
		t.Fatal(files)
	}
}

func TestSelectedAppleMailboxKeepsRootAndChildren(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Sent.mbox")
	put(t, root, "Messages/1.emlx", "sample")
	put(t, root, "Work.mbox/Data/0/Messages/2.emlx", "sample")
	catalog, err := Scan(t.Context(), []Root{{Path: root}})
	if err != nil || len(catalog.Preview.Sources) != 1 {
		t.Fatal(catalog, err)
	}
	files := catalog.Files[catalog.Preview.Sources[0].ID]
	if len(files) != 2 || files[0].SubdirName != "Sent" || files[1].SubdirName != "Sent/Work" {
		t.Fatal(files)
	}
}

func TestAutomaticOutlookProfileAddresses(t *testing.T) {
	root := t.TempDir()
	put(t, root, "Work@example.test - Outlook.ost", "data")
	put(t, root, "work@example.test (1).pst", "data")
	put(t, root, "one@example.test - two@example.test.ost", "data")
	put(t, root, "work@example.test/other@example.test.ost", "data")
	put(t, root, "unrelated.eml", "data")
	cat, err := Scan(t.Context(), []Root{{root, outlook}})
	if err != nil || len(cat.Preview.Sources) != 4 {
		t.Fatal(err, cat)
	}
	counts := map[string]int{}
	for _, source := range cat.Preview.Sources {
		counts[source.Email]++
	}
	if counts["work@example.test"] != 2 || counts[""] != 2 {
		t.Fatal("带有配置后缀的地址未匹配或冲突身份被合并", counts)
	}
}
