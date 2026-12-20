//go:build !windows

package main

func hasWindowsTouchscreen() bool { return false }
