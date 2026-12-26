// Package tollbooth_fasthttp provides rate-limiting middleware for fasthttp.
package tollbooth_fasthttp

import (
	"net/http"

	"github.com/didip/tollbooth/v9"
	"github.com/didip/tollbooth/v9/limiter"
	"github.com/valyala/fasthttp"
	"github.com/valyala/fasthttp/fasthttpadaptor"
)

// LimitHandler wraps handler so that requests are rate-limited with lmt.
//
// The request and response writer passed to the limiter's OnLimitReached
// function are only valid until that function returns.
func LimitHandler(handler fasthttp.RequestHandler, lmt *limiter.Limiter) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		var r http.Request
		if err := fasthttpadaptor.ConvertRequest(ctx, &r, true); err != nil {
			ctx.Error(fasthttp.StatusMessage(fasthttp.StatusBadRequest), fasthttp.StatusBadRequest)
			return
		}

		w := &responseWriter{ctx: ctx, header: make(http.Header)}
		httpError := tollbooth.LimitByRequest(lmt, w, &r)
		if httpError == nil {
			w.copyHeader()
			handler(ctx)
			return
		}

		lmt.ExecOnLimitReached(w, &r)
		if lmt.GetOverrideDefaultResponseWriter() {
			w.copyHeader()
			return
		}
		w.Header().Set("Content-Type", lmt.GetMessageContentType())
		w.WriteHeader(httpError.StatusCode)
		w.Write([]byte(httpError.Message))
	}
}

type responseWriter struct {
	ctx         *fasthttp.RequestCtx
	header      http.Header
	wroteHeader bool
}

func (w *responseWriter) Header() http.Header {
	return w.header
}

func (w *responseWriter) WriteHeader(statusCode int) {
	if w.wroteHeader {
		return
	}
	w.wroteHeader = true
	w.copyHeader()
	w.ctx.SetStatusCode(statusCode)
}

func (w *responseWriter) Write(b []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.ctx.Write(b)
}

func (w *responseWriter) copyHeader() {
	for key, values := range w.header {
		w.ctx.Response.Header.Del(key)
		for _, value := range values {
			w.ctx.Response.Header.Add(key, value)
		}
	}
}
