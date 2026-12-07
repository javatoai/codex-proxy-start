package main

import "codex-proxy-start/internal/application"

type platformServices struct {
	resolver     application.CodexResolver
	processes    application.ProcessController
	capabilities application.PlatformCapabilities
	target       string
}
