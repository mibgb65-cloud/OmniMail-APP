package syncer

import (
	"bufio"
	"fmt"
	"github.com/emersion/go-imap/v2/imapclient"
	"net"
	"omnimail/internal/search"
	"strconv"
	"strings"
	"testing"
	"time"
)

// 只实现本测试使用的 IMAP 对话，直接验证线上发出的 UID 区间与命令次数。
func TestCompactFlushAndFullUnreadReconciliation(t *testing.T) {
	db := unreadFixture(t, 161)
	local, peer := net.Pipe()
	defer peer.Close()
	local.SetDeadline(time.Now().Add(6 * time.Second))
	client := imapclient.New(local, nil)
	defer client.Close()
	counts := make(chan [2]int, 1)
	go func() {
		fmt.Fprint(peer, "* OK [CAPABILITY IMAP4rev1] test\r\n")
		scan := bufio.NewScanner(peer)
		var selects, stores int
		for scan.Scan() {
			cmd := strings.Fields(scan.Text())
			if len(cmd) < 2 {
				return
			}
			switch {
			case cmd[1] == "SELECT":
				selects++
				fmt.Fprint(peer, "* 161 EXISTS\r\n* FLAGS (\\Seen)\r\n")
			case len(cmd) > 3 && cmd[2] == "STORE":
				stores++
				if cmd[3] != "1:161" {
					t.Errorf("STORE 没有合并连续 UID：%s", cmd[3])
				}
				counts <- [2]int{selects, stores}
			case len(cmd) > 3 && cmd[2] == "FETCH":
				parts := strings.Split(cmd[3], ":")
				lo, _ := strconv.Atoi(parts[0])
				hi, _ := strconv.Atoi(parts[len(parts)-1])
				for i := lo; i <= hi; i++ {
					fmt.Fprintf(peer, "* %d FETCH (UID %d FLAGS (\\Seen \\Flagged))\r\n", i, i)
				}
			default:
				t.Errorf("未预期的测试命令 %v", cmd)
				return
			}
			fmt.Fprintf(peer, "%s OK done\r\n", cmd[0])
		}
	}()
	r, _, err := MarkAllReadLocalAndQueue(db, search.MarkAllReadScope{Folder: "inbox"})
	if err != nil || r.UpdatedCount != 161 {
		t.Fatal(err)
	}
	FlushOpQueue(db, client, "a")
	select {
	case n := <-counts:
		if n != [2]int{1, 1} {
			t.Fatal(n)
		}
	default:
		t.Fatal("未执行合并写回")
	}
	checkCount(t, db, "SELECT count(*) FROM imap_op_queue", 0)
	if _, err := db.Exec(`UPDATE messages SET is_unread=1;UPDATE threads SET unread_count=161`); err != nil {
		t.Fatal(err)
	}
	if err := syncExistingFlags(client, db, "a", "a:INBOX", 161); err != nil {
		t.Fatal(err)
	}
	checkCount(t, db, "SELECT sum(is_unread) FROM messages", 0)
	checkCount(t, db, "SELECT unread_count FROM threads", 0)
	checkCount(t, db, "SELECT has_star FROM threads", 1)
}
