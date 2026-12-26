package adapters

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"io"
	"log/slog"
	"math"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	modal "github.com/modal-labs/modal-client/go"
	pb "github.com/modal-labs/modal-client/go/proto/modal_proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// modalSandboxEngine drives Modal Sandboxes through Modal's Go SDK: Modal has
// no REST API, only gRPC. A token is an ID (ak-…, the account's tokenId field)
// and a secret (as-…, the account's key).
type modalSandboxEngine struct{}

const (
	modalApp = "neorouter-sandboxes"
	// modalLifetime is the hard stop at Modal, past NeoRouter's own longest
	// lifetime. Modal's default would end every sandbox after five minutes.
	modalLifetime = 9 * time.Hour
	modalHome     = "/root"
)

// client opens a connection for one operation. The caller closes it.
func (modalSandboxEngine) client(a *SandboxAdapter) (*modal.Client, error) {
	tokenID, err := sandboxNeedField(a, "tokenId")
	if err != nil {
		return nil, err
	}
	client, err := modal.NewClientWithOptions(&modal.ClientParams{
		TokenID:     tokenID,
		TokenSecret: a.secret,
		Logger:      slog.New(slog.DiscardHandler),
	})
	return client, modalError(err)
}

// modalError classifies an SDK failure.
func modalError(err error) error {
	if err == nil {
		return nil
	}
	if providers.AsProviderError(err) != nil {
		return err
	}
	kind := providers.KindServer
	message := err.Error()
	var notFound modal.NotFoundError
	var fileMissing modal.SandboxFilesystemNotFoundError
	var terminated modal.SandboxTerminatedError
	var execTimeout modal.ExecTimeoutError
	var invalid modal.InvalidError
	var exhausted modal.ResourceExhaustedError
	switch {
	case errors.As(err, &notFound), errors.As(err, &fileMissing), errors.As(err, &terminated):
		kind = providers.KindNotFound
	case errors.As(err, &execTimeout):
		kind = providers.KindTimeout
	case errors.As(err, &invalid):
		kind = providers.KindBadRequest
	case errors.As(err, &exhausted):
		kind = providers.KindRateLimit
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return providers.FromNetwork(err)
	default:
		if st, ok := status.FromError(err); ok {
			message = st.Message()
			switch st.Code() {
			case codes.Unauthenticated, codes.PermissionDenied:
				kind = providers.KindAuth
			case codes.NotFound:
				kind = providers.KindNotFound
			case codes.InvalidArgument, codes.FailedPrecondition:
				kind = providers.KindBadRequest
			case codes.ResourceExhausted:
				kind = providers.KindRateLimit
			case codes.DeadlineExceeded:
				kind = providers.KindTimeout
			case codes.Unavailable:
				kind = providers.KindNetwork
			}
		}
	}
	return providers.NewError(kind, message, providers.ErrorOptions{})
}

func (e modalSandboxEngine) validate(ctx context.Context, a *SandboxAdapter) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	client, err := e.client(a)
	if err != nil {
		return err
	}
	defer client.Close()
	environments, err := client.Environments.Objects.List(ctx)
	if err != nil {
		return modalError(err)
	}
	for _, err := range environments {
		return modalError(err)
	}
	return nil
}

func (e modalSandboxEngine) create(ctx context.Context, a *SandboxAdapter, req providers.SandboxCreateRequest) (*providers.SandboxInstance, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	client, err := e.client(a)
	if err != nil {
		return nil, err
	}
	defer client.Close()
	app, err := client.Apps.FromName(ctx, modalApp, &modal.AppFromNameParams{CreateIfMissing: true})
	if err != nil {
		return nil, modalError(err)
	}
	image := firstNonEmptyStr(req.Image, "python:3.13-slim")
	sandbox, err := client.Sandboxes.Create(ctx, app, client.Images.FromRegistry(image, nil), &modal.SandboxCreateParams{
		// Modal counts physical cores, two vCPUs each.
		CPU:         req.VCPUs / 2,
		MemoryMiB:   req.MemoryMiB,
		Timeout:     modalLifetime,
		IdleTimeout: time.Duration(req.IdleTimeoutSec) * time.Second,
		Env:         req.Env,
	})
	if err != nil {
		return nil, modalError(err)
	}
	defer func() { _ = sandbox.Detach() }()
	return &providers.SandboxInstance{
		UpstreamID: sandbox.SandboxID,
		Status:     "running",
		VCPUs:      req.VCPUs,
		MemoryMiB:  req.MemoryMiB,
		Image:      image,
	}, nil
}

// with runs fn on an existing sandbox.
func (e modalSandboxEngine) with(ctx context.Context, a *SandboxAdapter, id string, fn func(*modal.Sandbox) error) error {
	client, err := e.client(a)
	if err != nil {
		return err
	}
	defer client.Close()
	sandbox, err := client.Sandboxes.FromID(ctx, id, nil)
	if err != nil {
		return modalError(err)
	}
	defer func() { _ = sandbox.Detach() }()
	return modalError(fn(sandbox))
}

