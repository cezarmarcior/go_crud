// Package main Todo List API
//
// API REST para gerenciamento de tarefas (CRUD).
//
// @title           Todo List API
// @version         1.0
// @description     API REST para CRUD de Todo List com SQLite configurável
// @termsOfService  http://swagger.io/terms/
//
// @contact.name   API Support
// @contact.email  support@example.com
//
// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT
//
// @host      localhost:8080
// @BasePath  /
//
// @schemes   http
package main

import (
	"log"
	"net/http"

	_ "github.com/marcio/todo-app/backend/docs"
	"github.com/marcio/todo-app/backend/internal/config"
	"github.com/marcio/todo-app/backend/internal/handler"
	gormrepo "github.com/marcio/todo-app/backend/internal/repository/gorm"
	"github.com/marcio/todo-app/backend/internal/service"
	"github.com/marcio/todo-app/backend/pkg/database"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	db, err := database.NewConnection(cfg.Database)
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	repo := gormrepo.NewTodoRepository(db)
	todoService := service.NewTodoService(repo)
	router := handler.NewRouter(todoService)

	log.Printf("servidor iniciado em http://%s", cfg.ServerAddress())
	log.Printf("swagger disponível em http://%s/swagger/index.html", cfg.ServerAddress())
	log.Printf("banco: driver=%s dsn=%s", cfg.Database.Driver, cfg.Database.DSN)

	if err := http.ListenAndServe(cfg.ServerAddress(), router); err != nil {
		log.Fatalf("server: %v", err)
	}
}
