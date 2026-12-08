package httpx

import (
	"aura/config"
	"aura/logging"
	"bytes"
	"cmp"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"syscall"
	"time"
)

var sharedTransport = &http.Transport{
	TLSClientConfig:     &tls.Config{InsecureSkipVerify: false},
	ForceAttemptHTTP2:   true,
	MaxIdleConns:        100,
	MaxIdleConnsPerHost: 20,
	IdleConnTimeout:     90 * time.Second,
}

var sharedClient = &http.Client{
	Transport: sharedTransport,
	// no Timeout here; use request context timeout instead
}

type hidePathKey struct{}

// WithHiddenPath keeps a request's path out of the log, like a webhook URL with its token in the path
func WithHiddenPath(ctx context.Context) context.Context {
	return context.WithValue(ctx, hidePathKey{}, true)
}

// requestTarget is the URL as it's logged: the path, and the query with secrets hidden.
// When the path is hidden, it's only the host.
func requestTarget(ctx context.Context, rawURL string) (target, query, logged string) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", "", RedactURL(rawURL)
	}
	if hidden, _ := ctx.Value(hidePathKey{}).(bool); hidden {
		return parsed.Host, "", parsed.Scheme + "://" + parsed.Host
	}
	target = cmp.Or(parsed.Path, "/")
	if len(target) > maxLoggedPath {
		target = target[:maxLoggedPath] + "…"
	}
	if parsed.RawQuery != "" {
		query = RedactQuery(parsed.Query()).Encode()
	}
	return target, query, RedactURL(rawURL)
}

const maxLoggedPath = 80

// stoppedHelp says why a request stopped before it was answered
const stoppedHelp = "What asked for it stopped waiting, like a closed page or a stopped task"
const maxLoggedErrorBody = 500

// MakeHTTPRequest sends a request. Its step says the method, path, status and size.
func MakeHTTPRequest(ctx context.Context, rawURL, method string, headers map[string]string, timeout int, body []byte, siteName string) (*http.Response, []byte, logging.LogErrorInfo) {
	target, query, loggedURL := requestTarget(ctx, rawURL)
	ctx, logAction := logging.AddSubActionToContext(ctx, strings.TrimSpace(fmt.Sprintf("%s: %s %s", siteName, method, target)), logging.LevelTrace)
	defer logAction.Complete()
	if query != "" {
		logAction.AppendResult("query", query)
	}
	errorDetail := func(err error) map[string]any {
		return map[string]any{"method": method, "url": loggedURL, "error": strings.ReplaceAll(err.Error(), rawURL, loggedURL)}
	}

	// An answer already got in this task is used again
	reused := reusedStore(ctx, method)
	if reused != nil {
		if resp, respBody, failed, ok := reused.get(rawURL); ok {
			if failed != nil {
				logAction.AppendResult("reused", "failed earlier in this task")
				logAction.SetError(failed.Message, failed.Help, failed.Detail)
				return nil, nil, *logAction.Error
			}
			logAction.SetOutcome("reused, " + responseOutcome(resp.StatusCode, len(respBody)))
			return resp, respBody, logging.LogErrorInfo{}
		}
	}

	// The request stops at the timeout, or when the caller stops, like a closed page or a stopped task
	callerCtx := ctx
	ctx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
	defer cancel()

	// Create a new request with context
	req, err := http.NewRequestWithContext(ctx, method, rawURL, bytes.NewBuffer(body))
	if err != nil {
		logAction.SetError(fmt.Sprintf("Failed to create %s request to %s", method, siteName),
			fmt.Sprintf("Check the %s URL in Settings", siteName), errorDetail(err))
		return nil, nil, *logAction.Error
	}

	// Add a User-Agent header to the request
	req.Header.Set("User-Agent", "aura/"+config.AppVersion)
	req.Header.Set("X-Request", "mediux-aura")

	for key, value := range headers {
		req.Header.Add(key, value)
	}

	// Only set Content-Type to application/json if not already set
	if req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}

	// Add common headers
	req.Header.Set("Connection", "keep-alive")

	// Send the HTTP request
	resp, err := sharedClient.Do(req)
	if err != nil && callerCtx.Err() == context.Canceled {
		logAction.SetError(fmt.Sprintf("%s request to %s stopped", method, siteName), stoppedHelp, errorDetail(err))
		return nil, nil, *logAction.Error
	}
	if err != nil {
		logAction.SetError(fmt.Sprintf("Failed to send %s request to %s", method, siteName),
			sendErrorHelp(err, siteName, timeout), errorDetail(err))
		if reused != nil {
			reused.keepFailure(rawURL, *logAction.Error)
		}
		return nil, nil, *logAction.Error
	}

	// Read the response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		resp.Body.Close()
		detail := errorDetail(err)
		detail["status_code"] = resp.StatusCode
		help := fmt.Sprintf("%s stopped sending its response, try again", siteName)
		if callerCtx.Err() == context.Canceled {
			help = stoppedHelp
		}
		logAction.SetError(fmt.Sprintf("Failed to read the response from %s", siteName), help, detail)
		return nil, nil, *logAction.Error
	}
	defer resp.Body.Close()

	// The start of a failed response says why it failed
	if resp.StatusCode >= 400 && len(respBody) > 0 {
		text := string(respBody)
		if len(text) > maxLoggedErrorBody {
			text = text[:maxLoggedErrorBody] + "…"
		}
		logAction.AppendResult("response", text)
	}
	logAction.SetOutcome(responseOutcome(resp.StatusCode, len(respBody)))
	if reused != nil {
		reused.keep(rawURL, resp, respBody)
	}

	// Return the response
	return resp, respBody, logging.LogErrorInfo{}
}

// responseOutcome is the status and size, like "200 OK, 2.7 MB"
func responseOutcome(status, size int) string {
	text := fmt.Sprintf("%d %s", status, http.StatusText(status))
	if status == http.StatusNotModified {
		return "304 not modified"
	}
	if size > 0 {
		text += ", " + logging.FormatBytes(int64(size))
	}
	return text
}

// sendErrorHelp says what to check when a request couldn't be sent
func sendErrorHelp(err error, siteName string, timeout int) string {
	var dnsErr *net.DNSError
	var certErr *tls.CertificateVerificationError
	switch {
	case errors.Is(err, context.DeadlineExceeded) || os.IsTimeout(err):
		return fmt.Sprintf("%s didn't answer within %d seconds, check that it's running and reachable from aura", siteName, timeout)
	case errors.As(err, &dnsErr):
		return fmt.Sprintf("The host name in the %s URL wasn't found, check the URL. Inside Docker, use a name or IP aura can reach.", siteName)
	case errors.Is(err, syscall.ECONNREFUSED):
		return fmt.Sprintf("%s refused the connection, check that it's running and that the URL and port are right", siteName)
	case errors.As(err, &certErr):
		return fmt.Sprintf("%s's HTTPS certificate isn't trusted, check the URL or use http", siteName)
	}
	return fmt.Sprintf("Check that %s is running and reachable from aura", siteName)
}
