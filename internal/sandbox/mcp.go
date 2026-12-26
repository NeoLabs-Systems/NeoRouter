package sandbox

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
	"github.com/NeoLabs-Systems/neorouter/internal/providers"
	"github.com/NeoLabs-Systems/neorouter/internal/routerkeys"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const sandboxMCPInstructions = "Cloud sandbox tools for running code and editing files in isolated remote environments. Start with sandbox_start, run commands with sandbox_exec, and stop with sandbox_stop when done."

func mcpError(err error) error {
	var he *httpserver.HttpError
	if errors.As(err, &he) {
		return errors.New(he.Message)
	}
	return errors.New("the sandbox request failed")
}

type mcpStartArgs struct {
	Provider       string            `json:"provider,omitempty" jsonschema:"optional provider slug or id (default auto)"`
	Image          string            `json:"image,omitempty" jsonschema:"optional container or VM image"`
	VCPUs          float64           `json:"vcpus,omitempty" jsonschema:"requested vCPU count"`
	MemoryMiB      int               `json:"memory_mib,omitempty" jsonschema:"requested memory in MiB"`
	IdleTimeoutSec int               `json:"idle_timeout_seconds,omitempty" jsonschema:"idle auto-stop timeout in seconds"`
	Env            map[string]string `json:"env,omitempty" jsonschema:"environment variables for the sandbox"`
}

type mcpListArgs struct {
	IncludeStopped bool `json:"include_stopped,omitempty" jsonschema:"include already stopped sandboxes"`
}

type mcpExecArgs struct {
	SandboxID      string            `json:"sandbox_id" jsonschema:"id of the sandbox from sandbox_start"`
	Command        string            `json:"command" jsonschema:"shell command to execute"`
	Cwd            string            `json:"cwd,omitempty" jsonschema:"working directory inside the sandbox"`
	Env            map[string]string `json:"env,omitempty" jsonschema:"extra environment variables for this command"`
	TimeoutSeconds int               `json:"timeout_seconds,omitempty" jsonschema:"command timeout in seconds (default 30, max 120)"`
}

type mcpReadFileArgs struct {
	SandboxID string `json:"sandbox_id" jsonschema:"id of the sandbox"`
	Path      string `json:"path" jsonschema:"path of the file to read"`
}

type mcpWriteFileArgs struct {
	SandboxID string `json:"sandbox_id" jsonschema:"id of the sandbox"`
	Path      string `json:"path" jsonschema:"path of the file to write"`
	Content   string `json:"content" jsonschema:"file contents (UTF-8 text or base64 when encoding is base64)"`
	Encoding  string `json:"encoding,omitempty" jsonschema:"utf8 (default) or base64"`
}

type mcpStopArgs struct {
	SandboxID string `json:"sandbox_id" jsonschema:"id of the sandbox to stop and delete"`
}

