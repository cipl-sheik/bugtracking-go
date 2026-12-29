package crosstest

import (
	"context"
	"log/slog"
	"testing"

	"github.com/cipl-sheik/bugtracking-go/internal/bugtracktest"
	bugtracklogrus "github.com/cipl-sheik/bugtracking-go/logrus"
	bugtrackslog "github.com/cipl-sheik/bugtracking-go/slog"
	bugtrackzap "github.com/cipl-sheik/bugtracking-go/zap"
	"github.com/sirupsen/logrus"
	"go.uber.org/zap"
)

type noopContextKey struct{}

func TestLogrusLogHookLinksOTelTrace(t *testing.T) {
	t.Parallel()
	bugtracktest.Run(t, func(t *testing.T, f *bugtracktest.Fixture) {
		otelCtx, traceID, spanID := fixedOTelContext()

		logger := logrus.New()
		logger.AddHook(bugtracklogrus.NewLogHook(f.NewContext(context.Background()), []logrus.Level{logrus.InfoLevel}))
		logger.WithContext(context.WithValue(otelCtx, noopContextKey{}, "noop")).Info("logrus linked log")

		f.Flush()
		requireLinked(t, f, linkedLogEvent(traceID, spanID, "logrus linked log"))
	}, otelOpts()...)
}

func TestSlogLinksOTelTrace(t *testing.T) {
	t.Parallel()
	bugtracktest.Run(t, func(t *testing.T, f *bugtracktest.Fixture) {
		otelCtx, traceID, spanID := fixedOTelContext()

		baseCtx := f.NewContext(context.Background())
		handler := bugtrackslog.Option{}.NewBugTrackHandler(baseCtx)
		logger := slog.New(handler)
		logger.InfoContext(f.NewContext(otelCtx), "slog linked log")

		f.Flush()
		requireLinked(t, f, linkedLogEvent(traceID, spanID, "slog linked log"))
	}, otelOpts()...)
}

func TestZapLinksOTelTrace(t *testing.T) {
	t.Parallel()
	bugtracktest.Run(t, func(t *testing.T, f *bugtracktest.Fixture) {
		otelCtx, traceID, spanID := fixedOTelContext()

		logger := zap.New(bugtrackzap.NewBugTrackCore(f.NewContext(otelCtx), bugtrackzap.Option{}))
		logger.Info("zap linked log")

		f.Flush()
		requireLinked(t, f, linkedLogEvent(traceID, spanID, "zap linked log"))
	}, otelOpts()...)
}
