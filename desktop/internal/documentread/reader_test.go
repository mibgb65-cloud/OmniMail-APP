package documentread

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestPDFAndUnicodeContinuation(t *testing.T) {
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")
	stream := "BT /F1 12 Tf 24 96 Td (Report verified) Tj ET"
	objects := []string{"<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Count 1 /Kids [3 0 R] >>", "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>", fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream), "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>"}
	var offsets []int
	for i, obj := range objects {
		offsets = append(offsets, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", i+1, obj)
	}
	xref := buf.Len()
	buf.WriteString("xref\n0 6\n0000000000 65535 f \n")
	for _, offset := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size 6 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", xref)
	page, err := Read(t.Context(), "report.pdf", bytes.NewReader(buf.Bytes()), int64(buf.Len()), PageRequest{})
	if err != nil || !strings.Contains(page.Text, "Report verified") {
		t.Fatalf("PDF 正文解析失败 %v %q", err, page.Text)
	}
	original := strings.Repeat("中🙂", 1600) + "末尾"
	var joined strings.Builder
	for offset := 0; ; {
		got, err := Read(t.Context(), "body.txt", strings.NewReader(original), int64(len(original)), PageRequest{Offset: offset, Limit: 511})
		if err != nil {
			t.Fatal(err)
		}
		joined.WriteString(got.Text)
		if !got.HasMore {
			break
		}
		if got.NextOffset <= offset {
			t.Fatal("游标未推进")
		}
		offset = got.NextOffset
	}
	if joined.String() != original {
		t.Fatal("跨页中文或表情出现截断")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Read(ctx, "cancel.txt", strings.NewReader(original), int64(len(original)), PageRequest{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("取消原因丢失 %v", err)
	}
}
