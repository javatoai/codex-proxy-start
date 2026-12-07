package application

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"codex-proxy-start/internal/domain"
)

func TestProxyConnectivityUsesOnlyTheSelectedProxy(t *testing.T) {
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:1")
	t.Setenv("NO_PROXY", "*")
	var requests atomic.Int32
	target := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Method != http.MethodGet {
			t.Error("expected a GET request")
		}
		switch r.URL.Path {
		case "/redirect":
			http.Redirect(w, r, "/success", http.StatusFound)
		case "/unavailable":
			w.WriteHeader(http.StatusServiceUnavailable)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer target.Close()
	tlsConfig := target.Client().Transport.(*http.Transport).TLSClientConfig
	var tunnels atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tunnels.Add(1)
		if r.Method != http.MethodConnect || r.Host != target.Listener.Addr().String() ||
			r.Header.Get("Proxy-Authorization") != "" {
			t.Error("unexpected tunnel request")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		forwardProxyTunnel(w, r, target.Listener.Addr().String())
	}))
	defer proxy.Close()
	port := localTestPort(t, proxy.URL)

	for _, test := range []struct {
		path string
		want string
	}{
		{path: "/success"},
		{path: "/redirect", want: "HTTP 302"},
		{path: "/unavailable", want: "HTTP 503"},
	} {
		t.Run(test.path, func(t *testing.T) {
			err := checkProxyHTTPS(context.Background(), port, target.URL+test.path, tlsConfig)
			if test.want == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("probe error = %v, want %s", err, test.want)
			}
		})
	}
	if tunnels.Load() != 3 || requests.Load() != 3 {
		t.Fatalf("expected exactly 3 tunnels and 3 requests, got %d and %d", tunnels.Load(), requests.Load())
	}

	proxy.Close()
	err := checkProxyHTTPS(context.Background(), port, target.URL+"/success", tlsConfig)
	if err == nil || !strings.Contains(err.Error(), "无法连接") || requests.Load() != 3 {
		t.Fatalf("unreachable proxy was not reported without fallback: %v", err)
	}
}

func TestProxyConnectivityReportsTunnelRejectionAndTimeout(t *testing.T) {
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusProxyAuthRequired)
	}))
	defer proxy.Close()
	err := checkProxyConnectivity(context.Background(), localTestPort(t, proxy.URL))
	if err == nil || !strings.Contains(err.Error(), "HTTP 407") {
		t.Fatalf("CONNECT rejection = %v, want HTTP 407", err)
	}

	release := make(chan struct{})
	unresponsive := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		<-release
	}))
	defer unresponsive.Close()
	defer close(release)
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	err = checkProxyConnectivity(ctx, localTestPort(t, unresponsive.URL))
	if err == nil || !strings.Contains(err.Error(), "测试超时") {
		t.Fatalf("timeout = %v", err)
	}
}

func TestDesktopProxyConnectivityUsesDraftWithoutChangingSettingsOrCodex(t *testing.T) {
	store := &memoryStore{settings: domain.DefaultSettings()}
	processes := &fakeProcesses{handles: []domain.ProcessHandle{{PID: 1}}}
	d := desktopFixture(t, processes, &fakeResolver{identity: codexFixture()}, store)
	var ports []int
	d.deps.CheckConnectivity = func(_ context.Context, port int) error {
		ports = append(ports, port)
		return nil
	}
	if err := d.TestProxyConnectivity(context.Background(), 9000); err != nil {
		t.Fatal(err)
	}
	if err := d.TestProxyConnectivity(context.Background(), 0); err == nil {
		t.Fatal("invalid port was accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := d.TestProxyConnectivity(ctx, 9001); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled check = %v", err)
	}
	if len(ports) != 1 || ports[0] != 9000 {
		t.Fatalf("probe used unexpected ports: %v", ports)
	}
	if d.Snapshot().Settings != domain.DefaultSettings() || store.settings != domain.DefaultSettings() {
		t.Fatal("probe changed saved settings")
	}
	processes.mu.Lock()
	defer processes.mu.Unlock()
	if processes.starts != 0 || processes.stops != 0 {
		t.Fatal("probe changed running Codex")
	}
}

func localTestPort(t *testing.T, address string) int {
	t.Helper()
	parsed, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(parsed.Port())
	if err != nil {
		t.Fatal(err)
	}
	return port
}

func forwardProxyTunnel(w http.ResponseWriter, r *http.Request, address string) {
	upstream, err := (&net.Dialer{Timeout: time.Second}).DialContext(r.Context(), "tcp", address)
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	defer upstream.Close()
	client, buffer, err := w.(http.Hijacker).Hijack()
	if err != nil {
		return
	}
	defer client.Close()
	if _, err := buffer.WriteString("HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
		return
	}
	if err := buffer.Flush(); err != nil {
		return
	}
	closed := make(chan struct{})
	go func() {
		_, _ = io.Copy(upstream, buffer)
		_ = upstream.Close()
		close(closed)
	}()
	_, _ = io.Copy(client, upstream)
	_ = client.Close()
	<-closed
}
