package service

import (
	"errors"
	"strings"
	"time"

	"github.com/marcio/todo-app/backend/internal/domain"
	"github.com/marcio/todo-app/backend/internal/repository"
	"gorm.io/gorm"
)

var (
	ErrTodoNotFound   = errors.New("todo não encontrado")
	ErrInvalidTitle   = errors.New("título é obrigatório")
	ErrInvalidPayload = errors.New("payload inválido")
)

type TodoService struct {
	repo repository.TodoRepository
}

func NewTodoService(repo repository.TodoRepository) *TodoService {
	return &TodoService{repo: repo}
}

func (s *TodoService) Create(input domain.CreateTodoInput) (*domain.Todo, error) {
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return nil, ErrInvalidTitle
	}

	todo := domain.NewTodo(title, strings.TrimSpace(input.Description))
	if err := s.repo.Create(todo); err != nil {
		return nil, err
	}
	return todo, nil
}

func (s *TodoService) List() ([]domain.Todo, error) {
	return s.repo.FindAll()
}

func (s *TodoService) GetByID(id string) (*domain.Todo, error) {
	todo, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if todo == nil {
		return nil, ErrTodoNotFound
	}
	return todo, nil
}

func (s *TodoService) Update(id string, input domain.UpdateTodoInput) (*domain.Todo, error) {
	todo, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	if input.Title != nil {
		title := strings.TrimSpace(*input.Title)
		if title == "" {
			return nil, ErrInvalidTitle
		}
		todo.Title = title
	}
	if input.Description != nil {
		todo.Description = strings.TrimSpace(*input.Description)
	}
	if input.Completed != nil {
		todo.Completed = *input.Completed
	}

	todo.UpdatedAt = time.Now().UTC()
	if err := s.repo.Update(todo); err != nil {
		return nil, err
	}
	return todo, nil
}

func (s *TodoService) Delete(id string) error {
	if err := s.repo.Delete(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrTodoNotFound
		}
		return err
	}
	return nil
}
