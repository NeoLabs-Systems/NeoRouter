package adapters

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// sandboxEngine is one cloud sandbox provider's HTTP dialect.
type sandboxEngine interface {
	validate(ctx context.Context, a *SandboxAdapter) error
	create(ctx context.Context, a *SandboxAdapter, req providers.SandboxCreateRequest) (*providers.SandboxInstance, error)
	get(ctx context.Context, a *SandboxAdapter, upstreamID string) (*providers.SandboxStatus, error)
	exec(ctx context.Context, a *SandboxAdapter, upstreamID string, req providers.SandboxExecRequest) (*providers.SandboxExecResult, error)
	readFile(ctx context.Context, a *SandboxAdapter, upstreamID, path string) ([]byte, error)
	writeFile(ctx context.Context, a *SandboxAdapter, upstreamID, path string, data []byte) error
	delete(ctx context.Context, a *SandboxAdapter, upstreamID string) error
}

var sandboxEngines = map[string]sandboxEngine{
	"freestyle":    freestyleSandboxEngine{},
	"daytona":      daytonaSandboxEngine{},
	"e2b":          e2bSandboxEngine{},
	"novita":       e2bSandboxEngine{novita: true},
	"standard":     standardSandboxEngine{},
	"upstash":      upstashSandboxEngine{},
	"modal":        modalSandboxEngine{},
	"agentcore":    agentcoreSandboxEngine{},
	"vercel":       vercelSandboxEngine{},
	"blaxel":       blaxelSandboxEngine{},
	"sprites":      spritesSandboxEngine{},
	"railway":      railwaySandboxEngine{},
	"tensorlake":   tensorlakeSandboxEngine{},
	"digitalocean": digitaloceanSandboxEngine{},
	"buddy":        buddySandboxEngine{},
}

// SandboxAdapter speaks one cloud sandbox provider's HTTP API.
type SandboxAdapter struct {
	*mediaBase
}

// NewSandboxAdapter builds the sandbox adapter for def.
func NewSandboxAdapter(def providers.Definition, deps providers.AdapterDeps) *SandboxAdapter {
	base := newMediaBase(def, deps)
	if !def.EditableBaseURL {
		// The address is the provider's own, so one an older account saved is
		// out of date.
		base.baseURL = strings.TrimRight(mediaTemplate(def.BaseURL, base.options), "/")
	}
	return &SandboxAdapter{mediaBase: base}
}

func (a *SandboxAdapter) engine() (sandboxEngine, error) {
	name := ""
	if a.def.Sandbox != nil {
		name = a.def.Sandbox.Engine
	}
	eng, ok := sandboxEngines[name]
	if !ok {
		return nil, providers.NewError(providers.KindBadRequest, "Unknown sandbox engine "+name+".", providers.ErrorOptions{})
	}
	return eng, nil
}

// Supports reports the sandbox capability.
func (a *SandboxAdapter) Supports(method providers.Capability) bool {
	return method == providers.CapSandbox
}

// TranscribeTranslate is unused by sandbox adapters.
func (a *SandboxAdapter) TranscribeTranslate() bool { return true }

// TranscribeTimestamps is unused by sandbox adapters.
func (a *SandboxAdapter) TranscribeTimestamps() bool { return true }

// Validate checks the account key with a read-only upstream call.
func (a *SandboxAdapter) Validate(ctx context.Context) (providers.Validation, error) {
	eng, err := a.engine()
	if err != nil {
		return providers.UnknownKey(err.Error()), nil
	}
	if err := eng.validate(ctx, a); err != nil {
		classified := providers.AsProviderError(err)
		if classified == nil {
			return providers.UnknownKey(err.Error()), nil
		}
		if classified.Kind == providers.KindAuth || classified.Kind == providers.KindPayment {
			return providers.InvalidKey(classified.Message), nil
		}
		return providers.UnknownKey(classified.Message), nil
	}
	return providers.ValidKey(), nil
}

// ListModels returns the definition's static sandbox entry.
func (a *SandboxAdapter) ListModels(context.Context) ([]providers.Model, error) {
	return a.staticModels(nil), nil
}

