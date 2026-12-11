package platform

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/piresc/gokit/tracing"
	"go.opentelemetry.io/otel/trace"
)

// TestHTTPClient_SendsTraceHeaders checks that a call made under a span
// carries that trace to the upstream in a W3C traceparent header, so the
// callee's spans join the caller's trace.
func TestHTTPClient_SendsTraceHeaders(t *testing.T) {
	var traceparent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		traceparent = r.Header.Get("traceparent")
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(srv.Close)

	// The stdout exporter only writes when spans are flushed; nothing is
	// flushed here, so the test stays quiet.
	tracer, err := tracing.NewTracer(&tracing.Config{
		Enabled:     true,
		ServiceName: "test",
		SampleRate:  1,
		Exporter:    tracing.ExporterStdout,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !tracer.IsEnabled() {
		t.Fatal("want an enabled OTel tracer")
	}

	ctx, end := tracer.StartSegment(context.Background(), "caller")
	defer end()
	traceID := trace.SpanContextFromContext(ctx).TraceID().String()

	c := newHTTPClient("price", HTTPClientSettings{BaseURL: srv.URL}, tracer)
	if err := c.GetJSON(ctx, "/prices/quotes", nil); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(traceparent, traceID) {
		t.Fatalf("traceparent %q does not carry the caller's trace %s", traceparent, traceID)
	}
}
