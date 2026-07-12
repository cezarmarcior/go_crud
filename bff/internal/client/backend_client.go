package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Todo struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type CreateTodoInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type UpdateTodoInput struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	Completed   *bool   `json:"completed,omitempty"`
}

type BackendClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewBackendClient(baseURL string) *BackendClient {
	return &BackendClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *BackendClient) ListTodos() ([]Todo, error) {
	resp, err := c.doRequest(http.MethodGet, "/api/v1/todos", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var todos []Todo
	if err := json.NewDecoder(resp.Body).Decode(&todos); err != nil {
		return nil, err
	}
	return todos, nil
}

func (c *BackendClient) GetTodo(id string) (*Todo, error) {
	resp, err := c.doRequest(http.MethodGet, fmt.Sprintf("/api/v1/todos/%s", id), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("todo não encontrado")
	}

	var todo Todo
	if err := json.NewDecoder(resp.Body).Decode(&todo); err != nil {
		return nil, err
	}
	return &todo, nil
}

func (c *BackendClient) CreateTodo(input CreateTodoInput) (*Todo, error) {
	resp, err := c.doRequest(http.MethodPost, "/api/v1/todos", input)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var todo Todo
	if err := json.NewDecoder(resp.Body).Decode(&todo); err != nil {
		return nil, err
	}
	return &todo, nil
}

func (c *BackendClient) UpdateTodo(id string, input UpdateTodoInput) (*Todo, error) {
	resp, err := c.doRequest(http.MethodPut, fmt.Sprintf("/api/v1/todos/%s", id), input)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("todo não encontrado")
	}

	var todo Todo
	if err := json.NewDecoder(resp.Body).Decode(&todo); err != nil {
		return nil, err
	}
	return &todo, nil
}

func (c *BackendClient) DeleteTodo(id string) error {
	resp, err := c.doRequest(http.MethodDelete, fmt.Sprintf("/api/v1/todos/%s", id), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("todo não encontrado")
	}
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("erro ao deletar: %s", string(body))
	}
	return nil
}

func (c *BackendClient) doRequest(method, path string, body any) (*http.Response, error) {
	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reqBody = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, c.baseURL+path, reqBody)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 && method != http.MethodDelete {
		defer resp.Body.Close()
		data, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("backend retornou %d: %s", resp.StatusCode, string(data))
	}

	return resp, nil
}
