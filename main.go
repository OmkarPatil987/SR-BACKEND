package main

import (
	"cmrf-campmgmt-backend/app"
	"cmrf-campmgmt-backend/database"
	"cmrf-campmgmt-backend/route"
	"cmrf-campmgmt-backend/util"
	"flag"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

func init() {
	envFile := flag.String("env", ".env", "specify the env file name")
	flag.Parse()

	if err := godotenv.Load(*envFile); err != nil {
		logrus.Fatalf("Error loading %s file: %v", *envFile, err)
	}

	util.InitializeLogger()

	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
		ForceColors:   true,
	})

	// Set log level (shows all logs)
	logrus.SetLevel(logrus.DebugLevel)

	logrus.Infof("Environment variables loaded successfully.")
}

func main() {
	// Load environment variables
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// Initialize the database
	if err := database.InitCampMgmtDB(); err != nil {
		logrus.Fatal("Failed to initialize database:", err)
	}

	defer func() {
		if db, err := database.CampMgmt.DB(); err == nil {
			db.Close()
			logrus.Info("Database connection closed")
		} else {
			logrus.Error("DB not initialized properly")
		}
	}()

	logrus.Info("✅ DB Initialized successfully!")

	// Initialize Cron Jobs

	application := app.InitApp()
	logrus.Info("✅ Application initialized successfully")

	// Check if controllers are initialized
	if application.UserController == nil {
		logrus.Fatal("❌ UserController is nil!")
	}
	logrus.Info("✅ UserController initialized")

	// Setup Router
	router := route.SetupRouter(application)
	logrus.Info("✅ Routes configured successfully")

	// Get port from environment
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
		logrus.Warn("⚠️ APP_PORT not set, using default port 8080")
	}

	// Print all registered routes for debugging
	logrus.Info("📋 Registered Routes:")
	for _, route := range router.Routes() {
		logrus.Infof("  %s %s", route.Method, route.Path)
	}

	// Start server
	logrus.Infof("🚀 Server starting on port %s...", port)
	logrus.Infof("📝 Health Check: http://localhost:%s/health-check", port)
	logrus.Infof("🔐 Login: http://localhost:%s/api/login", port)

	if err := router.Run(":" + port); err != nil {
		logrus.Fatal("❌ Failed to start server:", err)
	}
}
