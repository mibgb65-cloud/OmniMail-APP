package services

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestOmniStreamFallbackRetainsTools(t *testing.T) {
	for _, message := range []string{
		`{"error":{"code":"unknown_parameter","param":"stream"}}`,
		`{"error":{"message":"Tools are not supported in streaming mode"}}`,
	} {
		t.Run(message, func(t *testing.T) {
			f := newOmniHTTPFixture(t, false, func(w http.ResponseWriter, n int, in string) {
				if n == 1 {
					http.Error(w, message, http.StatusUnprocessableEntity)
					return
				}
				if strings.Contains(in, `"stream":`) || !strings.Contains(in, `"tools":`) {
					t.Error("服务拒绝流式参数后应省略该字段并保留工具")
					http.Error(w, message, http.StatusUnprocessableEntity)
					return
				}
				if n == 2 {
					fmt.Fprint(w, toolReply(readFirst))
					return
				}
				if n != 3 || !strings.Contains(in, "北京时间") {
					t.Error("回退后未正确回填工具")
				}
				fmt.Fprint(w, textReply("已核对 [M1]"))
			})
			turn := f.wait(f.send(f.request("one")), "completed")
			if turn.Progress.Omni.Mode != "tools" || turn.Progress.Omni.Tools != 1 || f.calls.Load() != 3 {
				t.Fatal("误判工具能力", turn.Progress.Omni)
			}
		})
	}
}
