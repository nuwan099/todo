import type { Task } from '../types';

interface TaskRowProps {
  task: Task;
  onToggle: (id: string, currentlyCompleted: boolean) => Promise<void>;
  onDelete: (id: string) => Promise<void>;
}

function formatDate(iso: string | undefined): string {
  if (!iso) return '—';
  try {
    return new Date(iso).toLocaleString(undefined, {
      dateStyle: 'medium',
      timeStyle: 'short',
    });
  } catch {
    return iso;
  }
}

export default function TaskRow({ task, onToggle, onDelete }: TaskRowProps) {
  const statusLabel = task.is_completed ? 'DONE' : task.is_overdue ? 'OVERDUE' : 'OPEN';
  const statusClass = task.is_completed
    ? 'text-gray-400'
    : task.is_overdue
    ? 'text-red-600 font-semibold'
    : 'text-green-700';

  const handleToggle = () => onToggle(task.id, task.is_completed);
  const handleDelete = async () => {
    if (window.confirm(`Delete task "${task.description}"?`)) {
      await onDelete(task.id);
    }
  };

  return (
    <tr className="border-b border-gray-100 hover:bg-gray-50">
      <td className="px-3 py-2 whitespace-nowrap">
        <span className={`text-xs font-mono uppercase ${statusClass}`}>{statusLabel}</span>
      </td>
      <td className="px-3 py-2 text-xs text-gray-400 font-mono whitespace-nowrap">{task.id.slice(0, 8)}</td>
      <td className="px-3 py-2 max-w-xs">
        <span className={task.is_completed ? 'line-through text-gray-400' : ''}>{task.description}</span>
      </td>
      <td className="px-3 py-2 text-sm text-gray-500 whitespace-nowrap">{formatDate(task.created_at)}</td>
      <td className="px-3 py-2 text-sm text-gray-500 whitespace-nowrap">{formatDate(task.complete_by)}</td>
      <td className="px-3 py-2 whitespace-nowrap">
        <button
          onClick={handleToggle}
          aria-label={task.is_completed ? `Unmark "${task.description}" as done` : `Mark "${task.description}" as done`}
          className="mr-2 text-xs px-2 py-1 rounded border border-gray-300 hover:bg-gray-100 focus:outline-none focus-visible:ring-2 focus-visible:ring-blue-500"
        >
          {task.is_completed ? '↩ Undo' : '✓ Done'}
        </button>
        <button
          onClick={handleDelete}
          aria-label={`Delete "${task.description}"`}
          className="text-xs px-2 py-1 rounded border border-red-300 text-red-600 hover:bg-red-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-red-400"
        >
          🗑 Delete
        </button>
      </td>
    </tr>
  );
}
