//go:build windows

package main

import (
	"runtime"

	"codex-proxy-start/internal/application"
	platform "codex-proxy-start/internal/platform/windows"
)

func newPlatformServices(string) (platformServices, error) {
	return platformServices{resolver: platform.NewResolver(), processes: platform.NewProcessController(),
		capabilities: application.WindowsCapabilities(), target: "windows-" + runtime.GOARCH}, nil
}
