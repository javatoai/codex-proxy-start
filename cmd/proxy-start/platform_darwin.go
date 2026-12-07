//go:build darwin

package main

import (
	"codex-proxy-start/internal/application"
	"codex-proxy-start/internal/platform/console"
	platform "codex-proxy-start/internal/platform/darwin"
	"runtime"
)

func newPlatformServices(string) (platformServices, error) {
	return platformServices{resolver: platform.NewResolver(), processes: platform.NewProcessController(), console: console.NewLauncher(),
		capabilities: application.MacOSCapabilities(), target: "darwin-" + runtime.GOARCH}, nil
}
