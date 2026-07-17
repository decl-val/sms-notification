package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	log "notification/pkg/logger"

	"github.com/golang-migrate/migrate"
	migratePostgres "github.com/golang-migrate/migrate/database/postgres"
	_ "github.com/golang-migrate/migrate/source/file"
	_ "github.com/lib/pq"
	gormPostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewClient(ctx context.Context, cfg *Config) (*sql.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		cfg.Host, cfg.Port, cfg.Username, cfg.Password, cfg.DatabaseName)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}

	return db, nil
}

func NewGormWithInstance(db *sql.DB, debug bool) (*gorm.DB, error) {
	cfg := gorm.Config{}
	if debug {
		cfg.Logger = logger.Default.LogMode(logger.Info)
	} else {
		cfg.Logger = logger.Default.LogMode(logger.Silent)
	}
	gormDB, err := gorm.Open(gormPostgres.New(gormPostgres.Config{
		Conn: db,
	}), &cfg)
	return gormDB, err
}

func Migrate(db *sql.DB) error {
	driver, err := migratePostgres.WithInstance(db, &migratePostgres.Config{})
	if err != nil {
		return fmt.Errorf("migration driver failed: %w", err)
	}

	f := "file://migrations"
	m, err := migrate.NewWithDatabaseInstance(f, "postgres", driver)
	if err != nil {
		return fmt.Errorf("failed to init migration: %w", err)
	}
	m.Log = MigrateLogger{}
	log.Info("migration starting", nil)
	start := time.Now()
	if err := m.Up(); err != nil {
		if err != migrate.ErrNoChange {
			return fmt.Errorf("migration failed: %w", err)
		}
		log.Info("migration no change", log.J{
			"duration": time.Since(start).Seconds(),
		})
		return nil
	}
	log.Info("migration successful", log.J{
		"duration": time.Since(start).Seconds(),
	})
	return nil
}

type MigrateLogger struct {
}

func (m MigrateLogger) Printf(format string, v ...interface{}) {
	log.Info("migration", log.J{
		"message": fmt.Sprintf(format, v...),
	})
}

func (m MigrateLogger) Verbose() bool {
	return true
}
