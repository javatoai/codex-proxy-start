package singleinstance

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	lockName       = "desktop-instance.lock"
	activationName = "desktop-activation.json"
	activationWait = 5 * time.Second
	requestTimeout = 400 * time.Millisecond
	retryDelay     = 50 * time.Millisecond
	serverReady    = "ready\n"
	focusRequest   = "focus\n"
	focusAccepted  = "accepted\n"
)

type endpoint struct {
	Address netip.AddrPort `json:"address"`
	PID     int            `json:"pid"`
	Token   string         `json:"token"`
}

// Instance holds the operating-system lock until Close or process exit.
type Instance struct {
	file       *os.File
	path       string
	listener   net.Listener
	done       chan struct{}
	closeOnce  sync.Once
	closeError error
}

// Acquire elects the primary process for a stable, private state directory.
// A nil instance and nil error mean the running primary accepted the activation.
// The primary's activate callback runs in the background and should return promptly.
func Acquire(ctx context.Context, stateDir string, activate func()) (*Instance, error) {
	ctx, cancel := context.WithTimeout(ctx, activationWait)
	defer cancel()
	if err := os.MkdirAll(stateDir, 0700); err != nil {
		return nil, fmt.Errorf("创建单实例状态目录: %w", err)
	}
	// Retain the lock file across exits. Removing it could split the lock
	// between an opener using the old file and a process creating a new file.
	file, err := os.OpenFile(filepath.Join(stateDir, lockName), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, fmt.Errorf("打开单实例锁: %w", err)
	}
	path := filepath.Join(stateDir, activationName)
	for ctx.Err() == nil {
		locked, err := tryLock(file)
		if err != nil {
			_ = file.Close()
			return nil, fmt.Errorf("获取单实例锁: %w", err)
		}
		if locked {
			instance, err := start(file, path, activate)
			if err != nil {
				_ = file.Close()
			}
			return instance, err
		}
		if notify(ctx, path) {
			_ = file.Close()
			return nil, nil
		}
		select {
		case <-ctx.Done():
		case <-time.After(retryDelay):
		}
	}
	_ = file.Close()
	return nil, fmt.Errorf("未能唤起正在运行的窗口: %w", ctx.Err())
}

func start(file *os.File, path string, activate func()) (*Instance, error) {
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return nil, fmt.Errorf("建立单实例通知通道: %w", err)
	}
	addr := listener.Addr().(*net.TCPAddr).AddrPort()
	service := endpoint{Address: netip.AddrPortFrom(addr.Addr().Unmap(), addr.Port()), PID: os.Getpid(), Token: rand.Text()}
	data, err := json.Marshal(service)
	if err == nil {
		// A contender can read during this short write and retries until it
		// receives a valid record. The kernel lock remains held the whole time.
		err = os.WriteFile(path, data, 0600)
	}
	if err != nil {
		_ = listener.Close()
		return nil, fmt.Errorf("写入单实例通知地址: %w", err)
	}
	instance := &Instance{file: file, path: path, listener: listener, done: make(chan struct{})}
	go instance.serve(service.Token, activate)
	return instance, nil
}

func (instance *Instance) serve(token string, activate func()) {
	defer close(instance.done)
	for {
		conn, err := instance.listener.Accept()
		if err != nil {
			return
		}
		handleActivation(conn, token, activate)
	}
}

func handleActivation(conn net.Conn, token string, activate func()) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(requestTimeout))
	key := make([]byte, len(token))
	if _, err := io.ReadFull(conn, key); err != nil || subtle.ConstantTimeCompare(key, []byte(token)) != 1 {
		return
	}
	if _, err := io.WriteString(conn, serverReady); err != nil || !readMessage(conn, focusRequest) {
		return
	}
	if activate != nil {
		activate()
	}
	_, _ = io.WriteString(conn, focusAccepted)
}

func notify(ctx context.Context, path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	data, err := io.ReadAll(io.LimitReader(file, 512))
	_ = file.Close()
	if err != nil {
		return false
	}
	var service endpoint
	if json.Unmarshal(data, &service) != nil || service.Address.Addr() != netip.AddrFrom4([4]byte{127, 0, 0, 1}) || service.Address.Port() == 0 || service.PID <= 0 || service.Token == "" {
		return false
	}
	request, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	var dialer net.Dialer
	conn, err := dialer.DialContext(request, "tcp4", service.Address.String())
	if err != nil {
		return false
	}
	defer conn.Close()
	deadline, _ := request.Deadline()
	_ = conn.SetDeadline(deadline)
	if _, err := io.WriteString(conn, service.Token); err != nil || !readMessage(conn, serverReady) {
		return false
	}
	allowForeground(service.PID)
	_, err = io.WriteString(conn, focusRequest)
	return err == nil && readMessage(conn, focusAccepted)
}

func readMessage(conn net.Conn, want string) bool {
	data := make([]byte, len(want))
	_, err := io.ReadFull(conn, data)
	return err == nil && string(data) == want
}

// Close stops accepting activation requests before releasing the lock.
func (instance *Instance) Close() error {
	instance.closeOnce.Do(func() {
		_ = instance.listener.Close()
		<-instance.done
		err := os.Remove(instance.path)
		if errors.Is(err, os.ErrNotExist) {
			err = nil
		}
		instance.closeError = errors.Join(err, instance.file.Close())
	})
	return instance.closeError
}
