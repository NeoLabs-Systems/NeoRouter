package adapters

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// Helpers shared by the sandbox engines.

var sandboxEnvName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// sandboxQuote quotes text as one POSIX shell word.
func sandboxQuote(text string) string {
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}

// sandboxShellCommand is the command with cwd and the request's variables set
// in the shell itself, for providers whose exec call has no field for them.
func sandboxShellCommand(cwd string, req providers.SandboxExecRequest) (string, error) {
	var out strings.Builder
	if cwd != "" {
		out.WriteString("cd " + sandboxQuote(cwd) + " || exit 1\n")
	}
	names := make([]string, 0, len(req.Env))
	for name := range req.Env {
		if !sandboxEnvName.MatchString(name) {
			return "", providers.NewError(providers.KindBadRequest, "Invalid environment variable name "+name+".", providers.ErrorOptions{})
		}
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		out.WriteString("export " + name + "=" + sandboxQuote(req.Env[name]) + "\n")
	}
	out.WriteString(req.Command)
	return out.String(), nil
}

// sandboxIgnoreGone treats a sandbox that no longer exists as deleted.
func sandboxIgnoreGone(err error) error {
	if providers.KindOf(err) == providers.KindNotFound {
		return nil
	}
	return err
}

func sandboxBadAnswer(a *SandboxAdapter, what string) error {
	return providers.NewError(providers.KindInvalidOutput, a.def.Label+" returned an unexpected "+what+" response.", providers.ErrorOptions{})
}

// sandboxNeedField is the failure of an account connected without a credential
// the provider needs next to its secret.
func sandboxNeedField(a *SandboxAdapter, key string) (string, error) {
	if value := strings.TrimSpace(a.option(key)); value != "" {
		return value, nil
	}
	label := key
	for _, field := range a.def.Fields {
		if field.Key == key {
			label = field.Label
		}
	}
	return "", providers.NewError(providers.KindAuth, label+" is missing. Edit this connection and enter it.", providers.ErrorOptions{NeedsAction: true})
}

// sandboxMaxOutput bounds each output stream kept from one command, and
// sandboxMaxFile one downloaded file.
const (
	sandboxMaxOutput = 4 << 20
	sandboxMaxFile   = 11 << 20
)

// send performs one JSON call and decodes its answer into dst, when given.
func (a *SandboxAdapter) send(ctx context.Context, method, path string, body, dst any, timeout time.Duration) error {
	resp, err := a.do(ctx, path, providers.Request{Method: method, JSON: body}, providers.Call{Timeout: timeout})
	if err != nil || dst == nil {
		return err
	}
	if err := sandboxDecodeJSON(resp.Data, dst); err != nil {
		return sandboxBadAnswer(a, "API")
	}
	return nil
}

// open performs one call and returns its body unread, for streams and files.
func (a *SandboxAdapter) open(ctx context.Context, path string, req providers.Request, timeout time.Duration) (io.ReadCloser, error) {
	resp, err := a.doRaw(ctx, path, req, providers.Call{Timeout: timeout})
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

// openAt is open for the running sandbox's own host, which takes its own
// credentials instead of the account's.
func (a *SandboxAdapter) openAt(ctx context.Context, rawURL string, req providers.Request, timeout time.Duration) (io.ReadCloser, error) {
	if a.deps.HTTP == nil {
		return nil, errors.New("adapters: no provider HTTP layer configured")
	}
	req.PublicOnly = a.account.PublicOnly
	req.Owner = a.account.UserID
	req.Timeout = timeout
	resp, err := a.deps.HTTP.Do(ctx, rawURL, req)
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

// sandboxFile reads and closes a downloaded file.
func sandboxFile(body io.ReadCloser, err error) ([]byte, error) {
	if err != nil {
		return nil, err
	}
	defer body.Close()
	data, err := io.ReadAll(io.LimitReader(body, sandboxMaxFile))
	if err != nil {
		return nil, providers.FromNetwork(err)
	}
	return data, nil
}

// sandboxDone finishes a call whose answer says nothing.
func sandboxDone(body io.ReadCloser, err error) error {
	if err != nil {
		return err
	}
	return body.Close()
}

// sandboxEvents decodes a stream of JSON values, one per line, sent either
// plainly or as server-sent events. fn returns true at the last one.
func sandboxEvents(body io.Reader, fn func(raw []byte) (bool, error)) error {
	lines := bufio.NewScanner(body)
	lines.Buffer(make([]byte, 64<<10), 32<<20)
	for lines.Scan() {
		line := bytes.TrimSpace(bytes.TrimPrefix(lines.Bytes(), []byte("data:")))
		if len(line) == 0 || line[0] != '{' {
			continue
		}
		if done, err := fn(line); done || err != nil {
			return err
		}
	}
	if err := lines.Err(); err != nil {
		return providers.FromNetwork(err)
	}
	return providers.NewError(providers.KindNetwork, "The connection ended before the command finished.", providers.ErrorOptions{})
}

// sandboxOutput collects one command's output.
type sandboxOutput struct{ stdout, stderr bytes.Buffer }

func (o *sandboxOutput) add(stderr bool, data []byte) {
	target := &o.stdout
	if stderr {
		target = &o.stderr
	}
	if room := sandboxMaxOutput - target.Len(); room < len(data) {
		data = data[:room]
	}
	target.Write(data)
}

func (o *sandboxOutput) result(code int) *providers.SandboxExecResult {
	return &providers.SandboxExecResult{ExitCode: code, Stdout: o.stdout.String(), Stderr: o.stderr.String()}
}

// sandboxWait calls ready until it reports true.
func sandboxWait(ctx context.Context, limit time.Duration, ready func(ctx context.Context) (bool, error)) error {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	for {
		done, err := ready(ctx)
		if done || err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return providers.FromNetwork(ctx.Err())
		case <-time.After(sandboxPollEvery):
		}
	}
}

// sandboxPollEvery is the pause between two looks at a starting sandbox.
var sandboxPollEvery = time.Second

// sandboxDiscard removes a sandbox that never became usable: nothing records
// it, so nothing else would.
func sandboxDiscard(ctx context.Context, a *SandboxAdapter, engine sandboxEngine, id string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 20*time.Second)
	defer cancel()
	_ = engine.delete(ctx, a, id)
}

