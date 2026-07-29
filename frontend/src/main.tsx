import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import './index.css';
import App from './App';
import { configWarnings } from './config';

// A bad setting does not stop the app, it falls back to a default, but whoever
// is running it has to be able to see that it happened.
for (const warning of configWarnings) {
  console.warn(`configuration warning: ${warning.setting}: ${warning.message}`);
}

const container = document.getElementById('root');
if (container === null) {
  throw new Error('index.html is missing the #root element');
}

createRoot(container).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
