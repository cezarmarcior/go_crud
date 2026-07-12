package service

import (
	"testing"

	"github.com/marcio/todo-app/backend/internal/domain"
)

type mockRepo struct {
	todos map[string]*domain.Todo
}

func (m *mockRepo) Create(todo *domain.Todo) error {
	m.todos[todo.ID] = todo
	return nil
}

func (m *mockRepo) FindAll() ([]domain.Todo, error) {
	result := make([]domain.Todo, 0, len(m.todos))
	for _, t := range m.todos {
		result = append(result, *t)
	}
	return result, nil
}

func (m *mockRepo) FindByID(id string) (*domain.Todo, error) {
	if t, ok := m.todos[id]; ok {
		return t, nil
	}
	return nil, nil
}

func (m *mockRepo) Update(todo *domain.Todo) error {
	m.todos[todo.ID] = todo
	return nil
}

func (m *mockRepo) Delete(id string) error {
	delete(m.todos, id)
	return nil
}

func TestTodoService_CreateAndGet(t *testing.T) {
	repo := &mockRepo{todos: make(map[string]*domain.Todo)}
	svc := NewTodoService(repo)

	created, err := svc.Create(domain.CreateTodoInput{
		Title:       "Teste",
		Description: "Descrição",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	found, err := svc.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if found.Title != "Teste" {
		t.Errorf("esperado Teste, got %s", found.Title)
	}
}

func TestTodoService_CreateEmptyTitle(t *testing.T) {
	repo := &mockRepo{todos: make(map[string]*domain.Todo)}
	svc := NewTodoService(repo)

	_, err := svc.Create(domain.CreateTodoInput{Title: "   "})
	if err != ErrInvalidTitle {
		t.Errorf("esperado ErrInvalidTitle, got %v", err)
	}
}
