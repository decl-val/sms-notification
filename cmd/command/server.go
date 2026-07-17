package command

import (
	"context"
	"fmt"
	"notification/internal/api/rest"
	health_handler "notification/internal/api/rest/handlers/health"
	template_handler "notification/internal/api/rest/handlers/template"
	"notification/internal/api/rest/middleware"
	"notification/internal/api/rest/transformer"
	"notification/internal/config"
	"notification/internal/repositories"
	clientservice "notification/internal/services/client"
	health_service "notification/internal/services/health"
	sms_service "notification/internal/services/sms"
	template_service "notification/internal/services/template"
	"notification/internal/tasks"
	"notification/pkg/asynq"

	log "notification/pkg/logger"
	"notification/pkg/logger/arvanlog"
	"notification/pkg/postgres"
	response_formatter "notification/pkg/response_formatter"

	"github.com/spf13/cobra"
)

type Server struct {
	logger log.Logger
}

func (cmd Server) Command(ctx context.Context, cfg *config.Config) *cobra.Command {
	cmd.logger = arvanlog.NewStdOutLogger(cfg.LogLevel, "notification:server:command")

	return &cobra.Command{
		Use:   "server",
		Short: "run setting server",
		Run: func(_ *cobra.Command, _ []string) {
			cmd.main(ctx, cfg)
		},
	}
}

func (cmd Server) main(ctx context.Context, cfg *config.Config) {
	db, err := postgres.NewClient(ctx, &cfg.Database.Postgres)
	if err != nil {
		cmd.logger.Fatal("failed to connect to postgres database", log.J{"error": err.Error()})
		return
	}
	gormDB, err := postgres.NewGormWithInstance(db, cfg.AppDebug)
	if err != nil {
		cmd.logger.Fatal("failed to connect to postgres database", log.J{"error": err.Error()})
		return
	}

	err = postgres.Migrate(db)
	if err != nil {
		cmd.logger.Fatal(fmt.Errorf("postgres migration failed: %w", err))
	}

	smsRepo := repositories.NewSmsRepository(gormDB)
	templateRepo := repositories.NewTemplateRepository(gormDB)
	providerRepo := repositories.NewProviderRepository(gormDB)
	clientRepo := repositories.NewClientRepository(gormDB)

	clientService := clientservice.New(clientRepo)
	smsService := sms_service.New(smsRepo)

	asynqClient := asynq.NewClient(cfg.Database.Redis)
	queue := tasks.NewBus(asynqClient, cfg.SmsConsumer.AsynqHighMaxRetry, cfg.SmsConsumer.AsynqTimeoutSeconds)
	logger := arvanlog.NewStdOutLogger(cfg.LogLevel, "notification:api:service:template-service")
	templateService := template_service.New(clientRepo, smsRepo, templateRepo, queue, providerRepo, cfg.MessagesTTL, logger)

	templateTransformer := transformer.NewTemplateTransformer()

	logger = arvanlog.NewStdOutLogger(cfg.LogLevel, "notification::api:response-formatter-pkg")
	responseFormatter := response_formatter.NewResponseFormatter(logger)
	templateHandler := template_handler.New(templateService, responseFormatter, templateTransformer)
	healthHandler := health_handler.NewHealthHandler(health_service.New())

	internalMiddleware := middleware.NewInternalMiddleware(clientService)
	throttleMiddleware := middleware.NewThrottleMiddleware(smsService, cfg.Throttle, responseFormatter)

	logger = arvanlog.NewStdOutLogger(cfg.LogLevel, "notification:api:server")
	server := rest.New(logger, cfg.TrustedProxies)
	server.SetupMonitoringRoutes(healthHandler)
	server.SetupAPIRoutes(
		templateHandler,
		internalMiddleware,
		throttleMiddleware,
	)
	if err := server.Serve(ctx, fmt.Sprintf("%s:%d", cfg.HTTP.Host, cfg.HTTP.Port)); err != nil {
		cmd.logger.Fatal(err)
	}
}
