import { UploadTask } from '../types';

// キャンセルは最終状態。後から届いた進捗や結果で上書きしない
export const applyTaskUpdate = (task: UploadTask, updates: Partial<UploadTask>): UploadTask =>
  task.status === 'cancelled' ? task : { ...task, ...updates };
