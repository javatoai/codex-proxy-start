//go:build darwin

package main

import (
	"runtime"

	"codex-proxy-start/internal/application"
	platform "codex-proxy-start/internal/platform/darwin"
)

func newPlatformServices(string) (platformServices, error) {
	return platformServices{resolver: platform.NewResolver(), processes: platform.NewProcessController(),
		capabilities: application.MacOSCapabilities(), target: "darwin-" + runtime.GOARCH}, nil
}
