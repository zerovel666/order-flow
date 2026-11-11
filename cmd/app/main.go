package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"order-flow/internal/api"
	"order-flow/internal/app"
	"order-flow/internal/config"
	"order-flow/internal/db"
	"order-flow/migration"

	"github.com/jackc/pgx/v5/stdlib"
)

// @title OrderFlow API
// @version 1.0
// @BasePath /
//
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Введите: Bearer <токен>
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	fmt.Println("Order-flow service is starting")

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// Загрузка фонового процесса
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Открытие пула коннекшенов PGSQL
	pool, err := db.OpenPool(ctx, cfg.DSN())
	if err != nil {
		return fmt.Errorf("open db pool: %w", err)
	}
	defer pool.Close()

	// Открытие пула коннекшенов REDIS
	redisClient, err := db.NewRedisClient(ctx, cfg)
	if err != nil {
		return fmt.Errorf("open redis: %w", err)
	}
	defer redisClient.Close()

	// Запуск миграций
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer sqlDB.Close()

	if err := migration.RunMigrations(ctx, sqlDB); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}

	application := app.App{
		Ctx:         ctx,
		Logger:      log.Default(),
		TxManager:   db.NewTxManager(pool),
		RedisClient: redisClient,
	}

	// Подключение апишек и регистрация зависимостей
	if err := api.HandleRequest(&application); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}

	return nil
}
