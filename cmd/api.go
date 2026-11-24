package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/hoangichtran1-sys/go-todo-app/internal/auth"
	"github.com/hoangichtran1-sys/go-todo-app/internal/cron"
	"github.com/hoangichtran1-sys/go-todo-app/internal/database"
	"github.com/hoangichtran1-sys/go-todo-app/internal/env"
	"github.com/hoangichtran1-sys/go-todo-app/internal/middleware"
	"github.com/hoangichtran1-sys/go-todo-app/internal/queue"
	"github.com/hoangichtran1-sys/go-todo-app/internal/repository"
	"github.com/hoangichtran1-sys/go-todo-app/internal/todo"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/wneessen/go-mail"
)

type application struct {
	config config
	db *pgxpool.Pool
	rdb *redis.Client
	logger *slog.Logger
	mc *mail.Client
	eq chan queue.EmailJob
}

type config struct {
	addr string
	db dbConfig
	rdb rdbConfig
	mcf mailConfig
	jwt_secret string
	admin_email string
}

type dbConfig struct {
	dsn string
}


type rdbConfig struct {
	dsn string
	password string
}

type mailConfig struct {
	host string
	port string
	username string
	password string
}

func NewApp(logger *slog.Logger) *application {
	cfg := config{
		addr: env.GetString("ADDRESS", ":4000"),
		db: dbConfig{
			dsn: env.GetString("DATABASE_URL", "host=localhost user=postgres password=postgres dbname=ecom sslmode=disable"),
		},
		rdb: rdbConfig{
			dsn: env.GetString("REDIS_ADDR", "127.0.0.1:6379"),
			password: env.GetString("REDIS_PASSWORD", ""),
		},
		mcf: mailConfig{
			host: env.GetString("MAIL_HOST", "smtp.gmail.com"),
			port: env.GetString("MAIL_PORT", "587"),
			username: env.GetString("MAIL_USERNAME", "admin@example.com"),
			password: env.GetString("MAIL_PASSWORD", "123456"),

		},
		jwt_secret: env.GetString("JWT_SECRET", "supersecret"),
		admin_email: env.GetString("ADMIN_EMAIL", "admin@example.com"),
	}

	return &application{
		config: cfg,
		logger: logger,
		eq: make(chan queue.EmailJob),
	}
}

func (app *application) Mount() *gin.Engine {
	r := gin.Default()

	r.SetTrustedProxies(nil)

	// Cors config
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		MaxAge:           12 * time.Hour,
		AllowCredentials: true,
	}))

	r.Use(middleware.RateLimiter())

	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Server health running"})
	})

	// Auth Api
	authService := auth.NewService(repository.New(app.db), app.rdb)
	authHandler := auth.NewHandler(authService, app.config.jwt_secret, app.eq)

	authGroup := r.Group("/api/auth")
	{
		authGroup.POST("/register", authHandler.RegisterHandler)
		authGroup.POST("/login", authHandler.LoginHandler)
		authGroup.POST("/login-with-guest", authHandler.LoginWithGuestHandler)
		authGroup.GET("/current", middleware.AuthMiddleware(app.rdb, app.config.jwt_secret), authHandler.GetCurrentUser)
		authGroup.POST("/logout", middleware.AuthMiddleware(app.rdb, app.config.jwt_secret), authHandler.LogoutHandler)
	}

	adminGroup := r.Group("/api/admin")
	adminGroup.Use(middleware.AuthMiddleware(app.rdb, app.config.jwt_secret))
	adminGroup.Use(middleware.AdminMiddleware(repository.New(app.db), app.config.admin_email))
	{
		adminGroup.POST("/baned", authHandler.BanUserHandler)
		adminGroup.GET("/list-ban", authHandler.ShowListBan)
	}

	// Todo API
	todoSerivce := todo.NewService(repository.New(app.db))
	todoHandler := todo.NewHandler(todoSerivce)

	todoGroup := r.Group("/api/todo")
	todoGroup.Use(middleware.AuthMiddleware(app.rdb, app.config.jwt_secret))
	{
		todoGroup.POST("", todoHandler.CreateTodo)
		todoGroup.GET("", todoHandler.GetAllTodos)
		todoGroup.GET("/:id", todoHandler.GetOneTodo)
		todoGroup.PUT("/:id", todoHandler.UpdateTodo)
		todoGroup.DELETE("/:id", todoHandler.DeleteTodo)
	}

	return r
}

func (app *application) Start(ctx context.Context) error {
	// DB
	var pool *pgxpool.Pool
	pool, err := database.Connect(app.config.db.dsn)
	if (err != nil) {
		return fmt.Errorf("failed to connect to postgresql: %w", err)
	}
	app.logger.Info("Connection Postgresql successful!")
	app.db = pool

	defer pool.Close()

	// Redis
	rdb := database.NewRedisClient(app.config.rdb.dsn, app.config.rdb.password)

	if err := rdb.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("failed to connect to redis: %w", err)
	}
	app.logger.Info("Connection Redis successful!")
	app.rdb = rdb

	// Mail
	port, err := strconv.Atoi(app.config.mcf.port)
	if err != nil {
		return fmt.Errorf("failed to convert: %w", err)
	}
	mc, err := mail.NewClient(
		app.config.mcf.host,
		mail.WithPort(port), 
		mail.WithSSL(),
		mail.WithSMTPAuth(mail.SMTPAuthPlain), 
		mail.WithUsername(app.config.mcf.username), 
		mail.WithPassword(app.config.mcf.password),
	)
	if err != nil {
		return fmt.Errorf("failed to create mail client: %w", err)
	}
	app.mc = mc

	// Start server and scheduler and queue
	router := app.Mount()

	server := &http.Server{
		Addr: app.config.addr,
		Handler: router,
	}

	done := make(chan struct{})

	emailConsumer := queue.NewConsumer(app.eq)
	for i := 0; i <= 3; i++ {
		go emailConsumer.Start(ctx, i, app.mc)
	}

	go cron.CleanUpUserGuest(ctx, repository.New(app.db))

	go func() {
		err := server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			app.logger.Error("failed to listen and serve: " + err.Error())
		}
		close(done)
	}()

	app.logger.Info("Server listening addr " + app.config.addr)

	select{
	case <-done:
		break
	case <-ctx.Done():
		ctx, cancel := context.WithTimeout(context.Background(), time.Second * 30)
		if err := server.Shutdown(ctx); err != nil {
			app.logger.Error("failed to stop server error: " + err.Error())
		}
		cancel()
	}

	return nil
}