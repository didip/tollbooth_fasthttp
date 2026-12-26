## tollbooth_fasthttp

[Fasthttp](https://github.com/valyala/fasthttp) middleware for rate limiting HTTP requests.

Requires [tollbooth](https://github.com/didip/tollbooth) v9 and Go 1.25 or newer.

Requests are converted with `fasthttpadaptor` and limited by `tollbooth.LimitByRequest`, so every tollbooth limiter setting works the same as with `net/http`. Context values are not supported, because fasthttp requests have no `context.Context` values.

## Five Minutes Tutorial

```go
package main

import (
	"github.com/didip/tollbooth/v9"
	"github.com/didip/tollbooth/v9/limiter"
	"github.com/didip/tollbooth_fasthttp"
	"github.com/valyala/fasthttp"
)

func main() {
	requestHandler := func(ctx *fasthttp.RequestCtx) {
		switch string(ctx.Path()) {
		case "/hello":
			helloHandler(ctx)
		default:
			ctx.Error("Unsupported path", fasthttp.StatusNotFound)
		}
	}

	// Create a limiter that allows 1 request per second.
	lmt := tollbooth.NewLimiter(1, nil)

	// Pick how to find the client IP address. Defaults to RemoteAddr.
	lmt.SetIPLookup(limiter.IPLookup{
		Name:           "X-Real-IP",
		IndexFromRight: 0,
	})

	fasthttp.ListenAndServe(":4444", tollbooth_fasthttp.LimitHandler(requestHandler, lmt))
}

func helloHandler(ctx *fasthttp.RequestCtx) {
	ctx.SetStatusCode(fasthttp.StatusOK)
	ctx.SetBody([]byte("Hello, World!"))
}
```
