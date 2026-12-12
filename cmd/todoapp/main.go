package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	core_logger "github.com/AzhigovAli/go-todoapp/internal/core/logger"
	core_pgx_pool "github.com/AzhigovAli/go-todoapp/internal/core/repository/postgres/pool/pgx"
	core_http_middleware "github.com/AzhigovAli/go-todoapp/internal/core/transport/http/middleware"
	core_http_server "github.com/AzhigovAli/go-todoapp/internal/core/transport/http/server"
	tasks_postgres_repository "github.com/AzhigovAli/go-todoapp/internal/features/tasks/repository/postgres"
	tasks_service "github.com/AzhigovAli/go-todoapp/internal/features/tasks/service"
	tasks_transport "github.com/AzhigovAli/go-todoapp/internal/features/tasks/transport/http"
	users_postgres_repository "github.com/AzhigovAli/go-todoapp/internal/features/users/repository/postgres"
	users_service "github.com/AzhigovAli/go-todoapp/internal/features/users/service"
	users_transport_http "github.com/AzhigovAli/go-todoapp/internal/features/users/transport/http"
	"go.uber.org/zap"

	_ "github.com/AzhigovAli/go-todoapp/docs"
)

// @title       Golang ToDo API
// @version     1.0
// @description ToDo Application REST API
// @host        127.0.0.1:8080
// @BasePath    /api/v1

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	logger, err := core_logger.NewLogger(core_logger.NewConfigMust())

	if err != nil {
		fmt.Println("failed to init application logger:", err)
		os.Exit(1)
	}
	defer logger.Close()

	logger.Debug("initializing postgres pool...")
	pool, err := core_pgx_pool.NewConnectionPool(ctx, core_pgx_pool.NewConfigMust())
	if err != nil {
		logger.Fatal("failed to init postgres pool", zap.Error(err))
	}
	defer pool.Close()

	logger.Debug("initializing feature", zap.String("feature", "users"))
	usersRepository := users_postgres_repository.NewUsersRepository(pool)
	usersService := users_service.NewUsersService(usersRepository)
	usersTransportHTTP := users_transport_http.NewUsersHTTPHandler(usersService)

	logger.Debug("initializing feature", zap.String("feature", "tasks"))
	tasksRepository := tasks_postgres_repository.NewTasksRepository(pool)
	tasksService := tasks_service.NewTasksService(tasksRepository)
	tasksTransportHTTP := tasks_transport.NewTasksHTTPHandler(tasksService)

	logger.Debug("initializing HTTP server")
	httpConfig := core_http_server.NewConfigMust()
	httpServer := core_http_server.NewHTTPServer(
		httpConfig,
		logger,
		core_http_middleware.CORS(httpConfig.AllowedOrigins),
		core_http_middleware.RequestID(),
		core_http_middleware.Logger(logger),
		core_http_middleware.Trace(),
		core_http_middleware.Panic(),
	)
	apiVersionRouter := core_http_server.NewAPIVersionRouter(core_http_server.ApiVersion1)
	apiVersionRouter.RegisterRoutes(usersTransportHTTP.Routes()...)
	apiVersionRouter.RegisterRoutes(tasksTransportHTTP.Routes()...)
	httpServer.RegisterAPIRouters(apiVersionRouter)
	httpServer.RegisterSwagger()

	if err := httpServer.Run(ctx); err != nil {
		logger.Error("failed to start HTTP server", zap.Error(err))
	}
}
