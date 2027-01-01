package main

import (
	"errors"
	"testing"
	"time"

	"github.com/spcfork/magnolia/internal/jitregistry"
)

func TestJITRegistryWaitsForActiveCalls(t *testing.T) {
	var r jitregistry.Registry
	r.Register(100, 64)
	started := make(chan struct{}, 2)
	finish := make(chan struct{})
	callsDone := make(chan bool, 2)
	for i := 0; i < 2; i++ {
		go func() {
			callsDone <- r.Call(100, func() { started <- struct{}{}; <-finish })
		}()
	}
	for i := 0; i < 2; i++ {
		select {
		case <-started:
		case <-time.After(5 * time.Second):
			t.Fatal("concurrent call did not start")
		}
	}
	releaseStarted := make(chan struct{})
	released := make(chan bool, 1)
	go func() {
		close(releaseStarted)
		ok, err := r.Release(100, func(size uintptr) error {
			if size != 64 {
				return errors.New("wrong mapping size")
			}
			return nil
		})
		released <- ok && err == nil
	}()
	<-releaseStarted
	select {
	case <-released:
		t.Fatal("mapping released while native calls were active")
	case <-time.After(50 * time.Millisecond):
	}
	close(finish)
	for i := 0; i < 2; i++ {
		if !<-callsDone {
			t.Fatal("registered call was rejected")
		}
	}
	select {
	case ok := <-released:
		if !ok {
			t.Fatal("release failed")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("release did not complete")
	}
	called := false
	if r.Call(100, func() { called = true }) || called {
		t.Fatal("freed address was callable")
	}
}

func TestJITRegistryKeepsFailedUnmap(t *testing.T) {
	var r jitregistry.Registry
	r.Register(42, 128)
	wantErr := errors.New("unmap failed")
	ok, err := r.Release(42, func(uintptr) error { return wantErr })
	if !ok || !errors.Is(err, wantErr) || !r.Call(42, func() {}) {
		t.Fatalf("failed unmap lost mapping: ok=%v err=%v", ok, err)
	}
	ok, err = r.Release(42, func(uintptr) error { return nil })
	if !ok || err != nil {
		t.Fatalf("retry: ok=%v err=%v", ok, err)
	}
	ok, err = r.Release(42, func(uintptr) error { t.Error("unmapped twice"); return nil })
	if ok || err != nil {
		t.Fatalf("double release: ok=%v err=%v", ok, err)
	}
}
