package gormrepo

import (
	"errors"

	"github.com/marcio/todo-app/backend/internal/domain"
	"github.com/marcio/todo-app/backend/internal/repository"
	"gorm.io/gorm"
)

type todoRepository struct {
	db *gorm.DB
}

func NewTodoRepository(db *gorm.DB) repository.TodoRepository {
	return &todoRepository{db: db}
}

func (r *todoRepository) Create(todo *domain.Todo) error {
	return r.db.Create(todo).Error
}

func (r *todoRepository) FindAll() ([]domain.Todo, error) {
	var todos []domain.Todo
	err := r.db.Order("created_at DESC").Find(&todos).Error
	return todos, err
}

func (r *todoRepository) FindByID(id string) (*domain.Todo, error) {
	var todo domain.Todo
	err := r.db.First(&todo, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &todo, nil
}

func (r *todoRepository) Update(todo *domain.Todo) error {
	return r.db.Save(todo).Error
}

func (r *todoRepository) Delete(id string) error {
	result := r.db.Delete(&domain.Todo{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
