---
name: scalar-go-sdk
description: "Go SDK for Scalar API. Use when writing Go code that calls Scalar API with the github.com/scalar/scalar-go package: installing it, constructing and authenticating the client, and calling API operations."
---

# Scalar Go SDK

Generated Go client for Scalar API, published as `github.com/scalar/scalar-go`. Use the generated client instead of hand-writing HTTP requests.

## Install

```sh
go get github.com/scalar/scalar-go
```

## Client setup and authentication

```go
import (
	"context"
	"fmt"

	sdk "github.com/scalar/scalar-go"
)

client := sdk.NewClient()
```

Provide credentials using the options below. Environment variables are read automatically when the target runtime supports them:

- `option.WithBearerAuth` (env: `BEARER_AUTH`) — Credential for the BearerAuth client option.
- `option.WithOAuth2` (env: `SCALAR_OAUTH_TOKEN`) — Credential for the OAuth2 client option.

## Calling operations

```go
package main

import (
	"context"
	"fmt"
	"os"

	sdk "github.com/scalar/scalar-go"
	"github.com/scalar/scalar-go/option"
)

func main() {
	client := sdk.NewClient(
		option.WithBearerAuth(os.Getenv("BEARER_AUTH")),
	)

	registry, err := client.Registry.ListAllAPIDocuments(context.Background())
	if err != nil {
		panic(err)
	}

	fmt.Println(registry)
}
```

Method names, parameter shapes, and response types are generated from the API description — do not guess them. Look up the exact call signature in [api.md](../../../api.md) before writing a call.

## Error handling

Non-success responses return generated API errors. Error objects expose status, headers, response body, and request metadata where the target runtime supports it. When a request times out, the call fails with a `*sdk.TimeoutError`, which `errors.As` finds. That covers a timeout the SDK set (`option.WithRequestTimeout`, a configured timeout, or the bound on reading a response body), whose length is its `Duration`, and a timeout the transport reports (connecting, the TLS handshake, or the default HTTP client's 10-minute wait for response headers), whose `Duration` is zero. It unwraps to the failure the timeout caused, so `errors.Is(err, context.DeadlineExceeded)` still matches, as does an `errors.As` to the transport's `*url.Error` when the transport is what failed (a type assertion on the returned error no longer finds it); `TimeoutError` is itself a `net.Error` whose `Timeout()` is true. A cancellation or deadline of your own `context.Context` is returned as the context's error, not as a `TimeoutError`.

```go
registry, err := client.Registry.ListAllAPIDocuments(context.Background())
if err != nil {
	var apiErr *sdk.Error
	if errors.As(err, &apiErr) {
		fmt.Println(apiErr.StatusCode, apiErr.JSON.RawJSON())
	}
	panic(err)
}

// imports: "context", "errors", "fmt", sdk "github.com/scalar/scalar-go"
```

## Requirements

- Go 1.22 or newer

## Reference files

- [README.md](../../../README.md) — full feature tour: client options, request options, retries and timeouts, raw responses, undocumented requests, logging.
- [api.md](../../../api.md) — complete catalogue of every operation with request and response types.
