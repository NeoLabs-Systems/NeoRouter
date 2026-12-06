//go:build windows

package claudeproxy

import "context"

func watchReloadSignal(_ context.Context, _ func()) func() {
	return func() {}
}
