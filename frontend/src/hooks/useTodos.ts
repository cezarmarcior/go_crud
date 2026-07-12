import { useCallback, useEffect, useState } from 'react'
import { todoApi, type Todo } from '../api/todoApi'

export function useTodos() {
  const [todos, setTodos] = useState<Todo[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const refresh = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const data = await todoApi.list()
      setTodos(data)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Erro ao carregar')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    refresh()
  }, [refresh])

  const create = async (title: string, description: string) => {
    await todoApi.create({ title, description })
    await refresh()
  }

  const toggle = async (todo: Todo) => {
    await todoApi.update(todo.id, { completed: !todo.completed })
    await refresh()
  }

  const remove = async (id: string) => {
    await todoApi.delete(id)
    await refresh()
  }

  return { todos, loading, error, create, toggle, remove, refresh }
}
