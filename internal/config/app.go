package config

import (
	"github.com/gin-gonic/gin"
	"github.com/rifkyrizkita/taskteam-api/internal/delivery/http/handler"
	"github.com/rifkyrizkita/taskteam-api/internal/delivery/http/route"
	"github.com/rifkyrizkita/taskteam-api/internal/repository"
	"github.com/rifkyrizkita/taskteam-api/internal/service"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

type AppConfig struct {
	DB    *gorm.DB
	App   *gin.Engine
	Log   *logrus.Logger
	Viper *viper.Viper
}

func (cfg *AppConfig) Run() {
	// Initialize repositories
	userRepository := repository.NewUserRepository(cfg.Log)
	// Initialize services
	userService := service.NewUserService(userRepository, cfg.Log, cfg.DB)
	// Initialize handlers
	userHandler := handler.NewUserHandler(userService, cfg.Log)
	// Setup routes
	routes := route.NewRoute(cfg.App, userHandler)
	routes.Setup()
}
