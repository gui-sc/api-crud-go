package main

import (
	"context"
	"log"

	"github.com/gui-sc/api-crud/internal/api"
	"github.com/gui-sc/api-crud/internal/container"
	"github.com/gui-sc/api-crud/pkg/dependency/helper/server"
)

func main() {
	ctx := context.Background()

	ctx, dependencies, domains, err := container.New(ctx, "./env/.env")

	if err != nil {
		log.Fatal(err)
		log.Print("Error")
	}

	server.NewServerService().Run(
		ctx,
		dependencies.Helper,
		api.Router(ctx, dependencies, domains),
	)
}
