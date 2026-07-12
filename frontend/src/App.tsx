import { TodoForm } from './components/TodoForm'
import { TodoList } from './components/TodoList'
import { useTodos } from './hooks/useTodos'
import './App.css'

export default function App() {
  const { todos, loading, error, create, toggle, remove } = useTodos()

  return (
    <div className="app">
      <header>
        <h1>Todo List</h1>
        <p className="subtitle">Frontend Web → Backend REST (porta 8080)</p>
      </header>

      <main>
        <TodoForm onSubmit={create} />

        {loading && <p className="status">Carregando...</p>}
        {error && <p className="error">{error}</p>}
        {!loading && !error && (
          <TodoList todos={todos} onToggle={toggle} onDelete={remove} />
        )}
      </main>
    </div>
  )
}
