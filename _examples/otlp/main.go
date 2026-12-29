// This example demonstrates two ways to set up OpenTelemetry tracing with BugTrack.
//
// setupTracerProviderWithBugTrack exports spans directly to BugTrack using
// bugtrackotlp.NewTraceExporter.
//
// setupTracerProviderWithCollector exports spans to a standard OpenTelemetry
// Collector using otlptracehttp.New.
//
// To link BugTrack errors, register bugtrackotel.NewOtelIntegration in
// bugtrack.Init.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/cipl-sheik/bugtracking-go"
	bugtrackotel "github.com/cipl-sheik/bugtracking-go/otel"
	bugtrackotlp "github.com/cipl-sheik/bugtracking-go/otel/otlp"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func main() {
	dsn := os.Getenv("BUGTRACK_DSN")
	if err := bugtrack.Init(bugtrack.ClientOptions{
		Dsn:              dsn,
		TracesSampleRate: new(1.0),
		Integrations: func(integrations []bugtrack.Integration) []bugtrack.Integration {
			return append(integrations, bugtrackotel.NewOtelIntegration())
		},
	}); err != nil {
		log.Fatalf("bugtrack.Init: %v", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		bugtrack.Flush(ctx)
	}()

	ctx := context.Background()
	// Direct-to-BugTrack setup:
	tp, err := setupTracerProviderWithBugTrack(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	// When exporting through a collector, keep the same BugTrack initialization above
	// and switch only the TracerProvider setup:
	//
	// tp, err := setupTracerProviderWithCollector(ctx)
	// ...
	defer func() {
		if err := tp.Shutdown(ctx); err != nil {
			log.Printf("TracerProvider.Shutdown: %v", err)
		}
	}()

	otel.SetTracerProvider(tp)

	mux := http.NewServeMux()
	mux.HandleFunc("/demo", func(w http.ResponseWriter, r *http.Request) {
		ctx, span := otel.Tracer("example-service").Start(r.Context(), "GET /demo")
		defer span.End()

		bugtrack.CaptureError(ctx, errors.New("demo handler failure"))

		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("captured an error and linked it to the active trace\n"))
	})

	fmt.Println("Send a request to http://localhost:8080/demo to generate one trace and one linked error.")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

// setupTracerProviderWithBugTrack sends spans directly to BugTrack's OTLP endpoint.
func setupTracerProviderWithBugTrack(ctx context.Context, dsn string) (*sdktrace.TracerProvider, error) {
	exporter, err := bugtrackotlp.NewTraceExporter(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("bugtrackotlp.NewTraceExporter: %w", err)
	}

	return sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
	), nil
}
