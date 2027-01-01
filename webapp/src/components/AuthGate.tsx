import React, { useEffect, useState } from 'react';
import { Alert, Button, Form } from 'react-bootstrap';
import { apiFetch, login, setUnauthorizedHandler } from '../services/api';

// ログインするまで中身を描かない。ログアウトや期限切れでログイン画面に戻る。
export const AuthGate: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [loggedIn, setLoggedIn] = useState<boolean | null>(null);
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');

  useEffect(() => {
    setUnauthorizedHandler(() => setLoggedIn(false));
    apiFetch('/api/session')
      .then((res) => setLoggedIn(res.ok))
      .catch(() => setLoggedIn(false));
  }, []);

  if (loggedIn === null) return null;
  if (loggedIn) return <>{children}</>;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    try {
      if (await login(password)) {
        setPassword('');
        setLoggedIn(true);
      } else {
        setError('Login failed. Check the password.');
      }
    } catch {
      setError('Cannot reach the server.');
    }
  };

  return (
    <Form onSubmit={handleSubmit} className="mx-auto mt-5 p-4 bg-white rounded-lg shadow-md" style={{ maxWidth: 360 }}>
      <h1 className="h4 mb-3">Log in</h1>
      {error && <Alert variant="danger">{error}</Alert>}
      <Form.Group controlId="password" className="mb-3">
        <Form.Label>Password</Form.Label>
        <Form.Control
          type="password"
          autoComplete="current-password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          required
        />
      </Form.Group>
      <Button type="submit" className="w-100">Log in</Button>
    </Form>
  );
};
