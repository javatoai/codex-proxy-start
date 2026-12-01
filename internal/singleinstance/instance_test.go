//go:build darwin || windows || linux

package singleinstance

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestConcurrentAcquireActivatesOnePrimary(t *testing.T) {
	dir := t.TempDir()
	const launches = 8
	type result struct {
		instance *Instance
		err      error
	}
	var activations atomic.Int32
	start := make(chan struct{})
	results := make(chan result, launches)
	for range launches {
		go func() {
			<-start
			instance, err := Acquire(t.Context(), dir, func() { activations.Add(1) })
			results <- result{instance, err}
		}()
	}
	close(start)
	var primaries []*Instance
	for range launches {
		result := <-results
		if result.err != nil {
			t.Error(result.err)
		}
		if result.instance != nil {
			primaries = append(primaries, result.instance)
		}
	}
	for _, instance := range primaries {
		if err := instance.Close(); err != nil {
			t.Error(err)
		}
	}
	if len(primaries) != 1 || activations.Load() != launches-1 {
		t.Fatalf("got %d primaries and %d activations from %d launches", len(primaries), activations.Load(), launches)
	}
	if _, err := os.Stat(filepath.Join(dir, activationName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("activation address should be cleared on close: %v", err)
	}
	// Simulate an address record left behind by a crash. The operating-system
	// lock allows the next launch to take over and replace the stale record.
	if err := os.WriteFile(filepath.Join(dir, activationName), []byte("stale"), 0600); err != nil {
		t.Fatal(err)
	}
	next, err := Acquire(t.Context(), dir, nil)
	if err != nil || next == nil {
		t.Fatalf("could not acquire after primary exit: %v", err)
	}
	if err := next.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestAcquireDoesNotStartAnotherPrimaryWhenOwnerIsUnresponsive(t *testing.T) {
	dir := t.TempDir()
	file, err := os.OpenFile(filepath.Join(dir, lockName), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if locked, err := tryLock(file); !locked || err != nil {
		t.Fatalf("cannot acquire test lock: %v", err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 150*time.Millisecond)
	defer cancel()
	instance, err := Acquire(ctx, dir, nil)
	if instance != nil {
		_ = instance.Close()
		t.Fatal("an unresponsive owner allowed a second primary")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected a timeout, got %v", err)
	}
}
