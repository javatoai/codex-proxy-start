//go:build windows

package main

import (
	"codex-proxy-start/internal/application"
	"codex-proxy-start/internal/platform/console"
	platform "codex-proxy-start/internal/platform/windows"
	"runtime"
)

func newPlatformServices(string) (platformServices, error) {
	return platformServices{resolver: platform.NewResolver(), processes: platform.NewProcessController(), console: console.NewLauncher(),
		capabilities: application.WindowsCapabilities(), target: "windows-" + runtime.GOARCH}, nil
}
