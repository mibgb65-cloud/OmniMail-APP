//go:build !darwin

package main

import "github.com/wailsapp/wails/v3/pkg/application"

func setupPlatformRuntime(_ *application.App, _ *DesktopService) {}
