//go:build windows

package mcpbridge

import (
	"bytes"
	"golang.org/x/sys/windows"
	"os/exec"
	"time"
	"unsafe"
)

// 只回收隔离测试进程及它启动的辅助进程。
func fixtureCommand(cmd *exec.Cmd) ([]byte, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(job)
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err = windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		return nil, err
	}
	var logBuffer bytes.Buffer
	cmd.Stdout, cmd.Stderr = &logBuffer, &logBuffer
	cmd.WaitDelay = 2 * time.Second
	if err = cmd.Start(); err != nil {
		return nil, err
	}
	proc, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(cmd.Process.Pid))
	if err == nil {
		err = windows.AssignProcessToJobObject(job, proc)
		windows.CloseHandle(proc)
	}
	if err != nil {
		cmd.Process.Kill()
		cmd.Wait()
		return nil, err
	}
	err = cmd.Wait()
	if stopErr := windows.TerminateJobObject(job, 0); stopErr != nil && err == nil {
		err = stopErr
	}
	return logBuffer.Bytes(), err
}
