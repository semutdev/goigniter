package main

import (
	"fmt"
	"log"

	"full-crud/application/config"
	"full-crud/database"

	// Import controllers for auto-register
	_ "full-crud/application/controllers"
	_ "full-crud/application/controllers/admin"

	"github.com/semutdev/goigniter/system/core"
	"github.com/semutdev/goigniter/system/helpers"
	"github.com/semutdev/goigniter/system/libraries/session"
	"github.com/semutdev/goigniter/system/middleware"
)

func main() {
	// Load .env and configuration via built-in zero-dependency loader
	cfg, err := core.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to DB
	config.ConnectDB()
	defer config.DB.Close()

	// Run seeder if DB_SEED=true (this also creates tables)
	if cfg.Bool("DB_SEED") {
		database.Seed(config.DB)
	}

	// Create app
	app := core.New()
	app.SetConfig(cfg)

	// Initialize helpers
	port := cfg.Port()
	helpers.Init(cfg.AppURL())

	// Initialize session
	sessionSecret := cfg.AppKey()
	if len(sessionSecret) < session.MinSecretLength {
		log.Fatal("APP_KEY must be set to at least 32 characters (generate one with: openssl rand -hex 32)")
	}
	session.Init(session.Config{
		Secret: sessionSecret,
		MaxAge: 86400,
	})

	// Load templates
	if err := app.LoadTemplatesWithFuncs("./application/views", cfg.Debug(), helpers.AllTemplateFuncs()); err != nil {
		log.Printf("Warning: Could not load templates: %v", err)
	}

	// Global middleware
	app.Use(middleware.Logger())
	app.Use(middleware.Recovery())

	// Static files
	app.Static("/static/", "./public")

	// Auto-route from registered controllers
	app.AutoRoute()

	// Default route
	app.GET("/", func(c *core.Context) error {
		return c.Redirect(302, "/welcome/index")
	})

	// Custom routes for auth with parameters
	app.GET("/auth/activate/:selector/:code", func(c *core.Context) error {
		return c.Redirect(302, "/auth/activate")
	})

	app.GET("/auth/reset/:selector/:code", func(c *core.Context) error {
		return c.Redirect(302, "/auth/reset")
	})

	// Start server
	fmt.Println("Default admin login:")
	fmt.Println("  Email: admin@admin.com")
	fmt.Println("  Password: password")
	fmt.Println()
	fmt.Println("Note: Run with DB_SEED=true to create tables and admin user")
	fmt.Println()

	log.Fatal(app.RunGraceful(port))
}