// FetchQuota returns nil; sandbox allowances are tracked per resource period.
func (a *SandboxAdapter) FetchQuota(context.Context) ([]providers.QuotaWindow, error) {
	return nil, nil
}

// CreateSandbox starts a remote sandbox.
func (a *SandboxAdapter) CreateSandbox(ctx context.Context, req providers.SandboxCreateRequest) (*providers.SandboxInstance, error) {
	eng, err := a.engine()
	if err != nil {
		return nil, err
	}
	return eng.create(ctx, a, req)
}

// GetSandbox reads a remote sandbox's current status.
func (a *SandboxAdapter) GetSandbox(ctx context.Context, upstreamID string) (*providers.SandboxStatus, error) {
	eng, err := a.engine()
	if err != nil {
		return nil, err
	}
	return eng.get(ctx, a, upstreamID)
}

// Exec runs a command inside a remote sandbox.
func (a *SandboxAdapter) Exec(ctx context.Context, upstreamID string, req providers.SandboxExecRequest) (*providers.SandboxExecResult, error) {
	eng, err := a.engine()
	if err != nil {
		return nil, err
	}
	started := time.Now()
	if req.Timeout <= 0 {
		req.Timeout = 30 * time.Second
	}
	// The provider's own timeout should end the command first.
	ctx, cancel := context.WithTimeout(ctx, req.Timeout+3*time.Second)
	defer cancel()
	result, err := eng.exec(ctx, a, upstreamID, req)
	if providers.KindOf(err) == providers.KindTimeout {
		result, err = &providers.SandboxExecResult{ExitCode: -1, TimedOut: true}, nil
	}
	if err != nil {
		return nil, err
	}
	if result.DurationMS == 0 {
		result.DurationMS = time.Since(started).Milliseconds()
	}
	return result, nil
}

// ReadFile reads one file from a remote sandbox.
func (a *SandboxAdapter) ReadFile(ctx context.Context, upstreamID, path string) ([]byte, error) {
	eng, err := a.engine()
	if err != nil {
		return nil, err
	}
	return eng.readFile(ctx, a, upstreamID, path)
}

// WriteFile writes one file into a remote sandbox.
func (a *SandboxAdapter) WriteFile(ctx context.Context, upstreamID, path string, data []byte) error {
	eng, err := a.engine()
	if err != nil {
		return err
	}
	return eng.writeFile(ctx, a, upstreamID, path, data)
}

// DeleteSandbox stops and removes a remote sandbox.
func (a *SandboxAdapter) DeleteSandbox(ctx context.Context, upstreamID string) error {
	eng, err := a.engine()
	if err != nil {
		return err
	}
	return eng.delete(ctx, a, upstreamID)
}

// SandboxUsage reads what the provider reports as left on the account.
func (a *SandboxAdapter) SandboxUsage(ctx context.Context) (*providers.SandboxLiveUsage, error) {
	eng, err := a.engine()
	if err != nil {
		return nil, err
	}
	if reporter, ok := eng.(interface {
		usage(context.Context, *SandboxAdapter) (*providers.SandboxLiveUsage, error)
	}); ok {
		return reporter.usage(ctx, a)
	}
	return nil, nil
}

// SandboxCPUSeconds reads the CPU time the provider bills one sandbox for.
func (a *SandboxAdapter) SandboxCPUSeconds(ctx context.Context, upstreamID string) (float64, bool, error) {
	eng, err := a.engine()
	if err != nil {
		return 0, false, err
	}
	if meter, ok := eng.(interface {
		cpuSeconds(context.Context, *SandboxAdapter, string) (float64, error)
	}); ok {
		seconds, err := meter.cpuSeconds(ctx, a, upstreamID)
		return seconds, true, err
	}
	return 0, false, nil
}

// sandboxDecodeJSON unmarshals a providers.Response body into dst.
func sandboxDecodeJSON(body any, dst any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("sandbox: re-encode response: %w", err)
	}
	return json.Unmarshal(raw, dst)
}
