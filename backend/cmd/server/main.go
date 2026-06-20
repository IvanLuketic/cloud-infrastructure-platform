package main

import (
    "context"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "cloudops/backend/internal/api"
    "cloudops/backend/internal/config"
    "cloudops/backend/internal/repository"
    "cloudops/backend/internal/service"

    "github.com/gin-gonic/gin"
    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
)

func main() {
    cfg := config.LoadConfig()

    // KORISTIMO SQLITE (ne treba nam PostgreSQL)
    db, err := gorm.Open(sqlite.Open("cloudops.db"), &gorm.Config{})
    if err != nil {
        log.Fatalf("Failed to connect to database: %v", err)
    }
    log.Println("✅ Database connected successfully (SQLite)")

    // Automatska migracija
    if err := repository.AutoMigrate(db); err != nil {
        log.Fatalf("Failed to migrate database: %v", err)
    }
    log.Println("✅ Database migration completed")

    // Inicijalizacija repozitorijuma
    userRepo := repository.NewUserRepository(db)
    envRepo := repository.NewEnvironmentRepository(db)
    deploymentRepo := repository.NewDeploymentRepository(db)
    costRepo := repository.NewCostRepository(db)

    // Inicijalizacija servisa
    userService := service.NewUserService(userRepo)
    envService := service.NewEnvironmentService(envRepo)
    deploymentService := service.NewDeploymentService(deploymentRepo)
    costService := service.NewCostService(costRepo)

    // Inicijalizacija API handler-a
    handler := api.NewHandler(userService, envService, deploymentService, costService)

    // Setup Gin router
    router := gin.Default()

    // Middleware
    router.Use(gin.Recovery())
    router.Use(api.CORSMiddleware())
    router.Use(api.LoggerMiddleware())

    // Health check endpoints
    router.GET("/health", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{
            "status":    "healthy",
            "timestamp": time.Now().Unix(),
        })
    })
    router.GET("/ready", func(c *gin.Context) {
        sqlDB, err := db.DB()
        if err != nil || sqlDB.Ping() != nil {
            c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not ready"})
            return
        }
        c.JSON(http.StatusOK, gin.H{"status": "ready"})
    })

    // API v1 routes
    v1 := router.Group("/api/v1")
    {
        // Auth routes
        auth := v1.Group("/auth")
        {
            auth.POST("/register", handler.Register)
            auth.POST("/login", handler.Login)
            auth.POST("/refresh", handler.RefreshToken)
        }

        // Protected routes
        protected := v1.Group("/")
        protected.Use(api.AuthMiddleware())
        {
            // Environments
            protected.GET("/environments", handler.GetEnvironments)
            protected.POST("/environments", handler.CreateEnvironment)
            protected.GET("/environments/:id", handler.GetEnvironment)
            protected.PUT("/environments/:id", handler.UpdateEnvironment)
            protected.DELETE("/environments/:id", handler.DeleteEnvironment)
            protected.POST("/environments/:id/deploy", handler.DeployEnvironment)

            // Deployments
            protected.GET("/deployments", handler.GetDeployments)
            protected.POST("/deployments", handler.CreateDeployment)
            protected.GET("/deployments/:id", handler.GetDeployment)
            protected.PUT("/deployments/:id/rollback", handler.RollbackDeployment)
            protected.PUT("/deployments/:id/scale", handler.ScaleDeployment)

            // Costs
            protected.GET("/costs", handler.GetCosts)
            protected.GET("/costs/forecast", handler.GetCostForecast)
            protected.GET("/costs/resources", handler.GetResourceCosts)

            // User profile
            protected.GET("/profile", handler.GetProfile)
            protected.PUT("/profile", handler.UpdateProfile)
        }
    }

    // Pokretanje servera
  srv := &http.Server{
    Addr:    "0.0.0.0:" + cfg.ServerPort,
    Handler: router,
}

    // Graceful shutdown
    go func() {
        log.Printf("🚀 Server starting on port %s", cfg.ServerPort)
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatalf("Failed to start server: %v", err)
        }
    }()

    // Wait for interrupt signal
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit
    log.Println("🛑 Shutting down server...")

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    if err := srv.Shutdown(ctx); err != nil {
        log.Fatalf("Server forced to shutdown: %v", err)
    }
    log.Println("✅ Server exited properly")
}
