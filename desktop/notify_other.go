//go:build !windows && !darwin && !linux

package main

import (
	"context"
	"errors"
)

func showSystemToast(_ context.Context, _ toastMessage) error {
	return errors.New("当前系统不支持 OmniMail 原生桌面通知")
}
