package main

import (
	"context"
	"flag"
	"log"

	"github.com/ponchik327/WarehouseControl/internal/app"
)

func main() {
	cfg := flag.String("config", "config.yaml", "path to config file")
	env := flag.String("env", ".env", "path to env file")
	web := flag.String("web", "web", "path to web directory")
	flag.Parse()

	if err := app.Run(context.Background(), *cfg, *env, *web); err != nil {
		log.Fatalf("app: %v", err)
	}
}
