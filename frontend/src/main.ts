import '@fontsource/pixelify-sans/latin-400.css';
import '@fontsource/pixelify-sans/latin-500.css';
import '@fontsource/pixelify-sans/latin-600.css';
import '@fontsource/pixelify-sans/latin-700.css';
import '@fontsource/silkscreen/latin-400.css';
import '@fontsource/silkscreen/latin-700.css';
import '@fontsource/jersey-10/latin-400.css';
import './lib/styles/tokens.css';
import { mount } from 'svelte';
import App from './App.svelte';

// Mark the document route before first paint so panel windows stay transparent.
const hash = window.location.hash;
document.body.dataset.route = hash === '#/settings' ? 'settings' : hash === '#/popup' ? 'popup' : 'panel';

const app = mount(App, {
  target: document.getElementById('app')!
});

export default app;
