package application

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"time"

	"codex-proxy-start/internal/domain"
)

const proxyConnectivityURL = "https://chatgpt.com/robots.txt"
const proxyConnectivityTimeout = 8 * time.Second

type proxyTunnelError int

func (e proxyTunnelError) Error() string {
	return fmt.Sprintf("代理未建立 HTTPS 隧道（HTTP %d）", e)
}

// TestProxyConnectivity checks the supplied port independently of the saved settings.
func (d *Desktop) TestProxyConnectivity(ctx context.Context, port int) error {
	if err := domain.ValidatePort(port); err != nil {
		return err
	}
	ctx, cancel := d.operationContext(ctx)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return err
	}
	return d.deps.CheckConnectivity(ctx, port)
}

func checkProxyConnectivity(ctx context.Context, port int) error {
	return checkProxyHTTPS(ctx, port, proxyConnectivityURL, nil)
}

func checkProxyHTTPS(ctx context.Context, port int, endpoint string, tlsConfig *tls.Config) error {
	ctx, cancel := context.WithTimeout(ctx, proxyConnectivityTimeout)
	defer cancel()

	proxy, err := url.Parse(domain.ProxyURL(port))
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	transport := &http.Transport{
		Proxy:             http.ProxyURL(proxy),
		TLSClientConfig:   tlsConfig,
		DisableKeepAlives: true,
		OnProxyConnectResponse: func(_ context.Context, _ *url.URL, _ *http.Request, response *http.Response) error {
			if response.StatusCode != http.StatusOK {
				return proxyTunnelError(response.StatusCode)
			}
			return nil
		},
	}
	defer transport.CloseIdleConnections()
	client := &http.Client{
		Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	response, err := client.Do(req)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return context.Canceled
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return errors.New("连通性测试超时，请检查代理线路")
		}
		var networkErr *net.OpError
		if errors.As(err, &networkErr) && networkErr.Op == "proxyconnect" {
			return fmt.Errorf("无法连接端口 %d，请检查代理设置", port)
		}
		var tunnelErr proxyTunnelError
		if errors.As(err, &tunnelErr) {
			return tunnelErr
		}
		return errors.New("经代理访问 ChatGPT 失败，请检查端口和线路")
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("ChatGPT 返回 HTTP %d", response.StatusCode)
	}
	return nil
}
