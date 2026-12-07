//go:build !windows && !darwin

package main

import (
	"errors"

	buildinfo "codex-proxy-start"
)

func newPlatformServices(string) (platformServices, error) {
	return platformServices{}, errors.New(buildinfo.ProductName + " 当前仅提供 Windows 与 macOS 客户端")
}
