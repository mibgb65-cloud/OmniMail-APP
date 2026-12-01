package storage

import (
	"bytes"
	"fmt"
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
