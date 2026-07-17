package command

import (
	"context"
	"fmt"
	"notification/internal/config"
	"notification/internal/consumers/sms_consumer"
	"notification/internal/factories/sms_resolver"
	"notification/internal/repositories"
	"notification/internal/tasks"
	"notification/pkg/asynq"
	"notification/pkg/postgres"

	log "notification/pkg/logger"
	"notification/pkg/logger/arvanlog"

	"github.com/spf13/cobra"
)

type Consumer struct {
	express bool
	Normal  bool
	logger  log.Logger
}

func (cmd Consumer) Command(ctx context.Context, cfg *config.Config) *cobra.Command {
	cmd.logger = arvanlog.NewStdOutLogger(cfg.LogLevel, "notification:consumer:command")

	consumerCmd := &cobra.Command{
		Use:   "consumer",
		Short: "run consumer",
		Run: func(_ *cobra.Command, _ []string) {
			cmd.main(ctx, cfg)
		},
	}

	consumerCmd.Flags().BoolVarP(&cmd.express, "express", "", false, "Run express consumer")
	consumerCmd.Flags().BoolVarP(&cmd.Normal, "normal", "", false, "Run normal consumer")

	return consumerCmd
}
func (cmd Consumer) main(ctx context.Context, cfg *config.Config) {
	if cmd.express {
		cmd.ExpressConsumer(ctx, cfg)
	}
	if cmd.Normal {
		cmd.NormalConsumer(ctx, cfg)
	}
}

func (cmd Consumer) ExpressConsumer(ctx context.Context, cfg *config.Config) {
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

	smsRepository := repositories.NewSmsRepository(gormDB)
	clientRepository := repositories.NewClientRepository(gormDB)
	logger := arvanlog.NewStdOutLogger(cfg.LogLevel, "notification:sms:provider-resolver")
	resolver := sms_resolver.NewResolver(cfg.SMSProvider, cfg.AppEnv, logger)

	logger = arvanlog.NewStdOutLogger(cfg.LogLevel, "notification:consumer:sms:express")
	highConsumer := sms_consumer.New(cfg.SMSProvider, logger, smsRepository, clientRepository, gormDB, resolver)

	logger = arvanlog.NewStdOutLogger(cfg.LogLevel, "notification:sms:asynq-express")
	server := asynq.NewServer(
		logger, cfg.Database.Redis,
		cfg.SmsConsumer.AsynqHighWorkerCount,
		map[string]int{"default": 10},
	)

	logger = arvanlog.NewStdOutLogger(cfg.LogLevel, "notification:sms:express-worker")
	worker := tasks.NewWorker(server, highConsumer, logger)
	if err := worker.StartWorker("express"); err != nil {
		cmd.logger.Error(err)
		return
	}
}

func (cmd Consumer) NormalConsumer(ctx context.Context, cfg *config.Config) {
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

	smsRepository := repositories.NewSmsRepository(gormDB)
	clientRepository := repositories.NewClientRepository(gormDB)
	logger := arvanlog.NewStdOutLogger(cfg.LogLevel, "notification:sms:provider-resolver")
	resolver := sms_resolver.NewResolver(cfg.SMSProvider, cfg.AppEnv, logger)

	logger = arvanlog.NewStdOutLogger(cfg.LogLevel, "notification:consumer:sms:normal")
	highConsumer := sms_consumer.New(cfg.SMSProvider, logger, smsRepository, clientRepository, gormDB, resolver)

	logger = arvanlog.NewStdOutLogger(cfg.LogLevel, "notification:sms:asynq-normal-server")
	server := asynq.NewServer(
		logger,
		cfg.Database.Redis,
		cfg.SmsConsumer.AsynqLowWorkerCount,
		map[string]int{"high": 10, "low": 2},
	)

	logger = arvanlog.NewStdOutLogger(cfg.LogLevel, "notification:sms:normal-worker")
	worker := tasks.NewWorker(server, highConsumer, logger)
	if err := worker.StartWorker("normal"); err != nil {
		cmd.logger.Error(err)
		return
	}
}
