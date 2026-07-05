package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/naren/b2b-backend/config"
	"github.com/naren/b2b-backend/internal/application/usecases"
	"github.com/naren/b2b-backend/internal/infrastructure/cache"
	"github.com/naren/b2b-backend/internal/infrastructure/database"
	"github.com/naren/b2b-backend/internal/infrastructure/email"
	"github.com/redis/go-redis/v9"
	"github.com/naren/b2b-backend/internal/infrastructure/pubsub"
	"github.com/naren/b2b-backend/internal/infrastructure/repository"
	"github.com/naren/b2b-backend/internal/interfaces/http/handlers"
	"github.com/naren/b2b-backend/internal/interfaces/http/middleware"
	"github.com/naren/b2b-backend/internal/interfaces/http/routes"
	"github.com/naren/b2b-backend/pkg/jwt"
	"github.com/naren/b2b-backend/pkg/logger"
	"github.com/naren/b2b-backend/pkg/validator"
	"go.uber.org/zap"
)

func main() {
	// 1. Load Configuration
	cfg, err := config.LoadConfig(".")
	if err != nil {
		panic("Failed to load configuration: " + err.Error())
	}

	// 2. Initialize Structured Logger
	log, err := logger.NewLogger(cfg.AppEnv)
	if err != nil {
		panic("Failed to initialize logger: " + err.Error())
	}
	defer func() { _ = log.Sync() }()

	log.Info("Starting B2B Backend Server", zap.String("env", cfg.AppEnv), zap.String("port", cfg.Port))

	// 3. Connect to Postgres DB
	db, err := database.NewPostgresDB(cfg)
	if err != nil {
		log.Fatal("PostgreSQL connection failed", zap.Error(err))
	}
	log.Info("Connected to PostgreSQL database successfully")

	// 4. Connect to Redis Cache
	redisCache, err := cache.NewRedisCache(cfg)
	if err != nil {
		// Log warning instead of failing if local development cache isn't required for startup
		log.Warn("Redis connection failed (Tokens blacklist cache will be limited)", zap.Error(err))
		// In production, fail immediately
		if cfg.AppEnv == "production" {
			log.Fatal("Production Redis connection required", zap.Error(err))
		}
	} else {
		log.Info("Connected to Redis cache successfully")
	}

	// 5. Initialize JWT Token Generator
	jwtGenerator := jwt.NewJWTGenerator(cfg.JWTSecret)

	// 6. Initialize Email service (Mock SMTP)
	emailService := email.NewEmailService(cfg)

	// 7. Initialize Custom Validator
	customValidator := validator.NewCustomValidator()

	// 8. Initialize Repository Layer
	userRepo := repository.NewPostgresUserRepository(db)
	roleRepo := repository.NewPostgresRoleRepository(db)
	permRepo := repository.NewPostgresPermissionRepository(db)
	tokenRepo := repository.NewPostgresRefreshTokenRepository(db)
	auditRepo := repository.NewPostgresAuditLogRepository(db)
	pickupRepo := repository.NewPostgresPickupRequestRepository(db)
	tankRepo := repository.NewPostgresTankRepository(db)
	auctionRepo := repository.NewPostgresAuctionLotRepository(db)

	// 9. Initialize Use Case Layer (Business Logic Orchestrators)
	var rClient *redis.Client
	if redisCache != nil {
		rClient = redisCache.GetRedisClient()
	}
	
	authUseCase := usecases.NewAuthUseCase(userRepo, roleRepo, tokenRepo, redisCache, emailService, jwtGenerator, cfg)
	userUseCase := usecases.NewUserUseCase(userRepo, roleRepo, rClient)
	roleUseCase := usecases.NewRoleUseCase(roleRepo, permRepo, auditRepo, rClient)
	pickupUseCase := usecases.NewPickupUseCase(pickupRepo, userRepo)
	tankUseCase := usecases.NewTankUseCase(tankRepo)
	auctionUseCase := usecases.NewAuctionUseCase(auctionRepo)

	// 10. Initialize Middleware Manager
	mw := middleware.NewMiddlewareManager(jwtGenerator, userRepo, redisCache, auditRepo)

	// 11. Initialize HTTP Handlers
	locationBroker := pubsub.NewLocationBroker()

	authHandler := handlers.NewAuthHandler(authUseCase, customValidator)
	userHandler := handlers.NewUserHandler(userUseCase, customValidator)
	roleHandler := handlers.NewRoleHandler(roleUseCase, customValidator)
	pickupHandler := handlers.NewPickupHandler(pickupUseCase, customValidator, locationBroker)
	tankHandler := handlers.NewTankHandler(tankUseCase, customValidator)
	auctionHandler := handlers.NewAuctionHandler(auctionUseCase, customValidator)
	zoneRepo := repository.NewPostgresZoneRepository(db)
	zoneUseCase := usecases.NewZoneUseCase(zoneRepo)
	zoneHandler := handlers.NewZoneHandler(zoneUseCase)
	collectorRepo := repository.NewPostgresCollectorRepository(db)
	collectorUseCase := usecases.NewCollectorUseCase(collectorRepo, tankRepo, locationBroker)
	collectorHandler := handlers.NewCollectorHandler(collectorUseCase)
	communityRepo := repository.NewPostgresCommunityRepository(db)
	communityUseCase := usecases.NewCommunityUseCase(userRepo, pickupRepo, communityRepo)
	communityHandler := handlers.NewCommunityHandler(communityUseCase)
	warehouseRepo := repository.NewPostgresWarehouseRepository(db)
	warehouseUseCase := usecases.NewWarehouseUseCase(warehouseRepo, tankRepo)
	warehouseHandler := handlers.NewWarehouseHandler(warehouseUseCase)
	donorUseCase := usecases.NewDonorUseCase(pickupRepo)
	donorHandler := handlers.NewDonorHandler(donorUseCase)

	payoutRepo := repository.NewPostgresPayoutRepository(db)
	payoutUseCase := usecases.NewPayoutUseCase(payoutRepo)
	payoutHandler := handlers.NewPayoutHandler(payoutUseCase)

	pricingHandler := handlers.NewPricingHandler(pickupUseCase)

	// 12. Setup Gin HTTP Router
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Inject Global Middlewares
	router.Use(mw.RequestID())
	router.Use(mw.Logger(log))
	router.Use(mw.Recovery(log))
	router.Use(mw.CORS())

	// Serve uploaded images statically
	router.Static("/uploads", "./uploads")

	// Register REST Endpoints
	routes.SetupRoutes(router, mw, authHandler, userHandler, roleHandler, pickupHandler, tankHandler, auctionHandler, zoneHandler, collectorHandler, communityHandler, warehouseHandler, donorHandler, payoutHandler, pricingHandler)

	// 13. Create HTTP Server
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("Server startup failed", zap.Error(err))
		}
	}()

	log.Info("Server successfully started and listening", zap.String("addr", srv.Addr))

	// 14. Support Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info("Shutting down server gracefully...")

	// The context is used to inform the server it has 5 seconds to finish
	// the request it is currently handling
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown", zap.Error(err))
	}

	log.Info("Server exited gracefully")
}
