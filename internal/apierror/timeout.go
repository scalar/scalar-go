// File generated from our OpenAPI spec by Scalar. See README.md for details.

package apierror

import (
	"context"
	"fmt"
	"time"

	"github.com/scalar/scalar-go/internal/redact"
)

// TimeoutError is the error a call fails with when a request timed out: a timeout the SDK set ran
// out (the per-attempt timeout from option.WithRequestTimeout or a configured one, the bound on
// reading a response body when there is no per-attempt timeout, or a signed URL fetch's or a signed
// upload's own timeout), or the transport reported a timeout (a net.Error whose Timeout is true:
// connecting, the TLS handshake, the wait for response headers, or any other limit under the
// request). Test for it with errors.As:
//
//	var timeoutErr *TimeoutError
//	if errors.As(err, &timeoutErr) { ... }
//
// A transport timeout is retried like any connection error first; the TimeoutError is what the last
// attempt fails with.
//
// The caller's own context is not the SDK's: when it is cancelled, or its deadline passes, the call
// fails with the context's error (context.Canceled or context.DeadlineExceeded), as net/http
// reports it, and not with a TimeoutError.
//
// It unwraps to the failure the timeout caused, so errors.Is(err, context.DeadlineExceeded) keeps
// matching, and so does errors.As to the transport's *url.Error or net.Error when the transport is
// what failed. It is a net.Error itself, whose Timeout reports true. Test for it with errors.As, not
// a type assertion on the transport's error, which is now under it.
type TimeoutError struct {
	// Duration is the timeout that ran out, or zero when the limit is the transport's (a dial,
	// TLS-handshake or response-header limit, or an *http.Client's Timeout), whose length the SDK
	// cannot read back, even when its own default client set it.
	Duration time.Duration
	// Err is the failure the timeout caused.
	Err error
}

// Error names the timeout and the failure it caused. That failure's text is masked by the
// printed-URL rule, as every error the SDK builds around a request is: a *url.Error names the
// request's URL, and a caller's transport can name it in a text of its own.
func (e TimeoutError) Error() string {
	message := "request timed out"
	if e.Duration > 0 {
		message = fmt.Sprintf("request timed out after %s", e.Duration)
	}
	if e.Err != nil {
		message += ": " + redact.String(e.Err.Error())
	}
	return message
}

// Unwrap returns the failure the timeout caused.
func (e TimeoutError) Unwrap() error { return e.Err }

// Is reports a TimeoutError as a context.DeadlineExceeded, whatever the failure under it says: a
// caller's middleware or HTTPDoer can hand back an error of its own when the attempt's deadline
// passed, and errors.Is(err, context.DeadlineExceeded) is how a Go caller asks whether a call timed
// out.
func (e TimeoutError) Is(target error) bool { return target == context.DeadlineExceeded }

// Timeout reports true, so a caller that asks errors.As for a net.Error, or for any Timeout() bool,
// finds the TimeoutError itself, whatever failure it wraps.
func (e TimeoutError) Timeout() bool { return true }

// Temporary reports true, as context.DeadlineExceeded's does; with Timeout it makes TimeoutError a
// net.Error. net.Error deprecates it.
func (e TimeoutError) Temporary() bool { return true }

// GoString is the %#v form: the timeout and the masked text of the failure under it, quoted. Without
// it the default struct dump would walk into Err, and a failure held by value prints every field it
// holds, a URL included.
func (e TimeoutError) GoString() string {
	cause := ""
	if e.Err != nil {
		cause = redact.String(e.Err.Error())
	}
	return fmt.Sprintf("&apierror.TimeoutError{Duration:%q, Err:%q}", e.Duration.String(), cause)
}
