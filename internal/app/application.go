package app

import (
	"context"
	"log"
	"net/http"
	"time"

	"protein-crystal-screening-yq/internal/config"
	"protein-crystal-screening-yq/internal/jobs"
	"protein-crystal-screening-yq/internal/service"
	transport "protein-crystal-screening-yq/internal/transport/http"
)

type Application struct {
	Config  config.Config
	Runtime *service.Runtime
	Handler http.Handler
}

func New(cfg config.Config) *Application {
	runtime := service.NewRuntime(service.Policy{
		MinimumPurity:        cfg.MinPurity,
		MaximumAggregation:   cfg.MaxAggregation,
		MinimumStability:     cfg.MinStability,
		MinimumCrystalSize:   20,
		MinimumIntegrity:     0.62,
		MinimumBirefringence: 0.25,
		MinimumConfidence:    0.58,
		MinimumCrystalScore:  cfg.MinCrystalScore,
		MaximumResolution:    cfg.MinResolution,
		MinimumCompleteness:  cfg.MinCompleteness,
		MinimumSignal:        cfg.MinSignal,
	})
	return &Application{
		Config:  cfg,
		Runtime: runtime,
		Handler: transport.NewRouter(runtime),
	}
}

func (application *Application) RunBackground(ctx context.Context) {
	reminder := jobs.NewReminder(application.Runtime, application.Config.ReminderEvery, log.Default())
	go reminder.Run(ctx)
}

func (application *Application) Shutdown(wait time.Duration) {
	if wait <= 0 {
		return
	}
	time.Sleep(wait)
}
