package httpx

import (
	"aura/logging"
	"bytes"
	"context"
	"io"
	"net/http"
	"sync"
)

type reusedResponsesKey struct{}
type reusableKey struct{}

// reusedResponses keeps the responses of the requests marked Reusable, by URL
type reusedResponses struct {
	mu    sync.Mutex
	byURL map[string]reusedResponse
}

type reusedResponse struct {
	status int
	header http.Header
	body   []byte
	failed *logging.LogErrorInfo // Why the request couldn't be sent
}

// WithReusedResponses keeps the answers to requests marked Reusable while ctx is used,
// like a media server's list of libraries while each library loads
func WithReusedResponses(ctx context.Context) context.Context {
	if _, ok := ctx.Value(reusedResponsesKey{}).(*reusedResponses); ok {
		return ctx
	}
	return context.WithValue(ctx, reusedResponsesKey{}, &reusedResponses{byURL: map[string]reusedResponse{}})
}

// Reusable marks a GET request whose answer can be reused within WithReusedResponses
func Reusable(ctx context.Context) context.Context {
	return context.WithValue(ctx, reusableKey{}, true)
}

// reusedStore is where the request's answer is kept, nil when it isn't reused
func reusedStore(ctx context.Context, method string) *reusedResponses {
	if method != http.MethodGet {
		return nil
	}
	if reusable, _ := ctx.Value(reusableKey{}).(bool); !reusable {
		return nil
	}
	store, _ := ctx.Value(reusedResponsesKey{}).(*reusedResponses)
	return store
}

func (r *reusedResponses) get(url string) (*http.Response, []byte, *logging.LogErrorInfo, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	kept, ok := r.byURL[url]
	if !ok {
		return nil, nil, nil, false
	}
	if kept.failed != nil {
		return nil, nil, kept.failed, true
	}
	return &http.Response{
		StatusCode: kept.status,
		Status:     http.StatusText(kept.status),
		Header:     kept.header.Clone(),
		Body:       io.NopCloser(bytes.NewReader(nil)),
	}, kept.body, nil, true
}

// keep keeps an answer, a failed one too as the other libraries would get the same
func (r *reusedResponses) keep(url string, resp *http.Response, body []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byURL[url] = reusedResponse{status: resp.StatusCode, header: resp.Header.Clone(), body: body}
}

// keepFailure keeps why a request couldn't be sent, so an unreachable server isn't asked again in the same task
func (r *reusedResponses) keepFailure(url string, failed logging.LogErrorInfo) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byURL[url] = reusedResponse{failed: &failed}
}
