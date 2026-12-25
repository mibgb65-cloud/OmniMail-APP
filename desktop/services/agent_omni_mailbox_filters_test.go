package services

import (
	"encoding/json"
	"testing"
)

func TestOmniWorkspaceMailboxFilters(t *testing.T) {
	for _, tc := range []struct{ name, query, folder string }{
		{"mixed", "exampleuser食堂 就餐", ""},
		{"fallback", "就餐", "inbox"},
		{"folder", "食堂", "inbox"},
		{"starred", "is:starred 食堂", "inbox"},
		{"label", "label:排班", ""},
		{"labels", "label:排班 label:通知", ""},
		{"senders", "from:example_user from:example", ""},
		{"literal", "_%", ""},
		{"sender", "from:example_user", ""},
		{"recipient", "to:team_user", ""},
		{"intersection", "in:inbox label:排班 is:starred from:example_user 就餐", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			params := map[string]string{"query": tc.query}
			if tc.folder != "" {
				params["folder"] = tc.folder
			}
			args, _ := json.Marshal(params)
			f := newOmniFixture(t, true, func(n int, input string) string {
				if n == 1 {
					return toolReply(toolRequest{"search_mailbox", string(args)})
				}
				return textReply("已核对。")
			})
			_, err := f.sess.DB.Exec(`UPDATE messages SET subject='食堂通知',is_starred=1;
    UPDATE messages SET sender_name='ExampleUser',sender_email='example_user@example.test',to_json='["team_user@example.test"]',body_text='',snippet='就餐安排_%' WHERE id='one';
    UPDATE messages SET folder='archive',sender_email='exampleXuser@example.test',to_json='["teamXuser@example.test"]',body_text='就餐安排' WHERE id='two';
    INSERT INTO labels(id,name,color) VALUES('l','排班','#2563eb'),('n','通知','#334155');
    INSERT INTO message_labels(message_id,label_id) VALUES('one','l'),('one','n'),('two','n')`)
			if err != nil {
				t.Fatal(err)
			}
			req := f.request()
			req.ApprovalMode = "auto"
			p := f.wait(f.send(req), "completed").Progress.Omni
			if p.Partial || len(p.Sources) != 1 || p.Sources[0].ID != "one" {
				t.Errorf("未按确定的邮箱筛选条件返回唯一原信: %+v", p.Sources)
			}
		})
	}
}
