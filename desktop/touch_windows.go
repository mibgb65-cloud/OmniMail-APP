package main

import "github.com/wailsapp/wails/v3/pkg/w32"

func hasWindowsTouchscreen() bool {
	const (
		smDigitizer        = 94
		nidIntegratedTouch = 0x01
		nidExternalTouch   = 0x02
	)
	return w32.GetSystemMetrics(smDigitizer)&(nidIntegratedTouch|nidExternalTouch) != 0
}
