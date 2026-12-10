//go:build !windows

package winfx

// ClearChrome is a no-op outside Windows (macOS transparency comes from the window options).
func ClearChrome() {}
