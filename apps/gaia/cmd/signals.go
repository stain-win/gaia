package cmd

import (
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// shutdownGrace bounds how long a signalled process may take to reach its normal
// exit before the handler forces it out with 128+signal. It also covers a start
// that cannot reach its pre-listen stop check (for example while blocked reading
// a passphrase FIFO), so a supervisor's SIGTERM can never be swallowed.
const shutdownGrace = 5 * time.Second

// stopRequester is the part of *daemon.Daemon a shutdown handler needs.
type stopRequester interface {
	RequestStop()
}

// exitCodeForSignal returns the conventional shell exit status for a process
// ended by sig: 128 plus the signal number (130 for SIGINT, 143 for SIGTERM).
// It returns 1 when sig is not a syscall.Signal (including nil).
func exitCodeForSignal(sig os.Signal) int {
	s, ok := sig.(syscall.Signal)
	if !ok {
		return 1
	}
	return 128 + int(s)
}

// watchShutdown routes signals received on sigs into stopper.RequestStop.
//
// The first signal is recorded and RequestStop is called once; a grace timer
// then starts. A second signal, or the timer expiring, before release is called
// ends the process by calling exit(exitCodeForSignal(sig)). received returns the
// first signal seen (nil if none). release stops the timer and the goroutine,
// waits for it to finish, and is safe to call more than once; once release has
// returned, exit is never called.
func watchShutdown(sigs <-chan os.Signal, stopper stopRequester, grace time.Duration, exit func(int)) (received func() os.Signal, release func()) {
	var (
		mu       sync.Mutex
		first    os.Signal
		released bool
	)
	done := make(chan struct{})
	finished := make(chan struct{})

	forceExit := func(sig os.Signal) {
		mu.Lock()
		skip := released
		mu.Unlock()
		if !skip {
			exit(exitCodeForSignal(sig))
		}
	}

	go func() {
		defer close(finished)

		select {
		case sig := <-sigs:
			mu.Lock()
			first = sig
			mu.Unlock()
		case <-done:
			return
		}

		stopper.RequestStop()

		timer := time.NewTimer(grace)
		defer timer.Stop()

		select {
		case <-sigs:
			forceExit(first)
		case <-timer.C:
			forceExit(first)
		case <-done:
		}
	}()

	received = func() os.Signal {
		mu.Lock()
		defer mu.Unlock()
		return first
	}

	var once sync.Once
	release = func() {
		once.Do(func() {
			mu.Lock()
			released = true
			mu.Unlock()
			close(done)
		})
		<-finished
	}
	return received, release
}

// notifyShutdown installs the process-wide SIGINT/SIGTERM handler: the first
// signal takes the daemon's graceful stop path (the same one `gaia stop` uses),
// and a second signal or the grace period expiring forces exit with 128+signal.
// The returned release uninstalls the handler and must be called once the
// daemon's Start has returned.
func notifyShutdown(stopper stopRequester, grace time.Duration, exit func(int)) (received func() os.Signal, release func()) {
	ch := make(chan os.Signal, 2)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)

	received, stopWatching := watchShutdown(ch, stopper, grace, exit)

	var once sync.Once
	release = func() {
		once.Do(func() { signal.Stop(ch) })
		stopWatching()
	}
	return received, release
}
