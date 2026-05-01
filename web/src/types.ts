export interface Task {
  id: string;
  description: string;
  created_at: string;
  complete_by?: string;
  is_completed: boolean;
  is_overdue: boolean;
}

export type FilterValue = 'incomplete' | 'completed' | 'overdue' | 'all';

export interface ApiError {
  error: string;
}
