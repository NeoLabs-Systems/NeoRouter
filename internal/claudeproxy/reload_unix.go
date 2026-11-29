//go:build !windows

package claudeproxy

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

func watchReloadSignal(ctx context.Context, onReload func()) func() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGHUP)
	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-ch:
				onReload()
			case <-ctx.Done():
				return
			case <-done:
				return
			}
		}
	}()
	return func() {
		signal.Stop(ch)
		close(done)
	}
}
