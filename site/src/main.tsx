import { createRoot, hydrateRoot } from 'react-dom/client';
import { App } from './App';
import './globals.css';

const root = document.getElementById('root');
if (!root) throw new Error('missing #root');
if (root.firstElementChild) hydrateRoot(root, <App />);
else createRoot(root).render(<App />);