func (e modalSandboxEngine) get(ctx context.Context, a *SandboxAdapter, upstreamID string) (*providers.SandboxStatus, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	out := &providers.SandboxStatus{}
	err := e.with(ctx, a, upstreamID, func(sandbox *modal.Sandbox) error {
		state, err := sandbox.Status(ctx, nil)
		if err != nil {
			return err
		}
		switch state.State {
		case modal.SandboxStateCreated, modal.SandboxStateScheduled, modal.SandboxStateStarting:
			out.Status = "starting"
		case modal.SandboxStateTerminating:
			out.Status = "stopping"
		case modal.SandboxStateTerminated:
			out.Status = "stopped"
			if state.TerminatedWithError != nil && *state.TerminatedWithError {
				message := firstNonEmptyStr(state.Message, state.TerminationReasonName)
				out.Status, out.Err = "failed", &message
			}
		default:
			out.Status = "running"
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (e modalSandboxEngine) exec(ctx context.Context, a *SandboxAdapter, upstreamID string, req providers.SandboxExecRequest) (*providers.SandboxExecResult, error) {
	result := &providers.SandboxExecResult{}
	err := e.with(ctx, a, upstreamID, func(sandbox *modal.Sandbox) error {
		process, err := sandbox.Exec(ctx, []string{"sh", "-c", req.Command}, &modal.SandboxExecParams{
			Workdir: req.Cwd,
			Env:     req.Env,
			// Modal takes whole seconds only.
			Timeout: time.Duration(math.Ceil(req.Timeout.Seconds())) * time.Second,
		})
		if err != nil {
			return err
		}
		// Both streams are read at once so a full one never blocks the other.
		var stdout, stderr string
		var readers sync.WaitGroup
		readers.Go(func() { stdout = modalOutput(process.Stdout) })
		readers.Go(func() { stderr = modalOutput(process.Stderr) })
		code, err := process.Wait(ctx, nil)
		if err != nil {
			_ = process.Stdout.Close()
			_ = process.Stderr.Close()
			return err
		}
		readers.Wait()
		result.ExitCode, result.Stdout, result.Stderr = code, stdout, stderr
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// modalOutput reads one output stream, keeping its first sandboxMaxOutput bytes.
func modalOutput(stream io.Reader) string {
	var kept bytes.Buffer
	_, _ = io.Copy(&kept, io.LimitReader(stream, sandboxMaxOutput))
	_, _ = io.Copy(io.Discard, stream)
	return kept.String()
}

// usage reads the cost of the current billing cycle. Modal reports what was
// used, not what is left; the included credit comes from the definition. The
// SDK has no call for it, so this one goes to the same API directly.
func (modalSandboxEngine) usage(ctx context.Context, a *SandboxAdapter) (*providers.SandboxLiveUsage, error) {
	tokenID, err := sandboxNeedField(a, "tokenId")
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	conn, err := grpc.NewClient(modalServer.address, grpc.WithTransportCredentials(modalServer.credentials))
	if err != nil {
		return nil, providers.FromNetwork(err)
	}
	defer conn.Close()
	ctx = metadata.AppendToOutgoingContext(ctx,
		"x-modal-client-type", strconv.Itoa(int(pb.ClientType_CLIENT_TYPE_LIBMODAL_GO)),
		"x-modal-client-version", "1.0.0",
		"x-modal-token-id", tokenID,
		"x-modal-token-secret", a.secret,
	)
	summary, err := pb.NewModalClientClient(conn).WorkspaceBillingSummary(ctx, pb.WorkspaceBillingSummaryRequest_builder{}.Build())
	if err != nil {
		return nil, modalError(err)
	}
	used, err := strconv.ParseFloat(summary.GetMeteredCost(), 64)
	if err != nil {
		return nil, sandboxBadAnswer(a, "billing")
	}
	live := &providers.SandboxLiveUsage{UsedUSD: &used}
	if end := summary.GetEndTimestamp(); end != nil {
		reset := end.AsTime().UnixMilli()
		live.ResetsAt = &reset
	}
	return live, nil
}

// modalServer is replaced by tests.
var modalServer = struct {
	address     string
	credentials credentials.TransportCredentials
}{"api.modal.com:443", credentials.NewTLS(&tls.Config{MinVersion: tls.VersionTLS12})}

func modalFile(file string) string {
	if strings.HasPrefix(file, "/") {
		return file
	}
	return path.Join(modalHome, file)
}

func (e modalSandboxEngine) readFile(ctx context.Context, a *SandboxAdapter, upstreamID, file string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	var data []byte
	err := e.with(ctx, a, upstreamID, func(sandbox *modal.Sandbox) (err error) {
		data, err = sandbox.Filesystem.ReadBytes(ctx, modalFile(file), nil)
		return err
	})
	return data, err
}

func (e modalSandboxEngine) writeFile(ctx context.Context, a *SandboxAdapter, upstreamID, file string, data []byte) error {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	return e.with(ctx, a, upstreamID, func(sandbox *modal.Sandbox) error {
		return sandbox.Filesystem.WriteBytes(ctx, data, modalFile(file), nil)
	})
}

func (e modalSandboxEngine) delete(ctx context.Context, a *SandboxAdapter, upstreamID string) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	return sandboxIgnoreGone(e.with(ctx, a, upstreamID, func(sandbox *modal.Sandbox) error {
		_, err := sandbox.Terminate(ctx, nil)
		return err
	}))
}
