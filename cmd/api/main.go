package main

import (
	"log"

	"clean-architecture/internal/bootstrap"
	"clean-architecture/internal/config"
	"clean-architecture/internal/platform/database"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(database.Config{
		Host:     cfg.DBHost,
		Port:     cfg.DBPort,
		User:     cfg.DBUser,
		Password: cfg.DBPassword,
		DBName:   cfg.DBName,
		SSLMode:  cfg.DBSSLMode,
		TimeZone: cfg.DBTimeZone,
	})
	if err != nil {
		log.Fatal("could not connect to database:", err)
	}

	if err := database.RunMigrations(db); err != nil {
		log.Fatal("could not run migrations:", err)
	}

	router := gin.Default()

	bootstrap.RegisterRoutes(router, db)

	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatal("could not start server:", err)
	}
}
