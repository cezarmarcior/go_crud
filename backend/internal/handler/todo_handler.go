package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/marcio/todo-app/backend/internal/domain"
	"github.com/marcio/todo-app/backend/internal/service"
)

type TodoHandler struct {
	service *service.TodoService
}

func NewTodoHandler(svc *service.TodoService) *TodoHandler {
	return &TodoHandler{service: svc}
}

// CreateTodo godoc
// @Summary      Criar todo
// @Description  Cria um novo item na lista de tarefas
// @Tags         todos
// @Accept       json
// @Produce      json
// @Param        todo  body      domain.CreateTodoInput  true  "Dados do todo"
// @Success      201   {object}  domain.Todo
// @Failure      400   {object}  domain.ErrorResponse
// @Failure      500   {object}  domain.ErrorResponse
// @Router       /todos [post]
func (h *TodoHandler) CreateTodo(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateTodoInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}

	todo, err := h.service.Create(input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, todo)
}

// ListTodos godoc
// @Summary      Listar todos
// @Description  Retorna todos os itens da lista de tarefas
// @Tags         todos
// @Produce      json
// @Success      200  {array}   domain.Todo
// @Failure      500  {object}  domain.ErrorResponse
// @Router       /todos [get]
func (h *TodoHandler) ListTodos(w http.ResponseWriter, r *http.Request) {
	todos, err := h.service.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erro ao listar todos")
		return
	}
	if todos == nil {
		todos = []domain.Todo{}
	}
	writeJSON(w, http.StatusOK, todos)
}

// GetTodo godoc
// @Summary      Buscar todo por ID
// @Description  Retorna um item específico da lista
// @Tags         todos
// @Produce      json
// @Param        id   path      string  true  "ID do todo"
// @Success      200  {object}  domain.Todo
// @Failure      404  {object}  domain.ErrorResponse
// @Failure      500  {object}  domain.ErrorResponse
// @Router       /todos/{id} [get]
func (h *TodoHandler) GetTodo(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	todo, err := h.service.GetByID(id)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, todo)
}

// UpdateTodo godoc
// @Summary      Atualizar todo
// @Description  Atualiza parcialmente um item da lista
// @Tags         todos
// @Accept       json
// @Produce      json
// @Param        id    path      string                 true  "ID do todo"
// @Param        todo  body      domain.UpdateTodoInput true  "Campos a atualizar"
// @Success      200   {object}  domain.Todo
// @Failure      400   {object}  domain.ErrorResponse
// @Failure      404   {object}  domain.ErrorResponse
// @Failure      500   {object}  domain.ErrorResponse
// @Router       /todos/{id} [put]
func (h *TodoHandler) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var input domain.UpdateTodoInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}

	todo, err := h.service.Update(id, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, todo)
}

// DeleteTodo godoc
// @Summary      Remover todo
// @Description  Remove um item da lista
// @Tags         todos
// @Param        id   path  string  true  "ID do todo"
// @Success      204
// @Failure      404  {object}  domain.ErrorResponse
// @Failure      500  {object}  domain.ErrorResponse
// @Router       /todos/{id} [delete]
func (h *TodoHandler) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.service.Delete(id); err != nil {
		h.handleServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *TodoHandler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrTodoNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrInvalidTitle), errors.Is(err, service.ErrInvalidPayload):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "erro interno")
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, domain.ErrorResponse{Error: message})
}
