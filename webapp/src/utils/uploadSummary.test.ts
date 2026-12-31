import { describe, expect, it } from 'vitest';
import { getUploadWorkerManager } from './uploadWorkerManager';

describe('uploadTask', () => {
  it('reports whether the upload succeeded', async () => {
    const manager = getUploadWorkerManager() as any;
    manager.initialized = true;
    for (const success of [true, false]) {
      manager.worker = {
        postMessage: (message: any) =>
          manager.handleWorkerMessage({
            type: 'TASK_COMPLETE',
            payload: { taskId: message.payload.taskId, success },
          }),
      };
      await expect(
        manager.uploadTask(`t-${success}`, new File(['x'], 'a.txt'), 's3', 'http://localhost'),
      ).resolves.toBe(success);
    }
  });
});
