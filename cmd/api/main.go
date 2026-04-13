package main

// @title Go Boilerplate API
// @version 1.0
// @description Enterprise Go REST API Boilerplate with Multi-tenancy and RBAC.
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey Bearer
// @in header
// @name Authorization

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/term"

	"github.com/gixtech/go-boilerplate/config"
	"github.com/gixtech/go-boilerplate/internal/entity"
	"github.com/gixtech/go-boilerplate/internal/handler"
	"github.com/gixtech/go-boilerplate/internal/middleware"
	"github.com/gixtech/go-boilerplate/internal/repository"
	"github.com/gixtech/go-boilerplate/internal/usecase"
	"github.com/gixtech/go-boilerplate/pkg/generator"
	applogger "github.com/gixtech/go-boilerplate/pkg/logger"
	"github.com/gixtech/go-boilerplate/pkg/token"
	"github.com/gixtech/go-boilerplate/pkg/validator"
)

func main() {
	// 1. Config & Logger
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}
	applogger.Init(cfg.App.Env)
	log := applogger.Get()
	log.Info().Msgf("Starting application %s in %s mode", cfg.App.Name, cfg.App.Env)

	// 2. CLI subcommands
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "generate-superuser":
			runGenerateSuperUser(cfg, log)
		case "init-admin":
			runGenerateSuperUser(cfg, log)
		default:
			fmt.Printf("Unknown command: %s\n", os.Args[1])
			os.Exit(1)
		}
		os.Exit(0)
	}

	// 3. PostgreSQL
	ctx := context.Background()
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s&pool_max_conns=%d",
		cfg.DB.User, cfg.DB.Password, cfg.DB.Host, cfg.DB.Port, cfg.DB.Name, cfg.DB.SSLMode, cfg.DB.MaxOpenConns)
	dbPool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal().Err(err).Msg("Unable to connect to database")
	}
	defer dbPool.Close()

	if err := dbPool.Ping(ctx); err != nil {
		log.Fatal().Err(err).Msg("Database ping failed")
	}
	log.Info().Msg("Connected to PostgreSQL")

	// 4. Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatal().Err(err).Msg("Unable to connect to Redis")
	}
	defer rdb.Close()
	log.Info().Msg("Connected to Redis")

	// 5. Utilities & Tools
	val := validator.New()
	tokenSvc := token.NewJWT(cfg.JWT)
	rateLimiter := middleware.NewRateLimiter(cfg.RateLimit.RPS, cfg.RateLimit.Burst)

	// 6. Repositories
	userRepo := repository.NewUserRepository(dbPool)
	orgRepo := repository.NewOrganizationRepository(dbPool)
	authRepo := repository.NewAuthRepository(dbPool)
	auditRepo := repository.NewAuditLogRepository(dbPool)
	tokenStore := repository.NewTokenStore(rdb)

	// 7. UseCases
	authUC := usecase.NewAuthUseCase(userRepo, orgRepo, authRepo, tokenStore, tokenSvc, cfg.JWT)
	userUC := usecase.NewUserUseCase(userRepo, auditRepo)
	orgUC := usecase.NewOrganizationUseCase(orgRepo, auditRepo)

	// 8. Router Setup
	r := chi.NewRouter()

	// Global Middleware
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(middleware.CORS)
	r.Use(middleware.SecurityHeaders)
	r.Use(rateLimiter.Middleware)

	// Reusable auth verification mapping layer
	authMw := middleware.Auth(tokenSvc)

	// Public Routes
	r.Group(func(pub chi.Router) {
		handler.SetupPublicRoutes(pub, authMw, authUC, val)
	})

	// Private Routes
	r.Group(func(priv chi.Router) {
		priv.Use(authMw)
		handler.SetupPrivateRoutes(priv, orgUC, userUC, auditRepo, val)
	})

	// 9. Server Bootstrap
	srv := &http.Server{
		Addr:         ":" + cfg.App.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Info().Msgf("Server listening on port %s", cfg.App.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Err(err).Msg("Server failure")
		}
	}()

	// 10. Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info().Msg("Shutting down server...")

	ctxShutDown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctxShutDown); err != nil {
		log.Fatal().Err(err).Msg("Server shutdown error")
	}
	log.Info().Msg("Server gracefully stopped")
}

// -------------------------------------------------------------
// generate-superuser CLI (interactive)
// -------------------------------------------------------------
func runGenerateSuperUser(cfg *config.Config, log *zerolog.Logger) {
	scanner := bufio.NewScanner(os.Stdin)

	orgName := promptInput(scanner, "Organization name")
	adminName := promptInput(scanner, "Admin full name")
	email := promptInput(scanner, "Email")
	password := promptPassword("Password")

	ctx := context.Background()
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.DB.User, cfg.DB.Password, cfg.DB.Host, cfg.DB.Port, cfg.DB.Name, cfg.DB.SSLMode)
	dbPool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal().Err(err).Msg("Unable to connect to database")
	}
	defer dbPool.Close()

	orgRepo := repository.NewOrganizationRepository(dbPool)
	userRepo := repository.NewUserRepository(dbPool)

	org := &entity.Organization{
		Code:     generator.GeneratePrefixedCode("ORG", 10),
		Name:     orgName,
		IsActive: true,
	}
	if _, err := orgRepo.Save(ctx, org); err != nil {
		log.Fatal().Err(err).Msg("Failed adding organization")
	}

	hashed, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	u := &entity.User{
		OrgID:               org.ID,
		Code:                generator.GeneratePrefixedCode("USR", 10),
		Name:                adminName,
		Email:               email,
		PasswordHash:        string(hashed),
		Role:                entity.RoleSuperAdmin,
		IsActive:            true,
		ForcePasswordChange: false,
	}

	if _, err := userRepo.Save(ctx, u); err != nil {
		log.Fatal().Err(err).Msg("Failed adding super_admin")
	}

	fmt.Println()
	fmt.Println("───────────────────────────────────────────")
	fmt.Println(" Super Admin created successfully!")
	fmt.Println("───────────────────────────────────────────")
	fmt.Printf(" Org Code : %s\n", org.Code)
	fmt.Printf(" Org Name : %s\n", org.Name)
	fmt.Printf(" User Code: %s\n", u.Code)
	fmt.Printf(" Name     : %s\n", u.Name)
	fmt.Printf(" Email    : %s\n", u.Email)
	fmt.Println("───────────────────────────────────────────")
}

func promptInput(scanner *bufio.Scanner, label string) string {
	for {
		fmt.Printf("%s: ", label)
		if !scanner.Scan() {
			os.Exit(0)
		}
		value := strings.TrimSpace(scanner.Text())
		if value != "" {
			return value
		}
		fmt.Println("  ⚠ This field is required.")
	}
}

func promptPassword(label string) string {
	for {
		fmt.Printf("%s: ", label)
		b, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		if err != nil {
			os.Exit(0)
		}
		value := strings.TrimSpace(string(b))
		if value != "" {
			return value
		}
		fmt.Println("  ⚠ This field is required.")
	}
}
