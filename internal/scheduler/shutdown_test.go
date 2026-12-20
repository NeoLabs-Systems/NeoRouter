package scheduler

import (
	"context"
	"github.com/NeoLabs-Systems/neorouter/internal/config"
	"testing"
	"testing/synctest"
)

// The app cancels its context, stops the scheduler, then closes the DB.
// An in-flight startup probe must finish unwinding before Stop returns.
func TestStopWaitsForStartupProbe(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		entered, release, stopped := make(chan struct{}), make(chan struct{}), make(chan struct{})
		s := &Service{Cfg: func() config.Config { return testConfig(true) }, CheckUpdates: func(ctx context.Context) error {
			close(entered)
			<-ctx.Done()
			<-release
			return nil
		}}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		s.Start(ctx)
		<-entered
		cancel()
		go func() { s.Stop(); close(stopped) }()
		synctest.Wait()
		select {
		case <-stopped:
			t.Error("Stop returned while the startup callback still held its dependencies")
		default:
		}
		close(release)
		<-stopped
	})
}
