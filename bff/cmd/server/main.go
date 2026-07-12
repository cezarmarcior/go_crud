package main

import (
	"log"
	"net/http"

	"github.com/marcio/todo-app/bff/internal/client"
	"github.com/marcio/todo-app/bff/internal/config"
	gqlschema "github.com/marcio/todo-app/bff/internal/graphql"
	"github.com/marcio/todo-app/bff/internal/handler"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	backendClient := client.NewBackendClient(cfg.Backend.URL)
	schema, err := gqlschema.NewSchema(backendClient)
	if err != nil {
		log.Fatalf("graphql schema: %v", err)
	}

	router := handler.NewRouter(schema)

	log.Printf("BFF mobile iniciado em http://%s", cfg.ServerAddress())
	log.Printf("GraphQL endpoint: http://%s/graphql", cfg.ServerAddress())
	log.Printf("Backend REST: %s", cfg.Backend.URL)

	if err := http.ListenAndServe(cfg.ServerAddress(), router); err != nil {
		log.Fatalf("server: %v", err)
	}
}
