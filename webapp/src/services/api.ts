// API は画面と同じオリジンにある。401 が返ったら、ログイン画面に戻す。
let onUnauthorized = () => {};

export const setUnauthorizedHandler = (handler: () => void) => {
  onUnauthorized = handler;
};

export const reportUnauthorized = () => onUnauthorized();

export const apiFetch = async (url: string, init?: RequestInit): Promise<Response> => {
  const response = await fetch(url, init);
  if (response.status === 401) reportUnauthorized();
  return response;
};

export const login = async (password: string): Promise<boolean> => {
  const response = await fetch('/api/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ password }),
  });
  return response.ok;
};

export const logout = async () => {
  await fetch('/api/logout', { method: 'POST' });
  reportUnauthorized();
};
