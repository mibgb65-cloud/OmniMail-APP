package main

import (
	"os"
	"strconv"
	"testing"
)

func TestTakeRestartWait(t *testing.T) {
	pid, args := takeRestartWait([]string{"--autostart", "--restart-wait=4321", "--silent-tray"})
	if pid != 4321 || len(args) != 2 || args[0] != "--autostart" || args[1] != "--silent-tray" {
		t.Fatal("重启等待参数解析错误", pid, args)
	}
	self := "--restart-wait=" + strconv.Itoa(os.Getpid())
	if pid, args = takeRestartWait([]string{self, "--normal"}); pid != 0 || len(args) != 1 || args[0] != "--normal" {
		t.Fatal("自身进程或普通参数不应触发等待", pid, args)
	}
	if pid, _ = takeRestartWait([]string{"--restart-wait=bad", "--restart-wait=0"}); pid != 0 {
		t.Fatal("无效进程号不应触发等待")
	}
}
