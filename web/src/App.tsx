import { useState, useEffect, useCallback } from 'react';
import { listTasks, completeTask, uncompleteTask, deleteTask } from './api/client';
import type { Task, FilterValue } from './types';
import FilterTabs from './components/FilterTabs';
import TaskList from './components/TaskList';
import AddTaskForm from './components/AddTaskForm';

export default function App() {
  const [tasks, setTasks] = useState<Task[]>([]);
  const [filter, setFilter] = useState<FilterValue>('incomplete');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  // Dark mode: default to dark; persist preference in localStorage.
  const [dark, setDark] = useState<boolean>(() => {
    const saved = localStorage.getItem('theme');
    return saved !== null ? saved === 'dark' : true;
  });

  useEffect(() => {
    document.documentElement.classList.toggle('dark', dark);
    localStorage.setItem('theme', dark ? 'dark' : 'light');
  }, [dark]);

  const fetchTasks = useCallback(async (f: FilterValue) => {
    setLoading(true);
    setError('');
    try {
      const data = await listTasks(f);
      setTasks(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load tasks.');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void fetchTasks(filter);
  }, [filter, fetchTasks]);

  const handleFilterChange = (f: FilterValue) => {
    setFilter(f);
  };

  const handleToggle = async (id: string, currentlyCompleted: boolean) => {
    setError('');
    try {
      if (currentlyCompleted) {
        await uncompleteTask(id);
      } else {
        await completeTask(id);
      }
      await fetchTasks(filter);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to update task.');
    }
  };

  const handleDelete = async (id: string) => {
    setError('');
    try {
      await deleteTask(id);
      await fetchTasks(filter);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to delete task.');
    }
  };

  const handleCreated = () => {
    void fetchTasks(filter);
  };

  return (
    <div className="min-h-screen bg-gray-50 dark:bg-gray-900">
      <header className="bg-white dark:bg-gray-800 border-b border-gray-200 dark:border-gray-700 px-6 py-4 flex items-center">
        <h1 className="text-xl font-bold text-gray-800 dark:text-gray-100">📋 Todo</h1>
        <button
          onClick={() => setDark(d => !d)}
          aria-label={dark ? 'Switch to light mode' : 'Switch to dark mode'}
          className="ml-auto text-sm px-3 py-1 rounded border border-gray-200 dark:border-gray-600
                     text-gray-600 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700
                     focus:outline-none focus-visible:ring-2 focus-visible:ring-blue-500 transition-colors"
        >
          {dark ? '☀ Light' : '🌙 Dark'}
        </button>
      </header>

      <main className="max-w-4xl mx-auto px-4 py-6">
        <AddTaskForm onCreated={handleCreated} />

        {error && (
          <div role="alert" className="mb-4 px-4 py-3 bg-red-50 dark:bg-red-950 border border-red-200 dark:border-red-800 rounded text-sm text-red-700 dark:text-red-400">
            {error}
          </div>
        )}

        <div className="bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 rounded-lg p-4">
          <FilterTabs active={filter} onChange={handleFilterChange} />
          <TaskList
            tasks={tasks}
            loading={loading}
            filter={filter}
            onToggle={handleToggle}
            onDelete={handleDelete}
          />
        </div>
      </main>
    </div>
  );
}
