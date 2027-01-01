import { afterEach, describe, expect, it, vi } from 'vitest';
import { apiFetch, logout, setUnauthorizedHandler } from '../services/api';
import { UploadWorkerManager } from './uploadWorkerManager';

afterEach(() => vi.unstubAllGlobals());

const respond = (status: number) => vi.fn(async () => new Response(null, { status }));

describe('login expiry', () => {
  it('reports 401 and nothing else', async () => {
    const expired = vi.fn();
    setUnauthorizedHandler(expired);
    vi.stubGlobal('fetch', respond(204));
    await apiFetch('/api/session');
    expect(expired).not.toHaveBeenCalled();
    vi.stubGlobal('fetch', respond(401));
    expect((await apiFetch('/api/session')).status).toBe(401);
    expect(expired).toHaveBeenCalledTimes(1);
  });

  it('returns to the login screen after logout', async () => {
    const expired = vi.fn();
    setUnauthorizedHandler(expired);
    const fetch = respond(204);
    vi.stubGlobal('fetch', fetch);
    await logout();
    expect(fetch).toHaveBeenCalledWith('/api/logout', { method: 'POST' });
    expect(expired).toHaveBeenCalled();
  });

  it('uploads to the given origin and reports 401 from the worker', async () => {
    let listener: (event: any) => Promise<void> = async () => {};
    const posted: any[] = [];
    const self = {
      addEventListener: (_: string, l: typeof listener) => (listener = l),
      postMessage: (m: any) => posted.push(m),
    };
    const fetch = respond(401);
    const manager = new UploadWorkerManager() as any;
    new Function('self', 'fetch', manager.getWorkerCode())(self, fetch);
    await listener({
      data: {
        type: 'UPLOAD_TASK',
        payload: { taskId: 't', fileData: new ArrayBuffer(1), fileName: 'a.txt', apiBaseUrl: 'http://127.0.0.1:8080' },
      },
    });
    expect((fetch.mock.calls[0] as unknown[])[0]).toBe('http://127.0.0.1:8080/api/upload-file');

    const expired = vi.fn();
    setUnauthorizedHandler(expired);
    posted.forEach((m) => manager.handleWorkerMessage(m));
    expect(expired).toHaveBeenCalled();
  });
});
