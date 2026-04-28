package main

import (
	"log"
	"os"

	"github.com/deeptrack-ai/backend/internal/firebase"
	"github.com/deeptrack-ai/backend/internal/gemini"
	"github.com/deeptrack-ai/backend/internal/handlers"
	"github.com/deeptrack-ai/backend/internal/middleware"
	"github.com/deeptrack-ai/backend/internal/storage"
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

	// ── Initialise Firestore (for candidate storage) ─────────────────────
	projectID := os.Getenv("FIREBASE_PROJECT_ID")
	if projectID != "" {
		if err := storage.InitFirestore(projectID); err != nil {
			log.Fatalf("Firestore init failed: %v", err)
		}
	} else {
		log.Println("⚠️  FIREBASE_PROJECT_ID not set — Firestore disabled")
	}

	// ── Initialise Gemini AI (for piracy detection) ───────────────────────
	if err := gemini.Init(); err != nil {
		log.Printf("⚠️  Gemini AI not available: %v", err)
		log.Println("   Set GEMINI_API_KEY to enable AI-powered piracy detection")
	}
	defer gemini.Close()

	// ── Set up Gin router ──────────────────────────────────────────────────
	r := gin.Default()

	// CORS — allow the Vite dev server and preview origins
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:5173", // Vite dev
			"http://localhost:4173", // Vite preview
		},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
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
	}

	// ── Crawler candidate ingestion (called by n8n workflows) ─────────────
	v1 := r.Group("/v1")
	{
		// Candidates
		v1.POST("/candidates", handlers.PostCandidate)
		v1.GET("/candidates", handlers.ListCandidates)
		v1.GET("/candidates/:id", handlers.GetCandidate)

		// Official reference assets
		v1.POST("/assets", handlers.PostAsset)
		v1.GET("/assets", handlers.ListAssets)
		v1.GET("/assets/:id", handlers.GetAsset)

		// AI-powered piracy detection
		v1.POST("/candidates/:id/analyse", handlers.AnalyseCandidate)

		// Evidence & case management
		v1.GET("/evidence", handlers.ListEvidence)
		v1.PATCH("/evidence/:id/status", handlers.UpdateEvidenceStatus)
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
