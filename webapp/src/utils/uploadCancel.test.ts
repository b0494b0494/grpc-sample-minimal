import { afterEach, describe, expect, it, vi } from 'vitest';
import { UploadTask } from '../types';
import { applyTaskUpdate } from './taskState';
import { UploadWorkerManager } from './uploadWorkerManager';

afterEach(() => vi.unstubAllGlobals());

describe('upload cancel', () => {
  it('aborts the request that the worker is sending', async () => {
    let listener: (event: any) => Promise<void> = async () => {};
    const posted: any[] = [];
    const self = {
      addEventListener: (_: string, l: typeof listener) => (listener = l),
      postMessage: (m: any) => posted.push(m),
    };
    let signal: AbortSignal | undefined;
    const fetch = (_: string, init: RequestInit) => {
      signal = init.signal ?? undefined;
      return new Promise((_resolve, reject) =>
        signal?.addEventListener('abort', () => reject(new Error('aborted'))),
      );
    };
    const code = (new UploadWorkerManager() as any).getWorkerCode();
    new Function('self', 'fetch', code)(self, fetch);

    const upload = listener({
      data: { type: 'UPLOAD_TASK', payload: { taskId: 't', fileData: new ArrayBuffer(1), fileName: 'a.txt' } },
    });
    await listener({ data: { type: 'CANCEL_TASK', payload: { taskId: 't' } } });

    expect(signal?.aborted).toBe(true);
    await upload;
    expect(posted.filter((m) => m.type !== 'PROGRESS_UPDATE')).toEqual([]);
  });

  it('does not send a file cancelled while it is being read', async () => {
    const manager = new UploadWorkerManager() as any;
    const postMessage = vi.fn();
    manager.initialized = true;
    manager.worker = { postMessage };

    const upload = manager.uploadTask('t', new File(['x'], 'a.txt'), 's3', 'http://localhost');
    manager.cancelTask('t');

    await expect(upload).rejects.toThrow('Upload cancelled');
    expect(manager.isCancelled('t')).toBe(true);
    expect(postMessage.mock.calls.map(([m]) => m.type)).not.toContain('UPLOAD_TASK');
  });

  it('keeps a cancelled task cancelled', () => {
    const task = { id: 't', status: 'cancelled' } as UploadTask;
    expect(applyTaskUpdate(task, { status: 'success' }).status).toBe('cancelled');
    expect(applyTaskUpdate({ ...task, status: 'uploading' }, { status: 'success' }).status).toBe('success');
  });
});
