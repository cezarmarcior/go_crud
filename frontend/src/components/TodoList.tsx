import type { Todo } from '../api/todoApi'

interface TodoListProps {
  todos: Todo[]
  onToggle: (todo: Todo) => void
  onDelete: (id: string) => void
}

export function TodoList({ todos, onToggle, onDelete }: TodoListProps) {
  if (todos.length === 0) {
    return <p className="empty">Nenhuma tarefa ainda. Adicione a primeira!</p>
  }

  return (
    <ul className="todo-list">
      {todos.map((todo) => (
        <li key={todo.id} className={todo.completed ? 'completed' : ''}>
          <label>
            <input
              type="checkbox"
              checked={todo.completed}
              onChange={() => onToggle(todo)}
            />
            <div>
              <strong>{todo.title}</strong>
              {todo.description && <p>{todo.description}</p>}
            </div>
          </label>
          <button className="danger" onClick={() => onDelete(todo.id)}>
            Remover
          </button>
        </li>
      ))}
    </ul>
  )
}
