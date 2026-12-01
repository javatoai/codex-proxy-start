package singleinstance

import (
	"os"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	lockFileEx = syscall.NewLazyDLL("kernel32.dll").NewProc("LockFileEx")
	foreground = syscall.NewLazyDLL("user32.dll").NewProc("AllowSetForegroundWindow")
)

func tryLock(file *os.File) (bool, error) {
	const (
		failImmediately = 1
		exclusiveLock   = 2
		lockViolation   = syscall.Errno(33)
	)
	var offset syscall.Overlapped
	result, _, err := lockFileEx.Call(file.Fd(), failImmediately|exclusiveLock, 0, 1, 0, uintptr(unsafe.Pointer(&offset)))
	runtime.KeepAlive(file)
	if result != 0 {
		return true, nil
	}
	if err == lockViolation {
		return false, nil
	}
	return false, err
}

func allowForeground(pid int) {
	// Windows may allow the newer foreground-eligible process to pass its
	// activation privilege to the already running instance.
	_, _, _ = foreground.Call(uintptr(pid))
}
