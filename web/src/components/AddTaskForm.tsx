import { useState } from 'react';
import { createTask } from '../api/client';

interface AddTaskFormProps {
  onCreated: () => void;
}

function defaultDueDateTime(): string {
  const d = new Date();
  d.setHours(17, 0, 0, 0);
  // datetime-local format: YYYY-MM-DDTHH:mm
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T17:00`;
}

export default function AddTaskForm({ onCreated }: AddTaskFormProps) {
  const [description, setDescription] = useState('');
  const [completeBy, setCompleteBy] = useState(defaultDueDateTime());
  const [error, setError] = useState('');
  const [submitting, setSubmitting] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    if (!description.trim()) {
      setError('Description is required.');
      return;
    }
    if (!completeBy) {
      setError('Complete-by date is required.');
      return;
    }
    setSubmitting(true);
    try {
      await createTask({
        description: description.trim(),
        complete_by: new Date(completeBy).toISOString(),
      });
      setDescription('');
      setCompleteBy(defaultDueDateTime());
      onCreated();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to create task.');
    } finally {
      setSubmitting(false);
    }
  };

  const descriptionId = 'add-description';
  const dueDateId = 'add-due-date';
  const errorId = 'add-form-error';

  return (
    <form
      onSubmit={handleSubmit}
      className="bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 rounded-lg p-4 mb-6"
      aria-label="Add a new task"
      noValidate
    >
      <h2 className="text-sm font-semibold text-gray-700 dark:text-gray-200 mb-3">Add Task</h2>
      {error && (
        <p id={errorId} role="alert" className="text-sm text-red-600 dark:text-red-400 mb-2">
          {error}
        </p>
      )}
      <div className="flex flex-col sm:flex-row gap-3">
        <div className="flex-1">
          <label htmlFor={descriptionId} className="sr-only">Description</label>
          <input
            id={descriptionId}
            type="text"
            placeholder="Task description"
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            aria-describedby={error ? errorId : undefined}
            aria-required="true"
            className="w-full border border-gray-300 dark:border-gray-600 rounded px-3 py-2 text-sm
                       bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100
                       placeholder-gray-400 dark:placeholder-gray-500
                       focus:outline-none focus:ring-2 focus:ring-blue-400 dark:focus:ring-blue-500"
          />
        </div>
        <div>
          <label htmlFor={dueDateId} className="sr-only">Due date and time</label>
          <input
            id={dueDateId}
            type="datetime-local"
            value={completeBy}
            onChange={(e) => setCompleteBy(e.target.value)}
            aria-required="true"
            className="border border-gray-300 dark:border-gray-600 rounded px-3 py-2 text-sm
                       bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100
                       focus:outline-none focus:ring-2 focus:ring-blue-400 dark:focus:ring-blue-500"
          />
        </div>
        <button
          type="submit"
          disabled={submitting || !description.trim()}
          className="px-4 py-2 bg-blue-600 hover:bg-blue-700 dark:bg-blue-500 dark:hover:bg-blue-600
                     text-white text-sm rounded disabled:opacity-50 disabled:cursor-not-allowed
                     focus:outline-none focus-visible:ring-2 focus-visible:ring-blue-500"
        >
          {submitting ? 'Adding…' : '+ Add'}
        </button>
      </div>
    </form>
  );
}
