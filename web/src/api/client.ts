import type { FilterValue, Task } from '../types';

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(path, options);
  if (!res.ok) {
    let message = `HTTP ${res.status}`;
    try {
      const body = await res.json() as { error?: string };
      if (body.error) message = body.error;
    } catch {
      // ignore parse error; use status message
    }
    throw new Error(message);
  }
  // 204 No Content has no body
  if (res.status === 204) return undefined as T;
  return res.json() as Promise<T>;
}

export async function listTasks(filter: FilterValue = 'incomplete'): Promise<Task[]> {
  return request<Task[]>(`/api/tasks?filter=${filter}`);
}

export interface CreateTaskBody {
  description: string;
  complete_by: string;
}

export async function createTask(body: CreateTaskBody): Promise<Task> {
  return request<Task>('/api/tasks', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });
}

export async function completeTask(id: string): Promise<Task> {
  return request<Task>(`/api/tasks/${id}/complete`, { method: 'PATCH' });
}

export async function uncompleteTask(id: string): Promise<Task> {
  return request<Task>(`/api/tasks/${id}/uncomplete`, { method: 'PATCH' });
}

export async function deleteTask(id: string): Promise<void> {
  return request<void>(`/api/tasks/${id}`, { method: 'DELETE' });
}

export async function purgeTasks(): Promise<void> {
  return request<void>('/api/tasks', {
    method: 'DELETE',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ confirm: 'purge-all' }),
  });
}
