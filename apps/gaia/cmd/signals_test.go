package cmd

import (
	"os"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// fakeStopper records RequestStop calls and signals the first one on stopped.
type fakeStopper struct {
	calls   atomic.Int32
	stopped chan struct{}
}

func newFakeStopper() *fakeStopper { return &fakeStopper{stopped: make(chan struct{}, 8)} }

func (f *fakeStopper) RequestStop() {
	f.calls.Add(1)
	f.stopped <- struct{}{}
}

// exitRecorder is an injected exit func that records the code it was given.
type exitRecorder struct {
	codes chan int
}

func newExitRecorder() *exitRecorder { return &exitRecorder{codes: make(chan int, 4)} }

func (e *exitRecorder) exit(code int) { e.codes <- code }

func waitStopped(t *testing.T, f *fakeStopper) {
	t.Helper()
	select {
	case <-f.stopped:
	case <-time.After(2 * time.Second):
		t.Fatal("RequestStop was not called after the first signal")
	}
}

func TestExitCodeForSignal(t *testing.T) {
	tests := []struct {
		name string
		sig  os.Signal
		want int
	}{
		{"SIGINT", syscall.SIGINT, 130},
		{"SIGTERM", syscall.SIGTERM, 143},
		{"os.Interrupt", os.Interrupt, 130},
		{"nil", nil, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := exitCodeForSignal(tt.sig); got != tt.want {
				t.Errorf("exitCodeForSignal(%v) = %d, want %d", tt.sig, got, tt.want)
			}
		})
	}
}

func TestWatchShutdown_FirstSignalRequestsStopOnce(t *testing.T) {
	sigs := make(chan os.Signal, 2)
	stopper := newFakeStopper()
	rec := newExitRecorder()

	received, release := watchShutdown(sigs, stopper, time.Hour, rec.exit)

	if received() != nil {
		t.Fatalf("received() = %v before any signal, want nil", received())
	}

	sigs <- syscall.SIGTERM
	waitStopped(t, stopper)
	release()

	if got := stopper.calls.Load(); got != 1 {
		t.Errorf("RequestStop calls = %d, want 1", got)
	}
	if got := received(); got != syscall.SIGTERM {
		t.Errorf("received() = %v, want SIGTERM", got)
	}
	select {
	case code := <-rec.codes:
		t.Errorf("exit(%d) called after a single signal and release", code)
	default:
	}
}

func TestWatchShutdown_SecondSignalForcesExit(t *testing.T) {
	tests := []struct {
		name   string
		first  os.Signal
		second os.Signal
		want   int
	}{
		{"SIGTERM then SIGTERM", syscall.SIGTERM, syscall.SIGTERM, 143},
		{"SIGINT then SIGINT", syscall.SIGINT, syscall.SIGINT, 130},
		{"exit code follows the first signal", syscall.SIGINT, syscall.SIGTERM, 130},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sigs := make(chan os.Signal, 2)
			stopper := newFakeStopper()
			rec := newExitRecorder()

			_, release := watchShutdown(sigs, stopper, time.Hour, rec.exit)
			defer release()

			sigs <- tt.first
			waitStopped(t, stopper)
			sigs <- tt.second

			select {
			case code := <-rec.codes:
				if code != tt.want {
					t.Errorf("exit code = %d, want %d", code, tt.want)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("second signal did not force exit")
			}
			if got := stopper.calls.Load(); got != 1 {
				t.Errorf("RequestStop calls = %d, want 1", got)
			}
		})
	}
}

func TestWatchShutdown_GraceElapsedForcesExit(t *testing.T) {
	sigs := make(chan os.Signal, 1)
	stopper := newFakeStopper()
	rec := newExitRecorder()

	_, release := watchShutdown(sigs, stopper, 20*time.Millisecond, rec.exit)
	defer release()

	sigs <- syscall.SIGTERM

	select {
	case code := <-rec.codes:
		if code != 143 {
			t.Errorf("exit code = %d, want 143", code)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("grace period elapsing did not force exit")
	}
}

func TestWatchShutdown_ReleaseBeforeGraceNeverExits(t *testing.T) {
	sigs := make(chan os.Signal, 1)
	stopper := newFakeStopper()
	rec := newExitRecorder()

	_, release := watchShutdown(sigs, stopper, 50*time.Millisecond, rec.exit)

	sigs <- syscall.SIGTERM
	waitStopped(t, stopper)
	release()
	release() // safe to call more than once

	time.Sleep(150 * time.Millisecond) // well past the grace period
	select {
	case code := <-rec.codes:
		t.Errorf("exit(%d) called after release", code)
	default:
	}
}

func TestWatchShutdown_ReleaseWithoutSignal(t *testing.T) {
	sigs := make(chan os.Signal, 1)
	stopper := newFakeStopper()
	rec := newExitRecorder()

	_, release := watchShutdown(sigs, stopper, time.Millisecond, rec.exit)
	release()

	if got := stopper.calls.Load(); got != 0 {
		t.Errorf("RequestStop calls = %d, want 0", got)
	}
	select {
	case code := <-rec.codes:
		t.Errorf("exit(%d) called without a signal", code)
	default:
	}
}
