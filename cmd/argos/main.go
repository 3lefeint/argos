package main

import (
	"database/sql"
	"log/slog"
	"os"

	"argos/internal/db"
	"argos/internal/logging"
	"argos/internal/util"
	web "argos/internal/web/server"
	"argos/pkg/cron"

	"github.com/joho/godotenv"
)

var (
	appName string
	port    string
	version string
	dbConn  *sql.DB
)

// init loads the .env file and sets environment variables depending on the
// environment specified (PRODUCTION or local). It also initializes
// the database connection and the database itself.
func init() {
	loadEnvOptional(".env/.env")

	environment := "local"
	if os.Getenv("PRODUCTION") == "true" {
		environment = "production"
		loadEnvOptional(".env/prod.env")
	} else {
		loadEnvOptional(".env/local.env")
	}
	logging.Setup()
	appName = os.Getenv("APP_NAME")
	port = os.Getenv("PORT")
	version = os.Getenv("VERSION")
	slog.Info("service starting", "app", appName, "version", version, "environment", environment, "port", port)

	// Initialize the database connection

	// TimeScaleDB
	if err := db.InitTimescale(); err != nil {
		logging.Fatal("TimescaleDB connection failed", "error", err)
	}

	var err error
	dbConn, err = db.ConnectToDb()
	if err != nil {
		logging.Fatal("MariaDB connection failed", "error", err)
	}

	// Initialize the database
	err = db.InitializeDatabase()
	if err != nil {
		logging.Fatal("MariaDB migrations failed", "error", err)
	}
}

// Main starts the cron manager and web server, and ensures the database connection
// is closed when the application exits.
func main() {
	// Ensure the database connection is closed when the application exits
	defer dbConn.Close()

	// Display application name and version
	util.PrintFigure(appName)
	util.PrintFigure(version)

	// Start the cron manager in a separate goroutine
	go cron.CronManager()

	// Start the web server
	web.Server(port, dbConn)
	slog.Info("server stopped")
}

func loadEnvOptional(file string) {
	if err := godotenv.Load(file); err != nil && !os.IsNotExist(err) {
		slog.Warn("env file not loaded", "file", file, "error", err)
	}
}
