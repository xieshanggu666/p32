package main

import (
	"fmt"
	"insurance-claim-service/internal/config"
	"insurance-claim-service/internal/database"
	"insurance-claim-service/internal/handler"
	"insurance-claim-service/internal/repository"
	"insurance-claim-service/internal/service"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load()

	gin.SetMode(cfg.Server.Mode)

	if err := database.Init(&cfg.Database); err != nil {
		log.Fatalf("Database init failed: %v", err)
	}
	defer database.Close()

	claimRepo := repository.NewClaimRepository()
	policyRepo := repository.NewPolicyRepository()
	reviewLogRepo := repository.NewReviewLogRepository()

	claimService := service.NewClaimService(claimRepo, policyRepo, reviewLogRepo, &cfg.Rules)
	policyService := service.NewPolicyService(policyRepo)

	claimHandler := handler.NewClaimHandler(claimService)
	policyHandler := handler.NewPolicyHandler(policyService)

	r := gin.Default()

	setupRoutes(r, claimHandler, policyHandler)

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Server start failed: %v", err)
	}
}

func setupRoutes(r *gin.Engine, claimHandler *handler.ClaimHandler, policyHandler *handler.PolicyHandler) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	api := r.Group("/api/v1")
	{
		claims := api.Group("/claims")
		{
			claims.POST("", claimHandler.SubmitClaim)
			claims.GET("", claimHandler.ListClaims)
			claims.GET("/:id", claimHandler.GetClaim)
			claims.GET("/no/:claimNo", claimHandler.GetClaimByNo)
			claims.GET("/:id/logs", claimHandler.GetReviewLogs)
			claims.POST("/:id/review", claimHandler.ManualReview)
		}

		policies := api.Group("/policies")
		{
			policies.GET("/:id", policyHandler.GetPolicyByID)
			policies.GET("/no/:policyNo", policyHandler.GetPolicyByNo)
		}
	}
}
