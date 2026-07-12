package graphql

import (
	"github.com/graphql-go/graphql"
	"github.com/marcio/todo-app/bff/internal/client"
)

type Schema struct {
	Schema graphql.Schema
}

func NewSchema(backend *client.BackendClient) (*Schema, error) {
	todoType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Todo",
		Fields: graphql.Fields{
			"id": &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
			"title": &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
			"description": &graphql.Field{Type: graphql.String},
			"completed": &graphql.Field{Type: graphql.NewNonNull(graphql.Boolean)},
			"createdAt": &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
			"updatedAt": &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
		},
	})

	createTodoInput := graphql.NewInputObject(graphql.InputObjectConfig{
		Name: "CreateTodoInput",
		Fields: graphql.InputObjectConfigFieldMap{
			"title":       &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.String)},
			"description": &graphql.InputObjectFieldConfig{Type: graphql.String},
		},
	})

	updateTodoInput := graphql.NewInputObject(graphql.InputObjectConfig{
		Name: "UpdateTodoInput",
		Fields: graphql.InputObjectConfigFieldMap{
			"title":       &graphql.InputObjectFieldConfig{Type: graphql.String},
			"description": &graphql.InputObjectFieldConfig{Type: graphql.String},
			"completed":   &graphql.InputObjectFieldConfig{Type: graphql.Boolean},
		},
	})

	rootQuery := graphql.NewObject(graphql.ObjectConfig{
		Name: "Query",
		Fields: graphql.Fields{
			"todos": &graphql.Field{
				Type: graphql.NewList(todoType),
				Resolve: func(p graphql.ResolveParams) (any, error) {
					todos, err := backend.ListTodos()
					if err != nil {
						return nil, err
					}
					return mapTodos(todos), nil
				},
			},
			"todo": &graphql.Field{
				Type: todoType,
				Args: graphql.FieldConfigArgument{
					"id": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
				},
				Resolve: func(p graphql.ResolveParams) (any, error) {
					id := p.Args["id"].(string)
					todo, err := backend.GetTodo(id)
					if err != nil {
						return nil, err
					}
					return mapTodo(*todo), nil
				},
			},
		},
	})

	rootMutation := graphql.NewObject(graphql.ObjectConfig{
		Name: "Mutation",
		Fields: graphql.Fields{
			"createTodo": &graphql.Field{
				Type: todoType,
				Args: graphql.FieldConfigArgument{
					"input": &graphql.ArgumentConfig{Type: graphql.NewNonNull(createTodoInput)},
				},
				Resolve: func(p graphql.ResolveParams) (any, error) {
					input := p.Args["input"].(map[string]any)
					desc, _ := input["description"].(string)
					todo, err := backend.CreateTodo(client.CreateTodoInput{
						Title:       input["title"].(string),
						Description: desc,
					})
					if err != nil {
						return nil, err
					}
					return mapTodo(*todo), nil
				},
			},
			"updateTodo": &graphql.Field{
				Type: todoType,
				Args: graphql.FieldConfigArgument{
					"id":    &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
					"input": &graphql.ArgumentConfig{Type: graphql.NewNonNull(updateTodoInput)},
				},
				Resolve: func(p graphql.ResolveParams) (any, error) {
					id := p.Args["id"].(string)
					input := p.Args["input"].(map[string]any)

					updateInput := client.UpdateTodoInput{}
					if title, ok := input["title"].(string); ok {
						updateInput.Title = &title
					}
					if desc, ok := input["description"].(string); ok {
						updateInput.Description = &desc
					}
					if completed, ok := input["completed"].(bool); ok {
						updateInput.Completed = &completed
					}

					todo, err := backend.UpdateTodo(id, updateInput)
					if err != nil {
						return nil, err
					}
					return mapTodo(*todo), nil
				},
			},
			"deleteTodo": &graphql.Field{
				Type: graphql.Boolean,
				Args: graphql.FieldConfigArgument{
					"id": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
				},
				Resolve: func(p graphql.ResolveParams) (any, error) {
					id := p.Args["id"].(string)
					if err := backend.DeleteTodo(id); err != nil {
						return false, err
					}
					return true, nil
				},
			},
		},
	})

	schema, err := graphql.NewSchema(graphql.SchemaConfig{
		Query:    rootQuery,
		Mutation: rootMutation,
	})
	if err != nil {
		return nil, err
	}

	return &Schema{Schema: schema}, nil
}

func mapTodo(t client.Todo) map[string]any {
	return map[string]any{
		"id":          t.ID,
		"title":       t.Title,
		"description": t.Description,
		"completed":   t.Completed,
		"createdAt":   t.CreatedAt,
		"updatedAt":   t.UpdatedAt,
	}
}

func mapTodos(todos []client.Todo) []map[string]any {
	result := make([]map[string]any, len(todos))
	for i, t := range todos {
		result[i] = mapTodo(t)
	}
	return result
}
