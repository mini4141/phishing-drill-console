import { mount } from 'svelte';
import Taskpane from './Taskpane.svelte';
import { loadOffice } from './office';

// Office.js is only loaded inside Outlook; ?mock=1 runs the pane standalone (used by Playwright).
await loadOffice();
mount(Taskpane, { target: document.getElementById('app')! });
