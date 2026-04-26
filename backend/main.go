package main

import (
	"log"
	"os"

	"github.com/deeptrack-ai/backend/internal/firebase"
	"github.com/deeptrack-ai/backend/internal/handlers"
	"github.com/deeptrack-ai/backend/internal/middleware"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// ── Load environment variables ─────────────────────────────────────────
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found — reading from environment")
	}

	// ── Initialise Firebase Admin ──────────────────────────────────────────
	if err := firebase.Init(); err != nil {
		log.Fatalf("Firebase init failed: %v", err)
	}
	log.Println("✅ Firebase Admin SDK initialised")

	// ── Set up Gin router ──────────────────────────────────────────────────
	r := gin.Default()

	// CORS — allow the Vite dev server and preview origins
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:5173", // Vite dev
			"http://localhost:4173", // Vite preview
		},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	// ── Routes ─────────────────────────────────────────────────────────────
	r.GET("/health", handlers.Health)

	auth := r.Group("/auth")
	auth.Use(middleware.VerifyToken)
	{
		auth.POST("/verify", handlers.PostVerify)
		auth.GET("/me", handlers.GetMe)
		auth.POST("/logout", handlers.PostLogout)
		auth.GET("/org", handlers.GetOrganisation)
		auth.POST("/org", handlers.PostAddOrganisation)
	}

	// ── Start server ───────────────────────────────────────────────────────
	port := os.Getenv("PORT")
	if port == "" {
		port = "3001"
	}
	log.Printf("🚀 DeepTrack-AI backend running on http://localhost:%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
