package cmd

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/nikogura/terraform-monitor/pkg/config"
	"github.com/nikogura/terraform-monitor/pkg/drift"
	"github.com/nikogura/terraform-monitor/pkg/executor"
	"github.com/nikogura/terraform-monitor/pkg/monitor"
	"github.com/nikogura/terraform-monitor/pkg/server"
)

const shutdownGracePeriod = 10 * time.Second

// serveCmd starts the drift monitor service.
//
//nolint:gochecknoglobals // Cobra boilerplate
var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the drift monitoring service.",
	Long: `Start the terraform drift monitoring service. This runs terraform plan
on a schedule against configured directories, exposes Prometheus metrics,
and logs results as structured JSON.`,
	RunE: runServe,
}

//nolint:gochecknoinits // Cobra boilerplate
func init() {
	rootCmd.AddCommand(serveCmd)
}

func runServe(_ *cobra.Command, _ []string) (err error) {
	var cfg config.Config

	cfg, err = config.LoadConfig(configFile)
	if err != nil {
		return err
	}

	logger := buildLogger(cfg.LogLevel)
	slogAdapter := &slogLoggerAdapter{logger: logger}

	exec := executor.NewDirectExecutor(
		cfg.TerraformBinDir,
		cfg.DefaultTerraformVersion,
		cfg.PlanTimeout,
		slogAdapter,
	)

	mon := monitor.NewDriftMonitor(cfg, exec, slogAdapter)
	mon.OnResult(buildLogHandler(logger))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	err = mon.Start(ctx)
	if err != nil {
		return err
	}

	srv := server.NewServer(cfg.ListenAddr)

	errCh := make(chan error, 1)

	go func() {
		logger.Info("starting HTTP server", slog.String("addr", cfg.ListenAddr))

		errCh <- srv.Start()
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		logger.Info("received signal, shutting down", slog.String("signal", sig.String()))
	case srvErr := <-errCh:
		if srvErr != nil {
			logger.Error("server error", slog.String("error", srvErr.Error()))
		}
	}

	mon.Stop()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), shutdownGracePeriod)
	defer shutdownCancel()

	err = srv.Shutdown(shutdownCtx)

	return err
}

func buildLogger(level string) (logger *slog.Logger) {
	var logLevel slog.Level

	switch level {
	case "debug":
		logLevel = slog.LevelDebug
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	})

	logger = slog.New(handler)

	return logger
}

func buildLogHandler(logger *slog.Logger) (handler monitor.ResultHandler) {
	handler = func(result drift.DriftResult) {
		logger.Info("drift check complete",
			slog.String("project", result.Project.Name),
			slog.String("dir", result.Project.Dir),
			slog.String("workspace", result.Project.Workspace),
			slog.String("outcome", result.Outcome.String()),
			slog.Int("add", result.AddCount),
			slog.Int("change", result.ChangeCount),
			slog.Int("destroy", result.DestroyCount),
			slog.Int("resources", result.ResourceCount()),
			slog.Duration("duration", result.Duration),
			slog.String("error", result.Error),
		)
	}

	return handler
}

// slogLoggerAdapter adapts slog.Logger to the executor.Logger interface.
type slogLoggerAdapter struct {
	logger *slog.Logger
}

func (a *slogLoggerAdapter) Debugf(format string, args ...any) {
	a.logger.Debug(format, toSlogArgs(args)...)
}

func (a *slogLoggerAdapter) Infof(format string, args ...any) {
	a.logger.Info(format, toSlogArgs(args)...)
}

func (a *slogLoggerAdapter) Warnf(format string, args ...any) {
	a.logger.Warn(format, toSlogArgs(args)...)
}

func (a *slogLoggerAdapter) Errf(format string, args ...any) {
	a.logger.Error(format, toSlogArgs(args)...)
}

func toSlogArgs(args []any) (slogArgs []any) {
	slogArgs = args

	return slogArgs
}
