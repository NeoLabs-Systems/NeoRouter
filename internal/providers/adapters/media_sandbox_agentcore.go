package adapters

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentcore"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentcore/types"
	"github.com/aws/aws-sdk-go-v2/service/freetier"
	"github.com/aws/smithy-go"
	smithyhttp "github.com/aws/smithy-go/transport/http"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// agentcoreSandboxEngine runs sandboxes as Amazon Bedrock AgentCore code
// interpreter sessions. Calls are signed with an access key ID and a region
// (account fields) and the secret access key (the account's key).
type agentcoreSandboxEngine struct{}

// agentcoreLifetime is the longest session AWS allows, in seconds. NeoRouter
// stops idle sessions itself; AWS has no idle timeout.
const agentcoreLifetime = 28800

// interpreter is the account's own code interpreter, or the one AWS provides.
func (agentcoreSandboxEngine) interpreter(a *SandboxAdapter) *string {
	return aws.String(firstNonEmptyStr(a.option("codeInterpreterId"), "aws.codeinterpreter.v1"))
}

func (agentcoreSandboxEngine) client(a *SandboxAdapter) (*bedrockagentcore.Client, error) {
	keyID, err := sandboxNeedField(a, "accessKeyId")
	if err != nil {
		return nil, err
	}
	region, err := sandboxNeedField(a, "region")
	if err != nil {
		return nil, err
	}
	return bedrockagentcore.New(bedrockagentcore.Options{
		Region:       region,
		BaseEndpoint: aws.String(a.baseURL),
		Credentials:  credentials.NewStaticCredentialsProvider(keyID, a.secret, ""),
		HTTPClient:   &http.Client{},
	}), nil
}

// agentcoreError classifies an AWS failure.
func agentcoreError(err error) error {
	if err == nil || providers.AsProviderError(err) != nil {
		return err
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return providers.FromNetwork(err)
	}
	var api smithy.APIError
	if !errors.As(err, &api) {
		return providers.FromNetwork(err)
	}
	code := 0
	var response *smithyhttp.ResponseError
	if errors.As(err, &response) {
		code = response.HTTPStatusCode()
	}
	kind := providers.KindServer
	switch {
	case api.ErrorCode() == "ServiceQuotaExceededException":
		kind = providers.KindQuotaExhausted
	case code == http.StatusUnauthorized, code == http.StatusForbidden:
		kind = providers.KindAuth
	case code == http.StatusNotFound:
		kind = providers.KindNotFound
	case code == http.StatusTooManyRequests:
		kind = providers.KindRateLimit
	case code >= 400 && code < 500:
		kind = providers.KindBadRequest
	}
	return providers.NewError(kind, firstNonEmptyStr(api.ErrorMessage(), api.ErrorCode()), providers.ErrorOptions{Status: code})
}

func (e agentcoreSandboxEngine) validate(ctx context.Context, a *SandboxAdapter) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	client, err := e.client(a)
	if err != nil {
		return err
	}
	_, err = client.ListCodeInterpreterSessions(ctx, &bedrockagentcore.ListCodeInterpreterSessionsInput{
		CodeInterpreterIdentifier: e.interpreter(a),
		MaxResults:                aws.Int32(1),
	})
	return agentcoreError(err)
}

func (e agentcoreSandboxEngine) create(ctx context.Context, a *SandboxAdapter, req providers.SandboxCreateRequest) (*providers.SandboxInstance, error) {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	if err := sandboxRefuse(a, req, true, true); err != nil {
		return nil, err
	}
	client, err := e.client(a)
	if err != nil {
		return nil, err
	}
	session, err := client.StartCodeInterpreterSession(ctx, &bedrockagentcore.StartCodeInterpreterSessionInput{
		CodeInterpreterIdentifier: e.interpreter(a),
		Name:                      aws.String("neorouter"),
		SessionTimeoutSeconds:     aws.Int32(agentcoreLifetime),
	})
	if err != nil {
		return nil, agentcoreError(err)
	}
	if aws.ToString(session.SessionId) == "" {
		return nil, sandboxBadAnswer(a, "session")
	}
	return &providers.SandboxInstance{
		UpstreamID: aws.ToString(session.SessionId),
		Status:     "running",
		Image:      aws.ToString(session.CodeInterpreterIdentifier),
	}, nil
}

func (e agentcoreSandboxEngine) get(ctx context.Context, a *SandboxAdapter, upstreamID string) (*providers.SandboxStatus, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	client, err := e.client(a)
	if err != nil {
		return nil, err
	}
	session, err := client.GetCodeInterpreterSession(ctx, &bedrockagentcore.GetCodeInterpreterSessionInput{
		CodeInterpreterIdentifier: e.interpreter(a),
		SessionId:                 aws.String(upstreamID),
	})
	if err != nil {
		return nil, agentcoreError(err)
	}
	if session.Status == types.CodeInterpreterSessionStatusTerminated {
		return &providers.SandboxStatus{Status: "stopped"}, nil
	}
	return &providers.SandboxStatus{Status: "running"}, nil
}

