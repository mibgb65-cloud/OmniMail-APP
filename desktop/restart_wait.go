package main

import (
	"os"
	"strconv"
	"strings"
	"time"
)

const restartWaitFlag = "--restart-wait="
const restartWaitTimeout = 15 * time.Second

// 重启时新进程先等待旧进程退出，避免单实例锁尚未释放而转发参数后自行退出。
func waitForRestartParent(args []string) []string {
	pid, rest := takeRestartWait(args)
	if pid > 0 {
		waitProcessExit(pid, restartWaitTimeout)
	}
	return rest
}

func takeRestartWait(args []string) (int, []string) {
	rest := make([]string, 0, len(args))
	pid := 0
	for _, arg := range args {
		value, ok := strings.CutPrefix(arg, restartWaitFlag)
		if !ok {
			rest = append(rest, arg)
			continue
		}
		if n, err := strconv.Atoi(value); err == nil && n > 0 && n != os.Getpid() {
			pid = n
		}
	}
	return pid, rest
}
