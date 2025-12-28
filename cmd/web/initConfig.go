package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"bleep.lowsound.dev/dal"
	"bleep.lowsound.dev/models"
	"github.com/joho/godotenv"
)

type InitConfig struct {
	environment *models.Environment
	routes      *http.ServeMux
	app         *models.Application
}

func initConfig() InitConfig {
	myEnvironment := &models.Environment{}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level:     slog.LevelDebug,
		AddSource: true,
	}))
	err := godotenv.Load()
	if err != nil {
		logger.Error("Error loading .env file")
		os.Exit(1)
	}

	myEnvironment.Port = os.Getenv("PORT")
	myEnvironment.ConnectionString = os.Getenv("DB_CONNECTION_STRING")

	dbPool, err := dal.GetConnectionPool(context.Background(), myEnvironment.ConnectionString)
	logger.Debug(dbPool.Config().ConnString())
	if err != nil {
		logger.Error("Error connecting to database")
		os.Exit(1)
	}

	appDB := &dal.DB{
		Pool: dbPool,
	}

	app := &models.Application{
		Logger: logger,
		DAL:    appDB,
	}

	app.TemplateCache, err = createTemplateCache()
	if err != nil {
		logger.Error("Error loading HTML templates")
		os.Exit(1)
	}

	routes := router(app)()
	initConfig := InitConfig{
		environment: myEnvironment,
		routes:      routes,
		app:         app,
	}
	return initConfig
}
