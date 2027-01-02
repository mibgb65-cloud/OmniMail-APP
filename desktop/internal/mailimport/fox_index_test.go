package mailimport

import (
	"encoding/binary"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"
)

// 仅使用合成数据构造 7.2 的大端键值、小端记录和系统文件夹编号。
func kvFile(words int, rows ...[]uint32) string {
	header := []uint32{0x4b564c53, 0x10002, 4, uint32(words * 4), 0, 0, 0, 0}
	// 最后一项是追加记录。已删除的槽位不能覆盖任何当前记录。
	if len(rows) > 0 {
		header[6] = uint32(len(rows) - 1)
	}
	for _, row := range rows {
		header = append(header, 0xa1c23fae)
		header = append(header, row...)
	}
	header = append(header, 0xffffffff, 32)
	header = append(header, make([]uint32, words)...)
	buf, _ := binary.Append(nil, binary.BigEndian, header)
	return string(buf)
}

func boxFile(ids ...uint32) string {
	data := make([]byte, 64)
	copy(data, "LSTG\x01\x00\x01\x00")
	data, _ = binary.Append(data, binary.LittleEndian, ids)
	return string(data)
}

func foxTexts(t *testing.T, base, name string, wide bool, values map[uint32]string) {
	t.Helper()
	data := make([]byte, 128)
	copy(data, "RECF")
	var rows [][]uint32
	for id, text := range values {
		if text == "" {
			rows = append(rows, []uint32{id, 0, 0})
			continue
		}
		block := make([]byte, 256)
		block[0], block[1], block[2] = 0xf4, 0xea, 8
		content := []byte(text)
		if wide {
			content, _ = binary.Append(nil, binary.LittleEndian, utf16.Encode([]rune(text)))
		}
		binary.LittleEndian.PutUint32(block[3:], uint32(len(content)))
		copy(block[12:], content)
		rows = append(rows, []uint32{id, uint32(len(data)), uint32(len(content))})
		data = append(data, block...)
	}
	putClientFile(t, base, "Indexes/"+name+".map", kvFile(2, rows...))
	putClientFile(t, base, "Indexes/"+name+".rec0", string(data))
}

func foxFixture(t *testing.T, root, account string) string {
	t.Helper()
	base := filepath.Join(root, "Foxmail 7.2", "Storage", account+"@example.test")
	put := func(path, content string) { putClientFile(t, base, "Indexes/"+path, content) }
	foxTexts(t, base, "msgBody/bodytxt_txt", true, map[uint32]string{32: account + "正文", 33: "", 34: "副本", 35: "无效", 36: "未引用"})
	foxTexts(t, base, "subject/subject_txt", true, map[uint32]string{32: "主题", 33: "图片", 34: "标题", 35: "无效"})
	foxTexts(t, base, "msgid/msgid_id_org", false, map[uint32]string{1: "shared@example.test", 2: "missing@example.test", 3: "other@example.test", 4: "deleted@example.test"})
	foxTexts(t, base, "email/emailid_org", false, map[uint32]string{12: "sender@example.test", 13: account + "@example.test"})
	put("msgid/id_msgid.map", kvFile(1, []uint32{32, 1}, []uint32{33, 2}, []uint32{34, 3}, []uint32{35, 4}))
	put("msgid/inReply.map", kvFile(1, []uint32{1, 3}))
	var from, tos, dates [][]uint32
	for n := uint32(32); n <= 35; n++ {
		from = append(from, []uint32{n, 12})
		tos = append(tos, []uint32{n, 13, 0})
		dates = append(dates, []uint32{n, 739000, 3600000})
		putClientFile(t, base, fmt.Sprintf("Mails/%d/1/%d", n%32, n), string(make([]byte, 1024)))
	}
	put("recipients/from.ind", kvFile(1, from...))
	put("recipients/tos.ind", kvFile(2, tos...))
	put("senddate.ind", kvFile(2, dates...))
	put("recvdate.ind", kvFile(2, dates...))
	putClientFile(t, base, "Boxes/all.box", boxFile(32, 33, 34))
	putClientFile(t, base, "Boxes/unread.box", boxFile(32))
	putClientFile(t, base, "Boxes/sent.box", boxFile(34))
	putClientFile(t, base, "Mime/34.eml", string(makeTestEML("<other@example.test>", "from@example.test", account+"@example.test", "Original", "", "Full")))
	return base
}

func TestFoxIndexAccountsAndOriginal(t *testing.T) {
	root := t.TempDir()
	sess, ids := clientSession(t)
	mgr := NewManager(nil)
	for _, name := range []string{"one", "two"} {
		foxFixture(t, root, name)
	}
	for i := range 2 {
		j := runAutomatic(t, sess, mgr, root)
		if j.ImportedCount != 4-4*i || j.TextOnlyCount != 2-2*i || j.MissingBodyCount != 2 || j.UnavailableCount != 2 || j.FailedCount != 0 || j.SkippedDuplicate != 2+4*i {
			t.Fatal(j)
		}
	}
	for n, account := range ids {
		var body, to string
		if err := sess.DB.QueryRow(`SELECT body_text,to_json FROM messages WHERE account_id=? AND folder='inbox' AND is_unread=1 AND in_reply_to='other@example.test' AND subject='主题'`, account).Scan(&body, &to); err != nil {
			t.Fatal(err)
		}
		name := []string{"one", "two"}[n]
		if !strings.Contains(body, name+"正文") || !strings.Contains(to, name+"@example.test") {
			t.Fatal(body, to)
		}
		if err := sess.DB.QueryRow(`SELECT body_text FROM messages WHERE account_id=? AND folder='sent' AND subject='Original'`, account).Scan(&body); err != nil || !strings.Contains(body, "Full") {
			t.Fatal(err, body)
		}
	}
}

func TestFoxInvalidRecordBounds(t *testing.T) {
	root := t.TempDir()
	sess, _ := clientSession(t)
	base := foxFixture(t, root, "one")
	putClientFile(t, base, "Indexes/msgBody/bodytxt_txt.map", kvFile(2, []uint32{32, 0xffffffc0, 8}, []uint32{33, 127, 50}))
	j := runAutomatic(t, sess, NewManager(nil), root)
	if j.ImportedCount != 1 || j.TextOnlyCount != 0 || j.UnavailableCount != 4 {
		t.Fatal(j)
	}
}
