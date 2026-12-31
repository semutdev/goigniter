package main

import (
	"log"

	"myapp/application/config"
	"myapp/application/controllers"
	"myapp/database"

	"github.com/semutdev/goigniter/system/core"
	"github.com/semutdev/goigniter/system/helpers"
	"github.com/semutdev/goigniter/system/middleware"
)

func main() {
	// Load .env file and configuration
	cfg, err := core.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to database
	config.ConnectDB(cfg)
	defer config.DB.Close()

	// Run seeder if DB_SEED=true (creates tables)
	if cfg.Bool("DB_SEED") {
		database.Seed(config.DB)
	}

	// Create application
	app := core.New()
	app.SetConfig(cfg)

	// Initialize helpers
	port := cfg.Port()
	helpers.Init(cfg.AppURL())

	// Global middleware
	app.Use(middleware.Logger())
	app.Use(middleware.Recovery())

	// Load templates with helper functions
	if err := app.LoadTemplatesWithFuncs("./application/views", cfg.Debug(), helpers.AllTemplateFuncs()); err != nil {
		log.Printf("Warning: Could not load templates: %v", err)
	}

	// Serve static files
	app.Static("/static/", "./public")

	// Register controllers
	core.Register(&controllers.Welcome{})

	// Enable auto-routing
	// GET /welcome -> Welcome.Index()
	app.AutoRoute()

	// Root redirect to /welcome
	app.GET("/", func(c *core.Context) error {
		return c.Redirect(302, "/welcome/index")
	})

	// Start server with graceful SIGINT/SIGTERM shutdown
	if err := app.RunGraceful(port); err != nil {
		log.Fatal(err)
	}
}
