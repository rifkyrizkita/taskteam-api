package main

import (
	"fmt"
	"io"
	"os"

	"ariga.io/atlas-provider-gorm/gormschema"
	"github.com/rifkyrizkita/taskteam-api/internal/config"
	"github.com/rifkyrizkita/taskteam-api/internal/entity"
)

func main() {
	viper := config.LoadConfig()
	log := config.NewLogger(viper)

	stmts, err := gormschema.New("postgres").Load(&entity.User{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load gorm schema: %v\n", err)
		os.Exit(1)
	}
	if _, err := io.WriteString(os.Stdout, stmts); err != nil {
		log.Fatalf("failed to write to stdout: %v", err)
	}
}
