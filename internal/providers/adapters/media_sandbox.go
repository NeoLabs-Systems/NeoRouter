package adapters

import (
	"context"
	"encoding/json"
	"fmt"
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
	"freestyle": freestyleSandboxEngine{},
	"daytona":   daytonaSandboxEngine{},
	"e2b":       e2bSandboxEngine{},
	"runloop":   runloopSandboxEngine{},
	"standard":  standardSandboxEngine{},
}

// SandboxAdapter speaks one cloud sandbox provider's HTTP API.
type SandboxAdapter struct {
	*mediaBase
}

// NewSandboxAdapter builds the sandbox adapter for def.
func NewSandboxAdapter(def providers.Definition, deps providers.AdapterDeps) *SandboxAdapter {
	return &SandboxAdapter{mediaBase: newMediaBase(def, deps)}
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
	return eng.exec(ctx, a, upstreamID, req)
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

// sandboxDecodeJSON unmarshals a providers.Response body into dst.
func sandboxDecodeJSON(body any, dst any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("sandbox: re-encode response: %w", err)
	}
	return json.Unmarshal(raw, dst)
}

func sandboxCallTimeout(d time.Duration, fallback time.Duration) providers.Call {
	if d > 0 {
		return providers.Call{Timeout: d}
	}
	return providers.Call{Timeout: fallback}
}
