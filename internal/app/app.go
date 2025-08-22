package app

import (
	"fmt"
	"notes-service/internal/config"
	"notes-service/internal/handler"
	"notes-service/internal/repository"
	"notes-service/internal/service"

	"github.com/gin-gonic/gin"
)

type App struct {
	config *config.Config
	router *gin.Engine
}

func New(cfg *config.Config) *App {
	// Создаем Redis репозиторий
	redisAddr := fmt.Sprintf("%s:%s", cfg.Redis.Host, cfg.Redis.Port)
	noteRepo := repository.NewRedisRepository(redisAddr, cfg.Redis.Password, cfg.Redis.DB)

	// Создаем сервис
	noteService := service.NewNoteService(noteRepo)

	// Создаем хендлеры
	noteHandler := handler.NewNoteHandler(noteService)

	// Настраиваем роутер
	router := gin.Default()

	// Middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// Роуты
	api := router.Group("/api/v1")
	{
		// Health check
		api.GET("/health", noteHandler.HealthCheck)

		// Notes endpoints
		notes := api.Group("/notes")
		{
			notes.POST("/", noteHandler.CreateNote)
			notes.GET("/", noteHandler.GetAllNotes)
			notes.GET("/:id", noteHandler.GetNote)
			notes.PUT("/:id", noteHandler.UpdateNote)
			notes.DELETE("/:id", noteHandler.DeleteNote)
		}
	}

	return &App{
		config: cfg,
		router: router,
	}
}

func (a *App) Run() error {
	return a.router.Run(":" + a.config.Server.Port)
}
