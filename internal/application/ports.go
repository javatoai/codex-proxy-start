package application

import (
	"context"

	"codex-proxy-start/internal/domain"
)

type SettingsStore interface {
	Load(context.Context) (domain.Settings, error)
	Save(context.Context, domain.Settings) error
}
type CodexResolver interface {
	Discover(context.Context) (domain.AppIdentity, error)
}
type ProcessController interface {
	Find(context.Context, domain.AppIdentity) ([]domain.ProcessHandle, error)
	Start(context.Context, domain.LaunchSpec) (domain.ProcessHandle, error)
	Inspect(context.Context, domain.ProcessHandle) (domain.ProcessInfo, error)
	Stop(context.Context, domain.AppIdentity, []domain.ProcessHandle) error
}
type PlatformCapabilities struct{ Name, UIFontFamily string }

func WindowsCapabilities() PlatformCapabilities {
	return PlatformCapabilities{Name: "Windows", UIFontFamily: "Microsoft YaHei UI, Segoe UI"}
}
func MacOSCapabilities() PlatformCapabilities {
	return PlatformCapabilities{Name: "macOS", UIFontFamily: "system-ui"}
}
