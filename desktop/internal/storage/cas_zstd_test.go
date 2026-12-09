package storage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"testing"
)

func TestSharedZstdConcurrentRoundTripAndBoundedCache(t *testing.T) {
	dir := t.TempDir()
	db, err := OpenProfileDB(dir)
	if err != nil {
		t.Fatalf("OpenProfileDB: %v", err)
	}
	defer CheckpointAndClose(db)

	var cacheSize int
	if err := db.QueryRow(`PRAGMA cache_size`).Scan(&cacheSize); err != nil {
		t.Fatalf("query cache_size pragma: %v", err)
	}
	if cacheSize != -16000 {
		t.Fatalf("expected bounded SQLite cache_size=-16000 (~16MB), got %d", cacheSize)
	}

	blobs := NewBlobStore(dir)
	const workers = 16
	var wg sync.WaitGroup
	errCh := make(chan error, workers)

	for i := range workers {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			raw := bytes.Repeat([]byte(fmt.Sprintf("Subject: Sync Mail %02d\r\n\r\nBody payload line.\r\n", idx)), 120)
			hash, err := blobs.PutRawEML(raw)
			if err != nil {
				errCh <- fmt.Errorf("worker %d PutRawEML: %w", idx, err)
				return
			}
			got, err := blobs.GetRawEML(hash)
			if err != nil {
				errCh <- fmt.Errorf("worker %d GetRawEML: %w", idx, err)
				return
			}
			if !bytes.Equal(got, raw) {
				errCh <- fmt.Errorf("worker %d decoded payload mismatch", idx)
			}
		}(i)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}
}

func TestCleanOrphanBlobsPreservesDraftAttachments(t *testing.T) {
	dir := t.TempDir()
	db, err := OpenProfileDB(dir)
	if err != nil {
		t.Fatalf("OpenProfileDB: %v", err)
	}
	defer CheckpointAndClose(db)

	blobs := NewBlobStore(dir)
	_, _, draftAttPath, err := blobs.PutAttachment(bytes.NewReader([]byte("draft-video-payload")))
	if err != nil {
		t.Fatalf("PutAttachment draft: %v", err)
	}
	_, _, orphanAttPath, err := blobs.PutAttachment(bytes.NewReader([]byte("orphan-payload")))
	if err != nil {
		t.Fatalf("PutAttachment orphan: %v", err)
	}

	attJSON, _ := json.Marshal([]map[string]any{
		{"id": "att-1", "name": "demo.mp4", "filePath": draftAttPath, "status": "ready"},
	})
	if _, err := db.Exec(
		`INSERT INTO drafts(id, account_id, mode, attachments_json, updated_at) VALUES ('d-keep', 'acc-1', 'new', ?, 1)`,
		string(attJSON),
	); err != nil {
		t.Fatalf("insert draft: %v", err)
	}

	if _, err := blobs.CleanOrphanBlobs(db); err != nil {
		t.Fatalf("CleanOrphanBlobs: %v", err)
	}
	if _, err := os.Stat(draftAttPath); err != nil {
		t.Fatalf("expected draft attachment CAS blob preserved, stat err: %v", err)
	}
	if _, err := os.Stat(orphanAttPath); !os.IsNotExist(err) {
		t.Fatalf("expected unreferenced orphan CAS blob removed, stat err: %v", err)
	}
}
