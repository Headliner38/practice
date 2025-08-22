package main

import (
	"log"
	"notes-service/internal/app"
	"notes-service/internal/config"
)

func main() {
	// Загружаем конфигурацию
	cfg := config.Load()

	// Создаем и запускаем приложение
	application := app.New(cfg)

	log.Printf("Starting Notes Service on port %s", cfg.Server.Port)
	if err := application.Run(); err != nil {
		log.Fatal("Failed to start application:", err)
	}
}
