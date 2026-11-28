package telemetry

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.opentelemetry.io/otel"
)

func TestInitTracingAcceptsEndpointURL(t *testing.T) {
	paths := make(chan string, 2)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths <- r.URL.Path
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	for _, endpoint := range []string{srv.URL, srv.URL + "/v1/traces", srv.Listener.Addr().String()} {
		t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", endpoint)
		t.Setenv("OTEL_EXPORTER_OTLP_INSECURE", "true")
		shutdown, err := InitTracing(context.Background(), "test-service")
		if err != nil {
			t.Fatalf("InitTracing(%q): %v", endpoint, err)
		}
		_, span := otel.Tracer("test").Start(context.Background(), "test-span")
		span.End()
		shutdown()

		select {
		case path := <-paths:
			if path != "/v1/traces" {
				t.Fatalf("path = %q, want /v1/traces", path)
			}
		default:
			t.Fatalf("no trace export for endpoint %q", endpoint)
		}
	}
}
