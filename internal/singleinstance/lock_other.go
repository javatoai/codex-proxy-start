//go:build !windows && !darwin && !linux

package singleinstance

import (
	"errors"
	"os"
)

func tryLock(*os.File) (bool, error) {
	return false, errors.New("当前系统不支持单实例锁")
}

func allowForeground(int) {}
