package mailproto

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func BenchmarkBuildFileAttachment(b *testing.B) {
	const size = 10 << 20
	path := filepath.Join(b.TempDir(), "upload.bin")
	if err := os.WriteFile(path, make([]byte, size), 0600); err != nil {
		b.Fatal(err)
	}
	input := BuildMessageInput{FromEmail: "from@example.test", To: []string{"to@example.test"},
		BodyText: "Test", Attachments: []OutgoingAttachment{{Filename: "upload.bin", FilePath: path}}}
	b.SetBytes(size)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		msg, err := BuildRFC5322(input)
		if err != nil || len(msg.RawBytes) < size || msg.Files[0].RemoteSize != size {
			b.Fatalf("附件组装失败 %v", err)
		}
	}
}

func TestBuildFileAttachmentRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sample.bin")
	data := bytes.Repeat([]byte{0, 1, 2, 3, 255}, 21001)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	input := BuildMessageInput{FromEmail: "from@example.test", To: []string{"to@example.test"},
		Attachments: []OutgoingAttachment{
			{FilePath: path}, {Filename: "memory.bin", Data: data[:7], FilePath: path}, {Filename: "empty.bin"},
		}}
	msg, err := BuildRFC5322(input)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseRawMessage(msg.RawBytes)
	if err != nil || len(parsed.Attachments) != 3 || len(msg.Files) != 3 {
		t.Fatalf("附件解析失败 %v", err)
	}
	for i, want := range [][]byte{data, data[:7], nil} {
		file := msg.Files[i]
		if file.RemoteSize != int64(len(want)) || file.Filename != parsed.Attachments[i].Filename || !bytes.Equal(parsed.Attachments[i].Data, want) {
			t.Fatalf("附件 %d 的内容、名称或长度不一致", i)
		}
	}
}

func TestBuildFileAttachmentEnforcesAggregateSize(t *testing.T) {
	path := filepath.Join(t.TempDir(), "oversized.bin")
	if err := os.WriteFile(path, []byte{0}, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(path, 50*1024*1024+1); err != nil {
		t.Fatal(err)
	}
	_, err := BuildRFC5322(BuildMessageInput{
		FromEmail: "from@example.test", To: []string{"to@example.test"},
		Attachments: []OutgoingAttachment{{Filename: "oversized.bin", FilePath: path}},
	})
	if err == nil {
		t.Fatal("超过 50 MiB 的附件应拒绝发送")
	}
}
