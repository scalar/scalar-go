# Scalar

This library provides convenient access to the Scalar REST API from Go.

The full API of this library can be found in [api.md](./api.md).

<br />

## Contents

- [Installation](#installation)
- [Usage](#usage)
- [API Reference](./api.md)
- [Authentication](#authentication)
- [Errors](#errors)
- [Client Options](#client-options)
- [Request Options](#request-options)
- [Retries and Timeouts](#retries-and-timeouts)
- [Raw responses](#raw-responses)
- [Undocumented requests](#undocumented-requests)
- [Helpers](#helpers)
- [Logging](#logging)
- [Requirements](#requirements)

<br />

## Installation

```sh
go get github.com/scalar/scalar-go
```

<br />

## Usage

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

The examples in the following sections assume a `client` configured as shown above.

See the [API reference](./api.md) for every available operation.

<br />

## Authentication

Pass credentials to the generated client constructor. Environment variables are read automatically when supported by the target runtime.

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `option.WithBearerAuth` | `func(string) option.RequestOption` | - | Credential for the BearerAuth client option. Defaults to BEARER_AUTH. |
| `option.WithOAuth2` | `func(string) option.RequestOption` | - | Credential for the OAuth2 client option. Defaults to SCALAR_OAUTH_TOKEN. |

Declared schemes:

- `BearerAuth` bearer token
- `OAuth2` OAuth2/OpenID Connect

<br />

## Errors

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

Documented error statuses: `400`, `401`, `403`, `404`, `422`, `500`.

<br />

## Client Options

Configure the generated client by setting any of these options when you create it.

```go
client := sdk.NewClient(
	option.WithBaseURL("https://api.example.com"),
	option.WithMaxRetries(2),
	option.WithRequestTimeout(60*time.Second),
)

// imports: sdk "github.com/scalar/scalar-go", "github.com/scalar/scalar-go/option", "time"
```

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `option.WithBearerAuth` | `func(string) option.RequestOption` | `os.Getenv("BEARER_AUTH")` | Credential for the BearerAuth client option. |
| `option.WithOAuth2` | `func(string) option.RequestOption` | `os.Getenv("SCALAR_OAUTH_TOKEN")` | Credential for the OAuth2 client option. |
| `option.WithEnvironmentProduction` | `func() option.RequestOption` | - | Select the production API environment. |
| `option.WithBaseURL` | `func(string) option.RequestOption` | `os.Getenv("SCALAR_BASE_URL")` | Override the default API base URL. |
| `option.WithRequestTimeout` | `func(time.Duration) option.RequestOption` | - | Maximum time to wait for each request attempt. |
| `option.WithMaxRetries` | `func(int) option.RequestOption` | `2` | Number of retries for temporary failures. |
| `option.WithHTTPClient` | `func(option.HTTPClient) option.RequestOption` | - | Custom HTTP client or transport implementation. |

<br />

## Request Options

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `option.WithHeader` | `func(string, string) option.RequestOption` | - | Set a per-request header. |
| `option.WithQuery` | `func(string, string) option.RequestOption` | - | Set a per-request query parameter. |
| `option.WithRequestBody` | `func(string, any) option.RequestOption` | - | Override the serialized request body and content type. |
| `option.WithResponseInto` | `func(**http.Response) option.RequestOption` | - | Capture the raw HTTP response. |
| `option.WithResponseBodyInto` | `func(any) option.RequestOption` | - | Override the response deserialization target. |

<br />

## Retries and Timeouts

Generated clients support request timeouts and retry temporary failures such as network errors, 408, 409, 429, and 5xx responses. Retry delays honor `Retry-After` headers when present. Tune the retry and timeout client options shown above, or override them per request.

<br />

## Raw responses

Pass `option.WithResponseInto` to capture the `*http.Response` a call received, alongside the value it returns:

```go
var httpResponse *http.Response
registry, err := client.Registry.ListAllAPIDocuments(context.Background(), option.WithResponseInto(&httpResponse))
if err != nil {
	panic(err)
}

fmt.Println(registry)
fmt.Println(httpResponse.StatusCode, httpResponse.Header)

// imports: "context", "fmt", "github.com/scalar/scalar-go/option", "net/http"
```

The response body has already been read into the returned value. To decode it into a type of your own instead, pass `option.WithResponseBodyInto(&dst)`.

<br />

## Undocumented requests

For an endpoint the SDK has no method for, call the client’s `Get`, `Post`, `Put`, `Patch` or `Delete`, or `Execute` with any method, with a path relative to the base URL. A params value that is not one of the SDK’s params types is sent as a JSON body, and the response is decoded into the value you point at:

```go
var result map[string]any
err := client.Post(context.TODO(), "/undocumented/endpoint", map[string]any{"name": "value"}, &result)
if err != nil {
	panic(err)
}
fmt.Println(result)

// imports: "context", "fmt"
```

These calls go through the client’s authentication, retries and timeouts like any generated method. To send what the document does not describe on a generated call, pass request options to it: `option.WithJSONSet(key, value)` sets a property of the JSON body, `option.WithQuery(key, value)` a query parameter, and `option.WithHeader(key, value)` a header.

<br />

## Helpers

- Use the generated `F`, `Null`, `Raw`, `Int`, `String`, `Float`, `Bool`, and `FileParam` helpers when setting optional params.

<br />

## Logging

- Wrap the HTTP client with `option.WithMiddleware(...)` to add request logging or tracing.

<br />

## Requirements

- Go 1.22 or newer

Powered by Scalar.
