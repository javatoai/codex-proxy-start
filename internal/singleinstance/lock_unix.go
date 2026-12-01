//go:build darwin || linux

package singleinstance

import (
	"errors"
	"os"
	"runtime"
	"syscall"
)

func tryLock(file *os.File) (bool, error) {
	err := syscall.Flock(int(file.Fd()), syscall.LOCK_NB|syscall.LOCK_EX)
	runtime.KeepAlive(file)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return false, nil
	}
	return err == nil, err
}

func allowForeground(int) {}
