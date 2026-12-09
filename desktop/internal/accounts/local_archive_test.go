package accounts

import (
	"context"
	"testing"

	"omnimail/internal/storage"
)

func TestCreateLocalArchiveAccount(t *testing.T) {
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatalf("OpenProfileDB: %v", err)
	}
	defer storage.CheckpointAndClose(db)

	acc, err := CreateLocalArchive(db, nil, CreateLocalArchiveRequest{Name: "旧公司历史邮件"})
	if err != nil {
		t.Fatalf("CreateLocalArchive: %v", err)
	}
	if !IsLocalArchive(acc) {
		t.Fatalf("expected IsLocalArchive=true, got %+v", acc)
	}
	if acc.Protocol != ProtocolLocal || acc.SendMode != SendReceiveOnly || acc.IsDefault {
		t.Fatalf("unexpected local archive fields: %+v", acc)
	}
	if !IsLocalArchiveByID(db, acc.ID) {
		t.Fatalf("expected IsLocalArchiveByID=true")
	}
	if err := SetDefault(db, acc.ID); err == nil {
		t.Fatalf("expected SetDefault to reject receive-only local archive account")
	}
	if _, _, err := ResolveEndpointConfig(context.Background(), db, nil, nil, acc.ID); err == nil {
		t.Fatalf("expected ResolveEndpointConfig to reject local archive account")
	}
}
