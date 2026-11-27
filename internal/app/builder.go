package app

import (
	"context"
	"log"
	"order-flow/internal/api/order_v1"
	"order-flow/internal/api/product_v1"
	"order-flow/internal/api/user_v1"
	"order-flow/internal/db"
	orderRepo "order-flow/internal/modules/order/repository"
	orderService "order-flow/internal/modules/order/service"
	productRepo "order-flow/internal/modules/product/repository"
	productService "order-flow/internal/modules/product/service"
	userRepo "order-flow/internal/modules/user/repository"
	userService "order-flow/internal/modules/user/service"

	"github.com/redis/go-redis/v9"
)

type App struct {
	Ctx         context.Context
	Logger      *log.Logger
	TxManager   *db.TxManager
	RedisClient *redis.Client

	UserRepo    *userRepo.UserRepository
	UserService *userService.UserService
	UserHandler *user_v1.UserHandler

	ProductRepo    *productRepo.ProductRepository
	ProductService *productService.ProductService
	ProductHandler *product_v1.ProductHandler

	OrderRepo    *orderRepo.OrderRepository
	OrderService *orderService.OrderService
	OrderHandler *order_v1.OrderHandler

	IdempotencyRecordRepo *orderRepo.IdempotencyRecordRepository
}

func (a *App) CompositeRoot() {
	a.buildUserHandle()
	a.buildProductHandle()
	a.buildOrderHandle()
}

func (a *App) buildUserHandle() *App {
	userRepo := userRepo.NewUserRepository(a.TxManager)
	userService := userService.NewUserService(userRepo)
	userHandler := user_v1.NewUserHandler(userService)

	a.UserRepo = userRepo
	a.UserService = userService
	a.UserHandler = userHandler

	return a
}

func (a *App) buildProductHandle() *App {
	productRepo := productRepo.NewProductRepository(a.TxManager)
	productService := productService.NewProductService(productRepo)
	productHandler := product_v1.NewProductHandler(productService)

	a.ProductRepo = productRepo
	a.ProductService = productService
	a.ProductHandler = productHandler

	return a
}

func (a *App) buildOrderHandle() *App {
	idempotencyRecordRepo := orderRepo.NewIdempotencyRecordRepository(a.TxManager)

	orderRepo := orderRepo.NewOrderRepository(a.TxManager)
	orderService := orderService.NewOrderService(orderRepo, a.ProductRepo, idempotencyRecordRepo)
	orderHandler := order_v1.NewOrderHandler(orderService)

	a.OrderRepo = orderRepo
	a.OrderService = orderService
	a.OrderHandler = orderHandler
	a.IdempotencyRecordRepo = idempotencyRecordRepo

	return a
}
