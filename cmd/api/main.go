package main

import (
	"fmt"

	"github.com/rifkyrizkita/taskteam-api/internal/config"
)

func main() {
	viper := config.LoadConfig()
	log := config.NewLogger(viper)
	db := config.NewDatabase(viper, log)
	app := config.NewGin()

	cfg := &config.AppConfig{
		DB:    db,
		App:   app,
		Log:   log,
		Viper: viper,
	}

	cfg.Run()

	webPort := viper.GetInt("APP_PORT")
	err := app.Run(fmt.Sprintf(":%d", webPort))
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