// RegisterMCP attaches sandbox tools to the shared /v1/mcp server when row has
// sandbox access enabled.
func (s *Service) RegisterMCP(server *sdk.Server, row *routerkeys.Row) (string, int) {
	if s == nil || row == nil || !row.AllowSandboxes() || !s.active(context.Background(), row.UserID) {
		return "", 0
	}
	ro := &sdk.ToolAnnotations{ReadOnlyHint: true}
	destructive := true

	sdk.AddTool(server, &sdk.Tool{
		Name:        "sandbox_start",
		Description: "Start a new cloud sandbox on an available provider with remaining allowance.",
	}, func(ctx context.Context, _ *sdk.CallToolRequest, in mcpStartArgs) (*sdk.CallToolResult, any, error) {
		res, err := s.Start(ctx, row, "", StartInput{
			Provider:       in.Provider,
			Image:          in.Image,
			VCPUs:          in.VCPUs,
			MemoryMiB:      in.MemoryMiB,
			IdleTimeoutSec: in.IdleTimeoutSec,
			Env:            in.Env,
		})
		if err != nil {
			return nil, nil, mcpError(err)
		}
		return nil, res.Sandbox, nil
	})

	sdk.AddTool(server, &sdk.Tool{
		Name:        "sandbox_list",
		Description: "List sandboxes started by this NeoRouter key.",
		Annotations: ro,
	}, func(ctx context.Context, _ *sdk.CallToolRequest, in mcpListArgs) (*sdk.CallToolResult, any, error) {
		items, err := s.ListForKey(ctx, row, in.IncludeStopped)
		if err != nil {
			return nil, nil, mcpError(err)
		}
		return nil, map[string]any{"sandboxes": items}, nil
	})

	sdk.AddTool(server, &sdk.Tool{
		Name:        "sandbox_exec",
		Description: "Run a shell command inside a running sandbox and return stdout, stderr and exit code.",
	}, func(ctx context.Context, _ *sdk.CallToolRequest, in mcpExecArgs) (*sdk.CallToolResult, any, error) {
		timeout := DefaultExecTimeout
		if in.TimeoutSeconds > 0 {
			timeout = time.Duration(in.TimeoutSeconds) * time.Second
		}
		res, err := s.Exec(ctx, row, in.SandboxID, providers.SandboxExecRequest{
			Command: in.Command,
			Cwd:     in.Cwd,
			Env:     in.Env,
			Timeout: timeout,
		})
		if err != nil {
			return nil, nil, mcpError(err)
		}
		return nil, map[string]any{
			"exit_code":   res.ExitCode,
			"stdout":      res.Stdout,
			"stderr":      res.Stderr,
			"duration_ms": res.DurationMS,
			"timed_out":   res.TimedOut,
		}, nil
	})

	sdk.AddTool(server, &sdk.Tool{
		Name:        "sandbox_read_file",
		Description: "Read a file from a running sandbox (up to 2 MB inline).",
		Annotations: ro,
	}, func(ctx context.Context, _ *sdk.CallToolRequest, in mcpReadFileArgs) (*sdk.CallToolResult, any, error) {
		data, err := s.ReadFile(ctx, row, in.SandboxID, in.Path)
		if err != nil {
			return nil, nil, mcpError(err)
		}
		if len(data) > MaxMCPFileBytes {
			return nil, nil, errors.New("file is larger than 2 MB; download it from the REST endpoint instead")
		}
		encoding := "utf8"
		content := string(data)
		if !utf8.Valid(data) {
			encoding = "base64"
			content = base64.StdEncoding.EncodeToString(data)
		}
		return nil, map[string]any{
			"path":     in.Path,
			"encoding": encoding,
			"content":  content,
			"size":     len(data),
		}, nil
	})

	sdk.AddTool(server, &sdk.Tool{
		Name:        "sandbox_write_file",
		Description: "Write a file inside a running sandbox.",
	}, func(ctx context.Context, _ *sdk.CallToolRequest, in mcpWriteFileArgs) (*sdk.CallToolResult, any, error) {
		var data []byte
		if strings.EqualFold(in.Encoding, "base64") {
			decoded, err := base64.StdEncoding.DecodeString(in.Content)
			if err != nil {
				return nil, nil, errors.New("content is not valid base64")
			}
			data = decoded
		} else {
			data = []byte(in.Content)
		}
		if len(data) > MaxMCPFileBytes {
			return nil, nil, errors.New("file is larger than 2 MB; upload it via the REST endpoint instead")
		}
		if err := s.WriteFile(ctx, row, in.SandboxID, in.Path, data); err != nil {
			return nil, nil, mcpError(err)
		}
		return nil, map[string]any{"path": in.Path, "size": len(data)}, nil
	})

	sdk.AddTool(server, &sdk.Tool{
		Name:        "sandbox_stop",
		Description: "Stop and delete a running sandbox.",
		Annotations: &sdk.ToolAnnotations{DestructiveHint: &destructive},
	}, func(ctx context.Context, _ *sdk.CallToolRequest, in mcpStopArgs) (*sdk.CallToolResult, any, error) {
		view, err := s.StopForKey(ctx, row, in.SandboxID)
		if err != nil {
			return nil, nil, mcpError(err)
		}
		return nil, view, nil
	})

	return sandboxMCPInstructions, 6
}
