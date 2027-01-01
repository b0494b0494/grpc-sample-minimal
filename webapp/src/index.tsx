import React from 'react';
import ReactDOM from 'react-dom/client';
import { BrowserRouter } from 'react-router-dom';
import './index.css';
import App from './App';
import { AuthGate } from './components/AuthGate';
import { UploadQueueProvider } from './contexts/UploadQueueContext';

const rootElement = document.getElementById('root');
if (!rootElement) throw new Error('Failed to find the root element');
const root = ReactDOM.createRoot(rootElement);
root.render(
  <React.StrictMode>
    <BrowserRouter>
      <AuthGate>
        <UploadQueueProvider>
          <App />
        </UploadQueueProvider>
      </AuthGate>
    </BrowserRouter>
  </React.StrictMode>
);
