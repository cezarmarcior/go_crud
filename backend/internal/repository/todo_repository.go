package repository

import "github.com/marcio/todo-app/backend/internal/domain"

// TodoRepository define o contrato de persistência.
// Implementações concretas (SQLite, PostgreSQL) ficam isoladas,
// permitindo trocar o banco alterando apenas a configuração e o driver.
type TodoRepository interface {
	Create(todo *domain.Todo) error
	FindAll() ([]domain.Todo, error)
	FindByID(id string) (*domain.Todo, error)
	Update(todo *domain.Todo) error
	Delete(id string) error
}