// invoke runs one tool in the session and merges its streamed results.
func (e agentcoreSandboxEngine) invoke(ctx context.Context, a *SandboxAdapter, upstreamID string, tool types.ToolName, args *types.ToolArguments) (*types.CodeInterpreterResult, error) {
	client, err := e.client(a)
	if err != nil {
		return nil, err
	}
	answer, err := client.InvokeCodeInterpreter(ctx, &bedrockagentcore.InvokeCodeInterpreterInput{
		CodeInterpreterIdentifier: e.interpreter(a),
		SessionId:                 aws.String(upstreamID),
		Name:                      tool,
		Arguments:                 args,
	})
	if err != nil {
		return nil, agentcoreError(err)
	}
	stream := answer.GetStream()
	defer stream.Close()
	var merged *types.CodeInterpreterResult
	for event := range stream.Events() {
		result, ok := event.(*types.CodeInterpreterStreamOutputMemberResult)
		if !ok {
			continue
		}
		if merged == nil {
			merged = &types.CodeInterpreterResult{}
		}
		merged.Content = append(merged.Content, result.Value.Content...)
		if aws.ToBool(result.Value.IsError) {
			merged.IsError = aws.Bool(true)
		}
		if result.Value.StructuredContent != nil {
			merged.StructuredContent = result.Value.StructuredContent
		}
	}
	if err := stream.Err(); err != nil {
		return nil, agentcoreError(err)
	}
	if err := ctx.Err(); err != nil {
		return nil, providers.FromNetwork(err)
	}
	if merged == nil {
		return nil, sandboxBadAnswer(a, string(tool))
	}
	return merged, nil
}

func agentcoreText(result *types.CodeInterpreterResult) string {
	var parts []string
	for _, block := range result.Content {
		if text := aws.ToString(block.Text); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, "\n")
}

func (e agentcoreSandboxEngine) exec(ctx context.Context, a *SandboxAdapter, upstreamID string, req providers.SandboxExecRequest) (*providers.SandboxExecResult, error) {
	command, err := sandboxShellCommand(req.Cwd, req)
	if err != nil {
		return nil, err
	}
	result, err := e.invoke(ctx, a, upstreamID, types.ToolNameExecuteCommand, &types.ToolArguments{Command: aws.String("sh -c " + sandboxQuote(command))})
	if err != nil {
		return nil, err
	}
	out := &providers.SandboxExecResult{}
	if structured := result.StructuredContent; structured != nil {
		out.Stdout, out.Stderr = aws.ToString(structured.Stdout), aws.ToString(structured.Stderr)
		if structured.ExitCode != nil {
			out.ExitCode = int(*structured.ExitCode)
			return out, nil
		}
	} else if !aws.ToBool(result.IsError) {
		out.Stdout = agentcoreText(result)
	}
	if aws.ToBool(result.IsError) {
		out.ExitCode = 1
		out.Stderr = firstNonEmptyStr(out.Stderr, agentcoreText(result))
	}
	return out, nil
}

func (e agentcoreSandboxEngine) readFile(ctx context.Context, a *SandboxAdapter, upstreamID, path string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	result, err := e.invoke(ctx, a, upstreamID, types.ToolNameReadFiles, &types.ToolArguments{Paths: []string{path}})
	if err != nil {
		return nil, err
	}
	if aws.ToBool(result.IsError) {
		return nil, providers.NewError(providers.KindNotFound, firstNonEmptyStr(agentcoreText(result), "The file could not be read."), providers.ErrorOptions{})
	}
	for _, block := range result.Content {
		if block.Resource == nil {
			continue
		}
		if block.Resource.Text != nil {
			return []byte(*block.Resource.Text), nil
		}
		return block.Resource.Blob, nil
	}
	return nil, sandboxBadAnswer(a, "file")
}

func (e agentcoreSandboxEngine) writeFile(ctx context.Context, a *SandboxAdapter, upstreamID, path string, data []byte) error {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	result, err := e.invoke(ctx, a, upstreamID, types.ToolNameWriteFiles, &types.ToolArguments{
		Content: []types.InputContentBlock{{Path: aws.String(path), Blob: data}},
	})
	if err != nil {
		return err
	}
	if aws.ToBool(result.IsError) {
		return providers.NewError(providers.KindBadRequest, firstNonEmptyStr(agentcoreText(result), "The file could not be written."), providers.ErrorOptions{})
	}
	return nil
}

func (e agentcoreSandboxEngine) delete(ctx context.Context, a *SandboxAdapter, upstreamID string) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	client, err := e.client(a)
	if err != nil {
		return err
	}
	_, err = client.StopCodeInterpreterSession(ctx, &bedrockagentcore.StopCodeInterpreterSessionInput{
		CodeInterpreterIdentifier: e.interpreter(a),
		SessionId:                 aws.String(upstreamID),
	})
	return sandboxIgnoreGone(agentcoreError(err))
}

// awsFreeTier is the one endpoint of the Free Tier API; tests replace it.
var awsFreeTier = "https://freetier.us-east-1.api.aws"

// usage reads the credits left on the AWS account. It needs the
// freetier:GetAccountPlanState permission.
func (agentcoreSandboxEngine) usage(ctx context.Context, a *SandboxAdapter) (*providers.SandboxLiveUsage, error) {
	keyID, err := sandboxNeedField(a, "accessKeyId")
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	state, err := freetier.New(freetier.Options{
		Region:       "us-east-1",
		BaseEndpoint: aws.String(awsFreeTier),
		Credentials:  credentials.NewStaticCredentialsProvider(keyID, a.secret, ""),
	}).GetAccountPlanState(ctx, &freetier.GetAccountPlanStateInput{})
	if err != nil {
		return nil, agentcoreError(err)
	}
	if state.AccountPlanRemainingCredits == nil {
		return nil, nil
	}
	return &providers.SandboxLiveUsage{RemainingUSD: &state.AccountPlanRemainingCredits.Amount}, nil
}
