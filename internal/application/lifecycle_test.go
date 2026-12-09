package application

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"codex-proxy-start/internal/domain"
)

func runningFixture(t *testing.T) (*Desktop, *fakeProcesses, *fakeResolver) {
	p := &fakeProcesses{handles: []domain.ProcessHandle{{PID: 1, StartedAt: time.Unix(1, 0), Executable: "C:/Apps/old/Codex.exe"}, {PID: 2, ParentPID: 1}}, infos: map[int]domain.ProcessInfo{1: {Readable: true}}}
	r := &fakeResolver{identity: codexFixture()}
	d := desktopFixture(t, p, r, &memoryStore{settings: domain.DefaultSettings()})
	return d, p, r
}

func TestLaunchRequiresFreshProxyCheck(t *testing.T) {
	for _, tt := range []struct {
		name   string
		state  string
		launch func(*Desktop, context.Context) error
	}{
		{"start", "stopped", (*Desktop).StartCodex},
		{"restart", "running", (*Desktop).RestartCodex},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p := &fakeProcesses{}
			if tt.state == "running" {
				p.handles = []domain.ProcessHandle{{PID: 1}}
			}
			d := desktopFixture(t, p, &fakeResolver{identity: codexFixture()}, &memoryStore{settings: domain.DefaultSettings()})
			ctx := context.Background()
			const firstPort, secondPort = 8800, 8801
			if err := d.SaveProxyPort(ctx, firstPort); err != nil {
				t.Fatal(err)
			}
			probeError := errors.New("proxy unavailable")
			var checkedPorts []int
			d.deps.CheckConnectivity = func(_ context.Context, port int) error {
				checkedPorts = append(checkedPorts, port)
				if len(checkedPorts) == 1 {
					return probeError
				}
				return nil
			}
			err := tt.launch(d, ctx)
			if !errors.Is(err, probeError) || !strings.HasPrefix(err.Error(), "无法连通，请查看端口号是否正确") {
				t.Fatalf("unexpected proxy failure: %v", err)
			}
			if p.stops != 0 || p.starts != 0 || d.Snapshot().State != tt.state {
				t.Fatal("proxy failure changed the Codex process")
			}
			if err := d.SaveProxyPort(ctx, secondPort); err != nil {
				t.Fatal(err)
			}
			if err := tt.launch(d, ctx); err != nil {
				t.Fatal(err)
			}
			if len(checkedPorts) != 2 || checkedPorts[0] != firstPort || checkedPorts[1] != secondPort {
				t.Fatalf("proxy checks = %v, want [%d %d]", checkedPorts, firstPort, secondPort)
			}
			if p.starts != 1 || p.spec.Environment["HTTPS_PROXY"] != domain.ProxyURL(secondPort) {
				t.Fatal("launch did not use the tested proxy")
			}
		})
	}
}

func TestRestartUsesObservedPathAndFreshProxyPlan(t *testing.T) {
	d, p, r := runningFixture(t)
	r.identity.Executable = "C:/Apps/new/Codex.exe"
	if err := d.SaveProxyPort(context.Background(), 8800); err != nil {
		t.Fatal(err)
	}
	if err := d.RestartCodex(context.Background()); err != nil {
		t.Fatal(err)
	}
	if p.stops != 1 || p.starts != 1 || p.stopIdentity.Executable != "C:/Apps/old/Codex.exe" {
		t.Fatalf("stop identity: %+v, stops %d", p.stopIdentity, p.stops)
	}
	if p.spec.Identity.Executable != r.identity.Executable || p.spec.Environment["HTTP_PROXY"] != "http://127.0.0.1:8800" {
		t.Fatal("restart used old configuration")
	}
	if d.Snapshot().State != "running" {
		t.Fatal("restart state not updated")
	}
}

func TestStopWorksWithoutProxyOrInstalledPackageAndIsIdempotent(t *testing.T) {
	d, p, r := runningFixture(t)
	r.err = ErrNotFound
	d.deps.CheckConnectivity = func(context.Context, int) error { t.Fatal("stop checked proxy"); return nil }
	if err := d.StopCodex(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := d.StopCodex(context.Background()); err != nil {
		t.Fatal(err)
	}
	if p.stops != 1 || p.starts != 0 || d.Snapshot().State != "stopped" {
		t.Fatal("stop was not idempotent")
	}
}

func TestFailedStopPreventsRestart(t *testing.T) {
	d, p, _ := runningFixture(t)
	p.stopError = errors.New("access denied")
	if err := d.RestartCodex(context.Background()); err == nil {
		t.Fatal("stop failure hidden")
	}
	if p.starts != 0 || d.Snapshot().State != "running" {
		t.Fatal("started a new process after failed stop")
	}
}

func TestFailedLaunchAfterStopDoesNotClaimRunning(t *testing.T) {
	d, p, _ := runningFixture(t)
	p.startError = errors.New("launch failed")
	if err := d.RestartCodex(context.Background()); err == nil {
		t.Fatal("launch failure hidden")
	}
	if d.Snapshot().State != "stopped" {
		t.Fatalf("state = %s", d.Snapshot().State)
	}
}

func TestCancelledLifecycleDoesNotStop(t *testing.T) {
	d, p, _ := runningFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := d.StopCodex(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := d.RestartCodex(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	probeCtx, cancelProbe := context.WithCancel(context.Background())
	defer cancelProbe()
	d.deps.CheckConnectivity = func(context.Context, int) error {
		cancelProbe()
		return nil
	}
	if err := d.RestartCodex(probeCtx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if p.stops != 0 || p.starts != 0 {
		t.Fatal("cancelled operation changed processes")
	}
}

func TestLifecycleAcceptsExitedTargetDespiteCleanupRace(t *testing.T) {
	for _, restart := range []bool{false, true} {
		t.Run(map[bool]string{false: "stop", true: "restart"}[restart], func(t *testing.T) {
			d, p, _ := runningFixture(t)
			p.stopError, p.exitOnStopError = errors.New("child already exited"), true
			var err error
			if restart {
				err = d.RestartCodex(context.Background())
			} else {
				err = d.StopCodex(context.Background())
			}
			if err != nil {
				t.Fatalf("exited target reported as failure: %v", err)
			}
			if restart {
				if p.starts != 1 || d.Snapshot().State != "running" {
					t.Fatal("restart did not continue after confirmed stop")
				}
			} else if d.Snapshot().State != "stopped" {
				t.Fatal("stop state incorrect")
			}
		})
	}
}