// sandboxRemove is a delete call that accepts a sandbox already gone.
func sandboxRemove(ctx context.Context, a *SandboxAdapter, path string) error {
	_, err := a.do(ctx, path, providers.Request{Method: http.MethodDelete}, providers.Call{Timeout: 20 * time.Second})
	return sandboxIgnoreGone(err)
}

// sandboxRefuse fails a create that asks for something the provider has no
// setting for, so that routing moves on instead of dropping it silently.
func sandboxRefuse(a *SandboxAdapter, req providers.SandboxCreateRequest, image, env bool) error {
	if image && req.Image != "" {
		return providers.NewError(providers.KindBadRequest, a.def.Label+" cannot start from a container image.", providers.ErrorOptions{})
	}
	if env && len(req.Env) > 0 {
		return providers.NewError(providers.KindBadRequest, a.def.Label+" cannot set variables for a whole sandbox. Send env with each command.", providers.ErrorOptions{})
	}
	return nil
}

func sandboxName() string {
	id := make([]byte, 6)
	_, _ = rand.Read(id)
	return "neorouter-" + hex.EncodeToString(id)
}

// sandboxAbsolute resolves file against the directory commands start in.
func sandboxAbsolute(home, file string) string {
	if strings.HasPrefix(file, "/") {
		return file
	}
	return path.Join(home, file)
}

// sandboxForm is a file as a multipart upload, after the given names and
// values.
func sandboxForm(method, file string, data []byte, fields ...string) (providers.Request, error) {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for i := 0; i+1 < len(fields); i += 2 {
		if err := form.WriteField(fields[i], fields[i+1]); err != nil {
			return providers.Request{}, err
		}
	}
	part, err := form.CreateFormFile("file", path.Base(file))
	if err == nil {
		_, err = part.Write(data)
	}
	if err == nil {
		err = form.Close()
	}
	return providers.Request{Method: method, Body: &body, ContentType: form.FormDataContentType()}, err
}

// sandboxTar is a gzipped archive holding one file.
func sandboxTar(name string, data []byte) (io.Reader, error) {
	var body bytes.Buffer
	zipped := gzip.NewWriter(&body)
	archive := tar.NewWriter(zipped)
	err := archive.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(data)), Typeflag: tar.TypeReg})
	if err == nil {
		_, err = archive.Write(data)
	}
	if err == nil {
		err = errors.Join(archive.Close(), zipped.Close())
	}
	return &body, err
}

// sandboxDecoded is a file read through a command that printed it as base64,
// for providers without a file API.
func sandboxDecoded(a *SandboxAdapter, result *providers.SandboxExecResult, err error) ([]byte, error) {
	if err != nil {
		return nil, err
	}
	if result.ExitCode != 0 {
		return nil, providers.NewError(providers.KindNotFound, firstNonEmptyStr(strings.TrimSpace(result.Stderr), "The file could not be read."), providers.ErrorOptions{})
	}
	data, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(result.Stdout), ""))
	if err != nil {
		return nil, sandboxBadAnswer(a, "file")
	}
	return data, nil
}

// sandboxWrote checks the command that stored a file.
func sandboxWrote(result *providers.SandboxExecResult, err error) error {
	if err == nil && result.ExitCode != 0 {
		return providers.NewError(providers.KindBadRequest, firstNonEmptyStr(strings.TrimSpace(result.Stderr), "The file could not be written."), providers.ErrorOptions{})
	}
	return err
}
