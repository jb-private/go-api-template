package main

import (
	"github.com/CravingCollector-Inc/go-api-template/internal/app"
	"github.com/CravingCollector-Inc/go-api-template/internal/config"
	"log"
	"os"
)

func main() {
	path := os.Getenv("CONFIG_FILE")
	cfg, err := config.Load(path)
	if err != nil {
		log.Fatal(err)
	}
	app.New(cfg).Run()
}
