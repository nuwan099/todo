import type { Task, FilterValue } from '../types';
import TaskRow from './TaskRow';

interface TaskListProps {
  tasks: Task[];
  loading: boolean;
  filter: FilterValue;
  onToggle: (id: string, currentlyCompleted: boolean) => Promise<void>;
  onDelete: (id: string) => Promise<void>;
}

const EMPTY_MESSAGES: Record<FilterValue, string> = {
  incomplete: 'No open tasks. Run `todo add` or use the form above to create one.',
  completed: 'No completed tasks yet.',
  overdue: 'No overdue tasks — you\'re on track!',
  all: 'No tasks yet. Add your first task using the form above.',
};

export default function TaskList({ tasks, loading, filter, onToggle, onDelete }: TaskListProps) {
  if (loading) {
    return (
      <div className="text-center py-8 text-gray-400 dark:text-gray-500" aria-live="polite" aria-busy="true">
        Loading…
      </div>
    );
  }

  if (tasks.length === 0) {
    return (
      <p className="text-center py-8 text-gray-500 dark:text-gray-400" aria-live="polite">
        {EMPTY_MESSAGES[filter]}
      </p>
    );
  }

  return (
    <div className="overflow-x-auto">
      <table className="w-full text-sm">
        <thead>
          <tr className="text-left text-xs text-gray-400 dark:text-gray-500 uppercase border-b border-gray-200 dark:border-gray-700">
            <th className="px-3 py-2">Status</th>
            <th className="px-3 py-2">ID</th>
            <th className="px-3 py-2">Description</th>
            <th className="px-3 py-2">Created</th>
            <th className="px-3 py-2">Due</th>
            <th className="px-3 py-2">Actions</th>
          </tr>
        </thead>
        <tbody>
          {tasks.map((task) => (
            <TaskRow key={task.id} task={task} onToggle={onToggle} onDelete={onDelete} />
          ))}
        </tbody>
      </table>
    </div>
  );
}
