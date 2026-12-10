package devin

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
)

// testPoster is a Poster over a plain client, refusing any answer that is not
// 2xx the way the provider HTTP layer does.
func testPoster(ctx context.Context, rawURL string, body []byte, headers http.Header) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, rawURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header = headers.Clone()
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}
	return raw, nil
}

// boxSealer adapts a secretbox to the sign-in's StateSealer.
type boxSealer struct {
	box interface {
		Seal(string) (string, error)
		OpenSealed(string) (string, error)
	}
}

func (s boxSealer) Seal(plain string) (string, error)  { return s.box.Seal(plain) }
func (s boxSealer) Open(sealed string) (string, error) { return s.box.OpenSealed(sealed) }
